<!--
  @component GamingTab
  @description Game Mode, Low-Spec Mode, game library scanner, stutter stabilizer,
  and fullscreen display behavior settings.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import {
    AlarmClockOff,
    BellOff,
    ExternalLink,
    EyeOff,
    Gamepad2,
    Gauge,
    Maximize2,
    MonitorSmartphone,
    RotateCcw,
    VolumeX,
    Zap
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import GameLibraryCard from '../../gaming/GameLibraryCard.svelte'
  import GameModeMinimalCard from '../../gaming/GameModeMinimalCard.svelte'
  import LowSpecInfoPopover from '../../LowSpecInfoPopover.svelte'
  import MemoryCleanerCard from '../../gaming/MemoryCleanerCard.svelte'
  import SegmentedControl from '../../SegmentedControl.svelte'
  import StutterStabilizerCard from '../../gaming/StutterStabilizerCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingActionButton, {
    type SettingButtonStatus
  } from '../SettingActionButton.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import { gameModeFpsStore } from '../../../stores/gameModeFps'
  import { EnableGameModeFpsPermission } from '../../../../bindings/Vinta/backend/app'
  import GameModePage, {
    config as gameModeConfig
  } from '../../../pages/GameModePage.svelte'
  import {
    lowSpecModeStore,
    gameModeEnabledStore,
    gameModeLowSpecStore,
    gameModeDndStore,
    gameModeShowFpsMinimalStore,
    gameModeHideVintaStore,
    gameModePauseSoundsStore,
    gameModeSuppressTimersStore,
    autoHideBorderlessStore,
    fullscreenBehaviorStore,
    returnOnFullscreenExitStore,
    displayLayoutStore,
    tStore,
    type IslandConfig
  } from '../../../store'

  const navigate = getContext<
    (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
  >('navigate')

  let fullscreenBehaviorOptions = $derived([
    { label: $tStore('settings.fullscreen_move_display'), value: 'relocate' },
    { label: $tStore('common.hide_island'), value: 'hide' }
  ])

  let fpsPermStatus = $state<SettingButtonStatus>('idle')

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
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.gaming_open_page')}
      description={$tStore('settings.gaming_open_page_desc')}
      icon={Gamepad2}
    >
      <SettingActionButton
        onclick={() => navigate(GameModePage, gameModeConfig, true)}
      >
        <ExternalLink size={12} strokeWidth={2.2} />
        <span>{$tStore('common.open')}</span>
      </SettingActionButton>
    </SettingItem>
  </BentoCard>

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('gamemode.low_spec_label')}
      description={$tStore('gamemode.low_spec_desc')}
      icon={Zap}
      isDefault={$lowSpecModeStore === lowSpecModeStore.defaultValue}
      onReset={() => lowSpecModeStore.reset()}
    >
      <div class="gaming-lowspec-controls">
        <LowSpecInfoPopover />
        <ToggleSwitch
          bind:checked={$lowSpecModeStore}
          ariaLabel={$tStore('gamemode.low_spec_label')}
        />
      </div>
    </SettingItem>

    <SettingItem
      label={$tStore('gamemode.enable_label')}
      description={$tStore('gamemode.enable_desc')}
      icon={Gamepad2}
      isDefault={$gameModeEnabledStore === gameModeEnabledStore.defaultValue}
      onReset={() => gameModeEnabledStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$gameModeEnabledStore}
        ariaLabel={$tStore('gamemode.enable_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('gamemode.auto_low_spec_label')}
      description={$tStore('gamemode.auto_low_spec_desc')}
      icon={Zap}
      disabled={!$gameModeEnabledStore}
      isDefault={$gameModeLowSpecStore === gameModeLowSpecStore.defaultValue}
      onReset={() => gameModeLowSpecStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$gameModeLowSpecStore}
        disabled={!$gameModeEnabledStore}
        ariaLabel={$tStore('gamemode.auto_low_spec_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('gamemode.auto_dnd_label')}
      description={$tStore('gamemode.auto_dnd_desc')}
      icon={BellOff}
      disabled={!$gameModeEnabledStore}
      isDefault={$gameModeDndStore === gameModeDndStore.defaultValue}
      onReset={() => gameModeDndStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$gameModeDndStore}
        disabled={!$gameModeEnabledStore}
        ariaLabel={$tStore('gamemode.auto_dnd_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('gamemode.hide_vinta_label')}
      description={$tStore('gamemode.hide_vinta_desc')}
      icon={EyeOff}
      disabled={!$gameModeEnabledStore}
      isDefault={$gameModeHideVintaStore ===
        gameModeHideVintaStore.defaultValue}
      onReset={() => gameModeHideVintaStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$gameModeHideVintaStore}
        disabled={!$gameModeEnabledStore}
        ariaLabel={$tStore('gamemode.hide_vinta_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('gamemode.pause_sounds_label')}
      description={$tStore('gamemode.pause_sounds_desc')}
      icon={VolumeX}
      disabled={!$gameModeEnabledStore}
      isDefault={$gameModePauseSoundsStore ===
        gameModePauseSoundsStore.defaultValue}
      onReset={() => gameModePauseSoundsStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$gameModePauseSoundsStore}
        disabled={!$gameModeEnabledStore}
        ariaLabel={$tStore('gamemode.pause_sounds_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('gamemode.suppress_timers_label')}
      description={$tStore('gamemode.suppress_timers_desc')}
      icon={AlarmClockOff}
      disabled={!$gameModeEnabledStore}
      isDefault={$gameModeSuppressTimersStore ===
        gameModeSuppressTimersStore.defaultValue}
      onReset={() => gameModeSuppressTimersStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$gameModeSuppressTimersStore}
        disabled={!$gameModeEnabledStore}
        ariaLabel={$tStore('gamemode.suppress_timers_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('gamemode.show_fps_minimal_label')}
      description={$tStore('gamemode.show_fps_minimal_desc')}
      icon={Gauge}
      disabled={!$gameModeEnabledStore}
      isDefault={$gameModeShowFpsMinimalStore ===
        gameModeShowFpsMinimalStore.defaultValue}
      onReset={() => gameModeShowFpsMinimalStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$gameModeShowFpsMinimalStore}
        disabled={!$gameModeEnabledStore}
        ariaLabel={$tStore('gamemode.show_fps_minimal_label')}
      />
    </SettingItem>

    {#if $gameModeShowFpsMinimalStore && $gameModeFpsStore.permissionRequired}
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

  <SettingSectionHeader title={$tStore('gamemode.section_library')} />
  <GameLibraryCard />

  <GameModeMinimalCard />

  <SettingSectionHeader title={$tStore('gamemode.section_stabilizer')} />
  <StutterStabilizerCard />

  <SettingSectionHeader title={$tStore('gamemode.section_memory_cleaner')} />
  <MemoryCleanerCard />

  <SettingSectionHeader title={$tStore('settings.section_fullscreen')} />

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.autohide_borderless_label')}
      description={$tStore('settings.autohide_borderless_desc')}
      icon={Maximize2}
      isDefault={$autoHideBorderlessStore ===
        autoHideBorderlessStore.defaultValue}
      onReset={() => autoHideBorderlessStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$autoHideBorderlessStore}
        ariaLabel={$tStore('settings.autohide_borderless_label')}
      />
    </SettingItem>

    {#if $displayLayoutStore.monitors && $displayLayoutStore.monitors.length > 1}
      <SettingItem
        label={$tStore('settings.fullscreen_behavior_label')}
        description={$tStore('settings.fullscreen_behavior_desc')}
        icon={MonitorSmartphone}
        flexCol={true}
        isDefault={$fullscreenBehaviorStore ===
          fullscreenBehaviorStore.defaultValue}
        onReset={() => fullscreenBehaviorStore.reset()}
      >
        <SegmentedControl
          fullWidth={true}
          options={fullscreenBehaviorOptions}
          value={$fullscreenBehaviorStore}
          onchange={(val) => {
            $fullscreenBehaviorStore = val as 'relocate' | 'hide'
          }}
        />
      </SettingItem>

      <SettingItem
        label={$tStore('settings.return_fullscreen_label')}
        description={$tStore('settings.return_fullscreen_desc')}
        icon={RotateCcw}
        disabled={$fullscreenBehaviorStore !== 'relocate'}
        isDefault={$returnOnFullscreenExitStore ===
          returnOnFullscreenExitStore.defaultValue}
        onReset={() => returnOnFullscreenExitStore.reset()}
      >
        <ToggleSwitch
          bind:checked={$returnOnFullscreenExitStore}
          disabled={$fullscreenBehaviorStore !== 'relocate'}
          ariaLabel={$tStore('settings.return_fullscreen_label')}
        />
      </SettingItem>
    {/if}
  </BentoCard>
</div>

<style src="../../styles/settings/GamingTab.css"></style>
