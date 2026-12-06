<!--
  @fileoverview Game Mode and Low Spec Mode control page.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 148, h: 34, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 420, r: 28 }
  }
</script>

<script lang="ts">
  import { getContext, untrack } from 'svelte'
  import { BellOff, Gamepad2, Settings, Zap } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import SettingItem from '../components/settings/SettingItem.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import SettingsPage, { config as settingsConfig } from './SettingsPage.svelte'
  import { getNativeAppIcon } from '../services/iconService'
  import {
    activeSettingsTabStore,
    effectiveDndStore,
    effectiveLowSpecStore,
    gameModeDndStore,
    gameModeEnabledStore,
    gameModeLowSpecStore,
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

  $effect(loadDetectedGameIconsEffect)

  function openSystemSettings() {
    $activeSettingsTabStore = 'system'
    navigate?.(SettingsPage, settingsConfig, true)
  }
</script>

<div class="gamemode-page" data-vinta="game-mode-page">
  <IslandPage {expanded}>
    {#snippet minimal()}
      <div class="gamemode-minimal-pill">
        <Gamepad2 size={16} class="gamemode-minimal-icon" />
        <span class="gamemode-minimal-label">{$tStore('gamemode.title')}</span>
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
                onclick={openSystemSettings}
                tooltip={{
                  text: $tStore('gamemode.open_settings'),
                  position: 'top'
                }}
                ariaLabel={$tStore('gamemode.open_settings')}
              >
                <Settings size={16} />
              </HeaderActionButton>
            {/snippet}
          </PageHeader>
          <div class="gamemode-cards">
            <BentoCard variant="group">
              <div
                class="gamemode-hero"
                class:is-running={isGameModeRunning}
                class:is-armed={$gameModeEnabledStore && !isGameModeRunning}
              >
                <div class="gamemode-hero-main">
                  {#if isGameModeRunning && detectedGames.length > 1}
                    <div class="gamemode-icon-stack">
                      {#each detectedGames.slice(0, 3) as game (getGameIconKey(game))}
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
                    {@const iconUri = gameIcons[getGameIconKey(primaryGame)]}
                    <div class="gamemode-hero-icon is-game">
                      {#if iconUri}
                        <img src={iconUri} alt="" class="gamemode-app-img" />
                      {:else}
                        <Gamepad2 size={18} />
                      {/if}
                    </div>
                  {:else}
                    <div
                      class="gamemode-hero-icon"
                      class:is-armed={$gameModeEnabledStore}
                    >
                      <Gamepad2 size={18} />
                    </div>
                  {/if}

                  <div class="gamemode-status-info">
                    <span class="gamemode-status-title">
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
                    <span class="gamemode-status-sub">
                      {$effectiveLowSpecStore
                        ? $tStore('gamemode.low_spec_active')
                        : $tStore('gamemode.low_spec_inactive')}
                    </span>
                  </div>

                  <div class="gamemode-status-badges">
                    {#if isGameModeRunning}
                      <span class="gamemode-badge is-active">
                        <Gamepad2 size={12} />
                        <span>{$tStore('gamemode.badge_running')}</span>
                      </span>
                    {/if}
                    {#if $effectiveLowSpecStore}
                      <span class="gamemode-badge is-low-spec">
                        <Zap size={12} />
                        <span>{$tStore('gamemode.badge_low_spec')}</span>
                      </span>
                    {/if}
                    {#if isGameModeRunning && $gameModeDndStore && $effectiveDndStore}
                      <span class="gamemode-badge is-dnd">
                        <BellOff size={12} />
                        <span>{$tStore('gamemode.badge_dnd')}</span>
                      </span>
                    {/if}
                  </div>
                </div>

                {#if isGameModeRunning && detectedGames.length > 1}
                  <div class="gamemode-detected-list">
                    {#each detectedGames as game (getGameIconKey(game))}
                      {@const iconUri = gameIcons[getGameIconKey(game)]}
                      <div class="gamemode-detected-item">
                        <div class="gamemode-detected-icon">
                          {#if iconUri}
                            <img
                              src={iconUri}
                              alt=""
                              class="gamemode-app-img"
                            />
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
              </div>
            </BentoCard>

            <BentoCard variant="group">
              <SettingItem
                label={$tStore('gamemode.enable_label')}
                description={$tStore('gamemode.enable_desc')}
                icon={Gamepad2}
              >
                <ToggleSwitch
                  checked={$gameModeEnabledStore}
                  ariaLabel={$tStore('gamemode.enable_label')}
                  onchange={(val) => ($gameModeEnabledStore = val)}
                />
              </SettingItem>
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
            </BentoCard>

            <BentoCard variant="group">
              <SettingItem
                label={$tStore('gamemode.low_spec_label')}
                description={$tStore('gamemode.low_spec_desc')}
                icon={Zap}
              >
                <ToggleSwitch
                  checked={$lowSpecModeStore}
                  ariaLabel={$tStore('gamemode.low_spec_label')}
                  onchange={(val) => ($lowSpecModeStore = val)}
                />
              </SettingItem>
            </BentoCard>
          </div>
        </ScrollView>
      </div>
    {/snippet}
  </IslandPage>
</div>

<style src="./styles/GameModePage.css"></style>
