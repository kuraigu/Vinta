<!--
  @component MemoryCleanerCard
  @description Shared Windows memory cleaner card powered by pkg/winmem,
  used in both GameModePage and GamingTab for 1:1 parity.
-->
<script lang="ts">
  import { Cpu, Layers, RefreshCw, Shield, Timer, Trash2 } from 'lucide-svelte'
  import BentoCard from '../BentoCard.svelte'
  import CustomSelect from '../CustomSelect.svelte'
  import ToggleSwitch from '../ToggleSwitch.svelte'
  import SettingActionButton, {
    type SettingButtonStatus
  } from '../settings/SettingActionButton.svelte'
  import SettingItem from '../settings/SettingItem.svelte'
  import SettingSlider from '../settings/SettingSlider.svelte'
  import {
    CleanGameModeMemory,
    ListRunningWindowApps
  } from '../../../bindings/Vinta/backend/app'
  import { notifyMemoryCleaned } from '../../services/vintaNotification'
  import {
    subscribeToTelemetry,
    systemTelemetryStore
  } from '../../stores/systemTelemetry'
  import {
    memoryCleanerConfigStore,
    tStore,
    type MemoryCleanerConfig
  } from '../../store'

  type RegionKey =
    | 'workingSets'
    | 'lowPriorityStandby'
    | 'standbyList'
    | 'modifiedPageList'
    | 'systemFileCache'
    | 'combinedPageList'
    | 'registryCache'

  const REGIONS: Array<{ key: RegionKey; labelKey: string }> = [
    { key: 'workingSets', labelKey: 'gamemode.mem_region_working_sets' },
    {
      key: 'lowPriorityStandby',
      labelKey: 'gamemode.mem_region_low_prio_standby'
    },
    { key: 'standbyList', labelKey: 'gamemode.mem_region_standby_list' },
    {
      key: 'modifiedPageList',
      labelKey: 'gamemode.mem_region_modified_page_list'
    },
    {
      key: 'systemFileCache',
      labelKey: 'gamemode.mem_region_system_file_cache'
    },
    {
      key: 'combinedPageList',
      labelKey: 'gamemode.mem_region_combined_page_list'
    },
    { key: 'registryCache', labelKey: 'gamemode.mem_region_registry_cache' }
  ]

  let status = $state<SettingButtonStatus>('idle')
  let resultLabel = $state('')
  let skippedNote = $state('')
  let runningApps = $state<
    Array<{
      id: string
      name: string
      exeName: string
      exePath: string
      source: string
    }>
  >([])
  let selectedExcludeExe = $state('')
  let telemetry = $derived($systemTelemetryStore)
  let ramPct = $derived(
    Math.max(0, Math.min(100, Math.round(telemetry.ramPercent)))
  )
  let ramUsedGb = $derived((telemetry.ramUsedMB / 1024).toFixed(1))
  let ramTotalGb = $derived((telemetry.ramTotalMB / 1024).toFixed(1))

  $effect(function subscribeTelemetryEffect() {
    const unsub = subscribeToTelemetry()
    return () => unsub()
  })

  let runningAppOptions = $derived(
    runningApps.map((app) => ({
      value: app.exeName,
      label: `${app.name} (${app.exeName})`
    }))
  )

  let lastCleanedLabel = $derived.by(() => {
    const ts = $memoryCleanerConfigStore.lastCleanedAt
    if (!ts) return ''
    try {
      return new Date(ts).toLocaleTimeString([], {
        hour: '2-digit',
        minute: '2-digit'
      })
    } catch {
      return ''
    }
  })

  function formatFreedMB(bytes: number): string {
    const mb = bytes / (1024 * 1024)
    if (mb >= 1024) return `${(mb / 1024).toFixed(1)} GB`
    return `${Math.round(mb)} MB`
  }

  async function refreshRunningApps() {
    if (typeof ListRunningWindowApps !== 'function') return
    try {
      const list = await ListRunningWindowApps()
      runningApps = Array.isArray(list) ? list : []
    } catch {
      runningApps = []
    }
  }

  function handleAddExclusion(exeName: string) {
    selectedExcludeExe = ''
    if (!exeName) return
    const lower = exeName.toLowerCase()
    const current = $memoryCleanerConfigStore.excludeProcesses || []
    if (current.some((a) => a.toLowerCase() === lower)) return
    $memoryCleanerConfigStore = {
      ...$memoryCleanerConfigStore,
      excludeProcesses: [...current, exeName]
    }
  }

  function removeExclusion(exeName: string) {
    const lower = exeName.toLowerCase()
    const current = $memoryCleanerConfigStore.excludeProcesses || []
    $memoryCleanerConfigStore = {
      ...$memoryCleanerConfigStore,
      excludeProcesses: current.filter((a) => a.toLowerCase() !== lower)
    }
  }

  function toggleRegion(key: RegionKey) {
    $memoryCleanerConfigStore = {
      ...$memoryCleanerConfigStore,
      [key]: !$memoryCleanerConfigStore[key]
    }
  }

  function updateField<K extends keyof MemoryCleanerConfig>(
    key: K,
    value: MemoryCleanerConfig[K]
  ) {
    $memoryCleanerConfigStore = {
      ...$memoryCleanerConfigStore,
      [key]: value
    }
  }

  async function handleCleanNow() {
    if (typeof CleanGameModeMemory !== 'function') return
    status = 'loading'
    skippedNote = ''
    try {
      const cfg = $memoryCleanerConfigStore
      const res = await CleanGameModeMemory({
        workingSets: cfg.workingSets,
        lowPriorityStandby: cfg.lowPriorityStandby,
        standbyList: cfg.standbyList,
        modifiedPageList: cfg.modifiedPageList,
        systemFileCache: cfg.systemFileCache,
        combinedPageList: cfg.combinedPageList,
        registryCache: cfg.registryCache,
        excludeProcesses: cfg.excludeProcesses || []
      })
      const freed = res?.freedBytes ?? 0
      resultLabel =
        freed > 1024 * 1024
          ? $tStore('gamemode.mem_clean_freed', { size: formatFreedMB(freed) })
          : $tStore('gamemode.mem_clean_done')
      if (Array.isArray(res?.skipped) && res.skipped.length > 0) {
        skippedNote = $tStore('gamemode.mem_clean_skipped', {
          items: res.skipped.join(', ')
        })
      }
      updateField('lastCleanedAt', Date.now())
      notifyMemoryCleaned(resultLabel)
      status = 'success'
      setTimeout(() => {
        status = 'idle'
      }, 2400)
    } catch {
      status = 'error'
      setTimeout(() => {
        status = 'idle'
      }, 2400)
    }
  }

  $effect(function loadRunningAppsOnMount() {
    void refreshRunningApps()
  })
</script>

<BentoCard variant="group">
  <SettingItem
    label={$tStore('gamemode.mem_usage_label', { pct: ramPct })}
    description={`${ramUsedGb} / ${ramTotalGb} GB`}
    icon={Cpu}
    flexCol={true}
  >
    <div class="mem-usage-track">
      <div
        class="mem-usage-fill"
        class:is-elevated={ramPct >= 70 && ramPct < 85}
        class:is-high={ramPct >= 85}
        style="transform: scaleX({ramPct / 100});"
      ></div>
    </div>
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.mem_clean_label')}
    description={skippedNote ||
      (lastCleanedLabel
        ? $tStore('gamemode.mem_clean_last', { time: lastCleanedLabel })
        : $tStore('gamemode.mem_clean_desc'))}
    icon={Trash2}
    flexCol={true}
  >
    <SettingActionButton
      variant="default"
      {status}
      successLabel={resultLabel || $tStore('gamemode.mem_clean_done')}
      fullWidth={true}
      onclick={() => void handleCleanNow()}
    >
      <Trash2 size={14} />
      <span>{$tStore('gamemode.mem_clean_btn')}</span>
    </SettingActionButton>
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.mem_regions_label')}
    description={$tStore('gamemode.mem_regions_desc')}
    icon={Layers}
    flexCol={true}
  >
    <div class="gaming-stack">
      <div class="gaming-preset-chips">
        {#each REGIONS as region (region.key)}
          <button
            type="button"
            class="gaming-preset-chip"
            class:is-active={$memoryCleanerConfigStore[region.key]}
            onclick={() => toggleRegion(region.key)}
          >
            {$tStore(region.labelKey)}
          </button>
        {/each}
      </div>
    </div>
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.mem_exclude_label')}
    description={$tStore('gamemode.mem_exclude_desc')}
    icon={Shield}
    flexCol={true}
  >
    <div class="gaming-stack">
      <div class="gaming-picker-row">
        <CustomSelect
          options={runningAppOptions}
          value={selectedExcludeExe}
          placeholder={$tStore('gamemode.add_running_app_placeholder')}
          searchable={true}
          fullWidth={true}
          onChange={handleAddExclusion}
        />
        <SettingActionButton
          variant="default"
          onclick={() => void refreshRunningApps()}
        >
          <RefreshCw size={14} />
          <span>{$tStore('gamemode.add_running_app_refresh')}</span>
        </SettingActionButton>
      </div>

      {#if ($memoryCleanerConfigStore.excludeProcesses || []).length > 0}
        <div class="gaming-preset-chips">
          {#each $memoryCleanerConfigStore.excludeProcesses as excluded (excluded)}
            <button
              type="button"
              class="gaming-preset-chip is-active"
              onclick={() => removeExclusion(excluded)}
            >
              {excluded} ×
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.mem_clean_on_start_label')}
    description={$tStore('gamemode.mem_clean_on_start_desc')}
    icon={Trash2}
  >
    <ToggleSwitch
      checked={$memoryCleanerConfigStore.autoCleanOnGameStart}
      ariaLabel={$tStore('gamemode.mem_clean_on_start_label')}
      onchange={(val) => updateField('autoCleanOnGameStart', val)}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.mem_auto_label')}
    description={$tStore('gamemode.mem_auto_desc')}
    icon={Cpu}
  >
    <ToggleSwitch
      checked={$memoryCleanerConfigStore.autoCleanEnabled}
      ariaLabel={$tStore('gamemode.mem_auto_label')}
      onchange={(val) => updateField('autoCleanEnabled', val)}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.mem_threshold_label')}
    description={$tStore('gamemode.mem_threshold_desc')}
    icon={Cpu}
    flexCol={true}
    disabled={!$memoryCleanerConfigStore.autoCleanEnabled}
  >
    <SettingSlider
      min={70}
      max={95}
      step={5}
      unit="%"
      defaultValue={85}
      value={$memoryCleanerConfigStore.autoCleanThresholdPct}
      onchange={(val) => updateField('autoCleanThresholdPct', val)}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.mem_interval_label')}
    description={$memoryCleanerConfigStore.autoCleanIntervalHours === 0
      ? $tStore('gamemode.mem_interval_off')
      : $tStore('gamemode.mem_interval_desc')}
    icon={Timer}
    flexCol={true}
    disabled={!$memoryCleanerConfigStore.autoCleanEnabled}
  >
    <SettingSlider
      min={0}
      max={24}
      step={1}
      unit="h"
      defaultValue={0}
      value={$memoryCleanerConfigStore.autoCleanIntervalHours}
      onchange={(val) => updateField('autoCleanIntervalHours', Math.round(val))}
    />
  </SettingItem>
</BentoCard>

<style src="../styles/gaming/GamingControls.css"></style>
