<!--
  @fileoverview Unified Game Mode, Low Spec Mode, and live System Stats page.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 148, h: 34, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 404, r: 28 }
  }
</script>

<script lang="ts">
  import { getContext, untrack } from 'svelte'
  import { Activity, BellOff, Gamepad2, Gauge, Settings, Zap } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import SettingItem from '../components/settings/SettingItem.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import { getNativeAppIcon } from '../services/iconService'
  import {
    subscribeToTelemetry,
    systemTelemetryStore
  } from '../stores/systemTelemetry'
  import { gameModeFpsStore } from '../stores/gameModeFps'
  import {
    activeSettingsTabStore,
    effectiveDndStore,
    effectiveLowSpecStore,
    gameModeDndStore,
    gameModeEnabledStore,
    gameModeLowSpecStore,
    gameModeShowFpsMinimalStore,
    gamingStateStore,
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

  let gameIcons = $state<Record<string, string>>({})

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

  let cpuPct = $derived(Math.max(0, Math.min(100, Math.round(telemetry.cpuPercent))))
  let ramPct = $derived(Math.max(0, Math.min(100, Math.round(telemetry.ramPercent))))
  let gpuPct = $derived(Math.max(0, Math.min(100, Math.round(telemetry.gpuPercent))))

  let ramTooltip = $derived.by(() => {
    const usedGb = (telemetry.ramUsedMB / 1024).toFixed(1)
    const totalGb = (telemetry.ramTotalMB / 1024).toFixed(1)
    return `RAM: ${usedGb} / ${totalGb} GB (${ramPct}%)`
  })

  function getLoadTone(pct: number): 'normal' | 'elevated' | 'high' {
    if (pct >= 85) return 'high'
    if (pct >= 70) return 'elevated'
    return 'normal'
  }

  function getGameIconKey(game: DetectedGameEntry): string {
    return `${game.exeName}|${game.appName}`.toLowerCase()
  }

  function loadDetectedGameIconsEffect() {
    const games = detectedGames
    if (games.length === 0) return
    untrack(() => {
      for (const game of games) {
        const key = getGameIconKey(game)
        if (key in gameIcons) continue
        const primary = game.exeName || game.appName
        if (!primary) continue
        void getNativeAppIcon(primary).then(async (uri) => {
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

  function manageTelemetrySubscriptionEffect() {
    if (!expanded) return
    const unsubscribe = subscribeToTelemetry()
    return () => {
      unsubscribe()
    }
  }

  $effect(loadDetectedGameIconsEffect)
  $effect(manageTelemetrySubscriptionEffect)

  function toggleGameMode() {
    $gameModeEnabledStore = !$gameModeEnabledStore
  }

  function toggleLowSpecMode() {
    $lowSpecModeStore = !$lowSpecModeStore
  }

  async function openGamingSettings() {
    $activeSettingsTabStore = 'gaming'
    const mod = await import('./SettingsPage.svelte')
    navigate?.(mod.default, mod.config, true)
  }
</script>

<div class="gamemode-page" data-vinta="game-mode-page">
  <IslandPage {expanded}>
    {#snippet minimal()}
      <div class="gamemode-minimal-pill">
        <Gamepad2 size={16} class="gamemode-minimal-icon" />
        <span class="gamemode-minimal-label">{$tStore('gamemode.title')}</span>
        {#if $gameModeShowFpsMinimalStore && isGameModeRunning && $gameModeFpsStore.available && $gameModeFpsStore.fps > 0}
          <span class="gamemode-minimal-fps">{$gameModeFpsStore.fps} FPS</span>
        {/if}
        {#if isGameModeRunning || $effectiveLowSpecStore}
          <span class="gamemode-live-dot" aria-hidden="true"></span>
        {/if}
      </div>
    {/snippet}

    {#snippet expandedContent()}
      <div class="gamemode-content">
        <ScrollView class="gamemode-scroll">
          <PageHeader title={$tStore('gamemode.title')}>
            {#snippet actions()}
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
          </PageHeader>

          <div class="gamemode-cards">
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
                      class:is-game={isGameModeRunning &&
                        detectedGames.length === 1}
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
                    <span class="gamemode-cell-title">
                      {#if isGameModeRunning && detectedGames.length > 1}
                        {$tStore('gamemode.status_gaming_multi', {
                          count: detectedGames.length
                        })}
                      {:else if isGameModeRunning}
                        {detectedGames[0]?.appName ||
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
                        {$tStore('gamemode.turn_off')}
                      {/if}
                    </span>
                  </div>
                </button>

                <div class="gamemode-strip-divider" aria-hidden="true"></div>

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
                        {game.appName ||
                          game.exeName ||
                          $tStore('gamemode.status_game_fallback')}
                      </span>
                    </div>
                  {/each}
                </div>
              {/if}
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
            </BentoCard>

            <BentoCard variant="group">
              <div class="gamemode-stats-card">
                <div class="gamemode-stats-header">
                  <div class="gamemode-stats-title-group">
                    <Activity size={14} class="gamemode-stats-icon" />
                    <span class="gamemode-stats-title">
                      {$tStore('performance.title')}
                    </span>
                  </div>
                  {#if isGameModeRunning && $gameModeDndStore && $effectiveDndStore}
                    <span class="gamemode-dnd-pill">
                      <BellOff size={12} />
                      <span>{$tStore('gamemode.badge_dnd')}</span>
                    </span>
                  {/if}
                </div>

                <div class="gamemode-meters">
                  <div
                    class="gamemode-meter-row"
                    use:islandTooltip={{ text: `CPU: ${cpuPct}%` }}
                  >
                    <div class="gamemode-meter-meta">
                      <span class="gamemode-meter-label">CPU</span>
                      <span class="gamemode-meter-value">{cpuPct}%</span>
                    </div>
                    <div class="gamemode-meter-track">
                      <div
                        class="gamemode-meter-fill tone-{getLoadTone(cpuPct)}"
                        style="transform: scaleX({cpuPct / 100});"
                      ></div>
                    </div>
                  </div>

                  <div
                    class="gamemode-meter-row"
                    use:islandTooltip={{ text: ramTooltip }}
                  >
                    <div class="gamemode-meter-meta">
                      <span class="gamemode-meter-label">RAM</span>
                      <span class="gamemode-meter-value">{ramPct}%</span>
                    </div>
                    <div class="gamemode-meter-track">
                      <div
                        class="gamemode-meter-fill tone-{getLoadTone(ramPct)}"
                        style="transform: scaleX({ramPct / 100});"
                      ></div>
                    </div>
                  </div>

                  <div
                    class="gamemode-meter-row"
                    use:islandTooltip={{ text: `GPU: ${gpuPct}%` }}
                  >
                    <div class="gamemode-meter-meta">
                      <span class="gamemode-meter-label">GPU</span>
                      <span class="gamemode-meter-value">{gpuPct}%</span>
                    </div>
                    <div class="gamemode-meter-track">
                      <div
                        class="gamemode-meter-fill tone-{getLoadTone(gpuPct)}"
                        style="transform: scaleX({gpuPct / 100});"
                      ></div>
                    </div>
                  </div>
                </div>
              </div>
            </BentoCard>
          </div>
        </ScrollView>
      </div>
    {/snippet}
  </IslandPage>
</div>

<style src="./styles/GameModePage.css"></style>
