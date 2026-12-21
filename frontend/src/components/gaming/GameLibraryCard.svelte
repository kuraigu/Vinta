<!--
  @component GameLibraryCard
  @description Shared Game Library management card used in both GamingTab and GameModePage.
-->
<script lang="ts">
  import { untrack } from 'svelte'
  import {
    FolderPlus,
    Gamepad2,
    Maximize2,
    RefreshCw,
    Trash2
  } from 'lucide-svelte'
  import BentoCard from '../BentoCard.svelte'
  import CustomSelect from '../CustomSelect.svelte'
  import ToggleSwitch from '../ToggleSwitch.svelte'
  import SettingActionButton, {
    type SettingButtonStatus
  } from '../settings/SettingActionButton.svelte'
  import SettingItem from '../settings/SettingItem.svelte'
  import { getNativeAppIcon } from '../../services/iconService'
  import {
    ListRunningWindowApps,
    PickCustomGameExecutable,
    ScanInstalledGames
  } from '../../../bindings/Vinta/backend/app'
  import {
    gameLibraryStore,
    gameModeEnabledStore,
    gameModeFullscreenFallbackStore,
    tStore,
    type SavedGameEntry
  } from '../../store'

  let scanStatus = $state<SettingButtonStatus>('idle')
  let gameIcons = $state<Record<string, string>>({})
  let runningApps = $state<
    Array<{
      id: string
      name: string
      exeName: string
      exePath: string
      source: string
    }>
  >([])
  let selectedRunningExe = $state('')

  let runningAppOptions = $derived(
    runningApps.map((app) => ({
      value: app.exeName,
      label: `${app.name} (${app.exeName})`
    }))
  )

  async function refreshRunningApps() {
    if (typeof ListRunningWindowApps !== 'function') return
    try {
      const list = await ListRunningWindowApps()
      runningApps = Array.isArray(list) ? list : []
    } catch {
      runningApps = []
    }
  }

  async function handleScanGames() {
    if (typeof ScanInstalledGames !== 'function') return
    scanStatus = 'loading'
    try {
      const found = await ScanInstalledGames()
      const existingById = new Map(
        $gameLibraryStore.map((entry) => [entry.id, entry])
      )
      const merged: SavedGameEntry[] = [...$gameLibraryStore]
      for (const game of found || []) {
        if (!existingById.has(game.id)) {
          merged.push({
            id: game.id,
            name: game.name,
            exeName: game.exeName,
            exePath: game.exePath,
            source: game.source,
            appId: game.appId,
            enabled: true
          })
        }
      }
      $gameLibraryStore = merged.sort((a, b) => a.name.localeCompare(b.name))
      scanStatus = 'success'
      setTimeout(() => {
        scanStatus = 'idle'
      }, 1500)
    } catch {
      scanStatus = 'error'
      setTimeout(() => {
        scanStatus = 'idle'
      }, 1500)
    }
  }

  async function handleAddCustomExe() {
    if (typeof PickCustomGameExecutable !== 'function') return
    try {
      const picked = await PickCustomGameExecutable()
      if (!picked?.exeName) return
      const exists = $gameLibraryStore.some(
        (g) => g.exeName.toLowerCase() === picked.exeName.toLowerCase()
      )
      if (exists) return
      $gameLibraryStore = [
        ...$gameLibraryStore,
        {
          id: picked.id,
          name: picked.name,
          exeName: picked.exeName,
          exePath: picked.exePath,
          source: 'custom',
          enabled: true
        }
      ].sort((a, b) => a.name.localeCompare(b.name))
    } catch {
      // Ignore canceled picker errors
    }
  }

  function handleAddRunningApp(exeName: string) {
    const match = runningApps.find((a) => a.exeName === exeName)
    selectedRunningExe = ''
    if (!match) return
    const existing = $gameLibraryStore.find(
      (g) => g.exeName.toLowerCase() === match.exeName.toLowerCase()
    )
    if (existing) {
      if (!existing.exePath && match.exePath) {
        $gameLibraryStore = $gameLibraryStore.map((g) =>
          g.id === existing.id ? { ...g, exePath: match.exePath } : g
        )
      }
      return
    }
    $gameLibraryStore = [
      ...$gameLibraryStore,
      {
        id: match.id,
        name: match.name,
        exeName: match.exeName,
        exePath: match.exePath,
        source: 'custom',
        enabled: true
      }
    ].sort((a, b) => a.name.localeCompare(b.name))
  }

  function toggleGameEnabled(id: string, enabled: boolean) {
    $gameLibraryStore = $gameLibraryStore.map((entry) =>
      entry.id === id ? { ...entry, enabled } : entry
    )
  }

  function removeGame(id: string) {
    $gameLibraryStore = $gameLibraryStore.filter((entry) => entry.id !== id)
  }

  function loadLibraryIconsEffect() {
    const list = $gameLibraryStore
    if (list.length === 0) return
    untrack(() => {
      for (const game of list) {
        if (game.id in gameIcons) continue
        const target = game.exePath || game.exeName
        if (!target) continue
        void getNativeAppIcon(target).then((uri) => {
          if (uri) {
            gameIcons = { ...gameIcons, [game.id]: uri }
          }
        })
      }
    })
  }

  $effect(function loadRunningAppsOnMount() {
    void refreshRunningApps()
  })
  $effect(loadLibraryIconsEffect)
</script>

<BentoCard variant="group">
  <SettingItem
    label={$tStore('gamemode.fullscreen_fallback_label')}
    description={$tStore('gamemode.fullscreen_fallback_desc')}
    icon={Maximize2}
    disabled={!$gameModeEnabledStore}
    isDefault={$gameModeFullscreenFallbackStore ===
      gameModeFullscreenFallbackStore.defaultValue}
    onReset={() => gameModeFullscreenFallbackStore.reset()}
  >
    <ToggleSwitch
      bind:checked={$gameModeFullscreenFallbackStore}
      disabled={!$gameModeEnabledStore}
      ariaLabel={$tStore('gamemode.fullscreen_fallback_label')}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.library_manage_label')}
    description={$tStore('gamemode.library_manage_desc', {
      count: $gameLibraryStore.length
    })}
    icon={Gamepad2}
    flexCol={true}
  >
    <div class="gaming-stack">
      <div class="gaming-library-actions">
        <SettingActionButton
          variant="default"
          status={scanStatus}
          successLabel={$tStore('gamemode.scan_done')}
          fullWidth={true}
          onclick={() => void handleScanGames()}
        >
          <RefreshCw size={14} />
          <span>{$tStore('gamemode.scan_games_btn')}</span>
        </SettingActionButton>
        <SettingActionButton
          variant="default"
          fullWidth={true}
          onclick={() => void handleAddCustomExe()}
        >
          <FolderPlus size={14} />
          <span>{$tStore('gamemode.add_custom_exe_btn')}</span>
        </SettingActionButton>
      </div>
    </div>
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.add_running_app_label')}
    description={$tStore('gamemode.add_running_app_desc')}
    icon={FolderPlus}
    flexCol={true}
  >
    <div class="gaming-stack">
      <div class="gaming-picker-row">
        <CustomSelect
          options={runningAppOptions}
          value={selectedRunningExe}
          placeholder={$tStore('gamemode.add_running_app_placeholder')}
          searchable={true}
          fullWidth={true}
          onChange={handleAddRunningApp}
        />
        <SettingActionButton
          variant="default"
          onclick={() => void refreshRunningApps()}
        >
          <RefreshCw size={14} />
          <span>{$tStore('gamemode.add_running_app_refresh')}</span>
        </SettingActionButton>
      </div>
    </div>
  </SettingItem>

  {#if $gameLibraryStore.length > 0}
    <div class="gaming-library-list">
      {#each $gameLibraryStore as game (game.id)}
        {@const iconUri = gameIcons[game.id]}
        <div class="gaming-library-row">
          <div class="gaming-library-meta">
            {#if iconUri}
              <img src={iconUri} alt="" class="gaming-library-icon" />
            {:else}
              <div class="gaming-library-icon-fallback">
                <Gamepad2 size={14} />
              </div>
            {/if}
            <div class="gaming-library-text">
              <span class="gaming-library-name">{game.name}</span>
              <span class="gaming-library-sub">
                {game.source.toUpperCase()} · {game.exeName}
              </span>
            </div>
          </div>
          <div class="gaming-library-row-actions">
            <button
              type="button"
              class="gaming-remove-btn"
              aria-label={$tStore('gamemode.remove_game_aria')}
              onclick={() => removeGame(game.id)}
            >
              <Trash2 size={14} />
            </button>
            <ToggleSwitch
              checked={game.enabled}
              ariaLabel={game.name}
              onchange={(val) => toggleGameEnabled(game.id, val)}
            />
          </div>
        </div>
      {/each}
    </div>
  {/if}
</BentoCard>

<style src="../styles/gaming/GamingControls.css"></style>
