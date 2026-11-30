param(
  [double]$IntervalSeconds = 2,
  [switch]$SaveLog,
  [string]$LogPath = "",
  [double]$IdleThresholdPct = 1.0,
  [double]$SpikeThresholdPct = 8.0
)

$cores = [Environment]::ProcessorCount
$intervalMs = [Math]::Max(500, [int]($IntervalSeconds * 1000))
$prev = @{}
$hasBaseline = $false
$lastSampleUtc = [DateTime]::UtcNow

$totalSamples = 0
$sumTotalCpu = 0.0
$sumTotalGpu = 0.0
$sumTotalRam = 0.0

$activeSamples = 0
$sumActiveCpu = 0.0
$sumActiveGpu = 0.0
$sumActiveRam = 0.0

$idleSamples = 0
$sumIdleCpu = 0.0
$sumIdleGpu = 0.0
$sumIdleRam = 0.0

$peakCpu = 0.0
$peakGpu = 0.0
$peakRam = 0.0

$runtimeLogs = New-Object System.Collections.Generic.List[string]
$lastSavedMessage = ""

function Reset-ProfileStats {
  $script:totalSamples = 0
  $script:sumTotalCpu = 0.0
  $script:sumTotalGpu = 0.0
  $script:sumTotalRam = 0.0
  $script:activeSamples = 0
  $script:sumActiveCpu = 0.0
  $script:sumActiveGpu = 0.0
  $script:sumActiveRam = 0.0
  $script:idleSamples = 0
  $script:sumIdleCpu = 0.0
  $script:sumIdleGpu = 0.0
  $script:sumIdleRam = 0.0
  $script:peakCpu = 0.0
  $script:peakGpu = 0.0
  $script:peakRam = 0.0
  $script:runtimeLogs.Clear()
  $script:lastSavedMessage = "Stats reset."
}

function Resolve-ProfileLogPath {
  param([string]$RequestedPath)
  if ($RequestedPath -and $RequestedPath.Trim() -ne "") {
    return $RequestedPath.Trim()
  }
  $appData = $env:APPDATA
  if (-not $appData) {
    $appData = [Environment]::GetFolderPath('ApplicationData')
  }
  $logDir = Join-Path $appData "FreeMatrix Studios\Vinta\logs"
  $stamp = Get-Date -Format "yyyyMMdd-HHmmss"
  return Join-Path $logDir "resource-profile-$stamp.log"
}

function Save-ProfileLog {
  param([string]$TargetPath)
  $resolved = Resolve-ProfileLogPath -RequestedPath $TargetPath
  $dir = Split-Path -Parent $resolved
  if ($dir -and -not (Test-Path $dir)) {
    New-Item -ItemType Directory -Path $dir -Force | Out-Null
  }

  $runningAvgCpu = if ($totalSamples -gt 0) { [Math]::Round($sumTotalCpu / $totalSamples, 2) } else { 0.0 }
  $runningAvgGpu = if ($totalSamples -gt 0) { [Math]::Round($sumTotalGpu / $totalSamples, 2) } else { 0.0 }
  $runningAvgRam = if ($totalSamples -gt 0) { [Math]::Round($sumTotalRam / $totalSamples, 1) } else { 0.0 }
  $activeAvgCpu = if ($activeSamples -gt 0) { [Math]::Round($sumActiveCpu / $activeSamples, 2) } else { 0.0 }
  $activeAvgGpu = if ($activeSamples -gt 0) { [Math]::Round($sumActiveGpu / $activeSamples, 2) } else { 0.0 }
  $activeAvgRam = if ($activeSamples -gt 0) { [Math]::Round($sumActiveRam / $activeSamples, 1) } else { 0.0 }
  $idleAvgCpu = if ($idleSamples -gt 0) { [Math]::Round($sumIdleCpu / $idleSamples, 2) } else { 0.0 }
  $idleAvgGpu = if ($idleSamples -gt 0) { [Math]::Round($sumIdleGpu / $idleSamples, 2) } else { 0.0 }
  $idleAvgRam = if ($idleSamples -gt 0) { [Math]::Round($sumIdleRam / $idleSamples, 1) } else { 0.0 }

  $lines = New-Object System.Collections.Generic.List[string]
  $lines.Add("Vinta Resource Profile Report - $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')")
  $lines.Add("Sample Interval: ${IntervalSeconds}s | Cores: $cores | Idle Threshold: < ${IdleThresholdPct}% | Spike Threshold: >= ${SpikeThresholdPct}%")
  $lines.Add("Running Avg ($totalSamples samples): ${runningAvgCpu}% CPU | ${runningAvgGpu}% GPU | ${runningAvgRam} MB RAM")
  $lines.Add("Active Avg  ($activeSamples samples): ${activeAvgCpu}% CPU | ${activeAvgGpu}% GPU | ${activeAvgRam} MB RAM")
  $lines.Add("Idle Avg    ($idleSamples samples): ${idleAvgCpu}% CPU | ${idleAvgGpu}% GPU | ${idleAvgRam} MB RAM")
  $lines.Add("Peak Observed: ${peakCpu}% CPU | ${peakGpu}% GPU | ${peakRam} MB RAM")
  $lines.Add("")
  $lines.Add("--- Runtime Log ---")
  foreach ($entry in $runtimeLogs) {
    $lines.Add($entry)
  }

  [System.IO.File]::WriteAllLines($resolved, $lines)
  return $resolved
}

function Get-ProcessGpuMap {
  param([int[]]$TargetPids)
  $gpuMap = @{}
  if (-not $TargetPids -or $TargetPids.Count -eq 0) {
    return $gpuMap
  }
  $pidSet = [System.Collections.Generic.HashSet[int]]::new()
  foreach ($id in $TargetPids) {
    [void]$pidSet.Add($id)
  }

  try {
    $engines = Get-CimInstance Win32_PerfFormattedData_GPUPerformanceCounters_GPUEngine -ErrorAction SilentlyContinue
    foreach ($eng in $engines) {
      if ($eng.Name -match 'pid_(\d+)_') {
        $procId = [int]$matches[1]
        if ($pidSet.Contains($procId)) {
          $util = [double]$eng.UtilizationPercentage
          # Match Task Manager: use max engine utilization per PID rather than summing across engines
          if (-not $gpuMap.ContainsKey($procId) -or $util -gt $gpuMap[$procId]) {
            $gpuMap[$procId] = [Math]::Round($util, 2)
          }
        }
      }
    }
  } catch {
    # GPU counter unavailable on this system
  }
  return $gpuMap
}

$shouldExit = $false

try {
  while (-not $shouldExit) {
    $nowUtc = [DateTime]::UtcNow
    $elapsedMs = ($nowUtc - $lastSampleUtc).TotalMilliseconds
    if ($elapsedMs -lt 100) {
      $elapsedMs = $intervalMs
    }
    $lastSampleUtc = $nowUtc

    $procs = Get-CimInstance Win32_Process -Filter "Name LIKE '%Vinta%' OR (Name='msedgewebview2.exe' AND CommandLine LIKE '%Vinta%')"
    $targetPids = @($procs | ForEach-Object { [int]$_.ProcessId })

    $privMap = @{}
    Get-CimInstance Win32_PerfFormattedData_PerfProc_Process -Filter "Name LIKE '%Vinta%' OR Name LIKE '%msedgewebview2%'" -ErrorAction SilentlyContinue | ForEach-Object {
      $privMap[[int]$_.IDProcess] = [uint64]$_.WorkingSetPrivate
    }
    $gpuMap = Get-ProcessGpuMap -TargetPids $targetPids

    $curr = @{}
    $rows = @()

    foreach ($proc in $procs) {
      $gp = Get-Process -Id $proc.ProcessId -ErrorAction SilentlyContinue
      if ($null -eq $gp) { continue }

      $cpuMs = $gp.TotalProcessorTime.TotalMilliseconds
      $curr[$proc.ProcessId] = $cpuMs

      $pct = 0.0
      if ($prev.ContainsKey($proc.ProcessId)) {
        $delta = $cpuMs - $prev[$proc.ProcessId]
        if ($delta -ge 0) {
          $pct = [Math]::Round(($delta / ($elapsedMs * $cores)) * 100, 2)
        }
      }

      $ptype = if ($proc.CommandLine -match '--type=([^\s]+)') {
        $matches[1]
      } elseif ($proc.Name -match 'Vinta') {
        'host'
      } else {
        'browser'
      }

      $ramBytes = if ($privMap.ContainsKey([int]$proc.ProcessId)) {
        $privMap[[int]$proc.ProcessId]
      } else {
        $gp.PrivateMemorySize64
      }

      $gpuPct = if ($gpuMap.ContainsKey([int]$proc.ProcessId)) {
        $gpuMap[[int]$proc.ProcessId]
      } else {
        0.0
      }

      $rows += [PSCustomObject]@{
        PID     = $proc.ProcessId
        Type    = $ptype
        CPU_Pct = $pct
        GPU_Pct = $gpuPct
        RAM_MB  = [Math]::Round($ramBytes / 1MB, 1)
        Threads = $gp.Threads.Count
      }
    }

    $prev = $curr
    Clear-Host

    if ($rows.Count -eq 0) {
      $hasBaseline = $false
      Write-Host "Vinta Live Resource Profiler (${IntervalSeconds}s target) - Waiting for Vinta.exe... ([S] Save | [R] Reset | [Q] Quit)"
    } else {
      $hostRows = $rows | Where-Object { $_.Type -eq 'host' }
      $wvRows = $rows | Where-Object { $_.Type -ne 'host' }

      $hostCpu = [Math]::Round((($hostRows | Measure-Object CPU_Pct -Sum).Sum), 2)
      $hostGpu = [Math]::Round((($hostRows | Measure-Object GPU_Pct -Maximum).Maximum), 2)
      $hostRam = [Math]::Round((($hostRows | Measure-Object RAM_MB -Sum).Sum), 1)
      $wvCpu = [Math]::Round((($wvRows | Measure-Object CPU_Pct -Sum).Sum), 2)
      $wvGpu = [Math]::Round((($wvRows | Measure-Object GPU_Pct -Maximum).Maximum), 2)
      $wvRam = [Math]::Round((($wvRows | Measure-Object RAM_MB -Sum).Sum), 1)
      $totalCpu = [Math]::Round($hostCpu + $wvCpu, 2)
      $totalGpu = [Math]::Round([Math]::Max($hostGpu, $wvGpu), 2)
      $totalRam = [Math]::Round($hostRam + $wvRam, 1)

      if ($hasBaseline) {
        $totalSamples++
        $sumTotalCpu += $totalCpu
        $sumTotalGpu += $totalGpu
        $sumTotalRam += $totalRam

        if ($totalCpu -lt $IdleThresholdPct) {
          $idleSamples++
          $sumIdleCpu += $totalCpu
          $sumIdleGpu += $totalGpu
          $sumIdleRam += $totalRam
          $tag = "IDLE"
        } else {
          $activeSamples++
          $sumActiveCpu += $totalCpu
          $sumActiveGpu += $totalGpu
          $sumActiveRam += $totalRam
          $tag = if ($totalCpu -ge $SpikeThresholdPct) { "SPIKE" } else { "ACTIVE" }
        }

        if ($totalCpu -gt $peakCpu) { $peakCpu = $totalCpu }
        if ($totalGpu -gt $peakGpu) { $peakGpu = $totalGpu }
        if ($totalRam -gt $peakRam) { $peakRam = $totalRam }

        $ts = Get-Date -Format "HH:mm:ss"
        $runtimeLogs.Add("[$ts] [$tag] CPU=${totalCpu}% (Host ${hostCpu}% | WV2 ${wvCpu}%) | GPU=${totalGpu}% | RAM=${totalRam} MB")
        if ($runtimeLogs.Count -gt 500) {
          $runtimeLogs.RemoveAt(0)
        }
      } else {
        $hasBaseline = $true
      }

      $runningAvgCpu = if ($totalSamples -gt 0) { [Math]::Round($sumTotalCpu / $totalSamples, 2) } else { 0.0 }
      $runningAvgGpu = if ($totalSamples -gt 0) { [Math]::Round($sumTotalGpu / $totalSamples, 2) } else { 0.0 }
      $runningAvgRam = if ($totalSamples -gt 0) { [Math]::Round($sumTotalRam / $totalSamples, 1) } else { 0.0 }
      $activeAvgCpu = if ($activeSamples -gt 0) { [Math]::Round($sumActiveCpu / $activeSamples, 2) } else { 0.0 }
      $activeAvgGpu = if ($activeSamples -gt 0) { [Math]::Round($sumActiveGpu / $activeSamples, 2) } else { 0.0 }
      $activeAvgRam = if ($activeSamples -gt 0) { [Math]::Round($sumActiveRam / $activeSamples, 1) } else { 0.0 }
      $idleAvgCpu = if ($idleSamples -gt 0) { [Math]::Round($sumIdleCpu / $idleSamples, 2) } else { 0.0 }
      $idleAvgGpu = if ($idleSamples -gt 0) { [Math]::Round($sumIdleGpu / $idleSamples, 2) } else { 0.0 }
      $idleAvgRam = if ($idleSamples -gt 0) { [Math]::Round($sumIdleRam / $idleSamples, 1) } else { 0.0 }
      $actualSec = [Math]::Round($elapsedMs / 1000.0, 2)

      Write-Host "Vinta Live Resource Profiler (${actualSec}s window) - [S] Save | [R] Reset | [Q] Quit" -ForegroundColor Cyan
      Write-Host "  Vinta Host  : ${hostCpu}% CPU  |  ${hostGpu}% GPU  |  ${hostRam} MB RAM"
      Write-Host "  WebView2    : ${wvCpu}% CPU  |  ${wvGpu}% GPU  |  ${wvRam} MB RAM"
      Write-Host "  Total       : ${totalCpu}% CPU  |  ${totalGpu}% GPU  |  ${totalRam} MB RAM"
      Write-Host ""
      Write-Host "  Running Avg ($totalSamples) : ${runningAvgCpu}% CPU  |  ${runningAvgGpu}% GPU  |  ${runningAvgRam} MB RAM" -ForegroundColor Yellow
      Write-Host "  Active Avg  ($activeSamples) : ${activeAvgCpu}% CPU  |  ${activeAvgGpu}% GPU  |  ${activeAvgRam} MB RAM  (>= ${IdleThresholdPct}%)" -ForegroundColor Green
      Write-Host "  Idle Avg    ($idleSamples) : ${idleAvgCpu}% CPU  |  ${idleAvgGpu}% GPU  |  ${idleAvgRam} MB RAM  (< ${IdleThresholdPct}%)" -ForegroundColor Gray
      Write-Host "  Peak        : ${peakCpu}% CPU  |  ${peakGpu}% GPU  |  ${peakRam} MB RAM" -ForegroundColor Magenta

      $rows | Sort-Object CPU_Pct -Descending | Format-Table -AutoSize

      if ($runtimeLogs.Count -gt 0) {
        Write-Host "Recent Runtime Log (last 8 samples):" -ForegroundColor DarkCyan
        $startIdx = [Math]::Max(0, $runtimeLogs.Count - 8)
        for ($i = $startIdx; $i -lt $runtimeLogs.Count; $i++) {
          $line = $runtimeLogs[$i]
          if ($line -match '\[SPIKE\]') {
            Write-Host "  $line" -ForegroundColor Red
          } elseif ($line -match '\[IDLE\]') {
            Write-Host "  $line" -ForegroundColor DarkGray
          } else {
            Write-Host "  $line"
          }
        }
      }

      if ($lastSavedMessage) {
        Write-Host ""
        Write-Host "  $lastSavedMessage" -ForegroundColor Green
      }
    }

    $slept = 0
    while ($slept -lt $intervalMs -and -not $shouldExit) {
      try {
        if ([Console]::KeyAvailable) {
          $key = [Console]::ReadKey($true)
          if ($key.Key -eq [ConsoleKey]::S) {
            $savedPath = Save-ProfileLog -TargetPath $LogPath
            $lastSavedMessage = "Saved log to: $savedPath"
          } elseif ($key.Key -eq [ConsoleKey]::R) {
            Reset-ProfileStats
          } elseif ($key.Key -eq [ConsoleKey]::Q) {
            $shouldExit = $true
            break
          }
        }
      } catch {
        # Non-interactive host without console key buffer
      }
      $step = [Math]::Min(100, $intervalMs - $slept)
      Start-Sleep -Milliseconds $step
      $slept += $step
    }
  }
} finally {
  if ($SaveLog -and $runtimeLogs.Count -gt 0) {
    $savedPath = Save-ProfileLog -TargetPath $LogPath
    Write-Host ""
    Write-Host "Saved resource profile log to: $savedPath" -ForegroundColor Green
  }
}
