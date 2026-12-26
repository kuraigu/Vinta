# Vinta Developer Environment Setup Script
param(
    [switch]$InstallTools,
    [switch]$SkipTools,
    [switch]$Yes,
    [switch]$Help
)

if ($Help) {
    Write-Host "Usage: scripts.bat setup [--install-tools] [--skip-tools] [--yes] [--help]"
    Write-Host ""
    Write-Host "Options:"
    Write-Host "  --install-tools, -InstallTools  Install missing required and optional toolchains via winget"
    Write-Host "  --skip-tools, -SkipTools        Skip optional tool installation prompts"
    Write-Host "  --yes, -Yes                     Auto-accept optional tool installation prompts"
    Write-Host "  --help, -h                      Show this help message"
    exit 0
}

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "       Vinta Developer Setup            " -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$repoRoot = Split-Path -Parent $PSScriptRoot
$goModPath = Join-Path $repoRoot "go.mod"
$goModContent = if (Test-Path $goModPath -PathType Leaf) { Get-Content -Raw -Path $goModPath -Encoding UTF8 } else { "" }
$expectedWailsVersion = if ($goModContent -match 'github\.com/wailsapp/wails/v3\s+(\S+)') { $Matches[1] } else { "" }
$requiredGoVersion = if ($goModContent -match '(?m)^go\s+(\d+\.\d+(?:\.\d+)?)') { $Matches[1] } else { "" }

# 1. Check & Install Required System Tools if requested
if ($InstallTools) {
    Write-Host "Installing missing required system toolchains via winget..." -ForegroundColor Yellow

    if (-not (Get-Command "go" -ErrorAction SilentlyContinue)) {
        Write-Host "Installing Go..." -ForegroundColor Cyan
        winget install GoLang.Go --accept-source-agreements --accept-package-agreements
    }
    if (-not (Get-Command "node" -ErrorAction SilentlyContinue)) {
        Write-Host "Installing Node.js LTS..." -ForegroundColor Cyan
        winget install OpenJS.NodeJS.LTS --accept-source-agreements --accept-package-agreements
    }
    if (-not (Get-Command "cmake" -ErrorAction SilentlyContinue)) {
        Write-Host "Installing CMake..." -ForegroundColor Cyan
        winget install Kitware.CMake --accept-source-agreements --accept-package-agreements
    }
    if (-not (Get-Command "ninja" -ErrorAction SilentlyContinue)) {
        Write-Host "Installing Ninja..." -ForegroundColor Cyan
        winget install Ninja-build.Ninja --accept-source-agreements --accept-package-agreements
    }
    $needsWailsInstall = -not (Get-Command "wails3" -ErrorAction SilentlyContinue)
    if (-not $needsWailsInstall -and $expectedWailsVersion) {
        $wailsVerOut = (& wails3 version 2>&1 | Out-String).Trim()
        if ($wailsVerOut -match '(v\d+\.\d+\.\d+[^\s]*)' -and $Matches[1] -ne $expectedWailsVersion) {
            Write-Host "Wails v3 CLI ($($Matches[1])) differs from go.mod ($expectedWailsVersion). Updating..." -ForegroundColor Yellow
            $needsWailsInstall = $true
        }
    }
    if ($needsWailsInstall) {
        $wailsVersion = if ($expectedWailsVersion) { $expectedWailsVersion } else { "latest" }
        Write-Host "Installing Wails v3 CLI ($wailsVersion)..." -ForegroundColor Cyan
        go install "github.com/wailsapp/wails/v3/cmd/wails3@$wailsVersion"
    }

    # Warn if MSVC C++ Build Tools are missing (required for native WinRT bridge).
    $vswhere = "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe"
    $hasMsvc = [bool](Get-Command "cl.exe" -ErrorAction SilentlyContinue)
    if (-not $hasMsvc -and (Test-Path $vswhere)) {
        $vsPath = (& $vswhere -latest -products * -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath 2>$null)
        if ($vsPath -and (Test-Path $vsPath)) { $hasMsvc = $true }
    }
    if (-not $hasMsvc) {
        Write-Warning "MSVC C++ Build Tools and Windows SDK were not detected. Install them manually before building native code:"
        Write-Host "  winget install Microsoft.VisualStudio.2022.BuildTools --override `"--add Microsoft.VisualStudio.Workload.VCTools --add Microsoft.VisualStudio.Component.Windows11SDK.22621 --passive`"" -ForegroundColor DarkGray
    }
}

# 2b. Optional Tools: Prompt (or auto-install with --install-tools / --yes)
if (-not $SkipTools) {
    $hasNsis = (Get-Command "makensis" -ErrorAction SilentlyContinue) -or
               (Test-Path "C:\Program Files (x86)\NSIS\makensis.exe") -or
               (Test-Path "C:\Program Files\NSIS\makensis.exe")
    if (-not $hasNsis) {
        $installNsis = $InstallTools -or $Yes
        if (-not $installNsis -and [Environment]::UserInteractive -and -not [Console]::IsInputRedirected) {
            $reply = Read-Host "Optional tool 'NSIS' (installer packaging) is missing. Install via winget? [y/N]"
            $installNsis = $reply -match '^(y|yes)$'
        }
        if ($installNsis) {
            Write-Host "Installing NSIS..." -ForegroundColor Cyan
            winget install NSIS.NSIS --accept-source-agreements --accept-package-agreements
        }
    }

    $hasClangFormat = (Get-Command "clang-format" -ErrorAction SilentlyContinue) -or
                      (Test-Path "C:\Program Files\LLVM\bin\clang-format.exe") -or
                      (Test-Path "C:\Program Files (x86)\LLVM\bin\clang-format.exe")
    if (-not $hasClangFormat) {
        $installLlvm = $InstallTools -or $Yes
        if (-not $installLlvm -and [Environment]::UserInteractive -and -not [Console]::IsInputRedirected) {
            $reply = Read-Host "Optional tool 'LLVM (clang-format)' (C++ formatting) is missing. Install via winget? [y/N]"
            $installLlvm = $reply -match '^(y|yes)$'
        }
        if ($installLlvm) {
            Write-Host "Installing LLVM (clang-format)..." -ForegroundColor Cyan
            winget install LLVM.LLVM --accept-source-agreements --accept-package-agreements
        }
    }

    $hasGolangciLint = [bool](Get-Command "golangci-lint" -ErrorAction SilentlyContinue)
    if (-not $hasGolangciLint -and (Get-Command "go" -ErrorAction SilentlyContinue)) {
        $installLint = $InstallTools -or $Yes
        if (-not $installLint -and [Environment]::UserInteractive -and -not [Console]::IsInputRedirected) {
            $reply = Read-Host "Optional tool 'golangci-lint' (Go linting) is missing. Install via go install? [y/N]"
            $installLint = $reply -match '^(y|yes)$'
        }
        if ($installLint) {
            Write-Host "Installing golangci-lint v2.12.2..." -ForegroundColor Cyan
            go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2
        }
    }
}

# Verify Go & Wails version parity against go.mod
if ($requiredGoVersion -and (Get-Command "go" -ErrorAction SilentlyContinue)) {
    $goVerOut = (& go version 2>&1 | Out-String)
    if ($goVerOut -match 'go(\d+\.\d+(?:\.\d+)?)') {
        $installedGo = $Matches[1]
        $reqVer = [version]($(if ($requiredGoVersion.Split('.').Count -eq 2) { "$requiredGoVersion.0" } else { $requiredGoVersion }))
        $instVer = [version]($(if ($installedGo.Split('.').Count -eq 2) { "$installedGo.0" } else { $installedGo }))
        if ($instVer -lt $reqVer) {
            Write-Warning "Installed Go ($installedGo) is older than go.mod ($requiredGoVersion). Upgrade Go before building."
        }
    }
}
if ($expectedWailsVersion -and (Get-Command "wails3" -ErrorAction SilentlyContinue)) {
    $wailsVerOut = (& wails3 version 2>&1 | Out-String).Trim()
    if ($wailsVerOut -match '(v\d+\.\d+\.\d+[^\s]*)' -and $Matches[1] -ne $expectedWailsVersion) {
        Write-Warning "Installed Wails v3 CLI ($($Matches[1])) does not match go.mod ($expectedWailsVersion). Run '.\scripts.bat setup --install-tools' or 'go install github.com/wailsapp/wails/v3/cmd/wails3@$expectedWailsVersion'."
    }
}

# 3. Install Frontend Node Packages
Write-Host "Installing frontend dependencies (npm install)..." -ForegroundColor Cyan
cmd.exe /c "cd frontend && npm install"
if ($LASTEXITCODE -ne 0) {
    Write-Host "[ERROR] Failed to install frontend dependencies." -ForegroundColor Red
    exit 1
}

# 4. Download Go Modules
Write-Host "Downloading Go modules..." -ForegroundColor Cyan
go mod download
if ($LASTEXITCODE -ne 0) {
    Write-Host "[ERROR] Failed to download Go modules." -ForegroundColor Red
    exit 1
}

# 5. Configure CMake Native Build Directory
Write-Host "Configuring CMake native C++ build tree..." -ForegroundColor Cyan
if (Get-Command "ninja" -ErrorAction SilentlyContinue) {
    cmake -B build/native -S backend/services/native -G Ninja -DCMAKE_BUILD_TYPE=Release
} else {
    cmake -B build/native -S backend/services/native -A x64
}
if ($LASTEXITCODE -ne 0) {
    Write-Host "[ERROR] Failed to configure CMake." -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "Setup complete! You can now run '.\scripts.bat dev' or 'task dev' to start developing." -ForegroundColor Green
Write-Host "Note: If 'task' is not recognized in your current terminal, please restart your terminal or use '.\scripts.bat'." -ForegroundColor Gray
Write-Host ""
