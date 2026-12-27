<script module lang="ts">
  import { ISLAND_WIDTH_TIERS } from '../store'

  export const config = {
    minimal: { w: 330, h: 35, r: 16 },
    expanded: {
      w: ISLAND_WIDTH_TIERS.standard,
      h: 640,
      r: 28,
      minH: 260,
      maxH: 640
    },
    borderColor: 'var(--vinta-island-border-idle)',
    glowColor: 'var(--vinta-island-glow-idle)'
  }
</script>

<script lang="ts">
  /**
   * @fileoverview Main feed view for the expanded adaptive island.
   *
   * Displays the current time with localized greetings, mounts glance cards for
   * weather, calendar, and system alerts, and manages the downward scroll cue when
   * widget content overflows the viewport.
   */

  import { getContext, setContext } from 'svelte'
  import {
    SlidersHorizontal,
    ArrowUp,
    ArrowDown,
    ArrowUpToLine,
    ArrowUpRight,
    Check,
    RotateCcw,
    Download,
    Columns2,
    Columns3
  } from 'lucide-svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import { OpenURL } from '../../bindings/Vinta/backend/app'
  import BentoCard from '../components/BentoCard.svelte'
  import HomeMinimalView from './home/HomeMinimalView.svelte'
  import MessageBoxOverlay from '../components/MessageBoxOverlay.svelte'
  import SpotlightWidget from '../components/widgets/SpotlightWidget.svelte'
  import WeatherWidget from '../components/widgets/WeatherWidget.svelte'
  import MediaGlanceWidget from '../components/widgets/MediaGlanceWidget.svelte'
  import BriefFeedWidget from '../components/widgets/BriefFeedWidget.svelte'
  import GamingWidget from '../components/widgets/GamingWidget.svelte'
  import ActionCenterWidget from '../components/widgets/ActionCenterWidget.svelte'
  import FlashcardsGlanceWidget from '../components/widgets/FlashcardsGlanceWidget.svelte'
  import HabitsGlanceWidget from '../components/widgets/HabitsGlanceWidget.svelte'
  import PinnedNoteWidget from '../components/widgets/PinnedNoteWidget.svelte'
  import DevHubWidget from '../components/widgets/DevHubWidget.svelte'
  import QuickClipboardWidget from '../components/widgets/QuickClipboardWidget.svelte'
  import ActiveTimerWidget from '../components/widgets/ActiveTimerWidget.svelte'
  import AudioMiniMixerWidget from '../components/widgets/AudioMiniMixerWidget.svelte'
  import FileShelfDropzoneWidget from '../components/widgets/FileShelfDropzoneWidget.svelte'
  import QuickScratchpadWidget from '../components/widgets/QuickScratchpadWidget.svelte'
  import GamingFpsWidget from '../components/widgets/GamingFpsWidget.svelte'
  import {
    HOME_WIDGET_REGISTRY,
    WIDGET_CATEGORIES,
    getSupportedSizes,
    isWidgetVisible,
    setWidgetVisibility,
    type WidgetCategory
  } from '../components/widgets/widgetRegistry'
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../components/CustomContextMenu.svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import CalendarPage, { config as calendarConfig } from './CalendarPage.svelte'
  import {
    homeWidgetsVisibilityStore,
    isIslandHiddenStore,
    homeWidgetsOrderStore,
    normalizeHomeWidgetsOrder,
    moveHomeWidget,
    reorderHomeWidgets,
    homeWidgetSizesStore,
    homeWidgetMenuEnabledStore,
    homeLayoutPresetStore,
    pageVisibilityStore,
    type WidgetSizePreset,
    type HomeLayoutPreset,
    homeMeasuredHeightStore,
    userNameStore,
    timeFormatStore,
    timezoneStore,
    dateFormatStore,
    formatUserDate,
    getCachedDateTimeFormat,
    updateInfoStore,
    updateLifecycleStatusStore,
    updatePromptVisibleStore,
    triggerApplyUpdate,
    triggerDownload,
    triggerResumeDownload,
    triggerDevDownloadCycle,
    appInfoStore,
    batteryDataStore,
    notifData,
    activeSettingsTabStore,
    tStore,
    simulatedClockStore,
    type IslandConfig
  } from '../store'

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  let updateDownloadUrl = $derived(
    $updateInfoStore?.isPortable
      ? $updateInfoStore?.release?.portableUrl || ''
      : $updateInfoStore?.release?.installerUrl || ''
  )

  let updateModalMessage = $derived.by(() => {
    const status = $updateLifecycleStatusStore
    if (status === 'ready') return $tStore('update_alerts.card_ready_sub')
    if (status === 'verifying')
      return $tStore('update_alerts.card_verifying_sub')
    if (status === 'downloading')
      return $tStore('update_alerts.card_downloading_sub')
    if (status === 'paused') return $tStore('update_alerts.card_paused_sub')
    return $tStore('update_alerts.card_available_sub')
  })

  let updateModalConfirmLabel = $derived.by(() => {
    const status = $updateLifecycleStatusStore
    if (status === 'ready') return $tStore('update_alerts.restart_btn')
    if (status === 'paused') return $tStore('common.resume')
    if (status === 'downloading' || status === 'verifying') {
      return $tStore('update_alerts.view_updates_btn')
    }
    return updateDownloadUrl
      ? $tStore('update_alerts.download_btn')
      : $tStore('update_alerts.view_updates_btn')
  })

  function handleUpdateModalConfirm(): void {
    const status = $updateLifecycleStatusStore
    if (status === 'ready') {
      void triggerApplyUpdate()
      return
    }
    if (status === 'paused') {
      void triggerResumeDownload()
      return
    }
    if (
      status !== 'downloading' &&
      status !== 'verifying' &&
      updateDownloadUrl
    ) {
      if (updateDownloadUrl.includes('mock.vinta.app')) {
        void triggerDevDownloadCycle(false)
        return
      }
      void triggerDownload(
        updateDownloadUrl,
        $updateInfoStore?.release?.checksumsUrl || ''
      )
      return
    }
    updatePromptVisibleStore.set(false)
    openUpdatesTab()
  }

  function handleUpdateModalCancel(): void {
    updatePromptVisibleStore.set(false)
  }

  /**
   * Resolves the user-facing application version string for the footer pill.
   *
   * @returns Clean version string (e.g. "1.0.0").
   */
  function computeDisplayVersion() {
    const ver = $appInfoStore?.version
    if (!ver) return '0.1.0'
    const trimmed = ver.replace(/^v/, '').replace(/-dev$/i, '')
    return trimmed || '0.1.0'
  }
  let displayVersion = $derived.by(computeDisplayVersion)

  /**
   * Checks whether unread non-glance notifications exist in the backlog.
   *
   * @returns True if dismissible notifications are queued.
   */
  function computeHasStandardNotifications() {
    return ($notifData || []).some(
      (n) =>
        !n.isUpdate &&
        !n.title?.toLowerCase().includes('update available') &&
        !(
          (n.appName?.toLowerCase() === 'vinta' ||
            n.aumid?.toLowerCase().includes('vinta')) &&
          n.title?.toLowerCase().includes('update')
        )
    )
  }
  let hasStandardNotifications = $derived.by(computeHasStandardNotifications)

  /**
   * Navigates the island viewport to the full Calendar agenda view.
   */
  function openCalendar() {
    if ($pageVisibilityStore.calendar === false) return
    if (navigate) {
      navigate(CalendarPage, calendarConfig, true)
    }
  }

  /**
   * Navigates the island viewport to the Updates tab within Settings.
   */
  async function openUpdatesTab() {
    if (navigate) {
      $activeSettingsTabStore = 'updates'
      const mod = await import('./SettingsPage.svelte')
      navigate(mod.default, mod.config, true)
    }
  }

  /**
   * Navigates the island viewport to the Apps & Widgets tab within Settings.
   */
  async function openModulesTab() {
    if (navigate) {
      $activeSettingsTabStore = 'modules'
      const mod = await import('./SettingsPage.svelte')
      navigate(mod.default, mod.config, true)
    }
  }

  let hasMinimalStatusSlot = $derived(
    $homeWidgetsVisibilityStore.clock ||
      $homeWidgetsVisibilityStore.wireless ||
      ($homeWidgetsVisibilityStore.battery && $batteryDataStore.hasBattery)
  )

  let allMinimalWidgetsDisabled = $derived(
    !hasMinimalStatusSlot &&
      !$homeWidgetsVisibilityStore.weather &&
      !$homeWidgetsVisibilityStore.calendar
  )

  let allHomeWidgetsDisabled = $derived(
    HOME_WIDGET_REGISTRY.every(
      (w) => !isWidgetVisible(w.id, $homeWidgetsVisibilityStore)
    )
  )

  const openOverlay =
    getContext<
      (
        overlay: 'notifications' | 'apps' | null,
        opts?: { tab?: 'notifications' | 'announcements' | 'releases' }
      ) => void
    >('openOverlay')

  /**
   * Opens the Developer Announcements tab inside NotificationsOverlayPage.
   */
  function openAnnouncementsPage() {
    if (typeof openOverlay === 'function') {
      openOverlay('notifications', { tab: 'announcements' })
    }
  }

  let isCustomizing = $state(false)
  let pickerCategory = $state<'all' | WidgetCategory>('all')

  let pickerWidgets = $derived(
    pickerCategory === 'all'
      ? HOME_WIDGET_REGISTRY
      : HOME_WIDGET_REGISTRY.filter((w) => w.category === pickerCategory)
  )

  $effect(function resetCustomizingOnCollapse() {
    if (!expanded) {
      isCustomizing = false
      pickerCategory = 'all'
    }
  })

  function cycleWidgetSize(id: string) {
    const allowed = getSupportedSizes(id, $homeLayoutPresetStore)
    if (allowed.length <= 1) return
    const current = getWidgetSize(id)
    const nextIdx = (allowed.indexOf(current) + 1) % allowed.length
    setWidgetSize(id, allowed[nextIdx])
  }

  function setHomeWidgetVisible(id: string, visible: boolean) {
    homeWidgetsVisibilityStore.update((vis) =>
      setWidgetVisibility(vis, id, visible)
    )
  }

  function resetHomeLayout() {
    homeWidgetsVisibilityStore.reset()
    homeWidgetSizesStore.reset()
    homeWidgetsOrderStore.reset()
    homeLayoutPresetStore.reset()
  }

  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  const HOME_LAYOUT_PRESETS: { id: HomeLayoutPreset; labelKey: string; icon: any }[] = [
    { id: 'balanced', labelKey: 'home.layout_balanced', icon: Columns2 },
    { id: 'dense', labelKey: 'home.layout_dense', icon: Columns3 }
  ]

  setContext('homeCustomize', {
    isCustomizing: () => isCustomizing,
    cycleSize: (id: string) => cycleWidgetSize(id),
    hideWidget: (id: string) => setHomeWidgetVisible(id, false),
    canResize: (id: string) =>
      getSupportedSizes(id, $homeLayoutPresetStore).length > 1
  })

  let ctxOpen = $state(false)
  let ctxCoords = $state({ x: 0, y: 0 })
  let ctxWidgetId = $state<string | null>(null)

  function getWidgetSize(id: string): WidgetSizePreset {
    const allowed = getSupportedSizes(id, $homeLayoutPresetStore)
    const saved = $homeWidgetSizesStore?.[id]
    if (saved && allowed.includes(saved)) {
      return saved
    }
    return allowed[0]
  }

  function setWidgetSize(id: string, size: WidgetSizePreset) {
    homeWidgetSizesStore.update((prev) => ({
      ...prev,
      [id]: size
    }))
  }

  function handleWidgetContextMenu(e: MouseEvent, widgetId: string) {
    if (!$homeWidgetMenuEnabledStore) return
    e.preventDefault()
    e.stopPropagation()
    if (ctxOpen && ctxWidgetId === widgetId && e.type !== 'contextmenu') {
      ctxOpen = false
      return
    }
    ctxCoords = { x: e.clientX, y: e.clientY }
    ctxWidgetId = widgetId
    ctxOpen = true
  }

  let orderedWidgetIds = $derived(
    normalizeHomeWidgetsOrder($homeWidgetsOrderStore)
  )

  function getWidgetContextMenuItems(): ContextMenuItem[] {
    const id = ctxWidgetId
    if (!id) return []
    const currentSize = getWidgetSize(id)
    const allowed = getSupportedSizes(id, $homeLayoutPresetStore)
    const sizeLabels: Record<WidgetSizePreset, string> = {
      '1x1': $tStore('home.widget_size_1x1'),
      '1x2': $tStore('home.widget_size_1x2'),
      '2x1': $tStore('home.widget_size_2x1'),
      '2x2': $tStore('home.widget_size_2x2'),
      '3x1': $tStore('home.widget_size_3x1')
    }
    const items: ContextMenuItem[] = allowed.map((sz) => ({
      label: `${currentSize === sz ? '• ' : ''}${sizeLabels[sz]}`,
      action: () => setWidgetSize(id, sz)
    }))

    const idx = orderedWidgetIds.indexOf(id)
    if (idx >= 0) {
      items.push(
        { label: '', action: () => {}, divider: true },
        {
          label: $tStore('home.widget_move_top'),
          icon: ArrowUpToLine,
          disabled: idx === 0,
          action: () => moveHomeWidget(id, 'top')
        },
        {
          label: $tStore('home.widget_move_up'),
          icon: ArrowUp,
          disabled: idx === 0,
          action: () => moveHomeWidget(id, 'up')
        },
        {
          label: $tStore('home.widget_move_down'),
          icon: ArrowDown,
          disabled: idx === orderedWidgetIds.length - 1,
          action: () => moveHomeWidget(id, 'down')
        }
      )
    }

    items.push(
      { label: '', action: () => {}, divider: true },
      {
        label: $tStore('home.widget_hide'),
        action: () => {
          setHomeWidgetVisible(id, false)
        }
      }
    )
    return items
  }

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let feedContainerEl: HTMLElement | undefined = $state()

  /**
   * Synchronizes the measured height of the scrollable feed container
   * in a single ResizeObserver pass.
   */
  function syncHomeFeedMeasuredHeight() {
    const el = feedContainerEl
    if (!el || typeof ResizeObserver === 'undefined') {
      return
    }
    let measureTimer: ReturnType<typeof setTimeout> | undefined
    const ro = new ResizeObserver((entries) => {
      for (const entry of entries) {
        if (entry.target === el) {
          const height = Math.ceil(entry.contentRect.height)
          if (height > 0) {
            if (measureTimer !== undefined) clearTimeout(measureTimer)
            measureTimer = setTimeout(() => {
              measureTimer = undefined
              const totalContentHeight = $homeWidgetsVisibilityStore.weather
                ? height
                : height + 48
              homeMeasuredHeightStore.set(totalContentHeight)
            }, 60)
          }
        }
      }
    })
    ro.observe(el)
    return () => {
      if (measureTimer !== undefined) clearTimeout(measureTimer)
      ro.disconnect()
    }
  }
  $effect(syncHomeFeedMeasuredHeight)

  let internalTime = $state(new Date())
  let time = $derived($simulatedClockStore ?? internalTime)

  function syncHomeClockTicker() {
    if ($isIslandHiddenStore) return
    internalTime = new Date()

    const handleClockResync = () => {
      internalTime = new Date()
    }
    const handleClockVisibility = () => {
      if (!document.hidden) {
        internalTime = new Date()
      }
    }
    window.addEventListener('focus', handleClockResync)
    document.addEventListener('visibilitychange', handleClockVisibility)

    let timeoutId: ReturnType<typeof setTimeout> | null = null
    const scheduleNextMinute = () => {
      const now = new Date()
      const msToNextMinute =
        (60 - now.getSeconds()) * 1000 - now.getMilliseconds()
      timeoutId = setTimeout(
        () => {
          internalTime = new Date()
          scheduleNextMinute()
        },
        Math.max(250, msToNextMinute + 50)
      )
    }
    scheduleNextMinute()
    return () => {
      if (timeoutId) clearTimeout(timeoutId)
      window.removeEventListener('focus', handleClockResync)
      document.removeEventListener('visibilitychange', handleClockVisibility)
    }
  }
  $effect(syncHomeClockTicker)

  /**
   * Computes the active timezone identifier, falling back to system local.
   *
   * @returns IANA timezone string (e.g. "Asia/Tokyo").
   */
  function computeCurrentTimezone() {
    return $timezoneStore || 'Asia/Manila'
  }
  let currentTimezone = $derived.by(computeCurrentTimezone)

  /**
   * Derives decomposed 24-hour, 12-hour, minute, and second values adjusted for timezone.
   *
   * @returns Object containing h24, h12, min, and sec numbers.
   */
  function computeTimeParts() {
    try {
      if ($simulatedClockStore) {
        const h24 = $simulatedClockStore.getHours()
        const m = $simulatedClockStore.getMinutes().toString().padStart(2, '0')
        const s = $simulatedClockStore.getSeconds().toString().padStart(2, '0')
        const dateBadgeText = formatUserDate(
          $simulatedClockStore,
          $dateFormatStore
        )
        const friendlyDateText = formatUserDate(
          $simulatedClockStore,
          $dateFormatStore,
          {
            includeWeekday: true
          }
        )
        return {
          h24,
          m,
          s,
          friendlyDateText,
          fullDateStr: dateBadgeText
        }
      }
      const formatter = getCachedDateTimeFormat('en-US', {
        timeZone: currentTimezone,
        hour: 'numeric',
        minute: 'numeric',
        second: 'numeric',
        hour12: false,
        weekday: 'long',
        month: 'long',
        day: 'numeric',
        year: 'numeric'
      })
      const parts = formatter.formatToParts(time)
      const getVal = (type: string) =>
        parts.find((p) => p.type === type)?.value || '0'
      const h24 = parseInt(getVal('hour'), 10)
      const m = getVal('minute').padStart(2, '0')
      const s = parseInt(getVal('second'), 10).toString().padStart(2, '0')

      const dateBadgeText = formatUserDate(time, $dateFormatStore)
      const friendlyDateText = formatUserDate(time, $dateFormatStore, {
        includeWeekday: true
      })

      return {
        h24,
        m,
        s,
        friendlyDateText,
        fullDateStr: dateBadgeText
      }
    } catch {
      const dateBadgeText = formatUserDate(time, $dateFormatStore)
      const friendlyDateText = formatUserDate(time, $dateFormatStore, {
        includeWeekday: true
      })

      return {
        h24: time.getHours(),
        m: time.getMinutes().toString().padStart(2, '0'),
        s: time.getSeconds().toString().padStart(2, '0'),
        friendlyDateText,
        fullDateStr: dateBadgeText
      }
    }
  }
  let timeParts = $derived.by(computeTimeParts)

  /**
   * Computes a localized greeting phrase (Good morning, afternoon, evening, night)
   * corresponding to the current local hour.
   *
   * @returns Localized greeting from the active language catalog.
   */
  function computeSalutationText() {
    const hour = timeParts.h24
    if (hour >= 5 && hour < 12) return $tStore('home.good_morning')
    if (hour >= 12 && hour < 17) return $tStore('home.good_afternoon')
    if (hour >= 17 && hour < 22) return $tStore('home.good_evening')
    return $tStore('home.good_night')
  }
  let salutationText = $derived.by(computeSalutationText)

  /**
   * Resolves the display name to append to the salutation header.
   *
   * @returns User-configured name or empty string if unset.
   */
  function computeDisplayName() {
    return $userNameStore?.trim() || 'User'
  }
  let displayName = $derived.by(computeDisplayName)

  /**
   * Formats numeric hour value according to 12-hour or 24-hour presentation setting.
   *
   * @returns Formatted hour string.
   */
  function computeFormattedHours() {
    const h24 = timeParts.h24
    if ($timeFormatStore === '24h') {
      return h24.toString().padStart(2, '0')
    }
    const h = h24 % 12 || 12
    return h.toString().padStart(2, '0')
  }
  let formattedHours = $derived.by(computeFormattedHours)

  /**
   * Derives uppercase AM/PM designation for 12-hour clock modes.
   *
   * @returns "AM", "PM", or empty string when in 24-hour mode.
   */
  function computeAmPm() {
    if ($timeFormatStore === '24h') return ''
    return timeParts.h24 >= 12 ? 'PM' : 'AM'
  }
  let amPm = $derived.by(computeAmPm)
</script>

<div data-vinta="home-page" class="page-container">
  <IslandPage {expanded}>
    {#snippet minimal()}
      <HomeMinimalView {allMinimalWidgetsDisabled} {hasMinimalStatusSlot} />
    {/snippet}

    {#snippet expandedContent()}
      <div
        class="expanded-view"
        class:has-hero-weather={$homeWidgetsVisibilityStore.weather}
      >
        <ScrollView
          class="home-feed-scroll"
          showScrollIndicators={true}
          hideIndicatorOnScroll={true}
          scrollStep={180}
          scrollIndicatorLabel={$tStore('common.more')}
          scrollIndicatorAriaLabel={$tStore('home.scroll_cue_aria')}
        >
          <div class="social-feed-container" bind:this={feedContainerEl}>
            {#if $homeWidgetsVisibilityStore.weather}
              <!-- Full-Bleed Weather Hero Header (Background for Salutation + User + Time) -->
              <WeatherWidget
                salutation={salutationText}
                userName={displayName}
                timeText={$homeWidgetsVisibilityStore.clock
                  ? `${formattedHours}:${timeParts.m}`
                  : ''}
                amPmText={$homeWidgetsVisibilityStore.clock ? amPm : ''}
                paused={!expanded}
              />
            {:else}
              <!-- Social Feed Header Bar (Fallback when weather hero is disabled) -->
              <header class="home-feed-status-header">
                <div class="home-hero-greeting">
                  <span class="hero-salutation">{salutationText},</span>
                  <h1 class="hero-username">{displayName}</h1>
                </div>

                {#if $homeWidgetsVisibilityStore.clock}
                  <div class="time-subtle-bar">
                    <span class="meta-date-text">
                      {timeParts.friendlyDateText}
                    </span>
                    <span class="meta-bullet">•</span>
                    <span class="time-subtle-digits">
                      {formattedHours}:{timeParts.m}
                    </span>
                    {#if amPm}
                      <span class="time-subtle-ampm">{amPm}</span>
                    {/if}
                  </div>
                {/if}
              </header>
            {/if}

            <!-- Spotlight Promotional Carousel (Issue #201) -->
            {#if $homeWidgetsVisibilityStore.spotlight !== false}
              <section class="spotlight-card-feed">
                <SpotlightWidget />
              </section>
            {/if}

            <!-- Customize Toolbar & Widget Gallery Trigger -->
            <div class="home-customize-toolbar">
              {#if isCustomizing}
                <div class="home-layout-pills" role="group" aria-label={$tStore('home.customize_btn')}>
                  {#each HOME_LAYOUT_PRESETS as preset (preset.id)}
                    {@const LayoutIcon = preset.icon}
                    <button
                      type="button"
                      class="home-layout-icon-btn"
                      class:is-active={$homeLayoutPresetStore === preset.id}
                      aria-label={$tStore(preset.labelKey)}
                      aria-pressed={$homeLayoutPresetStore === preset.id}
                      use:islandTooltip={{
                        text: $tStore(preset.labelKey),
                        position: 'top'
                      }}
                      onclick={() => ($homeLayoutPresetStore = preset.id)}
                    >
                      <LayoutIcon size={14} aria-hidden="true" />
                    </button>
                  {/each}
                  <button
                    type="button"
                    class="home-layout-icon-btn"
                    onclick={resetHomeLayout}
                    aria-label={$tStore('common.reset')}
                    use:islandTooltip={{
                      text: $tStore('common.reset'),
                      position: 'top'
                    }}
                  >
                    <RotateCcw size={14} aria-hidden="true" />
                  </button>
                </div>
              {/if}

              <button
                type="button"
                class="home-customize-toggle"
                class:is-active={isCustomizing}
                onclick={() => (isCustomizing = !isCustomizing)}
              >
                {#if isCustomizing}
                  <Check size={14} aria-hidden="true" />
                  <span>{$tStore('common.done')}</span>
                {:else}
                  <SlidersHorizontal size={14} aria-hidden="true" />
                  <span>{$tStore('home.customize_btn')}</span>
                {/if}
              </button>
            </div>

            {#if isCustomizing}
              <div
                class="home-inline-picker"
                aria-label={$tStore('home.gallery_title')}
              >
                <div
                  class="home-picker-tabs no-swipe"
                  role="tablist"
                  aria-label={$tStore('home.gallery_title')}
                >
                  <button
                    type="button"
                    role="tab"
                    class="home-picker-tab"
                    class:is-active={pickerCategory === 'all'}
                    aria-selected={pickerCategory === 'all'}
                    onclick={() => (pickerCategory = 'all')}
                  >
                    {$tStore('common.all')}
                  </button>
                  {#each WIDGET_CATEGORIES as cat (cat.id)}
                    <button
                      type="button"
                      role="tab"
                      class="home-picker-tab"
                      class:is-active={pickerCategory === cat.id}
                      aria-selected={pickerCategory === cat.id}
                      onclick={() => (pickerCategory = cat.id)}
                    >
                      {$tStore(cat.labelKey)}
                    </button>
                  {/each}
                </div>

                <div class="home-picker-chips" role="group">
                  {#each pickerWidgets as widget (widget.id)}
                    {@const active = isWidgetVisible(
                      widget.id,
                      $homeWidgetsVisibilityStore
                    )}
                    {@const WidgetIcon = widget.icon}
                    <button
                      type="button"
                      class="home-picker-chip"
                      class:is-active={active}
                      aria-pressed={active}
                      onclick={() => setHomeWidgetVisible(widget.id, !active)}
                    >
                      <WidgetIcon width={14} height={14} aria-hidden="true" />
                      <span>{$tStore(widget.labelKey)}</span>
                    </button>
                  {/each}
                </div>
              </div>
            {/if}

            <!-- Modular Bento Widget Grid -->
            {#if allHomeWidgetsDisabled}
              <BentoCard variant="bento" class="home-empty-widgets-card">
                <div class="home-empty-widgets-body">
                  <div class="home-empty-widgets-icon" aria-hidden="true">
                    <SlidersHorizontal size={18} strokeWidth={2} />
                  </div>
                  <div class="home-empty-widgets-copy">
                    <h2 class="home-empty-widgets-title">
                      {$tStore('home.widgets_empty_title')}
                    </h2>
                    <p class="home-empty-widgets-desc">
                      {$tStore('home.widgets_empty_desc')}
                    </p>
                  </div>
                </div>
                <button
                  type="button"
                  class="home-empty-widgets-cta"
                  onclick={openModulesTab}
                >
                  {$tStore('home.widgets_empty_cta')}
                </button>
              </BentoCard>
            {:else}
              <div
                class="home-widgets-bento"
                data-layout={$homeLayoutPresetStore}
              >
                {#each orderedWidgetIds as widgetId (widgetId)}
                  {#if widgetId === 'media' && $homeWidgetsVisibilityStore.media !== false}
                    <MediaGlanceWidget
                      size={getWidgetSize('media')}
                      active={expanded}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) => handleWidgetContextMenu(e, 'media')}
                    />
                  {:else if widgetId === 'brief' && ($homeWidgetsVisibilityStore.announcements !== false || $homeWidgetsVisibilityStore.calendar || ($homeWidgetsVisibilityStore.notifications !== false && hasStandardNotifications))}
                    <BriefFeedWidget
                      showAnnouncements={$homeWidgetsVisibilityStore.announcements !==
                        false}
                      showNotifications={$homeWidgetsVisibilityStore.notifications !==
                        false && hasStandardNotifications}
                      showCalendar={$homeWidgetsVisibilityStore.calendar}
                      size={getWidgetSize('brief')}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onOpenAnnouncements={openAnnouncementsPage}
                      onOpenCalendar={openCalendar}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) => handleWidgetContextMenu(e, 'brief')}
                    />
                  {:else if widgetId === 'actionCenter' && $homeWidgetsVisibilityStore.actionCenter}
                    <ActionCenterWidget
                      size={getWidgetSize('actionCenter')}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'actionCenter')}
                    />
                  {:else if widgetId === 'flashcards' && $homeWidgetsVisibilityStore.flashcards !== false}
                    <FlashcardsGlanceWidget
                      size={getWidgetSize('flashcards')}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'flashcards')}
                    />
                  {:else if widgetId === 'habits' && $homeWidgetsVisibilityStore.habits !== false}
                    <HabitsGlanceWidget
                      size={getWidgetSize('habits')}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'habits')}
                    />
                  {:else if widgetId === 'pinnedNote' && $homeWidgetsVisibilityStore.pinnedNote !== false}
                    <PinnedNoteWidget
                      size={getWidgetSize('pinnedNote')}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'pinnedNote')}
                    />
                  {:else if (widgetId === 'gaming' || widgetId === 'systemStats') && ($homeWidgetsVisibilityStore.gaming || $homeWidgetsVisibilityStore.systemStats)}
                    <GamingWidget
                      size={getWidgetSize('gaming')}
                      active={expanded}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'gaming')}
                    />
                  {:else if widgetId === 'devhub' && $homeWidgetsVisibilityStore.devhub}
                    <DevHubWidget
                      size={getWidgetSize('devhub')}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'devhub')}
                    />
                  {:else if widgetId === 'quickClipboard' && $homeWidgetsVisibilityStore.quickClipboard}
                    <QuickClipboardWidget
                      size={getWidgetSize('quickClipboard')}
                      active={expanded}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'quickClipboard')}
                    />
                  {:else if widgetId === 'activeTimer' && $homeWidgetsVisibilityStore.activeTimer}
                    <ActiveTimerWidget
                      size={getWidgetSize('activeTimer')}
                      active={expanded}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'activeTimer')}
                    />
                  {:else if widgetId === 'audioMiniMixer' && $homeWidgetsVisibilityStore.audioMiniMixer}
                    <AudioMiniMixerWidget
                      size={getWidgetSize('audioMiniMixer')}
                      active={expanded}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'audioMiniMixer')}
                    />
                  {:else if widgetId === 'fileShelfDropzone' && $homeWidgetsVisibilityStore.fileShelfDropzone}
                    <FileShelfDropzoneWidget
                      size={getWidgetSize('fileShelfDropzone')}
                      active={expanded}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'fileShelfDropzone')}
                    />
                  {:else if widgetId === 'quickScratchpad' && $homeWidgetsVisibilityStore.quickScratchpad}
                    <QuickScratchpadWidget
                      size={getWidgetSize('quickScratchpad')}
                      active={expanded}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'quickScratchpad')}
                    />
                  {:else if widgetId === 'gamingFps' && $homeWidgetsVisibilityStore.gamingFps}
                    <GamingFpsWidget
                      size={getWidgetSize('gamingFps')}
                      active={expanded}
                      showMenuButton={$homeWidgetMenuEnabledStore}
                      onreorder={reorderHomeWidgets}
                      oncontextmenu={(e) =>
                        handleWidgetContextMenu(e, 'gamingFps')}
                    />
                  {/if}
                {/each}
              </div>
            {/if}

            <!-- Studio Branding Footer -->
            <footer class="home-brand-footer">
              <span class="home-brand-text">
                {$tStore('home.brand_footer')}
              </span>
              <span class="home-version-pill">v{displayVersion}</span>
            </footer>
          </div>
        </ScrollView>
      </div>
    {/snippet}
  </IslandPage>

  {#if ctxOpen}
    <CustomContextMenu
      x={ctxCoords.x}
      y={ctxCoords.y}
      items={getWidgetContextMenuItems()}
      onclose={() => {
        ctxOpen = false
      }}
    />
  {/if}

  <MessageBoxOverlay
    isOpen={Boolean(
      expanded && $updateInfoStore?.updateAvailable && $updatePromptVisibleStore
    )}
    title={`Vinta ${$updateInfoStore?.latestVersion || ''}`.trim()}
    message={updateModalMessage}
    confirmLabel={updateModalConfirmLabel}
    cancelLabel={$tStore('update_alerts.later_btn')}
    icon={Download}
    onConfirm={handleUpdateModalConfirm}
    onCancel={handleUpdateModalCancel}
  >
    {#if $updateInfoStore?.release?.htmlUrl}
      <button
        type="button"
        class="home-update-notes-link"
        onclick={() => OpenURL($updateInfoStore.release.htmlUrl)}
      >
        <span>{$tStore('update_alerts.release_notes_link')}</span>
        <ArrowUpRight size={12} />
      </button>
    {/if}
  </MessageBoxOverlay>
</div>

<style src="./styles/HomePage.css"></style>
