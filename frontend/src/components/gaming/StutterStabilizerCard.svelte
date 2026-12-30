<!--
  @component StutterStabilizerCard
  @description Shared Stutter Stabilizer card used in both GamingTab and GameModePage.
-->
<script lang="ts">
  import {
    Crosshair,
    Gauge,
    MousePointer2,
    RefreshCw,
    ShieldCheck,
    Zap
  } from 'lucide-svelte'
  import BentoCard from '../BentoCard.svelte'
  import CustomSelect from '../CustomSelect.svelte'
  import ToggleSwitch from '../ToggleSwitch.svelte'
  import SettingActionButton from '../settings/SettingActionButton.svelte'
  import SettingItem from '../settings/SettingItem.svelte'
  import { BACKGROUND_APP_PRESETS } from '../../services/gameModeSync'
  import { ListRunningWindowApps } from '../../../bindings/Vinta/backend/app'
  import {
    gameModeAutoPowerPlanStore,
    gameModeBelowNormalStore,
    gameModeBgAppsStore,
    gameModeDisableMouseAccelStore,
    gameModeEcoQoSStore,
    gameModeEnabledStore,
    gameModeLockPointerSpeedStore,
    tStore
  } from '../../store'

  let runningApps = $state<
    Array<{
      id: string
      name: string
      exeName: string
      exePath: string
      source: string
    }>
  >([])
  let selectedBgExe = $state('')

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

  function handleAddBgApp(exeName: string) {
    selectedBgExe = ''
    if (!exeName) return
    const lower = exeName.toLowerCase()
    if ($gameModeBgAppsStore.some((a) => a.toLowerCase() === lower)) return
    $gameModeBgAppsStore = [...$gameModeBgAppsStore, exeName]
  }

  function removeBgApp(exeName: string) {
    const lower = exeName.toLowerCase()
    $gameModeBgAppsStore = $gameModeBgAppsStore.filter(
      (a) => a.toLowerCase() !== lower
    )
  }

  $effect(function loadRunningAppsOnMount() {
    void refreshRunningApps()
  })
</script>

<BentoCard variant="group">
  <SettingItem
    label={$tStore('gamemode.disable_mouse_accel_label')}
    description={$tStore('gamemode.disable_mouse_accel_desc')}
    icon={MousePointer2}
    disabled={!$gameModeEnabledStore}
    isDefault={$gameModeDisableMouseAccelStore ===
      gameModeDisableMouseAccelStore.defaultValue}
    onReset={() => gameModeDisableMouseAccelStore.reset()}
  >
    <ToggleSwitch
      bind:checked={$gameModeDisableMouseAccelStore}
      disabled={!$gameModeEnabledStore}
      ariaLabel={$tStore('gamemode.disable_mouse_accel_label')}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.lock_pointer_speed_label')}
    description={$tStore('gamemode.lock_pointer_speed_desc')}
    icon={Crosshair}
    disabled={!$gameModeEnabledStore}
    isDefault={$gameModeLockPointerSpeedStore ===
      gameModeLockPointerSpeedStore.defaultValue}
    onReset={() => gameModeLockPointerSpeedStore.reset()}
  >
    <ToggleSwitch
      bind:checked={$gameModeLockPointerSpeedStore}
      disabled={!$gameModeEnabledStore}
      ariaLabel={$tStore('gamemode.lock_pointer_speed_label')}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.power_plan_label')}
    description={$tStore('gamemode.power_plan_desc')}
    icon={Zap}
    disabled={!$gameModeEnabledStore}
    isDefault={$gameModeAutoPowerPlanStore ===
      gameModeAutoPowerPlanStore.defaultValue}
    onReset={() => gameModeAutoPowerPlanStore.reset()}
  >
    <ToggleSwitch
      bind:checked={$gameModeAutoPowerPlanStore}
      disabled={!$gameModeEnabledStore}
      ariaLabel={$tStore('gamemode.power_plan_label')}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.eco_qos_label')}
    description={$tStore('gamemode.eco_qos_desc')}
    icon={ShieldCheck}
    disabled={!$gameModeEnabledStore}
    isDefault={$gameModeEcoQoSStore === gameModeEcoQoSStore.defaultValue}
    onReset={() => gameModeEcoQoSStore.reset()}
  >
    <ToggleSwitch
      bind:checked={$gameModeEcoQoSStore}
      disabled={!$gameModeEnabledStore}
      ariaLabel={$tStore('gamemode.eco_qos_label')}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.below_normal_label')}
    description={$tStore('gamemode.below_normal_desc')}
    icon={Gauge}
    disabled={!$gameModeEnabledStore}
    isDefault={$gameModeBelowNormalStore ===
      gameModeBelowNormalStore.defaultValue}
    onReset={() => gameModeBelowNormalStore.reset()}
  >
    <ToggleSwitch
      bind:checked={$gameModeBelowNormalStore}
      disabled={!$gameModeEnabledStore}
      ariaLabel={$tStore('gamemode.below_normal_label')}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.bg_apps_label')}
    description={$tStore('gamemode.bg_apps_desc')}
    icon={ShieldCheck}
    flexCol={true}
    disabled={!$gameModeEnabledStore}
  >
    <div class="gaming-stack">
      <div class="gaming-picker-row">
        <CustomSelect
          options={runningAppOptions}
          value={selectedBgExe}
          placeholder={$tStore('gamemode.add_running_app_placeholder')}
          searchable={true}
          fullWidth={true}
          onChange={handleAddBgApp}
        />
        <SettingActionButton
          variant="default"
          onclick={() => void refreshRunningApps()}
        >
          <RefreshCw size={14} />
          <span>{$tStore('common.refresh')}</span>
        </SettingActionButton>
      </div>

      {#if $gameModeBgAppsStore.length > 0}
        <div class="gaming-preset-chips">
          {#each $gameModeBgAppsStore as selectedApp (selectedApp)}
            <button
              type="button"
              class="gaming-preset-chip is-active"
              onclick={() => removeBgApp(selectedApp)}
            >
              {selectedApp} ×
            </button>
          {/each}
        </div>
      {/if}

      <div class="gaming-preset-chips">
        {#each BACKGROUND_APP_PRESETS.filter((preset) => !$gameModeBgAppsStore.some((a) => a.toLowerCase() === preset.toLowerCase())) as preset (preset)}
          <button
            type="button"
            class="gaming-preset-chip"
            onclick={() => handleAddBgApp(preset)}
          >
            + {preset}
          </button>
        {/each}
      </div>
    </div>
  </SettingItem>
</BentoCard>

<style src="../styles/gaming/GamingControls.css"></style>
