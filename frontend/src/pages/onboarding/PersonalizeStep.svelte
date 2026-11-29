<script lang="ts">
  import { Activity, Gauge, Power, Scale } from 'lucide-svelte'
  import { SetAutostart } from '../../../bindings/Vinta/backend/app.js'
  import {
    animScaleStore,
    autostartStore,
    displayLayoutStore,
    getMaxScaleForMonitor,
    getMonitorScaleKey,
    homeWidgetsVisibilityStore,
    monitorUiScalesStore,
    tStore,
    themeStore,
    uiScaleStore
  } from '../../store'
  import BentoCard from '../../components/BentoCard.svelte'
  import CustomSelect from '../../components/CustomSelect.svelte'
  import SegmentedControl from '../../components/SegmentedControl.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'
  import ToggleSwitch from '../../components/ToggleSwitch.svelte'

  const themes = [
    { id: 'dark-gold', name: 'Dark Gold' },
    { id: 'nord-frost', name: 'Nord Frost' },
    { id: 'colorblind-safe', name: 'Colorblind Safe' }
  ]

  let animPresetValue = $derived.by(() => {
    const val = $animScaleStore
    if (val <= 0) return '0'
    if (val <= 0.85) return '0.7'
    if (val <= 1.15) return '1'
    return '1.3'
  })

  const currentMonitor = $derived($displayLayoutStore.currentMonitor)
  const monitorWidth = $derived(currentMonitor?.width || 1920)
  const monitorHeight = $derived(currentMonitor?.height || 1080)
  const monitorDpi = $derived(
    currentMonitor?.dpiScale && currentMonitor.dpiScale > 0
      ? currentMonitor.dpiScale
      : 1.0
  )
  const monitorKey = $derived(getMonitorScaleKey(currentMonitor))
  const maxAllowedScale = $derived(
    getMaxScaleForMonitor(monitorWidth, monitorHeight, monitorDpi)
  )

  const uiScaleOptions = $derived([
    { label: '100% (1.0x)', value: '1', isDefault: true },
    {
      label:
        maxAllowedScale <= 1.1
          ? $tStore('appearance.scale_max', { pct: 110, scale: '1.1' })
          : '110% (1.1x)',
      value: '1.1'
    },
    ...(maxAllowedScale >= 1.2
      ? [
          {
            label:
              maxAllowedScale <= 1.2
                ? $tStore('appearance.scale_max', { pct: 120, scale: '1.2' })
                : '120% (1.2x)',
            value: '1.2'
          }
        ]
      : []),
    ...(maxAllowedScale >= 1.25
      ? [{ label: $tStore('appearance.scale_large'), value: '1.25' }]
      : []),
    ...(maxAllowedScale >= 1.5
      ? [
          {
            label:
              maxAllowedScale <= 1.5
                ? $tStore('appearance.scale_max', { pct: 150, scale: '1.5' })
                : '150% (1.5x)',
            value: '1.5'
          }
        ]
      : []),
    ...(maxAllowedScale >= 1.75
      ? [{ label: $tStore('appearance.scale_xl'), value: '1.75' }]
      : []),
    ...(maxAllowedScale >= 2.0
      ? [{ label: '200% (2.0x - 4K)', value: '2' }]
      : [])
  ])

  const activeMonitorScale = $derived.by(() => {
    const perMonitor = $monitorUiScalesStore?.[monitorKey]
    if (typeof perMonitor === 'number' && perMonitor >= 1.0) {
      return perMonitor
    }
    return currentMonitor?.isPrimary ? $uiScaleStore || 1.0 : 1.0
  })

  function handleScaleChange(val: string) {
    const num = parseFloat(val)
    if (isNaN(num) || num < 1.0) return
    const clamped = Math.max(1.0, Math.min(maxAllowedScale, num))
    monitorUiScalesStore.update((prev) => ({
      ...prev,
      [monitorKey]: clamped
    }))
    if (currentMonitor?.isPrimary && $uiScaleStore !== clamped) {
      $uiScaleStore = clamped
    }
  }

  function handleResetScale() {
    monitorUiScalesStore.update((prev) => {
      const next = { ...prev }
      delete next[monitorKey]
      return next
    })
    if (currentMonitor?.isPrimary) {
      uiScaleStore.reset()
    }
  }

  async function handleToggleAutostart() {
    const nextVal = !$autostartStore
    $autostartStore = nextVal
    if (typeof SetAutostart === 'function') {
      try {
        await SetAutostart(nextVal)
      } catch {
        $autostartStore = !nextVal
      }
    }
  }

  function handleToggleSystemStats() {
    $homeWidgetsVisibilityStore = {
      ...$homeWidgetsVisibilityStore,
      systemStats: !$homeWidgetsVisibilityStore.systemStats
    }
  }
</script>

<div class="onboarding-theme-grid">
  {#each themes as t (t.id)}
    <button
      type="button"
      class="theme-preview-card"
      class:active={$themeStore === t.id}
      onclick={() => ($themeStore = t.id)}
    >
      <span class="theme-dot {t.id}"></span>
      <span class="theme-name">{t.name}</span>
    </button>
  {/each}
</div>

<BentoCard variant="group">
  <SettingItem
    icon={Gauge}
    badgeColor="purple"
    label={$tStore('appearance.anim_scale_label')}
    description={$tStore('onboarding.anim_speed_desc')}
    flexCol={true}
  >
    <SegmentedControl
      size="sm"
      fullWidth={true}
      options={[
        {
          value: '0',
          label: $tStore('appearance.anim_off')
        },
        {
          value: '0.7',
          label: $tStore('appearance.anim_snappy')
        },
        {
          value: '1',
          label: $tStore('appearance.anim_default')
        },
        {
          value: '1.3',
          label: $tStore('appearance.anim_smooth')
        }
      ]}
      value={animPresetValue}
      onchange={(val) => {
        $animScaleStore = parseFloat(val)
      }}
    />
  </SettingItem>

  <SettingItem
    icon={Scale}
    badgeColor="blue"
    label={$tStore('appearance.scale_label')}
    description={`${$tStore('appearance.scale_desc')} (${monitorWidth}×${monitorHeight})`}
    flexCol={true}
    isDefault={activeMonitorScale === 1.0}
    onReset={handleResetScale}
  >
    <CustomSelect
      options={uiScaleOptions}
      value={String(activeMonitorScale)}
      onChange={handleScaleChange}
      defaultValue="1"
      fullWidth={true}
      direction="auto"
    />
  </SettingItem>

  <SettingItem
    icon={Power}
    badgeColor="emerald"
    label={$tStore('onboarding.start_with_windows')}
    description={$tStore('onboarding.start_with_windows_desc')}
  >
    <ToggleSwitch
      checked={$autostartStore}
      onchange={() => handleToggleAutostart()}
      ariaLabel={$tStore('onboarding.start_with_windows')}
    />
  </SettingItem>

  <SettingItem
    icon={Activity}
    badgeColor="cyan"
    label={$tStore('onboarding.system_stats')}
    description={$tStore('onboarding.system_stats_desc')}
  >
    <ToggleSwitch
      checked={Boolean($homeWidgetsVisibilityStore.systemStats)}
      onchange={() => handleToggleSystemStats()}
      ariaLabel={$tStore('onboarding.system_stats')}
    />
  </SettingItem>
</BentoCard>

<style src="../styles/onboarding/PersonalizeStep.css"></style>
