<!--
  @fileoverview Unified Game Mode, Low Spec Mode, Game Library, Stutter Stabilizer,
  Memory Cleaner, and System Stats page using SidebarLayout.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 148, h: 34, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.wide, h: 495, r: 30 }
  }
</script>

<script lang="ts">
  import { getContext, untrack } from 'svelte'
  import {
    AlarmClockOff,
    BellOff,
    EyeOff,
    Gamepad2,
    Gauge,
    Settings,
    VolumeX,
    Zap
  } from 'lucide-svelte'
  import GamesIcon from '~icons/fluent/games-16-filled'
  import LibraryIcon from '~icons/fluent/layer-diagonal-16-filled'
  import StabilizerIcon from '~icons/fluent/shield-checkmark-16-filled'
  import MemoryIcon from '~icons/fluent/memory-16-filled'
  import MinimalIcon from '~icons/fluent/options-16-filled'
  import GameLibraryCard from '../components/gaming/GameLibraryCard.svelte'
  import SettingsPage, {
    config as settingsConfig
  } from './SettingsPage.svelte'
  import GameModeMinimalCard from '../components/gaming/GameModeMinimalCard.svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import LowSpecInfoPopover from '../components/LowSpecInfoPopover.svelte'
  import MemoryCleanerCard from '../components/gaming/MemoryCleanerCard.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import SidebarLayout, {
    type SidebarNavItem
  } from '../components/SidebarLayout.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import SettingActionButton, {
    type SettingButtonStatus
  } from '../components/settings/SettingActionButton.svelte'
  import SettingItem from '../components/settings/SettingItem.svelte'
  import StutterStabilizerCard from '../components/gaming/StutterStabilizerCard.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import { EnableGameModeFpsPermission } from '../../bindings/Vinta/backend/app'
  import { islandTooltip } from '../services/islandTooltip'
  import { getNativeAppIcon } from '../services/iconService'
  import {
    cpuHistoryStore,
    gpuHistoryStore,
    ramHistoryStore,
    subscribeToTelemetry,
    systemTelemetryStore
  } from '../stores/systemTelemetry'
  import { gameModeFpsStore } from '../stores/gameModeFps'
  import {
    activeSettingsTabStore,
    effectiveLowSpecStore,
    gameLibraryStore,
    gameModeDndStore,
    gameModeEnabledStore,
    gameModeHideVintaStore,
    gameModeLowSpecStore,
    gameModeMinimalStatsStore,
    gameModePauseSoundsStore,
    gameModeShowFpsMinimalStore,
    gameModeSuppressTimersStore,
    gamingStateStore,
    isIslandHiddenStore,
    lowSpecModeStore,
    tStore,
    type DetectedGameEntry
  } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  const navigate = getContext<
    ((page: unknown, config: unknown, expand?: boolean) => void) | undefined
  >('navigate')

  let activeTab = $state<string>('overview')
  let gameIcons = $state<Record<string, string>>({})
  let fpsPermStatus = $state<SettingButtonStatus>('idle')
  let nowMs = $state(Date.now())

  let sidebarItems = $derived<SidebarNavItem[]>([
    { id: 'overview', label: $tStore('gamemode.tab_overview'), icon: GamesIcon },
    { id: 'library', label: $tStore('gamemode.tab_library'), icon: LibraryIcon },
    {
      id: 'stabilizer',
      label: $tStore('gamemode.tab_stabilizer'),
      icon: StabilizerIcon
    },
    { id: 'memory', label: $tStore('gamemode.tab_memory'), icon: MemoryIcon },
    {
      id: 'minimal',
      label: $tStore('gamemode.tab_minimal'),
      icon: MinimalIcon
    }
  ])

  async function handleEnableFpsPermission() {
    if (typeof EnableGameModeFpsPermission !== 'function') return
    fpsPermStatus = 'loading'
    try {
      await EnableGameModeFpsPermission()
      fpsPermStatus = 'success'
    } catch {
      fpsPermStatus = 'error'
      setTimeout(() => {
        fpsPermStatus = 'idle'
      }, 2000)
    }
  }

  let detectedGames = $derived.by<DetectedGameEntry[]>(() => {
    if ($gamingStateStore.games.length > 0) {
      return $gamingStateStore.games
    }
    if ($gamingStateStore.active) {
      return [
        {
          appName: $gamingStateStore.appName,
          exeName: $gamingStateStore.exeName,
          reason: $gamingStateStore.reason
        }
      ]
    }
    return []
  })

  let isGameModeRunning = $derived(
    $gameModeEnabledStore && $gamingStateStore.active
  )
  let telemetry = $derived($systemTelemetryStore)
  let fpsState = $derived($gameModeFpsStore)

  let cpuPct = $derived(
    Math.max(0, Math.min(100, Math.round(telemetry.cpuPercent)))
  )
  let ramPct = $derived(
    Math.max(0, Math.min(100, Math.round(telemetry.ramPercent)))
  )
  let gpuPct = $derived(
    Math.max(0, Math.min(100, Math.round(telemetry.gpuPercent)))
  )

  let ramTooltip = $derived.by(() => {
    const usedGb = (telemetry.ramUsedMB / 1024).toFixed(1)
    const totalGb = (telemetry.ramTotalMB / 1024).toFixed(1)
    return `${$tStore('gamemode.hud_ram')}: ${usedGb} / ${totalGb} GB (${ramPct}%)`
  })

  let hasLiveFps = $derived(
    isGameModeRunning && fpsState.available && fpsState.fps > 0
  )

  let frametimeTooltip = $derived.by(() => {
    if (!hasLiveFps || fpsState.avgFrameMs <= 0) {
      return $tStore('gamemode.hud_frametime')
    }
    return $tStore('gamemode.hud_p99_tooltip', {
      avg: fpsState.avgFrameMs.toFixed(1),
      p99: fpsState.p99FrameMs.toFixed(1)
    })
  })

  function formatSessionDuration(
    startedAt: number | null,
    currentMs: number
  ): string {
    if (!startedAt || !isGameModeRunning) return ''
    const totalSec = Math.max(0, Math.floor((currentMs - startedAt) / 1000))
    const hours = Math.floor(totalSec / 3600)
    const minutes = Math.floor((totalSec % 3600) / 60)
    const seconds = totalSec % 60
    return [hours, minutes, seconds]
      .map((unit) => String(unit).padStart(2, '0'))
      .join(':')
  }

  let sessionTimerText = $derived(
    formatSessionDuration(fpsState.sessionStartedAt, nowMs)
  )

  function buildFixedPolyline(
    history: number[],
    width = 100,
    height = 22
  ): string {
    if (!history || history.length < 2) {
      return `0,${height - 2} ${width},${height - 2}`
    }
    const step = width / (history.length - 1)
    return history
      .map((val, idx) => {
        const x = Math.round(idx * step * 10) / 10
        const clamped = Math.max(0, Math.min(100, val))
        const y =
          Math.round((height - (clamped / 100) * (height - 4) - 2) * 10) / 10
        return `${x},${y}`
      })
      .join(' ')
  }

  function buildAutoPolyline(
    history: number[],
    width = 320,
    height = 28,
    minCeil = 60
  ): { line: string; hasData: boolean } {
    if (!history || history.length === 0) {
      return { line: '', hasData: false }
    }
    const samples = history.length === 1 ? [history[0], history[0]] : history
    let minVal = samples[0]
    let maxVal = samples[0]
    for (const v of samples) {
      if (v < minVal) minVal = v
      if (v > maxVal) maxVal = v
    }
    const ceil = Math.max(minCeil, Math.ceil(maxVal * 1.15))
    const floor = Math.max(0, Math.floor(minVal * 0.7))
    const span = Math.max(1, ceil - floor)
    const step = width / (samples.length - 1)
    const padY = 3
    const usableH = height - padY * 2
    const line = samples
      .map((val, idx) => {
        const x = Math.round(idx * step * 10) / 10
        const norm = Math.max(0, Math.min(1, (val - floor) / span))
        const y = Math.round((height - padY - norm * usableH) * 10) / 10
        return `${x},${y}`
      })
      .join(' ')
    return { line, hasData: true }
  }

  let fpsSparkline = $derived(buildAutoPolyline(fpsState.fpsHistory, 180, 22, 60))
  let cpuLine = $derived(buildFixedPolyline($cpuHistoryStore, 100, 22))
  let ramLine = $derived(buildFixedPolyline($ramHistoryStore, 100, 22))
  let gpuLine = $derived(buildFixedPolyline($gpuHistoryStore, 100, 22))

  function getLoadTone(pct: number): 'normal' | 'elevated' | 'high' {
    if (pct >= 85) return 'high'
    if (pct >= 70) return 'elevated'
    return 'normal'
  }

  function getGameIconKey(game: DetectedGameEntry): string {
    return `${game.exeName}|${game.appName}`.toLowerCase()
  }

  function cleanGameDisplayName(game?: DetectedGameEntry): string {
    if (!game) return ''
    const exeLower = (game.exeName || '').toLowerCase()
    if (exeLower) {
      const matched = $gameLibraryStore.find(
        (entry) => entry.exeName.toLowerCase() === exeLower
      )
      if (matched?.name) return matched.name
    }
    const raw = (game.appName || game.exeName || '').trim()
    return raw
      .replace(/\s*[-|–—]\s*(steam|epic games|gog galaxy|xbox)$/i, '')
      .replace(/[™®]/g, '')
      .trim()
  }

  function loadDetectedGameIconsEffect() {
    const games = detectedGames
    if (games.length === 0) return
    untrack(() => {
      for (const game of games) {
        const key = getGameIconKey(game)
        if (key in gameIcons) continue
        const exeLower = (game.exeName || '').toLowerCase()
        const libMatch = exeLower
          ? $gameLibraryStore.find(
              (entry) => entry.exeName.toLowerCase() === exeLower
            )
          : undefined
        const primary = libMatch?.exePath || game.exeName || game.appName
        if (!primary) continue
        void getNativeAppIcon(primary).then(async (uri) => {
          if (!uri && game.exeName && primary !== game.exeName) {
            uri = await getNativeAppIcon(game.exeName)
          }
          if (!uri && game.appName && primary !== game.appName) {
            uri = await getNativeAppIcon(game.appName)
          }
          if (uri) {
            gameIcons = { ...gameIcons, [key]: uri }
          }
        })
      }
    })
  }

  let wantsMinimalTelemetry = $derived(
    isGameModeRunning &&
      ($gameModeMinimalStatsStore.cpu ||
        $gameModeMinimalStatsStore.gpu ||
        $gameModeMinimalStatsStore.ram)
  )

  let isOverviewVisible = $derived(
    expanded && !$isIslandHiddenStore && activeTab === 'overview'
  )

  function manageTelemetrySubscriptionEffect() {
    if (!isOverviewVisible && !wantsMinimalTelemetry) return
    const unsubscribe = subscribeToTelemetry()
    return () => {
      unsubscribe()
    }
  }

  function manageSessionTimerEffect() {
    if (!isOverviewVisible || !isGameModeRunning || !fpsState.sessionStartedAt) {
      return
    }
    nowMs = Date.now()
    const timer = setInterval(() => {
      nowMs = Date.now()
    }, 1000)
    return () => {
      clearInterval(timer)
    }
  }

  $effect(loadDetectedGameIconsEffect)
  $effect(manageTelemetrySubscriptionEffect)
  $effect(manageSessionTimerEffect)

  function toggleGameMode() {
    $gameModeEnabledStore = !$gameModeEnabledStore
  }

  function toggleLowSpecMode() {
    $lowSpecModeStore = !$lowSpecModeStore
  }

  function openGamingSettings() {
    $activeSettingsTabStore = 'gaming'
    navigate?.(SettingsPage, settingsConfig, true)
  }
</script>

<div class="gamemode-page" data-vinta="game-mode-page">
  <IslandPage {expanded}>
    {#snippet minimal()}
      <div class="gamemode-minimal-pill">
        <Gamepad2 size={16} class="gamemode-minimal-icon" />
        {#if isGameModeRunning && ($gameModeMinimalStatsStore.fps || $gameModeMinimalStatsStore.cpu || $gameModeMinimalStatsStore.gpu || $gameModeMinimalStatsStore.ram)}
          <div class="gamemode-minimal-stats">
            {#if $gameModeMinimalStatsStore.fps && $gameModeShowFpsMinimalStore && fpsState.available && fpsState.fps > 0}
              <span class="gamemode-minimal-stat">
                {fpsState.fps} {$tStore('gamemode.hud_fps')}
              </span>
            {/if}
            {#if $gameModeMinimalStatsStore.cpu}
              <span class="gamemode-minimal-stat">
                {$tStore('gamemode.hud_cpu')} {cpuPct}%
              </span>
            {/if}
            {#if $gameModeMinimalStatsStore.gpu}
              <span class="gamemode-minimal-stat">
                {$tStore('gamemode.hud_gpu')} {gpuPct}%
              </span>
            {/if}
            {#if $gameModeMinimalStatsStore.ram}
              <span class="gamemode-minimal-stat">
                {$tStore('gamemode.hud_ram')} {ramPct}%
              </span>
            {/if}
          </div>
        {:else}
          <span class="gamemode-minimal-label">{$tStore('gamemode.title')}</span>
        {/if}
      </div>
    {/snippet}

    {#snippet expandedContent()}
      <SidebarLayout
        title={$tStore('gamemode.title')}
        items={sidebarItems}
        activeId={activeTab}
        onSelect={(id) => (activeTab = id)}
        sidebarWidth="148px"
      >
        {#snippet sidebarFooter()}
          <HeaderActionButton
            variant="ghost"
            onclick={openGamingSettings}
            tooltip={{
              text: $tStore('gamemode.open_gaming_settings'),
              position: 'top'
            }}
            ariaLabel={$tStore('gamemode.open_gaming_settings')}
          >
            <Settings size={16} />
          </HeaderActionButton>
        {/snippet}

        {#snippet content()}
          <ScrollView class="gamemode-scroll">
            <div class="gamemode-cards">
              {#if activeTab === 'overview'}
                <BentoCard variant="group">
                  <div class="gamemode-dual-strip">
                    <button
                      type="button"
                      class="gamemode-status-cell"
                      class:is-active={isGameModeRunning}
                      class:is-armed={$gameModeEnabledStore && !isGameModeRunning}
                      aria-pressed={$gameModeEnabledStore}
                      aria-label={$tStore('gamemode.enable_label')}
                      use:islandTooltip={{
                        text: $tStore('gamemode.enable_desc'),
                        position: 'top'
                      }}
                      onclick={toggleGameMode}
                    >
                      <div class="gamemode-emblem-wrap">
                        <span class="gamemode-glow-halo" aria-hidden="true"></span>
                        <span class="gamemode-pulse-ring" aria-hidden="true"></span>
                        <div
                          class="gamemode-emblem"
                          class:is-game={isGameModeRunning}
                        >
                          {#if isGameModeRunning && detectedGames.length > 1}
                            <div class="gamemode-icon-stack">
                              {#each detectedGames.slice(0, 2) as game (getGameIconKey(game))}
                                {@const iconUri = gameIcons[getGameIconKey(game)]}
                                <div class="gamemode-stack-tile">
                                  {#if iconUri}
                                    <img
                                      src={iconUri}
                                      alt=""
                                      class="gamemode-app-img"
                                    />
                                  {:else}
                                    <Gamepad2 size={14} />
                                  {/if}
                                </div>
                              {/each}
                            </div>
                          {:else if isGameModeRunning && detectedGames.length === 1}
                            {@const primaryGame = detectedGames[0]}
                            {@const iconUri =
                              gameIcons[getGameIconKey(primaryGame)]}
                            {#if iconUri}
                              <img src={iconUri} alt="" class="gamemode-app-img" />
                            {:else}
                              <Gamepad2 size={20} />
                            {/if}
                          {:else}
                            <Gamepad2 size={20} />
                          {/if}
                        </div>
                      </div>
                      <div class="gamemode-cell-copy">
                        <span
                          class="gamemode-cell-title"
                          class:fx-ember={isGameModeRunning &&
                            expanded &&
                            !$isIslandHiddenStore}
                        >
                          {#if isGameModeRunning && detectedGames.length > 1}
                            {$tStore('gamemode.status_gaming_multi', {
                              count: detectedGames.length
                            })}
                          {:else if isGameModeRunning}
                            {cleanGameDisplayName(detectedGames[0]) ||
                              $tStore('gamemode.status_game_fallback')}
                          {:else if $gameModeEnabledStore}
                            {$tStore('gamemode.status_listening')}
                          {:else}
                            {$tStore('gamemode.status_off')}
                          {/if}
                        </span>
                        <span class="gamemode-cell-sub">
                          {#if isGameModeRunning}
                            {detectedGames[0]?.exeName ||
                              $tStore('gamemode.badge_running')}
                          {:else if $gameModeEnabledStore}
                            {$tStore('gamemode.status_idle')}
                          {:else}
                            {$tStore('common.off')}
                          {/if}
                        </span>
                      </div>
                    </button>

                    <div class="gamemode-strip-divider" aria-hidden="true"></div>

                    <div class="gamemode-low-spec-slot">
                      <button
                        type="button"
                        class="gamemode-status-cell is-low-spec-cell"
                        class:is-active={$effectiveLowSpecStore}
                        aria-pressed={$lowSpecModeStore}
                        aria-label={$tStore('gamemode.low_spec_label')}
                        use:islandTooltip={{
                          text: $tStore('gamemode.low_spec_desc'),
                          position: 'top'
                        }}
                        onclick={toggleLowSpecMode}
                      >
                        <div class="gamemode-emblem-wrap">
                          <span class="gamemode-glow-halo" aria-hidden="true"></span>
                          <span class="gamemode-pulse-ring" aria-hidden="true"></span>
                          <div class="gamemode-emblem">
                            <Zap size={20} />
                          </div>
                        </div>
                        <div class="gamemode-cell-copy">
                          <span class="gamemode-cell-title">
                            {$effectiveLowSpecStore
                              ? $tStore('gamemode.badge_low_spec')
                              : $tStore('gamemode.low_spec_inactive')}
                          </span>
                          <span class="gamemode-cell-sub">
                            {$effectiveLowSpecStore
                              ? $tStore('gamemode.low_spec_active')
                              : $tStore('gamemode.status_idle')}
                          </span>
                        </div>
                      </button>
                      <div class="gamemode-low-spec-info">
                        <LowSpecInfoPopover />
                      </div>
                    </div>
                  </div>

                  {#if isGameModeRunning && detectedGames.length > 1}
                    <div class="gamemode-detected-list">
                      {#each detectedGames as game (getGameIconKey(game))}
                        {@const iconUri = gameIcons[getGameIconKey(game)]}
                        <div class="gamemode-detected-item">
                          <div class="gamemode-detected-icon">
                            {#if iconUri}
                              <img src={iconUri} alt="" class="gamemode-app-img" />
                            {:else}
                              <Gamepad2 size={12} />
                            {/if}
                          </div>
                          <span class="gamemode-detected-name">
                            {cleanGameDisplayName(game) ||
                              $tStore('gamemode.status_game_fallback')}
                          </span>
                        </div>
                      {/each}
                    </div>
                  {/if}
                </BentoCard>

                <!-- Frame Pacing & System Stats -->
                <BentoCard variant="group">
                  <div class="gamemode-telemetry">
                    <div class="gamemode-frame-panel">
                      <div class="gamemode-fps-zone">
                        <div class="gamemode-fps-head">
                          <div class="gamemode-fps-primary">
                            <span
                              class="gamemode-fps-value"
                              class:is-live={hasLiveFps}
                            >
                              {hasLiveFps ? fpsState.fps : '--'}
                            </span>
                            <span class="gamemode-fps-unit">
                              {$tStore('gamemode.hud_fps')}
                            </span>
                          </div>

                          {#if sessionTimerText || fpsState.sessionAvgFps > 0}
                            <div class="gamemode-session-inline">
                              {#if sessionTimerText}
                                <span
                                  class="gamemode-session-item"
                                  use:islandTooltip={{
                                    text: $tStore('gamemode.hud_session'),
                                    position: 'top'
                                  }}
                                >
                                  {sessionTimerText}
                                </span>
                              {/if}
                              {#if fpsState.sessionAvgFps > 0}
                                <span
                                  class="gamemode-session-item"
                                  use:islandTooltip={{
                                    text: $tStore('gamemode.hud_peak_fps', {
                                      fps: fpsState.sessionPeakFps
                                    }),
                                    position: 'top'
                                  }}
                                >
                                  {$tStore('gamemode.hud_avg_fps', {
                                    fps: fpsState.sessionAvgFps
                                  })}
                                </span>
                              {/if}
                            </div>
                          {/if}
                        </div>

                        <svg
                          class="gamemode-fps-spark"
                          viewBox="0 0 180 22"
                          preserveAspectRatio="none"
                          role="img"
                          aria-label={$tStore('gamemode.hud_sparkline_fps_aria')}
                        >
                          <polyline
                            points={fpsSparkline.hasData
                              ? fpsSparkline.line
                              : '0,19 180,19'}
                            class="gamemode-spark-line"
                            class:is-fps={fpsSparkline.hasData}
                            class:is-idle={!fpsSparkline.hasData}
                          />
                        </svg>
                      </div>

                      <div class="gamemode-frame-vdivider" aria-hidden="true"></div>

                      <div class="gamemode-frame-secondary">
                        <div class="gamemode-frame-stat">
                          <span class="gamemode-frame-stat-label">
                            {$tStore('gamemode.hud_one_percent_low')}
                          </span>
                          <span class="gamemode-frame-stat-val">
                            {hasLiveFps && fpsState.onePercentLow > 0
                              ? fpsState.onePercentLow
                              : '--'}
                          </span>
                        </div>

                        <div
                          class="gamemode-frame-stat"
                          use:islandTooltip={{
                            text: frametimeTooltip,
                            position: 'top'
                          }}
                        >
                          <span class="gamemode-frame-stat-label">
                            {$tStore('gamemode.hud_frametime')}
                          </span>
                          <span class="gamemode-frame-stat-val">
                            {hasLiveFps && fpsState.avgFrameMs > 0
                              ? `${fpsState.avgFrameMs.toFixed(1)} ms`
                              : '--'}
                          </span>
                        </div>

                        <div class="gamemode-frame-stat">
                          <span class="gamemode-frame-stat-label">
                            {$tStore('gamemode.hud_hitches')}
                          </span>
                          <span
                            class="gamemode-frame-stat-val"
                            class:is-warn={hasLiveFps && fpsState.stutters > 0}
                          >
                            {hasLiveFps ? fpsState.stutters : '--'}
                          </span>
                        </div>
                      </div>
                    </div>

                    <div class="gamemode-hw-divider" aria-hidden="true"></div>

                    <div class="gamemode-hw-grid">
                      <div
                        class="gamemode-hw-item"
                        use:islandTooltip={{
                          text: `${$tStore('gamemode.hud_cpu')}: ${cpuPct}%`,
                          position: 'top'
                        }}
                      >
                        <div class="gamemode-hw-head">
                          <span class="gamemode-hw-label">
                            {$tStore('gamemode.hud_cpu')}
                          </span>
                          <span class="gamemode-hw-val tone-{getLoadTone(cpuPct)}">
                            {cpuPct}%
                          </span>
                        </div>
                        <svg
                          class="gamemode-hw-spark"
                          viewBox="0 0 100 22"
                          preserveAspectRatio="none"
                          aria-hidden="true"
                        >
                          <polyline
                            points={cpuLine}
                            class="gamemode-spark-line is-cpu"
                          />
                        </svg>
                      </div>

                      <div
                        class="gamemode-hw-item"
                        use:islandTooltip={{ text: ramTooltip, position: 'top' }}
                      >
                        <div class="gamemode-hw-head">
                          <span class="gamemode-hw-label">
                            {$tStore('gamemode.hud_ram')}
                          </span>
                          <span class="gamemode-hw-val tone-{getLoadTone(ramPct)}">
                            {ramPct}%
                          </span>
                        </div>
                        <svg
                          class="gamemode-hw-spark"
                          viewBox="0 0 100 22"
                          preserveAspectRatio="none"
                          aria-hidden="true"
                        >
                          <polyline
                            points={ramLine}
                            class="gamemode-spark-line is-ram"
                          />
                        </svg>
                      </div>

                      <div
                        class="gamemode-hw-item"
                        use:islandTooltip={{
                          text: `${$tStore('gamemode.hud_gpu')}: ${gpuPct}%`,
                          position: 'top'
                        }}
                      >
                        <div class="gamemode-hw-head">
                          <span class="gamemode-hw-label">
                            {$tStore('gamemode.hud_gpu')}
                          </span>
                          <span class="gamemode-hw-val tone-{getLoadTone(gpuPct)}">
                            {gpuPct}%
                          </span>
                        </div>
                        <svg
                          class="gamemode-hw-spark"
                          viewBox="0 0 100 22"
                          preserveAspectRatio="none"
                          aria-hidden="true"
                        >
                          <polyline
                            points={gpuLine}
                            class="gamemode-spark-line is-gpu"
                          />
                        </svg>
                      </div>
                    </div>
                  </div>
                </BentoCard>

                <BentoCard variant="group">
                  <SettingItem
                    label={$tStore('gamemode.auto_low_spec_label')}
                    description={$tStore('gamemode.auto_low_spec_desc')}
                    icon={Zap}
                    disabled={!$gameModeEnabledStore}
                  >
                    <ToggleSwitch
                      checked={$gameModeLowSpecStore}
                      disabled={!$gameModeEnabledStore}
                      ariaLabel={$tStore('gamemode.auto_low_spec_label')}
                      onchange={(val) => ($gameModeLowSpecStore = val)}
                    />
                  </SettingItem>
                  <SettingItem
                    label={$tStore('gamemode.auto_dnd_label')}
                    description={$tStore('gamemode.auto_dnd_desc')}
                    icon={BellOff}
                    disabled={!$gameModeEnabledStore}
                  >
                    <ToggleSwitch
                      checked={$gameModeDndStore}
                      disabled={!$gameModeEnabledStore}
                      ariaLabel={$tStore('gamemode.auto_dnd_label')}
                      onchange={(val) => ($gameModeDndStore = val)}
                    />
                  </SettingItem>
                  <SettingItem
                    label={$tStore('gamemode.hide_vinta_label')}
                    description={$tStore('gamemode.hide_vinta_desc')}
                    icon={EyeOff}
                    disabled={!$gameModeEnabledStore}
                  >
                    <ToggleSwitch
                      checked={$gameModeHideVintaStore}
                      disabled={!$gameModeEnabledStore}
                      ariaLabel={$tStore('gamemode.hide_vinta_label')}
                      onchange={(val) => ($gameModeHideVintaStore = val)}
                    />
                  </SettingItem>
                  <SettingItem
                    label={$tStore('gamemode.pause_sounds_label')}
                    description={$tStore('gamemode.pause_sounds_desc')}
                    icon={VolumeX}
                    disabled={!$gameModeEnabledStore}
                  >
                    <ToggleSwitch
                      checked={$gameModePauseSoundsStore}
                      disabled={!$gameModeEnabledStore}
                      ariaLabel={$tStore('gamemode.pause_sounds_label')}
                      onchange={(val) => ($gameModePauseSoundsStore = val)}
                    />
                  </SettingItem>
                  <SettingItem
                    label={$tStore('gamemode.suppress_timers_label')}
                    description={$tStore('gamemode.suppress_timers_desc')}
                    icon={AlarmClockOff}
                    disabled={!$gameModeEnabledStore}
                  >
                    <ToggleSwitch
                      checked={$gameModeSuppressTimersStore}
                      disabled={!$gameModeEnabledStore}
                      ariaLabel={$tStore('gamemode.suppress_timers_label')}
                      onchange={(val) => ($gameModeSuppressTimersStore = val)}
                    />
                  </SettingItem>
                  <SettingItem
                    label={$tStore('gamemode.show_fps_minimal_label')}
                    description={$tStore('gamemode.show_fps_minimal_desc')}
                    icon={Gauge}
                    disabled={!$gameModeEnabledStore}
                  >
                    <ToggleSwitch
                      checked={$gameModeShowFpsMinimalStore}
                      disabled={!$gameModeEnabledStore}
                      ariaLabel={$tStore('gamemode.show_fps_minimal_label')}
                      onchange={(val) => ($gameModeShowFpsMinimalStore = val)}
                    />
                  </SettingItem>
                  {#if $gameModeShowFpsMinimalStore && fpsState.permissionRequired}
                    <SettingItem
                      label={$tStore('gamemode.fps_perm_label')}
                      description={$tStore('gamemode.fps_perm_desc')}
                      icon={Gauge}
                      flexCol={true}
                    >
                      <SettingActionButton
                        variant="default"
                        status={fpsPermStatus}
                        successLabel={$tStore('gamemode.fps_perm_done')}
                        fullWidth={true}
                        onclick={() => void handleEnableFpsPermission()}
                      >
                        {$tStore('gamemode.fps_perm_btn')}
                      </SettingActionButton>
                    </SettingItem>
                  {/if}
                </BentoCard>
              {:else if activeTab === 'library'}
                <GameLibraryCard />
              {:else if activeTab === 'stabilizer'}
                <StutterStabilizerCard />
              {:else if activeTab === 'memory'}
                <MemoryCleanerCard />
              {:else if activeTab === 'minimal'}
                <GameModeMinimalCard />
              {/if}
            </div>
          </ScrollView>
        {/snippet}
      </SidebarLayout>
    {/snippet}
  </IslandPage>
</div>

<style src="./styles/GameModePage.css"></style>
