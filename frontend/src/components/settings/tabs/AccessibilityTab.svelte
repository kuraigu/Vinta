<!--
  @component AccessibilityTab
  @description Display scaling, motion sensitivity, and accessibility presets.
-->
<script lang="ts">
  import { Scale, Gauge, Eye, Layers, ScanEye } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import CustomSelect from '../../CustomSelect.svelte'
  import SegmentedControl from '../../SegmentedControl.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import {
    uiScaleStore,
    animScaleStore,
    reduceTransparencyStore,
    strongFocusRingsStore,
    monitorUiScalesStore,
    getMonitorScaleKey,
    getMaxScaleForMonitor,
    displayLayoutStore,
    themeStore,
    tStore
  } from '../../../store'

  const currentMonitor = $derived($displayLayoutStore.currentMonitor)
  const monitorHeight = $derived(currentMonitor?.height || 1080)
  const monitorWidth = $derived(currentMonitor?.width || 1920)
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

  const PRIOR_THEME_STORAGE_KEY = 'vinta_a11y_prior_theme'
  let isColorblindSafe = $derived($themeStore === 'colorblind-safe')

  function readPriorTheme(): string {
    try {
      const saved = localStorage.getItem(PRIOR_THEME_STORAGE_KEY)
      if (saved && saved !== 'colorblind-safe') {
        return saved
      }
    } catch {
      // Ignore storage access errors
    }
    return 'dark-gold'
  }

  function toggleColorblindTheme(checked: boolean) {
    if (checked) {
      if ($themeStore && $themeStore !== 'colorblind-safe') {
        try {
          localStorage.setItem(PRIOR_THEME_STORAGE_KEY, $themeStore)
        } catch {
          // Ignore storage access errors
        }
      }
      $themeStore = 'colorblind-safe'
    } else {
      $themeStore = readPriorTheme()
    }
  }
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('appearance.scale_label')}
      description={`${$tStore('appearance.scale_desc')} (${monitorWidth}×${monitorHeight} · ${Math.round(monitorDpi * 100)}%)`}
      icon={Scale}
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
      label={$tStore('appearance.anim_scale_label')}
      description={$tStore('appearance.anim_scale_desc')}
      icon={Gauge}
      flexCol={true}
      isDefault={$animScaleStore === animScaleStore.defaultValue}
      onReset={() => animScaleStore.reset()}
    >
      <SegmentedControl
        fullWidth={true}
        options={[
          { value: '0', label: $tStore('common.off') },
          { value: '0.7', label: $tStore('appearance.anim_snappy') },
          { value: '1', label: $tStore('appearance.anim_default') },
          { value: '1.3', label: $tStore('appearance.anim_smooth') },
          { value: '1.65', label: $tStore('appearance.anim_relaxed') }
        ]}
        value={String($animScaleStore)}
        onchange={(val) => {
          $animScaleStore = parseFloat(val)
        }}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.a11y_colorblind_label')}
      description={$tStore('settings.a11y_colorblind_desc')}
      icon={Eye}
      isDefault={!isColorblindSafe}
      onReset={() => toggleColorblindTheme(false)}
    >
      <ToggleSwitch
        checked={isColorblindSafe}
        ariaLabel={$tStore('settings.a11y_colorblind_label')}
        onchange={(checked) => toggleColorblindTheme(checked)}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.a11y_reduce_transparency_label')}
      description={$tStore('settings.a11y_reduce_transparency_desc')}
      icon={Layers}
      isDefault={$reduceTransparencyStore === reduceTransparencyStore.defaultValue}
      onReset={() => reduceTransparencyStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$reduceTransparencyStore}
        ariaLabel={$tStore('settings.a11y_reduce_transparency_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.a11y_strong_focus_label')}
      description={$tStore('settings.a11y_strong_focus_desc')}
      icon={ScanEye}
      isDefault={$strongFocusRingsStore === strongFocusRingsStore.defaultValue}
      onReset={() => strongFocusRingsStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$strongFocusRingsStore}
        ariaLabel={$tStore('settings.a11y_strong_focus_label')}
      />
    </SettingItem>
  </BentoCard>
</div>
