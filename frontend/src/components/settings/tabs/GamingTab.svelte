<!--
  @component GamingTab
  @description Game Mode, Low-Spec Mode, and fullscreen display behavior settings.
-->
<script lang="ts">
  import {
    BellOff,
    Gamepad2,
    Gauge,
    Maximize2,
    MonitorSmartphone,
    RotateCcw,
    Zap
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import SegmentedControl from '../../SegmentedControl.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import {
    lowSpecModeStore,
    gameModeEnabledStore,
    gameModeLowSpecStore,
    gameModeDndStore,
    gameModeShowFpsMinimalStore,
    autoHideBorderlessStore,
    fullscreenBehaviorStore,
    returnOnFullscreenExitStore,
    displayLayoutStore,
    tStore
  } from '../../../store'

  let fullscreenBehaviorOptions = $derived([
    { label: $tStore('settings.fullscreen_move_display'), value: 'relocate' },
    { label: $tStore('settings.fullscreen_hide_island'), value: 'hide' }
  ])
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('gamemode.low_spec_label')}
      description={$tStore('gamemode.low_spec_desc')}
      icon={Zap}
      isDefault={$lowSpecModeStore === lowSpecModeStore.defaultValue}
      onReset={() => lowSpecModeStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$lowSpecModeStore}
        ariaLabel={$tStore('gamemode.low_spec_label')}
      />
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
  </BentoCard>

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
