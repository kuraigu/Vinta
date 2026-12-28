<!--
  @component KeyboardSoundsPage
  @description Standalone Keyboard Sounds app page with active switch summary,
  tactile 2-row key tester, switch pack selector, and custom pack management.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 220, h: 35, r: 16 },
    expanded: {
      w: ISLAND_WIDTH_TIERS.standard,
      h: 490,
      r: 28,
      minH: 380,
      maxH: 560
    }
  }
</script>

<script lang="ts">
  import { getContext } from 'svelte'
  import {
    FolderOpen,
    Keyboard,
    Power,
    Settings,
    Trash2,
    Upload,
    Volume1,
    Volume2,
    VolumeX
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import SettingsPage, {
    config as settingsConfig
  } from './SettingsPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    BUILTIN_KEYBOARD_SOUNDPACKS,
    deleteKeyboardSoundpack,
    importKeyboardSoundpack,
    listKeyboardSoundpacks,
    openKeyboardSoundpacksFolder,
    triggerKeyboardTestKey,
    type KeyboardSoundpackInfo
  } from '../services/keyboardSoundService'
  import {
    activeSettingsTabStore,
    defaultKeyboardSoundConfig,
    gamingStateStore,
    keyboardSoundConfigStore,
    tStore
  } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  type NavFn = (page: unknown, config: IslandConfig, expand?: boolean) => void
  const navigate = getContext<NavFn | undefined>('navigate')

  interface TestKeyDef {
    id: string
    label: string
    makeCode: number
    span?: 'sm' | 'md' | 'lg' | 'space'
  }

  const TOP_ROW_KEYS: TestKeyDef[] = [
    { id: 'q', label: 'Q', makeCode: 0x10 },
    { id: 'w', label: 'W', makeCode: 0x11 },
    { id: 'e', label: 'E', makeCode: 0x12 },
    { id: 'r', label: 'R', makeCode: 0x13 },
    { id: 'backspace', label: '⌫', makeCode: 0x0e, span: 'lg' }
  ]

  const BOTTOM_ROW_KEYS: TestKeyDef[] = [
    { id: 'shift', label: 'Shift', makeCode: 0x2a, span: 'md' },
    { id: 'space', label: 'Space', makeCode: 0x39, span: 'space' },
    { id: 'enter', label: 'Enter', makeCode: 0x1c, span: 'md' }
  ]

  let soundpacks = $state<KeyboardSoundpackInfo[]>(BUILTIN_KEYBOARD_SOUNDPACKS)
  let isImporting = $state(false)
  let pressedKeyId = $state<string | null>(null)
  let lastNonZeroVolume = $state(60)

  let kbdConfig = $derived($keyboardSoundConfigStore)
  let activePack = $derived(
    soundpacks.find((pack) => pack.id === kbdConfig.packId) ??
      soundpacks[0] ??
      null
  )
  let isPausedInGaming = $derived(
    kbdConfig.enabled && kbdConfig.pauseInGameMode && $gamingStateStore.active
  )
  let volumePct = $derived(
    Math.max(0, Math.min(100, Math.round(kbdConfig.volume)))
  )

  async function refreshSoundpacks() {
    const packs = await listKeyboardSoundpacks()
    soundpacks = packs
  }

  function loadSoundpacksEffect() {
    void refreshSoundpacks()
  }
  $effect(loadSoundpacksEffect)

  function updateConfig(patch: Partial<typeof defaultKeyboardSoundConfig>) {
    keyboardSoundConfigStore.update((prev) => ({
      ...prev,
      ...patch
    }))
  }

  function handleToggleEnabled(checked: boolean) {
    updateConfig({ enabled: checked })
  }

  function handleMinimalToggle(e: MouseEvent) {
    e.stopPropagation()
    updateConfig({ enabled: !kbdConfig.enabled })
  }

  function handleSelectPack(pack: KeyboardSoundpackInfo) {
    updateConfig({ packId: pack.id })
    void triggerKeyboardTestKey(pack.id, 0x1e, false)
  }

  async function handleImportPack() {
    if (isImporting) return
    isImporting = true
    try {
      const importedId = await importKeyboardSoundpack()
      if (!importedId) return
      await refreshSoundpacks()
      updateConfig({ packId: importedId })
      void triggerKeyboardTestKey(importedId, 0x1e, false)
    } finally {
      isImporting = false
    }
  }

  function handleOpenFolder() {
    void openKeyboardSoundpacksFolder()
  }

  async function handleDeletePack(e: MouseEvent, pack: KeyboardSoundpackInfo) {
    e.stopPropagation()
    if (pack.isBuiltIn) return
    const removed = await deleteKeyboardSoundpack(pack.id)
    if (!removed) return
    await refreshSoundpacks()
    if (kbdConfig.packId === pack.id) {
      updateConfig({ packId: defaultKeyboardSoundConfig.packId })
    }
  }

  function handleVolumeInput(e: Event) {
    const val = Math.max(
      0,
      Math.min(100, Math.round(Number((e.target as HTMLInputElement).value)))
    )
    if (val > 0) lastNonZeroVolume = val
    updateConfig({ volume: val })
  }

  function handleToggleMute() {
    if (volumePct > 0) {
      lastNonZeroVolume = volumePct
      updateConfig({ volume: 0 })
    } else {
      updateConfig({ volume: lastNonZeroVolume > 0 ? lastNonZeroVolume : 60 })
    }
  }

  function handleVolumePointerStop(e: PointerEvent) {
    e.stopPropagation()
  }

  function handleKeyDown(keyDef: TestKeyDef) {
    pressedKeyId = keyDef.id
    void triggerKeyboardTestKey(kbdConfig.packId, keyDef.makeCode, false)
  }

  function handleKeyUp(keyDef: TestKeyDef) {
    if (pressedKeyId !== keyDef.id) return
    pressedKeyId = null
  }

  function handleKeyKeyboardActivate(e: KeyboardEvent, keyDef: TestKeyDef) {
    if (e.repeat) return
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      handleKeyDown(keyDef)
    }
  }

  function handleKeyKeyboardRelease(e: KeyboardEvent, keyDef: TestKeyDef) {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      handleKeyUp(keyDef)
    }
  }

  function openKeyboardSoundSettings() {
    $activeSettingsTabStore = 'keyboardsounds'
    navigate?.(SettingsPage, settingsConfig, true)
  }
</script>

<div class="kbd-sounds-page" data-vinta="keyboard-sounds-page">
  <IslandPage {expanded}>
    {#snippet minimal()}
      <div class="kbd-minimal-pill">
        <div class="kbd-minimal-left">
          <Keyboard
            size={16}
            class="kbd-minimal-icon {kbdConfig.enabled && !isPausedInGaming
              ? 'is-active'
              : ''}"
          />
          <span class="kbd-minimal-label">
            {#if !kbdConfig.enabled}
              {$tStore('keyboardsounds.off_label')}
            {:else if isPausedInGaming}
              {$tStore('keyboardsounds.paused_gaming')}
            {:else}
              {activePack?.name ?? $tStore('keyboardsounds.active_label')}
            {/if}
          </span>
        </div>

        <button
          type="button"
          class="kbd-minimal-toggle"
          class:is-enabled={kbdConfig.enabled}
          aria-pressed={kbdConfig.enabled}
          aria-label={$tStore('settings.kbd_sound_enable')}
          use:islandTooltip={{
            text: kbdConfig.enabled
              ? $tStore('keyboardsounds.active_label')
              : $tStore('keyboardsounds.off_label'),
            position: 'bottom'
          }}
          onclick={handleMinimalToggle}
        >
          <Power size={12} />
        </button>
      </div>
    {/snippet}

    {#snippet expandedContent()}
      <div class="kbd-page-content">
        <PageHeader title={$tStore('keyboardsounds.title')}>
          {#snippet actions()}
            <ToggleSwitch
              checked={kbdConfig.enabled}
              onchange={handleToggleEnabled}
              ariaLabel={$tStore('settings.kbd_sound_enable')}
            />
            <HeaderActionButton
              variant="ghost"
              onclick={openKeyboardSoundSettings}
              tooltip={{
                text: $tStore('keyboardsounds.open_settings'),
                position: 'bottom'
              }}
              ariaLabel={$tStore('keyboardsounds.open_settings')}
            >
              <Settings size={16} />
            </HeaderActionButton>
          {/snippet}
        </PageHeader>

        <ScrollView class="kbd-page-scroll">
          <div class="kbd-page-body">
            <!-- Active Switch + Volume Card -->
            <BentoCard variant="group">
              <div class="kbd-hero-card">
                <div class="kbd-hero-row">
                  <div class="kbd-hero-info">
                    <span class="kbd-hero-pack">
                      {activePack?.name ?? $tStore('keyboardsounds.title')}
                    </span>
                    {#if isPausedInGaming}
                      <span class="kbd-hero-state is-paused">
                        {$tStore('keyboardsounds.paused_gaming')}
                      </span>
                    {/if}
                  </div>
                  <span class="kbd-volume-readout">{volumePct}%</span>
                </div>

                <div class="kbd-volume-row no-swipe">
                  <button
                    type="button"
                    class="kbd-mute-btn"
                    aria-label={$tStore('settings.kbd_sound_volume')}
                    onclick={handleToggleMute}
                  >
                    {#if volumePct === 0}
                      <VolumeX size={16} />
                    {:else if volumePct < 50}
                      <Volume1 size={16} />
                    {:else}
                      <Volume2 size={16} />
                    {/if}
                  </button>

                  <div class="kbd-slider-track no-swipe">
                    <div class="kbd-slider-rail">
                      <div
                        class="kbd-slider-fill"
                        style="width: {volumePct}%;"
                      ></div>
                    </div>
                    <input
                      type="range"
                      min="0"
                      max="100"
                      step="1"
                      value={volumePct}
                      class="kbd-slider-input no-swipe"
                      aria-label={$tStore('settings.kbd_sound_volume')}
                      onpointerdown={handleVolumePointerStop}
                      onpointerup={handleVolumePointerStop}
                      onpointercancel={handleVolumePointerStop}
                      oninput={handleVolumeInput}
                    />
                  </div>
                </div>
              </div>
            </BentoCard>

            <!-- Sculpted 2-Row Key Tester -->
            <BentoCard variant="group">
              <div class="kbd-deck">
                <div class="kbd-deck-row">
                  {#each TOP_ROW_KEYS as keyDef (keyDef.id)}
                    <button
                      type="button"
                      class="kbd-keycap {keyDef.span
                        ? `span-${keyDef.span}`
                        : ''}"
                      class:is-pressed={pressedKeyId === keyDef.id}
                      aria-label={`${$tStore('settings.kbd_sound_test')} ${keyDef.label}`}
                      onpointerdown={() => handleKeyDown(keyDef)}
                      onpointerup={() => handleKeyUp(keyDef)}
                      onpointerleave={() => handleKeyUp(keyDef)}
                      onpointercancel={() => handleKeyUp(keyDef)}
                      onkeydown={(e) => handleKeyKeyboardActivate(e, keyDef)}
                      onkeyup={(e) => handleKeyKeyboardRelease(e, keyDef)}
                    >
                      <span>{keyDef.label}</span>
                    </button>
                  {/each}
                </div>

                <div class="kbd-deck-row">
                  {#each BOTTOM_ROW_KEYS as keyDef (keyDef.id)}
                    <button
                      type="button"
                      class="kbd-keycap {keyDef.span
                        ? `span-${keyDef.span}`
                        : ''}"
                      class:is-pressed={pressedKeyId === keyDef.id}
                      aria-label={`${$tStore('settings.kbd_sound_test')} ${keyDef.label}`}
                      onpointerdown={() => handleKeyDown(keyDef)}
                      onpointerup={() => handleKeyUp(keyDef)}
                      onpointerleave={() => handleKeyUp(keyDef)}
                      onpointercancel={() => handleKeyUp(keyDef)}
                      onkeydown={(e) => handleKeyKeyboardActivate(e, keyDef)}
                      onkeyup={(e) => handleKeyKeyboardRelease(e, keyDef)}
                    >
                      <span>{keyDef.label}</span>
                    </button>
                  {/each}
                </div>
              </div>
            </BentoCard>

            <!-- Switch Packs -->
            <section class="kbd-section">
              <div class="kbd-section-header">
                <h3 class="kbd-section-title">
                  {$tStore('keyboardsounds.packs_heading')}
                </h3>
                <div class="kbd-section-actions">
                  <button
                    type="button"
                    class="kbd-action-btn"
                    disabled={isImporting}
                    onclick={handleImportPack}
                    use:islandTooltip={{
                      text: $tStore('settings.kbd_sound_import'),
                      position: 'top'
                    }}
                  >
                    <Upload size={12} />
                    <span>{$tStore('settings.kbd_sound_import')}</span>
                  </button>
                  <button
                    type="button"
                    class="kbd-action-btn is-icon-only"
                    onclick={handleOpenFolder}
                    aria-label={$tStore('settings.kbd_sound_open_folder')}
                    use:islandTooltip={{
                      text: $tStore('settings.kbd_sound_open_folder'),
                      position: 'top'
                    }}
                  >
                    <FolderOpen size={14} />
                  </button>
                </div>
              </div>

              <div class="kbd-packs-grid">
                {#each soundpacks as pack (pack.id)}
                  {@const isSelected = pack.id === kbdConfig.packId}
                  <div
                    class="kbd-pack-tile"
                    class:is-selected={isSelected}
                    role="button"
                    tabindex="0"
                    aria-pressed={isSelected}
                    onclick={() => handleSelectPack(pack)}
                    onkeydown={(e) => {
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault()
                        handleSelectPack(pack)
                      }
                    }}
                  >
                    <div class="kbd-pack-copy">
                      <span class="kbd-pack-name">{pack.name}</span>
                      {#if !pack.isBuiltIn && pack.author}
                        <span class="kbd-pack-author">{pack.author}</span>
                      {/if}
                    </div>

                    <div class="kbd-pack-right">
                      {#if !pack.isBuiltIn}
                        <button
                          type="button"
                          class="kbd-pack-delete"
                          aria-label={$tStore('settings.kbd_sound_delete')}
                          use:islandTooltip={{
                            text: $tStore('settings.kbd_sound_delete'),
                            position: 'top'
                          }}
                          onclick={(e) => handleDeletePack(e, pack)}
                        >
                          <Trash2 size={12} />
                        </button>
                      {/if}
                      <span
                        class="kbd-pack-radio"
                        class:is-selected={isSelected}
                        aria-hidden="true"
                      ></span>
                    </div>
                  </div>
                {/each}
              </div>
            </section>
          </div>
        </ScrollView>
      </div>
    {/snippet}
  </IslandPage>
</div>

<style src="./styles/KeyboardSoundsPage.css"></style>
