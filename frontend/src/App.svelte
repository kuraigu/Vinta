<!--
  @component App
  @description Root application container. Initializes theme variables, loads user
  settings, binds global keyboard shortcuts (Esc to collapse, hotkeys to toggle pages),
  and coordinates layout between the main island capsule and floating satellite widgets.
-->
<script lang="ts">
  import { onMount, setContext, untrack, type Component } from 'svelte'
  import { get } from 'svelte/store'
  import {
    FocusWindow,
    Quit,
    GetDisplayLayout,
    SendMediaControl,
    SaveNotifications,
    RequestMediaUpdate,
    SetUIScale
  } from '../bindings/Vinta/backend/app.js'
  import type {
    DisplayLayout,
    MonitorInfo
  } from '../bindings/Vinta/backend/models.js'
  import { Events } from '$lib/events'

  // Pages & Configs
  import Notification, {
    config as notifConfig
  } from './components/Notification.svelte'
  import HomePage, { config as homeConfig } from './pages/HomePage.svelte'
  import MediaPage, { config as mediaConfig } from './pages/MediaPage.svelte'
  import NotesPage, { config as notesConfig } from './pages/NotesPage.svelte'
  import SettingsPage, {
    config as settingsConfig
  } from './pages/SettingsPage.svelte'
  import CalculatorPage, {
    config as calcConfig
  } from './pages/CalculatorPage.svelte'
  import TimerPage, { config as timerConfig } from './pages/TimerPage.svelte'
  import CalendarPage, {
    config as calendarConfig
  } from './pages/CalendarPage.svelte'
  import WeatherPage, {
    config as weatherConfig
  } from './pages/WeatherPage.svelte'
  import FileShelfPage, {
    config as fileShelfConfig
  } from './pages/FileShelfPage.svelte'
  import ActionCenterPage from './pages/ActionCenterPage.svelte'
  import PerformancePage from './pages/PerformancePage.svelte'
  import OnboardingPage, {
    config as onboardingConfig
  } from './pages/OnboardingPage.svelte'
  import FlashcardsPage, {
    config as flashcardsConfig
  } from './pages/FlashcardsPage.svelte'
  import HabitsPage, { config as habitsConfig } from './pages/HabitsPage.svelte'

  // Components & Overlays
  import MainIsland from './components/MainIsland.svelte'
  import ControlsSatellite from './components/ControlsSatellite.svelte'
  import NotificationSatellite from './components/NotificationSatellite.svelte'
  import CustomTooltip from './components/CustomTooltip.svelte'
  import VirtualCursor from './devtest/VirtualCursor.svelte'

  // Services & Utils
  import { AppControls, getFallbackPage } from './utils/navigation'
  import { initIslandEvents } from './services/islandEvents'
  import { WindowBoundsManager } from './services/windowBounds'
  import {
    IslandGestureController,
    computeAllowedOffsets,
    computeMonitorSnapOffsets,
    getMonitorForOffset
  } from './services/islandGestures'
  import {
    playNotifChime,
    startAlarmRingingChime,
    stopAlarmRingingChime
  } from './services/audioService'
  import { applyThemeToDOM, refreshStylesheetsAndTheme } from './themes/engine'

  // Stores
  import { fileShelfStore, clearFileShelf } from './stores/fileShelf'
  import {
    addAlarm,
    cleanShowcaseAlarms,
    dismissRingingAlarm
  } from './stores/timerApp'
  import { calendarStore } from './stores/calendarStore'
  import {
    satellitesStore,
    getActiveSatelliteFootprint,
    resyncAllSatellites
  } from './stores/satellites'
  import { hideTooltip, setCachedUiScale } from './stores/tooltip'
  import {
    debugBoundsOverlay,
    debugLogs,
    debugClassInspector,
    debugHitRects
  } from './devtest/debugConfig'
  import {
    themeStore,
    autoHideStore,
    homeAutoHideStore,
    mediaAutoHideStore,
    autoHideDelayStore,
    autoHideDisplayStore,
    wakeMethodStore,
    opacityMinimalStore,
    opacityExpandedStore,
    opacityHiddenStore,
    uiScaleStore,
    monitorUiScalesStore,
    animScaleStore,
    getMonitorScaleKey,
    getMonitorBasePhysicalScale,
    getMaxScaleForMonitor,
    hiddenPillOffsetXStore,
    hiddenPillPositionStore,
    type HiddenPillPosition,
    isIslandHiddenStore,
    notifSoundStore,
    notifVolumeStore,
    glowIntensityStore,
    globalMediaStore,
    ISLAND_WIDTH_TIERS,
    type IslandConfig,
    homeWidgetsVisibilityStore,
    pageVisibilityStore,
    minimalPillNavStore,
    type PageVisibility,
    hasCompletedOnboardingStore,
    syncSettingsToDisk,
    homeMeasuredHeightStore,
    calculateHomeMinimalWidth,
    calculateHomeExpandedHeight,
    notifData,
    updateInfoStore,
    batteryDataStore,
    wirelessDataStore,
    weatherLocationStore,
    weatherUnitStore,
    timezoneStore,
    simulateOfflineStore,
    simulateWeatherStore,
    isSimulatingBatteryStore,
    isSimulatingWirelessStore,
    devPinnedStore,
    activePageIdStore,
    activeOverlayStore,
    appsOverlayTabStore,
    appsLauncherHotkeyStore,
    clickOutsideMinimizeStore,
    overlayPinnedStore,
    overlayPinOverrideStore,
    clearOverlayPinOverride,
    authSignInActiveStore,
    notificationsOverlayTabStore,
    feedbackOverlayKindStore,
    type OverlayPageId,
    type AppsOverlayTab,
    type NotificationsOverlayTab,
    type FeedbackOverlayKind,
    isMediaDrawerOpenStore,
    timerAppStore,
    isAnyTimerRunning,
    type BatteryData,
    type WirelessData,
    type WeatherLocation,
    type TemperatureUnit,
    displayLayoutStore,
    alarmVolumeStore,
    alarmSoundPresetStore,
    simulatedClockStore
  } from './store'

  // Subsystem Managers & Static Maps
  const bounds = new WindowBoundsManager()
  const gestures = new IslandGestureController()
  const HOVER_GRACE_MS = 250

  const PAGE_MAPPINGS: Record<
    string,
    { page: Component; config: IslandConfig }
  > = {
    home: { page: HomePage, config: homeConfig },
    media: { page: MediaPage, config: mediaConfig },
    notifications: { page: Notification, config: notifConfig },
    notes: { page: NotesPage, config: notesConfig },
    settings: { page: SettingsPage, config: settingsConfig },
    calculator: { page: CalculatorPage, config: calcConfig },
    timer: { page: TimerPage, config: timerConfig },
    calendar: { page: CalendarPage, config: calendarConfig },
    weather: { page: WeatherPage, config: weatherConfig },
    fileshelf: { page: FileShelfPage, config: fileShelfConfig },
    flashcards: { page: FlashcardsPage, config: flashcardsConfig },
    habits: { page: HabitsPage, config: habitsConfig }
  }

  const PAGE_ID_BY_COMPONENT = new Map<Component, string>([
    [HomePage, 'home'],
    [MediaPage, 'media'],
    [Notification, 'notifications'],
    [NotesPage, 'notes'],
    [SettingsPage, 'settings'],
    [CalculatorPage, 'calculator'],
    [TimerPage, 'timer'],
    [CalendarPage, 'calendar'],
    [WeatherPage, 'weather'],
    [FileShelfPage, 'fileshelf'],
    [FlashcardsPage, 'flashcards'],
    [HabitsPage, 'habits'],
    [ActionCenterPage, 'actioncenter'],
    [PerformancePage, 'performance'],
    [OnboardingPage, 'onboarding']
  ])

  const PAGE_VISIBILITY_KEY_BY_COMPONENT = new Map<
    Component,
    keyof PageVisibility
  >([
    [MediaPage, 'media'],
    [Notification, 'notifications'],
    [NotesPage, 'notes'],
    [CalculatorPage, 'calculator'],
    [TimerPage, 'timer'],
    [CalendarPage, 'calendar'],
    [WeatherPage, 'weather'],
    [FileShelfPage, 'fileshelf'],
    [FlashcardsPage, 'flashcards'],
    [HabitsPage, 'habits'],
    [ActionCenterPage, 'actioncenter'],
    [PerformancePage, 'performance']
  ])

  // DOM References
  let islandContainerNode = $state<HTMLDivElement | null>(null)
  let islandWrapperNode = $state<HTMLDivElement | null>(null)
  let islandNode = $state<HTMLDivElement | null>(null)

  // Core Island State & Dynamic Routing
  let activePage = $state<Component>(
    $hasCompletedOnboardingStore ? HomePage : OnboardingPage
  )
  let islandConfig = $state<IslandConfig>(
    $hasCompletedOnboardingStore ? homeConfig : onboardingConfig
  )
  let expanded = $state(!$hasCompletedOnboardingStore)
  let isDockVisible = $derived(expanded && activePage !== OnboardingPage)

  let isHidden = $state(false)
  let isBlinking = $state(false)
  let isPageDormant = $state(false)
  let isQuitting = $state(false)
  let isTransitionGlow = $state(false)
  let hideTrigger = $state(0)
  function formatIslandAnim(
    baseSec: number,
    easing: string = 'cubic-bezier(0.18, 0.9, 0.32, 1)'
  ): string {
    const scale = $animScaleStore
    if (scale <= 0) return '0s linear'
    return `${+(baseSec * scale).toFixed(3)}s ${easing}`
  }

  function scaleAnimMs(baseMs: number): number {
    const scale = $animScaleStore
    return scale <= 0 ? 0 : Math.round(baseMs * scale)
  }

  let islandAnim = $state('0.65s cubic-bezier(0.18, 0.9, 0.32, 1)')

  let wasExpandedBeforeHide = $state(false)
  let wasHiddenBeforeNotif = $state(false)
  let hideReason = $state<'manual' | 'auto' | null>(null)
  let lastWorkspaceBeforeHide = $state<{
    page: Component
    config: IslandConfig
    expanded: boolean
  } | null>(null)
  let lastPageBeforeMinimize = $state<{
    page: Component
    config: IslandConfig
  } | null>(null)
  let previousExpanded: boolean | undefined = undefined

  // Timers
  let glowTimeout: number | undefined
  let hideTimeout: number | undefined
  let hoverGraceTimeout: number | undefined
  let hoverShowTimeout: number | undefined

  interface NavHistoryItem {
    page: Component
    config: IslandConfig
  }
  let navHistory = $state<NavHistoryItem[]>([])
  let navForwardHistory: NavHistoryItem[] = []

  // Memoized booleans so 1-second timer ticks don't re-trigger auto-hide or MainIsland effects
  let isTimerActive = $derived(isAnyTimerRunning($timerAppStore))
  let ringingAlarm = $derived($timerAppStore.ringingAlarm)

  let isMediaActive = $derived.by(() => {
    if (!$globalMediaStore.isAvailable) return false
    if ($globalMediaStore.isPlaying) return true
    if (Array.isArray($globalMediaStore.sessions)) {
      return $globalMediaStore.sessions.some((s) => Boolean(s.isPlaying))
    }
    return false
  })

  // Multi-Monitor Geometry & Derived Bounds
  let displayLayout = $state<DisplayLayout>({
    virtualLeft: 0,
    virtualTop: 0,
    virtualWidth: 1920,
    virtualHeight: 1080,
    primaryCenter: 960,
    currentMonitor: {
      id: 1,
      name: 'Primary Display',
      left: 0,
      top: 0,
      width: 1920,
      height: 1080,
      isPrimary: true,
      isPortrait: false,
      dpiScale: 1.0
    },
    monitors: []
  })

  let currentLiveOffsetX = $state(0)
  let liveGlideOffsetX: number | null = null
  let isDisplayLayoutReady = $state(false)
  let lastSyncedAlignment: HiddenPillPosition | null = null
  let extraDropdownW = $state(0)
  let extraDropdownH = $state(0)

  let cachedWindowDpr = $state(
    typeof window !== 'undefined' && window.devicePixelRatio > 0
      ? window.devicePixelRatio
      : 1.0
  )

  function getWindowDpr(): number {
    return cachedWindowDpr
  }

  let activeMonitor = $derived.by(() => {
    const baseCenter = displayLayout.virtualLeft + displayLayout.primaryCenter
    const resolved = getMonitorForOffset(
      currentLiveOffsetX,
      displayLayout.monitors,
      baseCenter,
      getWindowDpr()
    )
    return (
      resolved ||
      displayLayout.currentMonitor || {
        id: 1,
        name: 'Primary Display',
        left: 0,
        top: 0,
        width: 1920,
        height: 1080,
        isPrimary: true,
        isPortrait: false,
        dpiScale: 1.0
      }
    )
  })

  let monitorCustomScale = $derived.by(() => {
    const key = getMonitorScaleKey(activeMonitor)
    const perMonitor = $monitorUiScalesStore?.[key]
    if (typeof perMonitor === 'number' && perMonitor >= 1.0) {
      return perMonitor
    }
    return activeMonitor?.isPrimary ? $uiScaleStore || 1.0 : 1.0
  })

  let maxScaleForActiveMonitor = $derived.by(() =>
    getMaxScaleForMonitor(
      activeMonitor?.width,
      activeMonitor?.height,
      activeMonitor?.dpiScale
    )
  )

  let effectiveUiScale = $derived.by(() => {
    const clampedCustom = Math.max(
      1.0,
      Math.min(maxScaleForActiveMonitor, monitorCustomScale)
    )
    const windowDpr = getWindowDpr()
    const basePhysical = getMonitorBasePhysicalScale(
      activeMonitor?.width,
      activeMonitor?.height,
      activeMonitor?.dpiScale
    )
    return clampedCustom * (basePhysical / windowDpr)
  })

  let hiddenBounds = $derived(
    $autoHideDisplayStore === 'clock'
      ? { w: 128, h: 28, r: 14 }
      : { w: 112, h: 13, r: 6.5 }
  )

  let hasBattery = $derived($batteryDataStore.hasBattery)

  let currentMinimalW = $derived(
    activePage === HomePage
      ? calculateHomeMinimalWidth($homeWidgetsVisibilityStore, hasBattery)
      : islandConfig.minimal.w
  )

  let hasActiveNotification = $derived(
    $notifData.some(
      (n) =>
        !n.isUpdate &&
        !n.title?.toLowerCase().includes('update available') &&
        !(
          (n.appName?.toLowerCase() === 'vinta' ||
            n.aumid?.toLowerCase().includes('vinta')) &&
          n.title?.toLowerCase().includes('update')
        )
    )
  )

  let hasActiveUpdateBanner = $derived(
    Boolean($updateInfoStore?.updateAvailable)
  )

  let currentExpandedH = $derived.by(() => {
    const baseH =
      activePage === HomePage
        ? $homeMeasuredHeightStore > 0
          ? Math.max(
              islandConfig.expanded.minH ?? 260,
              Math.min(
                islandConfig.expanded.maxH ?? 640,
                $homeMeasuredHeightStore
              )
            )
          : calculateHomeExpandedHeight(
              $homeWidgetsVisibilityStore,
              hasActiveNotification,
              hasActiveUpdateBanner,
              islandConfig.expanded.minH ?? 260,
              islandConfig.expanded.maxH ?? islandConfig.expanded.h
            )
        : activePage === MediaPage && $isMediaDrawerOpenStore
          ? 335
          : islandConfig.expanded.h
    return $activeOverlayStore !== null ? Math.max(baseH, 380) : baseH
  })

  let currentIslandW = $derived(
    isHidden
      ? hiddenBounds.w
      : Math.min(
          expanded
            ? $activeOverlayStore !== null
              ? Math.max(islandConfig.expanded.w, ISLAND_WIDTH_TIERS.standard)
              : islandConfig.expanded.w
            : currentMinimalW,
          activeMonitor.width ? activeMonitor.width - 24 : 1920
        )
  )

  let scaledIslandW = $derived(currentIslandW * effectiveUiScale)

  let virtualMinOffset = $derived.by(() => {
    const halfW = scaledIslandW / 2
    const dpr = getWindowDpr()
    return Math.floor(12 + halfW - displayLayout.primaryCenter / dpr)
  })

  let virtualMaxOffset = $derived.by(() => {
    const halfW = scaledIslandW / 2
    const dpr = getWindowDpr()
    return Math.floor(
      displayLayout.virtualWidth / dpr -
        12 -
        halfW -
        displayLayout.primaryCenter / dpr
    )
  })

  let monitorSnapOffsets = $derived.by(() =>
    computeMonitorSnapOffsets(
      displayLayout.monitors,
      displayLayout.virtualLeft,
      displayLayout.primaryCenter,
      getWindowDpr()
    )
  )

  let activeLeftSatelliteFootprint = $derived.by(
    () =>
      getActiveSatelliteFootprint('left', $satellitesStore) * effectiveUiScale
  )
  let activeRightSatelliteFootprint = $derived.by(
    () =>
      getActiveSatelliteFootprint('right', $satellitesStore) * effectiveUiScale
  )

  let allowedOffsets = $derived.by(() =>
    computeAllowedOffsets(
      scaledIslandW,
      activeMonitor,
      displayLayout.virtualLeft + displayLayout.primaryCenter,
      activeLeftSatelliteFootprint,
      activeRightSatelliteFootprint,
      getWindowDpr()
    )
  )

  let clampedOffsetX = $derived.by(() => {
    if (Math.abs(currentLiveOffsetX) < 3) return 0
    if (gestures.isDragging || gestures.isInertia) {
      return currentLiveOffsetX
    }
    return Math.max(
      allowedOffsets.min,
      Math.min(allowedOffsets.max, currentLiveOffsetX)
    )
  })

  let glowOpacity = $derived(
    $glowIntensityStore === 'disabled'
      ? 0
      : $glowIntensityStore === 'vibrant'
        ? 1.0
        : 0.6
  )

  let activeOpacity = $derived(
    isHidden
      ? ($opacityHiddenStore ?? 1.0)
      : expanded
        ? ($opacityExpandedStore ?? 1.0)
        : ($opacityMinimalStore ?? 1.0)
  )

  function isGestureBusy(): boolean {
    return (
      gestures.isDragging ||
      gestures.isTrackRegionActive ||
      gestures.isSettling ||
      gestures.isInertia
    )
  }

  bounds.getLiveOffset = () => clampedOffsetX
  bounds.getIsDragging = isGestureBusy

  /**
   * Pre-calculates the target clamped horizontal offset for a specific island width,
   * taking monitor bounds and active satellite footprints into account.
   */
  function calculateTargetOffsetForWidth(
    width: number,
    offset: number = currentLiveOffsetX
  ): number {
    const range = computeAllowedOffsets(
      width * effectiveUiScale,
      activeMonitor,
      displayLayout.virtualLeft + displayLayout.primaryCenter,
      activeLeftSatelliteFootprint,
      activeRightSatelliteFootprint,
      getWindowDpr()
    )
    if (Math.abs(offset) < 3) return 0
    return Math.max(range.min, Math.min(range.max, offset))
  }

  /**
   * Computes the horizontal CSS offset for a resting alignment on a monitor.
   */
  function computeAlignmentOffset(
    alignment: HiddenPillPosition,
    mon: MonitorInfo = activeMonitor,
    targetWidth: number = currentIslandW
  ): number {
    const baseCenter = displayLayout.virtualLeft + displayLayout.primaryCenter
    const dpr = getWindowDpr()
    const range = computeAllowedOffsets(
      targetWidth * effectiveUiScale,
      mon,
      baseCenter,
      activeLeftSatelliteFootprint,
      activeRightSatelliteFootprint,
      dpr
    )
    if (alignment === 'top-left') return range.min
    if (alignment === 'top-right') return range.max
    const monCenter = mon.left + mon.width / 2
    const centerOffset = Math.round((monCenter - baseCenter) / dpr)
    return Math.max(range.min, Math.min(range.max, centerOffset))
  }

  /**
   * Glides or positions the island to the requested alignment on the target display.
   */
  function applyAlignment(
    alignment: HiddenPillPosition,
    targetMonitor: MonitorInfo = activeMonitor,
    animate: boolean = true
  ): void {
    gestures.finishSettling()
    lastSyncedAlignment = alignment
    if ($hiddenPillPositionStore !== alignment) {
      $hiddenPillPositionStore = alignment
    }
    const targetOffset = computeAlignmentOffset(alignment, targetMonitor)
    currentLiveOffsetX = targetOffset
    $hiddenPillOffsetXStore = targetOffset
    if (
      targetMonitor.id &&
      displayLayout.currentMonitor?.id !== targetMonitor.id
    ) {
      displayLayout = {
        ...displayLayout,
        currentMonitor: targetMonitor
      }
      $displayLayoutStore = displayLayout
    }
    islandAnim = animate ? formatIslandAnim(0.55) : '0s linear'
    bounds.syncBounds(
      getBoundsForState(),
      targetOffset,
      islandNode,
      false,
      isHidden
    )
    if (animate) {
      bounds.startLiveTracking(islandNode, scaleAnimMs(580), () => {
        recoverBoundsIfIdle()
        resyncAllSatellites()
      })
    } else {
      resyncAllSatellites()
    }
  }

  function getBoundsForState(
    config: IslandConfig = islandConfig,
    isExp: boolean = expanded,
    isHid: boolean = isHidden
  ) {
    const isTargetHome =
      config === homeConfig ||
      (config === islandConfig && activePage === HomePage)
    const isTargetMedia =
      config === mediaConfig ||
      (config === islandConfig && activePage === MediaPage)
    const isTargetNotif =
      config === notifConfig ||
      (config === islandConfig && activePage === Notification)

    const effectiveConfig =
      !isExp && !isHid && !isTargetHome && !isTargetMedia && !isTargetNotif
        ? getFallbackPage().config
        : config

    const isEffectiveHome =
      effectiveConfig === homeConfig ||
      (effectiveConfig === islandConfig && activePage === HomePage)

    const rawBaseW = isHid
      ? hiddenBounds.w
      : isExp
        ? effectiveConfig.expanded.w
        : isEffectiveHome
          ? calculateHomeMinimalWidth($homeWidgetsVisibilityStore, hasBattery)
          : effectiveConfig.minimal.w

    const baseW =
      !isHid && isExp && $activeOverlayStore !== null
        ? Math.max(rawBaseW, ISLAND_WIDTH_TIERS.standard)
        : rawBaseW

    const rawBaseH = isHid
      ? hiddenBounds.h
      : isExp
        ? isEffectiveHome
          ? $homeMeasuredHeightStore > 0
            ? Math.max(
                effectiveConfig.expanded.minH ?? 260,
                Math.min(
                  effectiveConfig.expanded.maxH ?? 640,
                  $homeMeasuredHeightStore
                )
              )
            : calculateHomeExpandedHeight(
                $homeWidgetsVisibilityStore,
                hasActiveNotification,
                hasActiveUpdateBanner,
                effectiveConfig.expanded.minH ?? 260,
                effectiveConfig.expanded.maxH ?? effectiveConfig.expanded.h
              )
          : effectiveConfig.expanded.h
        : effectiveConfig.minimal.h

    const baseH =
      !isHid && isExp && $activeOverlayStore !== null
        ? Math.max(rawBaseH, 380)
        : rawBaseH

    const maxMonW = activeMonitor?.width ? activeMonitor.width - 24 : 1920
    const boundedBaseW = isHid ? baseW : Math.min(baseW, maxMonW)
    const w = boundedBaseW + extraDropdownW
    const h = baseH + extraDropdownH
    const r = isHid
      ? hiddenBounds.r
      : isExp
        ? effectiveConfig.expanded.r
        : effectiveConfig.minimal.r

    return { w, h, r }
  }

  // Hover, Auto-Hide & Visual Feedback
  let isHovering = $state(false)
  let isSatelliteHovering = $state(false)
  let isTimeoutActive = $state(false)

  /**
   * Evaluates whether the current page should engage auto-hide countdown.
   * Notifications always auto-dismiss, while Home and Media follow user settings.
   */
  let shouldCurrentPageAutoHide = $derived.by(() => {
    if (activePage === OnboardingPage) return false
    if (activePage === Notification) return true
    if (activePage === HomePage) return $homeAutoHideStore
    if (activePage === MediaPage) {
      return !isMediaActive ? true : $mediaAutoHideStore
    }
    if (activePage === TimerPage) {
      return !isTimerActive
    }
    return $autoHideStore
  })

  function clearHoverGrace() {
    if (hoverGraceTimeout !== undefined) {
      clearTimeout(hoverGraceTimeout)
      hoverGraceTimeout = undefined
    }
    if (hoverShowTimeout !== undefined) {
      clearTimeout(hoverShowTimeout)
      hoverShowTimeout = undefined
    }
  }

  function triggerGlow() {
    clearTimeout(glowTimeout)
    isTransitionGlow = true
    glowTimeout = window.setTimeout(() => {
      isTransitionGlow = false
    }, 3000)
  }

  function triggerBlink() {
    isBlinking = true
    window.setTimeout(() => {
      isBlinking = false
    }, 150)
  }

  function resetHideTimer() {
    clearTimeout(hideTimeout)
    isTimeoutActive = false

    if (
      $devPinnedStore ||
      isHovering ||
      isSatelliteHovering ||
      isHidden ||
      expanded ||
      !shouldCurrentPageAutoHide
    ) {
      return
    }

    const delaySeconds = $autoHideDelayStore || 5
    isTimeoutActive = true
    hideTimeout = window.setTimeout(() => {
      isTimeoutActive = false
      if (activePage === Notification) {
        if (wasHiddenBeforeNotif) {
          wasHiddenBeforeNotif = false
          hideWidget('auto')
        } else {
          const fallback = getFallbackPage()
          navigateTo(fallback.page as Component, fallback.config, false)
        }
      } else if (activePage === TimerPage && !isTimerActive) {
        const fallback = getFallbackPage()
        navigateTo(fallback.page as Component, fallback.config, false)
      } else if (activePage === MediaPage && !isMediaActive) {
        navigateTo(HomePage, homeConfig, false)
      } else {
        hideWidget('auto')
      }
    }, delaySeconds * 1000)
  }

  let clickOutsideBlurTimeout: number | undefined
  let collapseOnOverlayClose = false

  function clearClickOutsideBlur() {
    if (clickOutsideBlurTimeout !== undefined) {
      clearTimeout(clickOutsideBlurTimeout)
      clickOutsideBlurTimeout = undefined
    }
  }

  function hasProtectedInteractionOpen(): boolean {
    if (typeof document === 'undefined') return false
    return Boolean(
      document.querySelector(
        '.ctx-menu, .context-menu, .editor-modal, .drawer-panel, [role="menu"]'
      )
    )
  }

  function collapseForOutsideClick() {
    if (
      typeof document !== 'undefined' &&
      document.activeElement instanceof HTMLElement
    ) {
      document.activeElement.blur()
    }
    if ($activeOverlayStore !== null) {
      activeOverlayStore.set(null)
    }
    collapseOnOverlayClose = false
    if (
      expanded &&
      activePage &&
      activePage !== HomePage &&
      activePage !== Notification &&
      activePage !== OnboardingPage
    ) {
      lastPageBeforeMinimize = {
        page: activePage,
        config: islandConfig
      }
    }
    AppControls.doMinimize(navigateTo, undefined, activePage)
  }

  function handleOutsideClick() {
    clearClickOutsideBlur()
    if (
      !expanded ||
      isHidden ||
      isQuitting ||
      !$clickOutsideMinimizeStore ||
      $overlayPinnedStore ||
      $devPinnedStore ||
      hasProtectedInteractionOpen()
    ) {
      return
    }
    collapseForOutsideClick()
  }

  function handleWindowBlur() {
    clearClickOutsideBlur()
    clearHoverGrace()
    isHovering = false
    isSatelliteHovering = false
    if (
      !expanded ||
      isHidden ||
      isQuitting ||
      !$clickOutsideMinimizeStore ||
      $overlayPinnedStore ||
      $devPinnedStore ||
      hasProtectedInteractionOpen()
    ) {
      return
    }

    clickOutsideBlurTimeout = window.setTimeout(() => {
      clickOutsideBlurTimeout = undefined
      if (
        !expanded ||
        isHidden ||
        isQuitting ||
        !$clickOutsideMinimizeStore ||
        $overlayPinnedStore ||
        $devPinnedStore ||
        isHovering ||
        isSatelliteHovering ||
        document.hasFocus() ||
        hasProtectedInteractionOpen()
      ) {
        return
      }
      collapseForOutsideClick()
    }, 120)
  }

  let currentPinScope = $derived(
    $activeOverlayStore !== null
      ? `overlay:${$activeOverlayStore}`
      : `page:${$activePageIdStore}`
  )
  let lastPinScope = ''
  let authPinScope: string | null = null

  /**
   * Computes and applies per-page and per-condition pin state:
   * - Manual pin/unpin applies strictly to the active page or overlay and resets on
   *   navigation or collapse so pin state never carries over to other pages.
   * - File Shelf auto-pins while expanded for drag-and-drop.
   * - External browser sign-in flows temporarily pin the originating page until done.
   */
  $effect(function syncOverlayPinState() {
    const scope = currentPinScope
    const authActive = $authSignInActiveStore
    const override = $overlayPinOverrideStore

    if (!expanded) {
      lastPinScope = scope
      if (!authActive) {
        authPinScope = null
      }
      clearOverlayPinOverride()
      if (get(overlayPinnedStore)) {
        overlayPinnedStore.set(false)
      }
      return
    }

    if (lastPinScope && lastPinScope !== scope) {
      clearOverlayPinOverride()
    }
    lastPinScope = scope

    if (authActive && authPinScope === null) {
      authPinScope = scope
    } else if (!authActive && authPinScope !== null) {
      authPinScope = null
    }

    const isShelfAutoPin =
      activePage === FileShelfPage &&
      $activeOverlayStore === null &&
      $clickOutsideMinimizeStore
    const isAuthAutoPin = authActive && authPinScope === scope

    const scopedOverride = override && override.scope === scope ? override : null
    const nextPinned = scopedOverride
      ? scopedOverride.pinned
      : isShelfAutoPin || isAuthAutoPin

    if (get(overlayPinnedStore) !== nextPinned) {
      overlayPinnedStore.set(nextPinned)
    }
  })

  function handleMouseEnter() {
    clearHoverGrace()
    clearClickOutsideBlur()
    isHovering = true
    isSatelliteHovering = false
    clearTimeout(hideTimeout)
    if (isHidden && $wakeMethodStore === 'hover') {
      hoverShowTimeout = window.setTimeout(showWidget, 150)
    } else if (!isHidden) {
      showWidget()
    }
  }

  function handleMouseLeave() {
    clearHoverGrace()
    hoverGraceTimeout = window.setTimeout(() => {
      isHovering = false
      isSatelliteHovering = false
      clearTimeout(hoverShowTimeout)
      hideTrigger++
    }, HOVER_GRACE_MS)
  }

  function handleSatelliteMouseEnter() {
    clearHoverGrace()
    clearClickOutsideBlur()
    isSatelliteHovering = true
    isHovering = false
    clearTimeout(hideTimeout)
  }

  function handleSatelliteMouseLeave() {
    clearHoverGrace()
    hoverGraceTimeout = window.setTimeout(() => {
      isSatelliteHovering = false
      isHovering = false
      hideTrigger++
    }, HOVER_GRACE_MS)
  }

  function openOverlay(
    overlay: OverlayPageId,
    options?: {
      tab?: NotificationsOverlayTab
      appsTab?: AppsOverlayTab
      feedbackKind?: FeedbackOverlayKind
      collapseOnClose?: boolean
    }
  ) {
    if (!overlay) {
      closeOverlay()
      return
    }
    if (options?.tab) {
      $notificationsOverlayTabStore = options.tab
    }
    if (options?.appsTab) {
      $appsOverlayTabStore = options.appsTab
    }
    if (options?.feedbackKind) {
      $feedbackOverlayKindStore = options.feedbackKind
    }
    collapseOnOverlayClose = Boolean(options?.collapseOnClose)
    if (activePage === Notification) {
      const fallback = getFallbackPage()
      activePage = fallback.page as Component
      islandConfig = fallback.config
      $activePageIdStore = PAGE_ID_BY_COMPONENT.get(activePage) ?? 'home'
    }
    if (isHidden) {
      isHidden = false
      bounds.notifyHidden(false)
    }
    isPageDormant = false
    clearTimeout(hideTimeout)
    isTimeoutActive = false
    $activeOverlayStore = overlay
    expanded = true
    const nextBounds = getBoundsForState(islandConfig, true, false)
    const targetOffset = calculateTargetOffsetForWidth(
      nextBounds.w,
      currentLiveOffsetX
    )
    if (targetOffset !== currentLiveOffsetX) {
      currentLiveOffsetX = targetOffset
      $hiddenPillOffsetXStore = targetOffset
    }
    bounds.currentOSBounds = { ...nextBounds }
    bounds.syncPillBounds(islandNode, false, true)
    islandAnim = formatIslandAnim(0.65)
    bounds.startTrackingTransition(islandNode, scaleAnimMs(660), false, () =>
      recoverBoundsIfIdle()
    )
    triggerGlow()
  }

  function closeOverlay() {
    if ($activeOverlayStore === null) return
    $activeOverlayStore = null
    if (collapseOnOverlayClose) {
      collapseOnOverlayClose = false
      expanded = false
      const nextBounds = getBoundsForState(islandConfig, false, false)
      const targetOffset = calculateTargetOffsetForWidth(
        nextBounds.w,
        currentLiveOffsetX
      )
      if (targetOffset !== currentLiveOffsetX) {
        currentLiveOffsetX = targetOffset
        $hiddenPillOffsetXStore = targetOffset
      }
      bounds.currentOSBounds = { ...nextBounds }
      islandAnim = formatIslandAnim(0.54)
      bounds.startTrackingTransition(islandNode, scaleAnimMs(550), false)
      resetHideTimer()
      return
    }
    const nextBounds = getBoundsForState(islandConfig, expanded, false)
    bounds.currentOSBounds = { ...nextBounds }
    islandAnim = formatIslandAnim(0.56)
    bounds.startTrackingTransition(islandNode, scaleAnimMs(570), false)
  }

  // Navigation, Show/Hide & Drag Gestures
  function navigateTo(
    page: Component,
    pageConfig: IslandConfig,
    expand: boolean = false,
    isBackNav: boolean = false
  ) {
    const visKey = PAGE_VISIBILITY_KEY_BY_COMPONENT.get(page)
    if (visKey && $pageVisibilityStore[visKey] === false) {
      return
    }
    if (expand && page === Notification) {
      if ($activeOverlayStore === 'notifications') {
        closeOverlay()
        return
      }
      openOverlay('notifications', {
        tab: 'notifications',
        collapseOnClose: !expanded && activePage === Notification
      })
      return
    }
    if ($activeOverlayStore !== null) {
      $activeOverlayStore = null
      collapseOnOverlayClose = false
    }
    if (page === HomePage && activePage === OnboardingPage) {
      hasCompletedOnboardingStore.set(true)
      try {
        localStorage.setItem(
          'vinta_has_completed_onboarding',
          JSON.stringify(true)
        )
      } catch {}
      syncSettingsToDisk(true)
    } else if (
      !$hasCompletedOnboardingStore &&
      page !== OnboardingPage &&
      page !== HomePage
    ) {
      return
    }

    if (!isBackNav && activePage && activePage !== page && expanded) {
      navHistory.push({ page: activePage as Component, config: islandConfig })
      if (navHistory.length > 20) {
        navHistory.shift()
      }
      navForwardHistory = []
    }

    gestures.finishSettling()
    if (!expand && (gestures.isDragging || gestures.isInertia)) {
      finishDragGesture()
    }

    if (page !== Notification) {
      wasHiddenBeforeNotif = false
    }

    bounds.stopTrackingTransition()
    bounds.cancelScheduledTrimMemory()
    isPageDormant = false

    if (isHidden) {
      wasExpandedBeforeHide = false
      finishDragGesture()
      isHidden = false
      bounds.notifyHidden(false)
    }
    if (activePage !== page && expanded === expand) {
      triggerBlink()
    }
    const expandedChanged = expanded !== expand
    if (expand) {
      lastPageBeforeMinimize = null
    }
    islandAnim = formatIslandAnim(expand ? 0.65 : 0.48)
    activePage = page
    islandConfig = pageConfig
    expanded = expand
    hideTrigger++

    const pageId = PAGE_ID_BY_COMPONENT.get(page) ?? 'home'
    $activePageIdStore = pageId
    try {
      Events.Emit('devtest-sync-page', { pageId })
    } catch {}

    const nextBounds = getBoundsForState(pageConfig, expand, false)
    const targetOffset = calculateTargetOffsetForWidth(
      nextBounds.w,
      currentLiveOffsetX
    )
    if (targetOffset !== currentLiveOffsetX) {
      currentLiveOffsetX = targetOffset
      $hiddenPillOffsetXStore = targetOffset
    }
    // Update currentOSBounds before startTrackingTransition so the transition union rect
    // expands immediately instead of leaving a click-through deadzone during the morph.
    bounds.currentOSBounds = { ...nextBounds }
    if (!expandedChanged) {
      bounds.syncPillBounds(islandNode, false, true)
      bounds.startTrackingTransition(
        islandNode,
        scaleAnimMs(expand ? 660 : 500),
        false,
        () => {
          if (!isGestureBusy()) {
            bounds.recoverRestingBounds(
              getBoundsForState(),
              clampedOffsetX,
              islandNode,
              isHidden
            )
            bounds.syncPillBounds(islandNode, isHidden, true)
          }
          Events.Emit('vinta:state-change', {
            expanded: expand,
            isHidden,
            page: pageId
          })
        }
      )
    }

    triggerGlow()
  }

  function goBack(): void {
    while (navHistory.length > 0) {
      const prev = navHistory.pop()
      if (prev && prev.page !== activePage) {
        if (activePage) {
          navForwardHistory.push({
            page: activePage as Component,
            config: islandConfig
          })
          if (navForwardHistory.length > 20) {
            navForwardHistory.shift()
          }
        }
        navigateTo(prev.page, prev.config, true, true)
        return
      }
    }
    openOverlay('apps')
  }

  function goForward(): void {
    while (navForwardHistory.length > 0) {
      const next = navForwardHistory.pop()
      if (next && next.page !== activePage) {
        if (activePage) {
          navHistory.push({
            page: activePage as Component,
            config: islandConfig
          })
          if (navHistory.length > 20) {
            navHistory.shift()
          }
        }
        navigateTo(next.page, next.config, true, true)
        return
      }
    }
  }

  let availableMinimalModes = $derived.by((): NavHistoryItem[] => [
    { page: HomePage, config: homeConfig },
    ...(isMediaActive && $pageVisibilityStore.media !== false
      ? [{ page: MediaPage, config: mediaConfig }]
      : []),
    ...(isTimerActive && $pageVisibilityStore.timer !== false
      ? [{ page: TimerPage, config: timerConfig }]
      : [])
  ])

  let activeMinimalModeIndex = $derived.by(() => {
    const idx = availableMinimalModes.findIndex((m) => m.page === activePage)
    return idx === -1 ? 0 : idx
  })

  function selectMinimalMode(index: number): void {
    if (!$minimalPillNavStore) return
    const target = availableMinimalModes[index]
    if (!target || target.page === activePage) return
    navigateTo(target.page, target.config, false, true)
  }

  function cycleMinimalMode(direction: 1 | -1): void {
    if (!$minimalPillNavStore) return
    const modes = availableMinimalModes
    if (modes.length <= 1) return
    const currentIdx = modes.findIndex((m) => m.page === activePage)
    const nextIdx =
      currentIdx === -1
        ? 0
        : (currentIdx + direction + modes.length) % modes.length
    const target = modes[nextIdx]
    navigateTo(target.page, target.config, false, true)
  }

  function showWidget() {
    clearHoverGrace()
    bounds.stopTrackingTransition()
    bounds.cancelScheduledTrimMemory()
    isPageDormant = false

    if (!isHidden) {
      resetHideTimer()
      return
    }

    if (typeof RequestMediaUpdate === 'function') {
      RequestMediaUpdate().catch(() => {})
    }
    finishDragGesture()
    const fallback = getFallbackPage()
    const hasPriorityFallback =
      !$hasCompletedOnboardingStore || fallback.page !== HomePage

    const shouldRestoreManualWorkspace =
      !wasHiddenBeforeNotif &&
      hideReason === 'manual' &&
      lastWorkspaceBeforeHide !== null &&
      !hasPriorityFallback

    const restoreExpanded = shouldRestoreManualWorkspace
      ? lastWorkspaceBeforeHide!.expanded
      : wasExpandedBeforeHide &&
        (!$hasCompletedOnboardingStore || activePage === OnboardingPage)

    if (shouldRestoreManualWorkspace && lastWorkspaceBeforeHide) {
      activePage = lastWorkspaceBeforeHide.page
      islandConfig = lastWorkspaceBeforeHide.config
      $activePageIdStore =
        PAGE_ID_BY_COMPONENT.get(lastWorkspaceBeforeHide.page) ?? 'home'
    } else if (activePage !== fallback.page) {
      activePage = fallback.page as Component
      islandConfig = fallback.config
      $activePageIdStore =
        PAGE_ID_BY_COMPONENT.get(fallback.page as Component) ?? 'home'
    }

    wasExpandedBeforeHide = false
    hideReason = null
    lastWorkspaceBeforeHide = null
    expanded = restoreExpanded

    islandAnim = formatIslandAnim(0.65)
    isHidden = false
    bounds.notifyHidden(false)
    const nextBounds = getBoundsForState(islandConfig, restoreExpanded, false)
    const targetOffset = calculateTargetOffsetForWidth(
      nextBounds.w,
      currentLiveOffsetX
    )
    if (targetOffset !== currentLiveOffsetX) {
      currentLiveOffsetX = targetOffset
      $hiddenPillOffsetXStore = targetOffset
    }
    bounds.startTrackingTransition(islandNode, scaleAnimMs(660), false)
    resetHideTimer()
  }

  function hideWidget(reason: 'manual' | 'auto' = 'manual') {
    if (isHidden) {
      return
    }
    wasHiddenBeforeNotif = false
    clearHoverGrace()
    clearTimeout(hideTimeout)
    isTimeoutActive = false
    isHovering = false
    finishDragGesture()

    hideReason = reason
    if (reason === 'manual' && activePage !== Notification) {
      lastWorkspaceBeforeHide = {
        page: activePage,
        config: islandConfig,
        expanded
      }
    } else {
      lastWorkspaceBeforeHide = null
    }

    wasExpandedBeforeHide = expanded
    const duration = wasExpandedBeforeHide ? 560 : 440
    islandAnim = formatIslandAnim(wasExpandedBeforeHide ? 0.56 : 0.44)

    isHidden = true
    bounds.startTrackingTransition(
      islandNode,
      scaleAnimMs(duration + 50),
      true,
      () => {
        if (!isHidden) return
        isPageDormant = true
        expanded = false
        const fallback = getFallbackPage()
        if (activePage !== fallback.page) {
          activePage = fallback.page as Component
          islandConfig = fallback.config
          $activePageIdStore =
            PAGE_ID_BY_COMPONENT.get(fallback.page as Component) ?? 'home'
        }
        bounds.notifyHidden(true)
        bounds.recoverRestingBounds(
          getBoundsForState(islandConfig, false, true),
          clampedOffsetX,
          islandNode,
          true
        )
        Events.Emit('vinta:state-change', {
          expanded: false,
          isHidden: true,
          dormant: true
        })
      }
    )
  }

  function finishDragGesture() {
    if (liveGlideOffsetX !== null) {
      currentLiveOffsetX = liveGlideOffsetX
      liveGlideOffsetX = null
    }
    const wasInRunway = isGestureBusy()
    gestures.finishDrag(undefined, () => {
      const baseCenter = displayLayout.virtualLeft + displayLayout.primaryCenter
      const dpr = getWindowDpr()
      const targetMon =
        getMonitorForOffset(
          currentLiveOffsetX,
          displayLayout.monitors,
          baseCenter,
          dpr
        ) || activeMonitor
      const monAllowed = computeAllowedOffsets(
        currentIslandW * effectiveUiScale,
        targetMon,
        baseCenter,
        activeLeftSatelliteFootprint,
        activeRightSatelliteFootprint,
        dpr
      )
      const resting = Math.max(
        monAllowed.min,
        Math.min(monAllowed.max, currentLiveOffsetX)
      )
      const delta = Math.abs(resting - currentLiveOffsetX)
      const needsSettle = delta > 2
      currentLiveOffsetX = resting
      $hiddenPillOffsetXStore = resting
      if (displayLayout.currentMonitor?.id !== targetMon.id) {
        displayLayout = {
          ...displayLayout,
          currentMonitor: targetMon
        }
        $displayLayoutStore = displayLayout
      }
      Events.Emit('cancel-fullscreen-relocate')
      const target = getBoundsForState()

      if (wasInRunway) {
        if (!needsSettle) {
          if (islandWrapperNode) {
            islandWrapperNode.style.transform = `translateX(${resting}px)`
          }
          gestures.finishSettling()
          bounds.cancelPendingTransition()
          bounds.recoverRestingBounds(target, resting, islandNode, isHidden)
        } else {
          gestures.isSettling = true
          gestures.isTrackRegionActive = true
          bounds.settleRunwayBounds(
            target,
            resting,
            islandWrapperNode,
            islandNode,
            () => {
              gestures.finishSettling()
              bounds.recoverRestingBounds(target, resting, islandNode, isHidden)
            }
          )
        }
      } else {
        bounds.syncBounds(target, resting, islandNode, false, isHidden)
        requestAnimationFrame(() =>
          bounds.syncPillBounds(islandNode, isHidden, true)
        )
      }
    })
  }

  async function handleExpand() {
    if (expanded) return
    if (gestures.isDragging || gestures.isInertia) finishDragGesture()
    if (activePage === Notification) {
      openOverlay('notifications', {
        tab: 'notifications',
        collapseOnClose: true
      })
      return
    }
    if (lastPageBeforeMinimize) {
      const target = lastPageBeforeMinimize
      lastPageBeforeMinimize = null
      navigateTo(target.page, target.config, true)
      return
    }
    if (isHidden) {
      isHidden = false
      bounds.notifyHidden(false)
    }
    const nextBounds = getBoundsForState(islandConfig, true, false)
    const targetOffset = calculateTargetOffsetForWidth(
      nextBounds.w,
      currentLiveOffsetX
    )
    if (targetOffset !== currentLiveOffsetX) {
      currentLiveOffsetX = targetOffset
      $hiddenPillOffsetXStore = targetOffset
    }
    bounds.cancelScheduledTrimMemory()
    bounds.currentOSBounds = { ...nextBounds }
    islandAnim = formatIslandAnim(0.65)
    bounds.startTrackingTransition(islandNode, scaleAnimMs(660), false)
    expanded = true
  }

  function recoverBoundsIfIdle() {
    if (!isGestureBusy()) {
      bounds.recoverRestingBounds(
        getBoundsForState(),
        clampedOffsetX,
        islandNode,
        isHidden
      )
    }
  }

  /**
   * Hides the minimized notification banner back to the fallback page (or hidden pill).
   */
  function foldMinimizedNotification() {
    clearTimeout(hideTimeout)
    isTimeoutActive = false
    if (activePage === Notification && !expanded) {
      if (wasHiddenBeforeNotif) {
        wasHiddenBeforeNotif = false
        hideWidget('auto')
      } else {
        const fallback = getFallbackPage()
        navigateTo(fallback.page as Component, fallback.config, false)
      }
    }
  }

  setContext('navigate', navigateTo)
  setContext('goBack', goBack)
  setContext('hidePill', hideWidget)
  setContext('openOverlay', openOverlay)
  setContext('closeOverlay', closeOverlay)
  setContext('foldMinimizedNotification', foldMinimizedNotification)

  // Reactive Effects
  $effect(function handleDebugBoundsOverlayEffect() {
    const enabled = $debugBoundsOverlay
    if (typeof document !== 'undefined') {
      document.body.classList.toggle('debug-bounds-overlay', enabled)
    }
    if (enabled) {
      bounds.syncPillBounds(islandNode, isHidden, true)
    } else {
      debugHitRects.set([])
    }
  })

  $effect(function handleOnboardingSync() {
    if (!$hasCompletedOnboardingStore) {
      if (activePage !== OnboardingPage) {
        activePage = OnboardingPage
        islandConfig = onboardingConfig
        expanded = true
        isPageDormant = false
        isHidden = false
      }
    } else if (activePage === OnboardingPage) {
      activePage = HomePage
      islandConfig = homeConfig
      expanded = false
      $activePageIdStore = 'home'
    }
  })

  $effect(function handleExpandedTransitionEffect() {
    const isExp = expanded
    if (previousExpanded === undefined) {
      previousExpanded = isExp
      return
    }
    if (previousExpanded === isExp) return
    previousExpanded = isExp

    hideTooltip()
    gestures.finishSettling()

    if (isExp) {
      bounds.cancelScheduledTrimMemory()
    }
    bounds.currentOSBounds = { ...getBoundsForState() }
    bounds.syncPillBounds(islandNode, isHidden, true)
    bounds.startTrackingTransition(
      islandNode,
      scaleAnimMs(isExp ? 660 : 500),
      false,
      () => {
        if (!isGestureBusy()) {
          bounds.recoverRestingBounds(
            getBoundsForState(),
            clampedOffsetX,
            islandNode,
            isHidden
          )
          bounds.syncPillBounds(islandNode, isHidden, true)
        }
        Events.Emit('vinta:state-change', {
          expanded: isExp,
          isHidden,
          page: $activePageIdStore
        })
      }
    )
  })

  $effect(function handleStateChangeTrim() {
    void activePage
    const exp = expanded
    const hidden = isHidden
    const dormant = isPageDormant
    untrack(() => {
      Events.Emit('vinta:state-change', {
        expanded: exp,
        isHidden: hidden,
        dormant
      })
    })
  })

  $effect(function handleAutoHideSync() {
    void activePage
    void hideTrigger
    void isHovering
    void isSatelliteHovering
    void isHidden
    void expanded
    void shouldCurrentPageAutoHide
    void isMediaActive
    void $devPinnedStore
    void $autoHideDelayStore
    untrack(() => resetHideTimer())
  })

  $effect(function handleSmartEdgeOffsetAdjustment() {
    if (!gestures.isDragging && !gestures.isInertia) {
      let adjusted = false
      if (currentLiveOffsetX > allowedOffsets.max) {
        currentLiveOffsetX = allowedOffsets.max
        $hiddenPillOffsetXStore = currentLiveOffsetX
        adjusted = true
      } else if (currentLiveOffsetX < allowedOffsets.min) {
        currentLiveOffsetX = allowedOffsets.min
        $hiddenPillOffsetXStore = currentLiveOffsetX
        adjusted = true
      }
      if (adjusted && !gestures.isTrackRegionActive && !gestures.isSettling) {
        bounds.syncBounds(
          getBoundsForState(),
          currentLiveOffsetX,
          islandNode,
          false,
          isHidden
        )
      }
    }
  })

  $effect(function handleHiddenPillOffsetSync() {
    const val = $hiddenPillOffsetXStore
    if (!gestures.isDragging && !gestures.isInertia) {
      currentLiveOffsetX = val
    }
  })

  $effect(function handleSavedAlignmentSync() {
    if (!isDisplayLayoutReady) return
    const align = $hiddenPillPositionStore
    if (lastSyncedAlignment === null) {
      lastSyncedAlignment = align
      if (align !== 'center') {
        untrack(() => applyAlignment(align, activeMonitor, false))
      }
      return
    }
    if (lastSyncedAlignment !== align) {
      lastSyncedAlignment = align
      untrack(() =>
        applyAlignment(align, activeMonitor, activePage === OnboardingPage)
      )
    }
  })

  $effect(function handleIsHiddenSyncEffect() {
    $isIslandHiddenStore = isHidden
  })

  let wasRingingAlarm = false

  $effect(function handleRingingAlarmNavigation() {
    if (ringingAlarm) {
      wasRingingAlarm = true
      if (isHidden) showWidget()
      if (activePage !== TimerPage) {
        navigateTo(TimerPage, timerConfig, false)
      }
    } else if (wasRingingAlarm) {
      wasRingingAlarm = false
      if (!expanded && activePage === TimerPage && !isTimerActive) {
        const fallback = getFallbackPage()
        navigateTo(fallback.page as Component, fallback.config, false)
      }
    }
  })

  $effect(function syncOSBounds() {
    if (isGestureBusy()) return
    const target = getBoundsForState()
    bounds.syncBounds(target, clampedOffsetX, islandNode, false, isHidden)
  })

  $effect(function handleActiveThemeChange() {
    const currentTheme = $themeStore || 'dark-gold'
    applyThemeToDOM(currentTheme)
  })

  $effect(function handleUiScaleSyncEffect() {
    const scale = effectiveUiScale
    setCachedUiScale(scale)
    if (typeof document !== 'undefined') {
      document.documentElement.style.setProperty(
        '--vinta-ui-scale',
        String(scale)
      )
    }
    if (typeof SetUIScale === 'function') {
      void SetUIScale(scale).catch(() => {})
    }
    const rafId = requestAnimationFrame(() => {
      resyncAllSatellites()
      bounds.syncPillBounds(islandNode, isHidden, true)
    })
    return () => cancelAnimationFrame(rafId)
  })

  $effect(function handleAnimScaleSyncEffect() {
    if (typeof document !== 'undefined') {
      document.documentElement.style.setProperty(
        '--vinta-anim-scale',
        String($animScaleStore)
      )
    }
  })

  // Wails Event Subscriptions (Top-Level for Auto-Unsubscribe)
  function unwrapEventData<T = any>(ev: { data?: unknown } | any): T {
    const raw =
      ev?.data !== undefined
        ? Array.isArray(ev.data)
          ? ev.data[0]
          : ev.data
        : ev
    return (Array.isArray(raw) ? raw[0] : (raw?.data ?? raw)) as T
  }

  // DevTest: Navigation, Theme & Debug Overlays
  Events.On('devtest-navigate', (ev) => {
    const data = unwrapEventData<{ mode?: string; expand?: boolean }>(ev)
    if (!data?.mode) return

    const expand = Boolean(data.expand)
    if (
      !expand &&
      (data.mode === 'fileshelf' ||
        data.mode === 'notes' ||
        data.mode === 'apps' ||
        data.mode === 'settings')
    ) {
      const fallback = getFallbackPage()
      $devPinnedStore = false
      navigateTo(fallback.page as Component, fallback.config, false)
      return
    }

    if (data.mode === 'apps' && expand) {
      $hasCompletedOnboardingStore = true
      hasCompletedOnboardingStore.set(true)
      $devPinnedStore = true
      openOverlay('apps')
      return
    }

    const match = PAGE_MAPPINGS[data.mode]
    if (match) {
      $hasCompletedOnboardingStore = true
      hasCompletedOnboardingStore.set(true)
      $devPinnedStore = true
      navigateTo(match.page, match.config, expand)
    }
  })

  Events.On('devtest-pin', (ev) => {
    const data = unwrapEventData<{ pinned?: boolean }>(ev)
    if (typeof data?.pinned === 'boolean') {
      $devPinnedStore = data.pinned
    }
  })

  Events.On('devtest-theme', (ev) => {
    const data = ev?.data as { theme?: string }
    if (data?.theme) {
      $themeStore = data.theme
    }
  })

  Events.On('devtest-reload-css', async (ev) => {
    const data = ev?.data as {
      theme?: string
      mode?: string
      expand?: boolean
      pinned?: boolean
    }
    const targetTheme = data?.theme || $themeStore || 'dark-gold'
    await refreshStylesheetsAndTheme(targetTheme)
    try {
      sessionStorage.setItem(
        'vinta_devtest_reload_state',
        JSON.stringify({
          mode: data?.mode || $activePageIdStore || 'home',
          expand: typeof data?.expand === 'boolean' ? data.expand : expanded,
          pinned:
            typeof data?.pinned === 'boolean' ? data.pinned : $devPinnedStore
        })
      )
    } catch {}
    window.location.reload()
  })

  Events.On('devtest-bounds-overlay', (ev) => {
    const data = ev?.data as { show?: boolean }
    if (typeof data?.show === 'boolean') {
      $debugBoundsOverlay = data.show
      document.body.classList.toggle('debug-bounds-overlay', data.show)
    }
  })

  Events.On('devtest-logs', (ev) => {
    const data = ev?.data as { enabled?: boolean }
    if (typeof data?.enabled === 'boolean') {
      $debugLogs = data.enabled
    }
  })

  Events.On('devtest-class-inspector', (ev) => {
    const data = ev?.data as { enabled?: boolean }
    if (typeof data?.enabled === 'boolean') {
      $debugClassInspector = data.enabled
    }
  })

  // DevTest: Hardware, Weather & Clock Simulation
  Events.On('devtest-battery', (ev) => {
    const data = ev?.data as { isSimulating?: boolean; data?: BatteryData }
    if (typeof data?.isSimulating === 'boolean') {
      isSimulatingBatteryStore.set(data.isSimulating)
      if (data.data) batteryDataStore.set(data.data)
    }
  })

  Events.On('devtest-wireless', (ev) => {
    const data = ev?.data as { isSimulating?: boolean; data?: WirelessData }
    if (typeof data?.isSimulating === 'boolean') {
      isSimulatingWirelessStore.set(data.isSimulating)
      if (data.data) wirelessDataStore.set(data.data)
    }
  })

  Events.On('devtest-weather', (ev) => {
    const data = ev?.data as {
      location?: WeatherLocation
      unit?: TemperatureUnit
      timezone?: string
      simulateOffline?: boolean
    }
    if (data?.location) weatherLocationStore.set(data.location)
    if (data?.unit) weatherUnitStore.set(data.unit)
    if (data?.timezone) timezoneStore.set(data.timezone)
    if (typeof data?.simulateOffline === 'boolean') {
      simulateOfflineStore.set(data.simulateOffline)
    }
  })

  Events.On('devtest-weather-mock', (ev) => {
    const data = ev?.data as { mock?: any }
    simulateWeatherStore.set(data?.mock ?? null)
  })

  Events.On('devtest-clock', (ev) => {
    const data = unwrapEventData<{ time?: number | string }>(ev)
    if (data?.time) {
      const d = new Date(data.time)
      if (!isNaN(d.getTime())) {
        simulatedClockStore.set(d)
        return
      }
    }
    simulatedClockStore.set(null)
  })

  // DevTest: Media, Timer, FileShelf & Notifications
  Events.On('devtest-trigger-ringing-alarm', (ev) => {
    const data = unwrapEventData<{ label?: string; time?: string }>(ev)
    try {
      SendMediaControl('pause')
    } catch {}
    globalMediaStore.update((m) => ({ ...m, isPlaying: false }))
    timerAppStore.update((s) => ({
      ...s,
      ringingAlarm: {
        id: 'showcase-alarm',
        alarmId: 'mock_alarm_1',
        label: data?.label || '16:00 Launch Review',
        time: data?.time || '16:00',
        days: [],
        repeat: 'once',
        triggeredAt: Date.now()
      }
    }))
    startAlarmRingingChime(get(alarmVolumeStore), get(alarmSoundPresetStore))
  })

  Events.On('devtest-dismiss-alarm', () => {
    stopAlarmRingingChime()
    dismissRingingAlarm()
  })

  Events.On('devtest-timer-state', (ev) => {
    const data = unwrapEventData<any>(ev) || {}
    if (data.activeTab) {
      timerAppStore.update((s) => ({ ...s, activeTab: data.activeTab }))
    }
    if (data.newAlarm) {
      addAlarm(
        data.newAlarm.time,
        data.newAlarm.label,
        data.newAlarm.repeat || 'once',
        data.newAlarm.days || []
      )
    }
  })

  Events.On('devtest-media-state', (ev) => {
    const data = unwrapEventData<any>(ev) || {}
    globalMediaStore.update((m) => ({ ...m, ...data }))
  })

  Events.On('devtest-mock-fileshelf', (ev) => {
    const data = unwrapEventData<{ singleFile?: boolean }>(ev) || {}
    const now = Date.now()
    const pdfItem = {
      path: 'C:\\Projects\\proposal_final.pdf',
      name: 'proposal_final.pdf',
      size: 2450000,
      extension: 'pdf',
      isDir: false,
      category: 'document' as const,
      addedAt: now
    }
    const items = data.singleFile
      ? [pdfItem]
      : [
          pdfItem,
          {
            path: 'C:\\Projects\\hero_render_4k.png',
            name: 'hero_render_4k.png',
            size: 8900000,
            extension: 'png',
            isDir: false,
            category: 'image' as const,
            addedAt: now
          }
        ]
    fileShelfStore.update((s) => ({ ...s, items }))
  })

  Events.On('devtest-clear-fileshelf', () => {
    clearFileShelf()
  })

  Events.On('devtest-file-drop-hold', (ev) => {
    const data = ev?.data as { active?: boolean; progress?: number }
    Events.Emit('devtest:file-hold', data)
  })

  Events.On('devtest-clear-notifications', () => {
    notifData.set([])
    try {
      localStorage.removeItem('vinta_notifications')
    } catch {}
    if (typeof SaveNotifications === 'function') {
      SaveNotifications('[]').catch(() => {})
    }
  })

  Events.On('devtest-cleanup', () => {
    simulatedClockStore.set(null)
    cleanShowcaseAlarms()
    calendarStore.update((s) => ({
      ...s,
      events: s.events.filter(
        (e) =>
          !e.title.toLowerCase().includes('showcase') &&
          !e.title.toLowerCase().includes('launch') &&
          !e.title.toLowerCase().includes('vinta') &&
          !e.title.toLowerCase().includes('demo')
      )
    }))
    timerAppStore.update((s) => ({
      ...s,
      ringingAlarm: null,
      focus: {
        ...s.focus,
        isRunning: false,
        timeRemaining: 0
      }
    }))
    fileShelfStore.update((s) => ({ ...s, items: [] }))
    try {
      localStorage.removeItem('vinta_file_shelf_paths')
    } catch {}
    notifData.set([])
    try {
      localStorage.removeItem('vinta_notifications')
    } catch {}
    if (typeof SaveNotifications === 'function') {
      SaveNotifications('[]').catch(() => {})
    }
    stopAlarmRingingChime()
  })

  // Mount & Window Lifecycle
  onMount(() => {
    const disableGlobalContextMenu = (e: MouseEvent) => e.preventDefault()
    const disableDefaultBrowserDrag = (e: DragEvent) => {
      const target = e.target as HTMLElement | null
      if (!target || target.closest('[draggable="true"]')) return
      if (
        target.tagName === 'IMG' ||
        target.tagName === 'SVG' ||
        target.tagName === 'A' ||
        target.closest('img, svg, a')
      ) {
        e.preventDefault()
      }
    }
    const disableMiddleClickScroll = (e: MouseEvent) => {
      if (e.button !== 1) return
      const target = e.target as HTMLElement | null
      if (target?.closest('[data-allow-middle-scroll]')) return
      e.preventDefault()
    }
    const disableBrowserShortcuts = (e: KeyboardEvent) => {
      if (e.defaultPrevented) return
      const target = e.target as HTMLElement | null
      if (target?.closest('[data-allow-browser-shortcut]')) return
      const mod = e.ctrlKey || e.metaKey
      const key = e.key.toLowerCase()
      if (
        e.key === 'F5' ||
        e.key === 'F3' ||
        (mod &&
          (key === 'p' ||
            key === 's' ||
            key === 'u' ||
            key === 'r' ||
            key === 'g' ||
            key === '=' ||
            key === '+' ||
            key === '-' ||
            key === '0'))
      ) {
        e.preventDefault()
      }
    }
    window.addEventListener('contextmenu', disableGlobalContextMenu)
    window.addEventListener('dragstart', disableDefaultBrowserDrag, true)
    window.addEventListener('mousedown', disableMiddleClickScroll, true)
    window.addEventListener('keydown', disableBrowserShortcuts)

    $hiddenPillOffsetXStore = 0
    currentLiveOffsetX = 0
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        const b = getBoundsForState()
        bounds.syncBounds(b, 0, islandNode, false, isHidden)
        bounds.syncPillBounds(islandNode, isHidden, true)
      })
    })

    const initSyncTimer1 = window.setTimeout(() => {
      bounds.syncPillBounds(islandNode, isHidden, true)
      resyncAllSatellites()
    }, 120)

    const initSyncTimer2 = window.setTimeout(() => {
      bounds.syncPillBounds(islandNode, isHidden, true)
      resyncAllSatellites()
    }, 320)

    const handleOverlayChange = (ev: unknown) => {
      const detail = unwrapEventData<
        | { open: boolean; x?: number; y?: number; w?: number; h?: number }
        | undefined
      >(ev)
      if (!detail?.open) {
        extraDropdownH = 0
        extraDropdownW = 0
        return
      }
      const { x = 0, y = 0, w = 0, h = 0 } = detail
      const margin = 8
      extraDropdownW = Math.max(0, x + w - window.innerWidth + margin)
      extraDropdownH = Math.max(0, y + h - window.innerHeight + margin)
    }

    const handleQuit = () => {
      if (isQuitting) return
      isQuitting = true
      if ($notifSoundStore) {
        playNotifChime($notifVolumeStore * 0.4)
      }
      window.setTimeout(() => {
        Quit().catch(() => {})
      }, 120)
    }

    const handleResyncBounds = () => {
      bounds.syncPillBounds(islandNode, isHidden)
      resyncAllSatellites()
    }

    const handleApplyAlignment = (ev: unknown) => {
      const data = unwrapEventData<{
        alignment?: HiddenPillPosition
        monitorId?: number | string
        animate?: boolean
      }>(ev)
      const alignment = data?.alignment || $hiddenPillPositionStore || 'center'
      const targetMon =
        data?.monitorId !== undefined
          ? displayLayout.monitors?.find(
              (m) => String(m.id) === String(data.monitorId)
            ) || activeMonitor
          : activeMonitor
      applyAlignment(alignment, targetMon, data?.animate !== false)
    }

    const handleSwitchMonitor = (ev: unknown) => {
      const data = unwrapEventData<{
        monitorId?: number | string
        alignment?: HiddenPillPosition
      }>(ev)
      if (data?.monitorId === undefined) return
      const targetMon = displayLayout.monitors?.find(
        (m) => String(m.id) === String(data.monitorId)
      )
      if (!targetMon) return
      const alignment = data.alignment || $hiddenPillPositionStore || 'center'
      applyAlignment(alignment, targetMon, true)
    }

    const refreshDisplay = async () => {
      try {
        const layout = await GetDisplayLayout()
        if (layout && layout.virtualWidth > 0) {
          displayLayout = layout
          $displayLayoutStore = layout
          isDisplayLayoutReady = true
          const clamped = Math.max(
            allowedOffsets.min,
            Math.min(allowedOffsets.max, currentLiveOffsetX)
          )
          if (clamped !== currentLiveOffsetX) {
            currentLiveOffsetX = clamped
            $hiddenPillOffsetXStore = clamped
          }
          bounds.syncBounds(
            getBoundsForState(),
            currentLiveOffsetX,
            islandNode,
            false,
            isHidden
          )
          resyncAllSatellites()
          requestAnimationFrame(() => {
            bounds.syncPillBounds(islandNode, isHidden, true)
            resyncAllSatellites()
          })
        }
      } catch {}
    }
    refreshDisplay()

    const handleResize = () => {
      if (typeof window !== 'undefined' && window.devicePixelRatio > 0) {
        cachedWindowDpr = window.devicePixelRatio
      }
      refreshDisplay()
      bounds.syncPillBounds(islandNode, isHidden, true)
      resyncAllSatellites()
      requestAnimationFrame(() => {
        bounds.syncPillBounds(islandNode, isHidden, true)
        resyncAllSatellites()
      })
    }

    const handleGlobalDragFailsafe = (e?: Event) => {
      if (e?.type === 'blur') {
        if (
          typeof document !== 'undefined' &&
          !document.hidden &&
          document.hasFocus()
        ) {
          return
        }
        if (gestures.isDragging) finishDragGesture()
        return
      }
      if (e?.type === 'pointercancel') {
        if (e instanceof PointerEvent && e.buttons === 1) return
        if (gestures.isDragging) finishDragGesture()
        return
      }
      if (gestures.isDragging) finishDragGesture()
    }

    const matchesAccelerator = (e: KeyboardEvent, accel: string): boolean => {
      const trimmed = accel.trim()
      if (!trimmed) return false
      const parts = trimmed.split('+').map((p) => p.trim().toUpperCase())
      const keyPart = parts.pop()
      if (!keyPart) return false
      const needCtrl = parts.includes('CTRL') || parts.includes('CONTROL')
      const needAlt = parts.includes('ALT')
      const needShift = parts.includes('SHIFT')
      const needMeta = parts.includes('SUPER') || parts.includes('META')
      if (
        (e.ctrlKey || e.metaKey) !== (needCtrl || needMeta) ||
        e.altKey !== needAlt ||
        e.shiftKey !== needShift
      ) {
        return false
      }
      const pressed =
        e.key === ' '
          ? 'SPACE'
          : e.key.length === 1
            ? e.key.toUpperCase()
            : e.key.toUpperCase()
      return pressed === keyPart
    }

    const handleWindowKeydownFailsafe = (e: KeyboardEvent) => {
      if (e.defaultPrevented) return
      if (matchesAccelerator(e, $appsLauncherHotkeyStore)) {
        e.preventDefault()
        if (isHidden) showWidget()
        if ($activeOverlayStore === 'apps') {
          $appsOverlayTabStore = 'island'
          Events.Emit('vinta:focus-apps-search')
        } else {
          openOverlay('apps', { appsTab: 'island' })
        }
        return
      }
      if (e.altKey && !e.ctrlKey && !e.metaKey && e.key === 'ArrowLeft') {
        if (expanded && !isHidden && $activeOverlayStore === null) {
          e.preventDefault()
          goBack()
        }
        return
      }
      if (e.altKey && !e.ctrlKey && !e.metaKey && e.key === 'ArrowRight') {
        if (expanded && !isHidden && $activeOverlayStore === null) {
          e.preventDefault()
          goForward()
        }
        return
      }
      if (
        e.altKey &&
        !e.ctrlKey &&
        !e.metaKey &&
        e.key >= '1' &&
        e.key <= '9'
      ) {
        e.preventDefault()
        Events.Emit('vinta:dock-jump', { index: Number(e.key) - 1 })
        return
      }
      if (e.key === 'Escape') {
        if (document.querySelector('.ctx-menu, .context-menu')) {
          return
        }
        if (gestures.isDragging || gestures.isInertia) {
          finishDragGesture()
          return
        }
        if ($activeOverlayStore !== null) {
          closeOverlay()
          return
        }
        if (expanded && !isHidden) {
          const fallback = getFallbackPage()
          if (activePage !== fallback.page) {
            navigateTo(fallback.page as Component, fallback.config, true)
          } else {
            expanded = false
            const nextBounds = getBoundsForState(islandConfig, false, false)
            const targetOffset = calculateTargetOffsetForWidth(
              nextBounds.w,
              currentLiveOffsetX
            )
            if (targetOffset !== currentLiveOffsetX) {
              currentLiveOffsetX = targetOffset
              $hiddenPillOffsetXStore = targetOffset
            }
            bounds.syncBounds(
              nextBounds,
              targetOffset,
              islandNode,
              false,
              false
            )
            resetHideTimer()
          }
        }
      }
    }

    const handleWindowFocus = () => {
      recoverBoundsIfIdle()
    }

    const handleHotkeyToggle = () => {
      if (!$hasCompletedOnboardingStore || activePage === OnboardingPage) {
        if (isHidden) {
          showWidget()
          FocusWindow().catch(() => {})
        } else {
          hideWidget()
        }
        return
      }
      if (expanded && !isHidden) {
        const fallback = getFallbackPage()
        if (activePage !== fallback.page) {
          activePage = fallback.page as Component
          islandConfig = fallback.config
          $activePageIdStore = fallback.page === HomePage ? 'home' : 'media'
        }
        hideWidget()
      } else {
        const fallback = getFallbackPage()
        navigateTo(fallback.page as Component, fallback.config, true)
        FocusWindow().catch(() => {})
      }
    }

    const handleQuickNotesHotkey = () => {
      if (
        !$hasCompletedOnboardingStore ||
        activePage === OnboardingPage ||
        $pageVisibilityStore.notes === false
      ) {
        return
      }
      if (activePage === NotesPage && expanded && !isHidden) {
        const fallback = getFallbackPage()
        navigateTo(fallback.page as Component, fallback.config, false)
      } else {
        navigateTo(NotesPage, notesConfig, true)
        FocusWindow().catch(() => {})
      }
    }

    const handleDesktopAppsHotkey = () => {
      if (!$hasCompletedOnboardingStore || activePage === OnboardingPage) {
        return
      }
      if (
        expanded &&
        !isHidden &&
        $activeOverlayStore === 'apps' &&
        $appsOverlayTabStore === 'desktop'
      ) {
        closeOverlay()
        return
      }
      if (isHidden) {
        showWidget()
      }
      openOverlay('apps', { appsTab: 'desktop' })
      FocusWindow().catch(() => {})
    }

    const handleModeSwitchHotkey = () => {
      if (isHidden) {
        showWidget()
        FocusWindow().catch(() => {})
        return
      }
      if (expanded) {
        expanded = false
        const fallback = getFallbackPage()
        if (activePage !== fallback.page) {
          activePage = fallback.page as Component
          islandConfig = fallback.config
          $activePageIdStore =
            PAGE_ID_BY_COMPONENT.get(fallback.page as Component) ?? 'home'
        }
        const nextBounds = getBoundsForState(islandConfig, false, false)
        const targetOffset = calculateTargetOffsetForWidth(
          nextBounds.w,
          currentLiveOffsetX
        )
        if (targetOffset !== currentLiveOffsetX) {
          currentLiveOffsetX = targetOffset
          $hiddenPillOffsetXStore = targetOffset
        }
        bounds.syncBounds(nextBounds, targetOffset, islandNode, false, false)
        resetHideTimer()
      } else {
        const fallback = getFallbackPage()
        navigateTo(fallback.page as Component, fallback.config, true)
        FocusWindow().catch(() => {})
      }
    }

    const unsubOverlay = Events.OnGlobal('vinta:overlay', handleOverlayChange)
    const unsubQuit = Events.OnGlobal('vinta:quit', handleQuit)
    const unsubResyncBounds = Events.OnGlobal(
      'vinta:resync-bounds',
      handleResyncBounds
    )
    const unsubApplyAlignment = Events.OnGlobal(
      'vinta:apply-alignment',
      handleApplyAlignment
    )
    const unsubSwitchMonitor = Events.OnGlobal(
      'vinta:switch-monitor',
      handleSwitchMonitor
    )
    const unsubClickOutside = Events.OnGlobal(
      'vinta:click-outside',
      handleOutsideClick
    )
    const handleWindowMouseUp = (e: MouseEvent) => {
      if (!expanded || isHidden || $activeOverlayStore !== null) return
      if (e.button === 3) {
        e.preventDefault()
        goBack()
      } else if (e.button === 4) {
        e.preventDefault()
        goForward()
      }
    }

    window.addEventListener('resize', handleResize)
    window.addEventListener('blur', handleGlobalDragFailsafe)
    window.addEventListener('pointercancel', handleGlobalDragFailsafe)
    window.addEventListener('keydown', handleWindowKeydownFailsafe)
    window.addEventListener('mouseup', handleWindowMouseUp)
    window.addEventListener('focus', handleWindowFocus)

    const stopIdleReconciler = bounds.startIdleReconciler(
      () => islandNode,
      () => getBoundsForState(),
      () => isHidden
    )

    // Event-driven working-set trim via $lib/events with idle-only delays to avoid page-fault spikes.
    const unsubStateTrim = Events.OnGlobal('vinta:state-change', () => {
      if (expanded && !isHidden) {
        bounds.cancelScheduledTrimMemory()
      } else {
        bounds.scheduleTrimMemory(isHidden ? 20000 : 180000)
      }
    })
    const unsubCollapseIsland = Events.OnGlobal(
      'vinta:collapse-island',
      collapseForOutsideClick
    )

    const cleanupEvents = initIslandEvents({
      showWidget,
      hideWidget,
      navigateTo,
      triggerGlow,
      getIsHidden: () => isHidden,
      getIsExpanded: () => expanded,
      getActivePage: () => activePage,
      getIsPageDormant: () => isPageDormant,
      onHideTrigger: () => {
        hideTrigger++
      },
      onMonitorChanged: (mon) => {
        displayLayout = {
          ...displayLayout,
          currentMonitor: mon
        }
      },
      onRefreshDisplay: refreshDisplay,
      onRelocateOffset: (offset) => {
        currentLiveOffsetX = offset
        $hiddenPillOffsetXStore = offset
        const baseCenter =
          displayLayout.virtualLeft + displayLayout.primaryCenter
        const targetMon = getMonitorForOffset(
          offset,
          displayLayout.monitors,
          baseCenter,
          getWindowDpr()
        )
        if (targetMon && displayLayout.currentMonitor?.id !== targetMon.id) {
          displayLayout = {
            ...displayLayout,
            currentMonitor: targetMon
          }
          $displayLayoutStore = displayLayout
        }
        bounds.syncBounds(
          getBoundsForState(),
          offset,
          islandNode,
          false,
          isHidden
        )
        requestAnimationFrame(() =>
          bounds.syncPillBounds(islandNode, isHidden, true)
        )
        bounds.startLiveTracking(islandNode, 400)
      },
      onNotificationWake: () => {
        wasHiddenBeforeNotif = isHidden
      },
      onHotkeyToggle: handleHotkeyToggle,
      onQuickNotesHotkey: handleQuickNotesHotkey,
      onModeSwitchHotkey: handleModeSwitchHotkey,
      onDesktopAppsHotkey: handleDesktopAppsHotkey
    })

    try {
      const savedDevReload = sessionStorage.getItem(
        'vinta_devtest_reload_state'
      )
      if (savedDevReload) {
        sessionStorage.removeItem('vinta_devtest_reload_state')
        const parsed = JSON.parse(savedDevReload) as {
          mode?: string
          expand?: boolean
          pinned?: boolean
        }
        if (typeof parsed.pinned === 'boolean') {
          $devPinnedStore = parsed.pinned
        }
        if (parsed.mode && PAGE_MAPPINGS[parsed.mode]) {
          const match = PAGE_MAPPINGS[parsed.mode]
          navigateTo(match.page, match.config, Boolean(parsed.expand))
        }
      }
    } catch {}

    return () => {
      clearTimeout(initSyncTimer1)
      clearTimeout(initSyncTimer2)
      stopIdleReconciler()
      unsubStateTrim()
      finishDragGesture()
      cleanupEvents()
      bounds.cleanup()
      gestures.cleanup()
      simulatedClockStore.set(null)
      clearHoverGrace()
      clearTimeout(glowTimeout)
      clearTimeout(hideTimeout)
      window.removeEventListener('contextmenu', disableGlobalContextMenu)
      window.removeEventListener('dragstart', disableDefaultBrowserDrag, true)
      window.removeEventListener('mousedown', disableMiddleClickScroll, true)
      window.removeEventListener('keydown', disableBrowserShortcuts)
      unsubOverlay()
      unsubQuit()
      unsubResyncBounds()
      unsubApplyAlignment()
      unsubSwitchMonitor()
      unsubClickOutside()
      unsubCollapseIsland()
      clearClickOutsideBlur()
      window.removeEventListener('resize', handleResize)
      window.removeEventListener('blur', handleGlobalDragFailsafe)
      window.removeEventListener('pointercancel', handleGlobalDragFailsafe)
      window.removeEventListener('keydown', handleWindowKeydownFailsafe)
      window.removeEventListener('mouseup', handleWindowMouseUp)
      window.removeEventListener('focus', handleWindowFocus)
    }
  })
</script>

<div
  bind:this={islandContainerNode}
  class="island-container"
  role="application"
  onfocusin={(e: FocusEvent) => {
    const t = e.target as HTMLElement
    if (
      t &&
      (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.isContentEditable)
    ) {
      FocusWindow().catch(() => {})
    }
  }}
  onpointerdown={() => {
    FocusWindow().catch(() => {})
  }}
  style="position: absolute; left: {displayLayout.primaryCenter /
    getWindowDpr()}px; top: {Math.max(
    0,
    (activeMonitor.top - displayLayout.virtualTop) / getWindowDpr()
  )}px; transform: translateX(-50%);"
>
  <div
    bind:this={islandWrapperNode}
    class="island-wrapper"
    ontransitionend={(e) => {
      if (e.target === islandWrapperNode) {
        recoverBoundsIfIdle()
      }
    }}
    ontransitioncancel={(e) => {
      if (e.target === islandWrapperNode) {
        recoverBoundsIfIdle()
      }
    }}
    style="
      pointer-events: {isQuitting ? 'none' : 'auto'};
      transform: translateX({clampedOffsetX}px);
      transition: {gestures.isDragging || gestures.isInertia
      ? 'none'
      : islandAnim};
    "
  >
    <div class="island-scale-box" style="--vinta-ui-scale: {effectiveUiScale};">
      <MainIsland
        bind:islandNode
        {activePage}
        {expanded}
        {isHidden}
        {isQuitting}
        {isTransitionGlow}
        {isBlinking}
        {isPageDormant}
        {isDockVisible}
        {isTimeoutActive}
        {shouldCurrentPageAutoHide}
        {isMediaActive}
        {isTimerActive}
        {hideTrigger}
        {islandConfig}
        {currentMinimalW}
        {currentExpandedH}
        activeOverlay={$activeOverlayStore}
        onCloseOverlay={closeOverlay}
        {hiddenBounds}
        {activeOpacity}
        {glowOpacity}
        {islandAnim}
        activeMonitorWidth={activeMonitor.width}
        {gestures}
        {virtualMinOffset}
        {virtualMaxOffset}
        {monitorSnapOffsets}
        {currentLiveOffsetX}
        {wasExpandedBeforeHide}
        onStartDragRunway={() => {
          const { h, r } = getBoundsForState()
          bounds.currentOSBounds = { w: -1, h: Math.max(h, 200), r }
          bounds.captureDragBaseline(islandNode, currentLiveOffsetX)
        }}
        onStartInertia={(start, target) => {
          bounds.syncGlideCorridor(islandNode, isHidden, start, target)
        }}
        onGlideStep={(live) => {
          liveGlideOffsetX = live
          // Apply transform directly during glide to avoid Svelte reactive updates every frame.
          if (islandWrapperNode) {
            islandWrapperNode.style.transform = `translateX(${live}px)`
          }
          bounds.syncDragOffset(live)
        }}
        onUpdateOffset={(next) => {
          liveGlideOffsetX = null
          currentLiveOffsetX = next
          if (islandWrapperNode) {
            islandWrapperNode.style.transform = `translateX(${next}px)`
          }
          if (gestures.isDragging || gestures.isInertia) {
            bounds.syncDragOffset(next)
          }
        }}
        onFinishDrag={finishDragGesture}
        onExpand={handleExpand}
        onShowWidget={showWidget}
        onHideWidget={hideWidget}
        onMouseEnter={handleMouseEnter}
        onMouseLeave={handleMouseLeave}
        onWindowBlur={handleWindowBlur}
        onRecoverBounds={recoverBoundsIfIdle}
        onAnimationDone={recoverBoundsIfIdle}
        onCycleMinimalMode={cycleMinimalMode}
        minimalModesCount={availableMinimalModes.length}
        {activeMinimalModeIndex}
        onSelectMinimalMode={selectMinimalMode}
        canGoBack={navHistory.length > 0}
        onGoBack={goBack}
      />

      {#if !isQuitting && !isHidden}
        <NotificationSatellite
          active={!isQuitting &&
            !isHidden &&
            activePage !== OnboardingPage &&
            $hasCompletedOnboardingStore}
          primaryCenter={displayLayout.primaryCenter / getWindowDpr()}
          {clampedOffsetX}
          monitorLeft={(activeMonitor.left - displayLayout.virtualLeft) /
            getWindowDpr()}
          activeMonitorWidth={activeMonitor.width / getWindowDpr()}
          islandWidth={currentIslandW}
          {expanded}
          minimalHeight={islandConfig.minimal.h}
          uiScale={effectiveUiScale}
        />
        <ControlsSatellite
          {activePage}
          {expanded}
          expandedHeight={currentExpandedH}
          expandedWidth={currentIslandW}
          activeMonitorWidth={activeMonitor.width / getWindowDpr()}
          monitorLeft={(activeMonitor.left - displayLayout.virtualLeft) /
            getWindowDpr()}
          primaryCenter={displayLayout.primaryCenter / getWindowDpr()}
          {clampedOffsetX}
          uiScale={effectiveUiScale}
          active={!isQuitting && !isHidden}
          onmouseenter={handleSatelliteMouseEnter}
          onmouseleave={handleSatelliteMouseLeave}
        />
      {/if}
    </div>
  </div>
</div>

<CustomTooltip />
{#if $debugBoundsOverlay}
  <div class="debug-bounds-layer" aria-hidden="true">
    {#each $debugHitRects as r, i (i)}
      {@const dpr = getWindowDpr()}
      <div
        class="debug-hit-rect"
        style="left: {r.left / dpr}px; top: {r.top / dpr}px; width: {r.width /
          dpr}px; height: {r.height / dpr}px;"
      >
        <span class="debug-hit-label">HIT {r.width}×{r.height}</span>
      </div>
    {/each}
  </div>
{/if}
{#if $debugClassInspector}
  {#await import('./devtest/ClassInspectorOverlay.svelte') then { default: ClassInspectorOverlay }}
    <ClassInspectorOverlay />
  {/await}
{/if}
<VirtualCursor
  primaryCenter={displayLayout.primaryCenter}
  {clampedOffsetX}
  monitorTop={Math.max(0, activeMonitor.top - displayLayout.virtualTop)}
  monitorWidth={activeMonitor.width}
/>

<style src="./App.css"></style>
