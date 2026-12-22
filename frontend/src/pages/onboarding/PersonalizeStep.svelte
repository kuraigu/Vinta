<script lang="ts">
  import { onMount } from 'svelte'
  import {
    Clock as ClockIcon,
    CloudSun,
    Gamepad2,
    Gauge,
    Palette,
    Power,
    Scale
  } from 'lucide-svelte'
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
    timeFormatStore,
    uiScaleStore,
    weatherUnitStore
  } from '../../store'
  import { BUILTIN_THEMES, listThemes } from '../../themes/engine'
  import type { ThemeInfo } from '../../themes/types'
  import BentoCard from '../../components/BentoCard.svelte'
  import CustomSelect from '../../components/CustomSelect.svelte'
  import SegmentedControl from '../../components/SegmentedControl.svelte'
  import SpotlightCarousel, {
    type SpotlightItem
  } from '../../components/SpotlightCarousel.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'
  import ToggleSwitch from '../../components/ToggleSwitch.svelte'

  let themes = $state<ThemeInfo[]>(BUILTIN_THEMES)

  let themeSlides: SpotlightItem[] = $derived(
    themes.map((t) => ({
      id: t.manifest.id,
      title: t.manifest.name,
      description: t.manifest.description || '',
      iconType: 'component',
      iconComponent: Palette,
      badgeColor: t.manifest.accentColor || 'var(--vinta-accent-primary)',
      badgeBg: t.manifest.accentColor
        ? `color-mix(in srgb, ${t.manifest.accentColor} 18%, transparent)`
        : 'var(--vinta-accent-muted)'
    }))
  )

  let initialThemeIndex = $derived(
    Math.max(
      0,
      themes.findIndex((t) => t.manifest.id === $themeStore)
    )
  )

  function handleThemeSelect(item: SpotlightItem) {
    if ($themeStore !== item.id) {
      $themeStore = item.id
    }
  }

  onMount(() => {
    void listThemes()
      .then((all) => {
        if (all.length > 0) {
          themes = all
        }
      })
      .catch(() => {})
  })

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

  function handleToggleGamingWidget() {
    const next = !($homeWidgetsVisibilityStore.gaming || $homeWidgetsVisibilityStore.systemStats)
    $homeWidgetsVisibilityStore = {
      ...$homeWidgetsVisibilityStore,
      gaming: next,
      systemStats: false
    }
  }
</script>

<div class="onboarding-theme-carousel">
  <div class="onboarding-theme-header">
    <span class="onboarding-theme-label">
      {$tStore('appearance.theme_label')}
    </span>
    <span class="onboarding-theme-counter">
      {initialThemeIndex + 1} / {themes.length}
    </span>
  </div>
  <SpotlightCarousel
    items={themeSlides}
    initialIndex={initialThemeIndex}
    selectedId={$themeStore}
    showChevron={false}
    onChange={handleThemeSelect}
    onSelect={handleThemeSelect}
  />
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
          label: $tStore('common.off')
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
        },
        {
          value: '1.65',
          label: $tStore('appearance.anim_relaxed')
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
    icon={ClockIcon}
    badgeColor="blue"
    label={$tStore('onboarding.clock_format_label')}
    flexCol={true}
  >
    <SegmentedControl
      size="sm"
      fullWidth={true}
      options={[
        { value: '12h', label: '12h' },
        { value: '24h', label: '24h' }
      ]}
      bind:value={$timeFormatStore}
    />
  </SettingItem>

  <SettingItem
    icon={CloudSun}
    badgeColor="amber"
    label={$tStore('onboarding.weather_unit_label')}
    flexCol={true}
  >
    <SegmentedControl
      size="sm"
      fullWidth={true}
      options={[
        { value: 'celsius', label: '°C' },
        { value: 'fahrenheit', label: '°F' },
        { value: 'kelvin', label: 'K' }
      ]}
      bind:value={$weatherUnitStore}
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
    icon={Gamepad2}
    badgeColor="cyan"
    label={$tStore('onboarding.gaming_widget')}
    description={$tStore('onboarding.gaming_widget_desc')}
  >
    <ToggleSwitch
      checked={Boolean($homeWidgetsVisibilityStore.gaming || $homeWidgetsVisibilityStore.systemStats)}
      onchange={() => handleToggleGamingWidget()}
      ariaLabel={$tStore('onboarding.gaming_widget')}
    />
  </SettingItem>
</BentoCard>

<style src="../styles/onboarding/PersonalizeStep.css"></style>
