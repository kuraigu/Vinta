<!--
  @component KeyboardSoundsTab
  @description Dedicated Settings tab for Vinta's Mechanical Keyboard Sounds engine.
  Controls activation, switch sound packs, previewing, volume, pitch variance,
  key-up release sounds, Game Mode auto-pause, and custom pack management.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import {
    ExternalLink,
    Keyboard,
    Volume2,
    Sliders,
    Play,
    Gamepad2,
    Upload,
    FolderOpen,
    Trash2
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import CustomSelect from '../../CustomSelect.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSlider from '../SettingSlider.svelte'
  import SettingActionButton, {
    type SettingButtonStatus
  } from '../SettingActionButton.svelte'
  import { islandTooltip } from '../../../services/islandTooltip'
  import {
    BUILTIN_KEYBOARD_SOUNDPACKS,
    deleteKeyboardSoundpack,
    importKeyboardSoundpack,
    listKeyboardSoundpacks,
    openKeyboardSoundpacksFolder,
    previewKeyboardSound,
    type KeyboardSoundpackInfo
  } from '../../../services/keyboardSoundService'
  import KeyboardSoundsPage, {
    config as keyboardSoundsConfig
  } from '../../../pages/KeyboardSoundsPage.svelte'
  import {
    defaultKeyboardSoundConfig,
    keyboardSoundConfigStore,
    tStore,
    type IslandConfig
  } from '../../../store'

  const navigate = getContext<
    (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
  >('navigate')

  let soundpacks = $state<KeyboardSoundpackInfo[]>(BUILTIN_KEYBOARD_SOUNDPACKS)
  let importPackStatus = $state<SettingButtonStatus>('idle')

  let soundpackOptions = $derived(
    soundpacks.map((pack) => ({
      value: pack.id,
      label: pack.isBuiltIn
        ? pack.name
        : $tStore('settings.kbd_sound_pack_custom_tag', { name: pack.name })
    }))
  )

  let selectedSoundpack = $derived(
    soundpacks.find((p) => p.id === $keyboardSoundConfigStore.packId) ?? null
  )

  async function refreshSoundpacks() {
    const packs = await listKeyboardSoundpacks()
    soundpacks = packs
  }

  function loadSoundpacksOnMount() {
    void refreshSoundpacks()
  }
  $effect(loadSoundpacksOnMount)

  function updateKeyboardSoundConfig(
    patch: Partial<typeof defaultKeyboardSoundConfig>
  ) {
    keyboardSoundConfigStore.update((prev) => ({
      ...prev,
      ...patch
    }))
  }

  function handlePreviewSound() {
    void previewKeyboardSound($keyboardSoundConfigStore.packId)
  }

  async function handleImportSoundpack() {
    importPackStatus = 'loading'
    const importedId = await importKeyboardSoundpack()
    if (!importedId) {
      importPackStatus = 'idle'
      return
    }
    await refreshSoundpacks()
    updateKeyboardSoundConfig({ packId: importedId })
    importPackStatus = 'success'
    setTimeout(() => {
      importPackStatus = 'idle'
    }, 1500)
  }

  async function handleDeleteSelectedPack() {
    const current = selectedSoundpack
    if (!current || current.isBuiltIn) return
    const removed = await deleteKeyboardSoundpack(current.id)
    if (!removed) return
    await refreshSoundpacks()
    updateKeyboardSoundConfig({ packId: defaultKeyboardSoundConfig.packId })
  }

  function handleOpenSoundpacksFolder() {
    void openKeyboardSoundpacksFolder()
  }
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.keyboardsounds_open_page')}
      description={$tStore('settings.keyboardsounds_open_page_desc')}
      icon={Keyboard}
    >
      <SettingActionButton
        onclick={() =>
          navigate(KeyboardSoundsPage, keyboardSoundsConfig, true)}
      >
        <ExternalLink size={12} strokeWidth={2.2} />
        <span>{$tStore('common.open')}</span>
      </SettingActionButton>
    </SettingItem>
  </BentoCard>

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.kbd_sound_enable_label')}
      description={$tStore('settings.kbd_sound_enable_desc')}
      icon={Keyboard}
      isDefault={$keyboardSoundConfigStore.enabled ===
        defaultKeyboardSoundConfig.enabled}
      onReset={() =>
        updateKeyboardSoundConfig({
          enabled: defaultKeyboardSoundConfig.enabled
        })}
    >
      <ToggleSwitch
        checked={$keyboardSoundConfigStore.enabled}
        onchange={(checked) => updateKeyboardSoundConfig({ enabled: checked })}
        ariaLabel={$tStore('settings.kbd_sound_enable_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.kbd_sound_pack_label')}
      description={$tStore('settings.kbd_sound_pack_desc')}
      icon={Volume2}
      flexCol={true}
      isDefault={$keyboardSoundConfigStore.packId ===
        defaultKeyboardSoundConfig.packId}
      onReset={() =>
        updateKeyboardSoundConfig({
          packId: defaultKeyboardSoundConfig.packId
        })}
    >
      <div class="kbd-pack-row">
        <div class="kbd-pack-select">
          <CustomSelect
            options={soundpackOptions}
            value={$keyboardSoundConfigStore.packId}
            defaultValue={defaultKeyboardSoundConfig.packId}
            onChange={(val) => updateKeyboardSoundConfig({ packId: val })}
            fullWidth={true}
            direction="auto"
          />
        </div>
        <button
          type="button"
          class="kbd-preview-btn"
          onclick={handlePreviewSound}
          use:islandTooltip={$tStore('settings.kbd_sound_test_tooltip')}
          aria-label={$tStore('settings.kbd_sound_test_aria')}
        >
          <Play size={12} />
          <span>{$tStore('settings.kbd_sound_test')}</span>
        </button>
        {#if selectedSoundpack && !selectedSoundpack.isBuiltIn}
          <button
            type="button"
            class="kbd-delete-btn"
            onclick={handleDeleteSelectedPack}
            use:islandTooltip={$tStore('settings.kbd_sound_delete_tooltip')}
            aria-label={$tStore('settings.kbd_sound_delete_aria')}
          >
            <Trash2 size={14} />
          </button>
        {/if}
      </div>
    </SettingItem>

    <SettingItem
      label={$tStore('settings.kbd_sound_volume_label')}
      description={$tStore('settings.kbd_sound_volume_desc')}
      icon={Volume2}
      flexCol={true}
      isDefault={$keyboardSoundConfigStore.volume ===
        defaultKeyboardSoundConfig.volume}
      onReset={() =>
        updateKeyboardSoundConfig({
          volume: defaultKeyboardSoundConfig.volume
        })}
    >
      <SettingSlider
        min={0}
        max={100}
        step={5}
        unit="%"
        defaultValue={defaultKeyboardSoundConfig.volume}
        value={$keyboardSoundConfigStore.volume}
        onchange={(val) => updateKeyboardSoundConfig({ volume: val })}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.kbd_sound_pitch_label')}
      description={$tStore('settings.kbd_sound_pitch_desc')}
      icon={Sliders}
      flexCol={true}
      isDefault={$keyboardSoundConfigStore.pitchVariance ===
        defaultKeyboardSoundConfig.pitchVariance}
      onReset={() =>
        updateKeyboardSoundConfig({
          pitchVariance: defaultKeyboardSoundConfig.pitchVariance
        })}
    >
      <SettingSlider
        min={0}
        max={15}
        step={1}
        unit="%"
        defaultValue={defaultKeyboardSoundConfig.pitchVariance}
        value={$keyboardSoundConfigStore.pitchVariance}
        onchange={(val) => updateKeyboardSoundConfig({ pitchVariance: val })}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.kbd_sound_pause_gaming_label')}
      description={$tStore('settings.kbd_sound_pause_gaming_desc')}
      icon={Gamepad2}
      isDefault={$keyboardSoundConfigStore.pauseInGameMode ===
        defaultKeyboardSoundConfig.pauseInGameMode}
      onReset={() =>
        updateKeyboardSoundConfig({
          pauseInGameMode: defaultKeyboardSoundConfig.pauseInGameMode
        })}
    >
      <ToggleSwitch
        checked={$keyboardSoundConfigStore.pauseInGameMode}
        onchange={(checked) =>
          updateKeyboardSoundConfig({ pauseInGameMode: checked })}
        ariaLabel={$tStore('settings.kbd_sound_pause_gaming_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.kbd_sound_manage_label')}
      description={$tStore('settings.kbd_sound_manage_desc')}
      icon={FolderOpen}
      flexCol={true}
    >
      <div class="kbd-actions-row">
        <SettingActionButton
          variant="default"
          status={importPackStatus}
          successLabel={$tStore('settings.kbd_sound_import_done')}
          errorLabel={$tStore('settings.kbd_sound_import_error')}
          fullWidth={true}
          onclick={handleImportSoundpack}
        >
          <Upload size={14} />
          <span>{$tStore('settings.kbd_sound_import_btn')}</span>
        </SettingActionButton>
        <SettingActionButton
          variant="default"
          fullWidth={true}
          onclick={handleOpenSoundpacksFolder}
        >
          <FolderOpen size={14} />
          <span>{$tStore('settings.kbd_sound_open_folder_btn')}</span>
        </SettingActionButton>
      </div>
    </SettingItem>
  </BentoCard>
</div>

<style src="../../styles/settings/KeyboardSoundsTab.css"></style>
