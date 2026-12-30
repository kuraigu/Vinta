<!--
  @component App
  @description Root application container. Initializes theme variables, loads user
  settings, binds global keyboard shortcuts (Esc to collapse, hotkeys to toggle pages),
  and coordinates layout between the main island capsule and floating satellite widgets.
-->
<script lang="ts">
  import { onMount, setContext, untrack, type Component } from 'svelte'
  import { get } from 'svelte/store'
  import { Info, Pin } from 'lucide-svelte'
  import {
    FocusWindow,
    IsTestMode,
    RequestMediaUpdate,
    SetUIScale
  } from '../bindings/Vinta/backend/app.js'
  import type {
    DisplayLayout,
    MonitorInfo
  } from '../bindings/Vinta/backend/models.js'
  import { gameModeFpsStore } from './stores/gameModeFps'
  import { Events } from '$lib/events'

  // Pages & Configs
  import Notification, {
    config as notifConfig
  } from './components/Notification.svelte'
  import HomePage, { config as homeConfig } from './pages/HomePage.svelte'
  import MediaPage, { config as mediaConfig } from './pages/MediaPage.svelte'
  import TimerPage, { config as timerConfig } from './pages/TimerPage.svelte'
  import DevHubPage, { config as devHubConfig } from './pages/DevHubPage.svelte'
  import FileShelfPage from './pages/FileShelfPage.svelte'
  import WebAppPage from './pages/WebAppPage.svelte'
  import {
    PAGE_MAPPINGS,
    PAGE_ID_BY_COMPONENT,
    PAGE_VISIBILITY_KEY_BY_COMPONENT,
    loadPageEntry,
    pageRegistryRevision
  } from './controllers/pageRegistry'
  import { mountIslandLifecycle } from './controllers/islandLifecycle'
  import { createNotificationPopupController } from './controllers/notificationPopup'
  import { registerDevTestBridge } from './controllers/devTestBridge'

  // Components & Overlays
  import MainIsland from './components/MainIsland.svelte'
  import ControlsSatellite from './components/ControlsSatellite.svelte'
  import NotificationSatellite from './components/NotificationSatellite.svelte'
  import OmniSearchSatellite from './components/OmniSearchSatellite.svelte'
  import CapturePreviewSatellite from './components/CapturePreviewSatellite.svelte'
  import AlarmSatellite from './components/AlarmSatellite.svelte'
  import CustomTooltip from './components/CustomTooltip.svelte'

  // Services & Utils
  import { AppControls, getFallbackPage } from './utils/navigation'
  import { WindowBoundsManager } from './services/windowBounds'
  import {
    IslandGestureController,
    computeAllowedOffsets,
    computeAllowedYRange,
    computeMonitorSnapOffsets,
    getMonitorForOffset
  } from './services/islandGestures'
  import { applyThemeToDOM } from './themes/engine'

  // Stores
  import {
    aiAgentHooksStore,
    devHubActiveTabStore,
    githubStatusStore,
    initAIAgentHooksListener,
    initAutoCloudBackupScheduler
  } from './stores/devIntegrationsStore'
  import {
    satellitesStore,
    getActiveSatelliteFootprint,
    resyncAllSatellites
  } from './stores/satellites'
  import {
    pushBanner,
    dismissBanner,
    clearBannersByVariant
  } from './stores/bannerStore'
  import { hideTooltip, setCachedUiScale } from './stores/tooltip'
  import {
    debugBoundsOverlay,
    debugClassInspector,
    debugHitRects
  } from './stores/debugFlags'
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
    effectiveLowSpecStore,
    gameModeAutoHideMinimalStore,
    gameModeAutoSwitchPageStore,
    gameModeEnabledStore,
    gameModeHideVintaStore,
    gameModeMinimalStatsStore,
    gameModeShowFpsMinimalStore,
    gamingStateStore,
    getMonitorScaleKey,
    getMonitorBasePhysicalScale,
    getMaxScaleForMonitor,
    hiddenPillOffsetXStore,
    hiddenPillPositionStore,
    type HiddenPillPosition,
    isUndockedStore,
    undockedPositionStore,
    isIslandHiddenStore,
    isWebAppViewportOpenStore,
    glowIntensityStore,
    reduceTransparencyStore,
    strongFocusRingsStore,
    globalMediaStore,
    ISLAND_WIDTH_TIERS,
    WEBAPP_SIZE_PRESETS,
    webAppSizePresetStore,
    OVERLAY_DIMENSIONS,
    type IslandConfig,
    homeWidgetsVisibilityStore,
    pageVisibilityStore,
    minimalPillNavStore,
    minimalUpdateIndicatorStore,
    hasCompletedOnboardingStore,
    syncSettingsToDisk,
    homeMeasuredHeightStore,
    calculateHomeMinimalWidth,
    calculateHomeExpandedHeight,
    notifData,
    updateInfoStore,
    updateLifecycleStatusStore,
    batteryDataStore,
    devPinnedStore,
    activePageIdStore,
    activeOverlayStore,
    skipOverlayAnimationStore,
    appsOverlayTabStore,
    clickOutsideMinimizeStore,
    expandOnLastPageStore,
    resumeBannerEnabledStore,
    autoPinBannerEnabledStore,
    pinnedHintBannerEnabledStore,
    overlayPinnedStore,
    tStore,
    overlayPinOverrideStore,
    authSignInActiveStore,
    screenPickActiveStore,
    notificationsOverlayTabStore,
    feedbackOverlayKindStore,
    type OverlayPageId,
    type AppsOverlayTab,
    type NotificationsOverlayTab,
    type FeedbackOverlayKind,
    isMediaDrawerOpenStore,
    timerAppStore,
    isAnyTimerRunning,
    displayLayoutStore
  } from './store'
  import {
    isSplitCapablePageId,
    splitSecondaryPageIdStore
  } from './stores/splitView'

  // Subsystem Managers & Static Maps
  const bounds = new WindowBoundsManager()
  const gestures = new IslandGestureController()
  const HOVER_GRACE_MS = 250

  // DOM References
  let islandContainerNode = $state<HTMLDivElement | null>(null)
  let islandWrapperNode = $state<HTMLDivElement | null>(null)
  let islandNode = $state<HTMLDivElement | null>(null)

  const onboardingConfig: IslandConfig = {
    minimal: { w: 320, h: 36, r: 18 },
    expanded: {
      w: ISLAND_WIDTH_TIERS.wide,
      h: 495,
      r: 30,
      minH: 440,
      maxH: 520
    },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
  let onboardingComponent = $state<Component | null>(null)
  let isOnboardingLoading = false

  function ensureOnboardingLoaded(): void {
    if (onboardingComponent || isOnboardingLoading) return
    isOnboardingLoading = true
    void import('./pages/OnboardingPage.svelte')
      .then((mod) => {
        onboardingComponent = mod.default
      })
      .finally(() => {
        isOnboardingLoading = false
      })
  }

  // Core Island State & Dynamic Routing
  let activePage = $state<Component>(HomePage)
  let islandConfig = $state<IslandConfig>(
    $hasCompletedOnboardingStore ? homeConfig : onboardingConfig
  )
  let expanded = $state(!$hasCompletedOnboardingStore)
  let isOnboardingActive = $derived(
    (onboardingComponent !== null && activePage === onboardingComponent) ||
      !$hasCompletedOnboardingStore
  )
  let isDockVisible = $derived(expanded && !isOnboardingActive)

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
    const scale = $effectiveLowSpecStore ? 0 : $animScaleStore
    if (scale <= 0) return '0s linear'
    return `${+(baseSec * scale).toFixed(3)}s ${easing}`
  }

  function scaleAnimMs(baseMs: number): number {
    const scale = $effectiveLowSpecStore ? 0 : $animScaleStore
    return scale <= 0 ? 0 : Math.round(baseMs * scale)
  }

  function syncLowSpecRootAttr() {
    if (typeof document === 'undefined') return
    if ($effectiveLowSpecStore) {
      document.documentElement.dataset.lowSpec = 'true'
    } else {
      delete document.documentElement.dataset.lowSpec
    }
  }
  $effect(syncLowSpecRootAttr)

  function syncReduceTransparencyAttr() {
    if ($reduceTransparencyStore) {
      document.documentElement.dataset.reduceTransparency = 'true'
    } else {
      delete document.documentElement.dataset.reduceTransparency
    }
  }
  $effect(syncReduceTransparencyAttr)

  function syncStrongFocusAttr() {
    if ($strongFocusRingsStore) {
      document.documentElement.dataset.strongFocus = 'true'
    } else {
      delete document.documentElement.dataset.strongFocus
    }
  }
  $effect(syncStrongFocusAttr)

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
  let resumeBannerTarget = $state<{
    page: Component
    config: IslandConfig
    id: string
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
      workLeft: 0,
      workTop: 0,
      workWidth: 1920,
      workHeight: 1080,
      isPrimary: true,
      isPortrait: false,
      dpiScale: 1.0
    },
    monitors: []
  })

  let currentLiveOffsetX = $state(0)
  let currentLiveOffsetY = $state(0)
  let liveGlideOffsetX: number | null = null
  let liveGlideOffsetY: number | null = null
  let isDockSettling = $state(false)
  let isDockSnapReady = $state(false)
  let isDockNearTop = $state(false)
  let dockSettleTimeout: number | undefined
  let isDisplayLayoutReady = $state(false)
  let lastSyncedAlignment: HiddenPillPosition | null = null
  let hasRestoredUndockedPos = false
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
        workLeft: 0,
        workTop: 0,
        workWidth: 1920,
        workHeight: 1080,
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
    const rawScale = clampedCustom * (basePhysical / windowDpr)
    return Math.round(rawScale * 1000) / 1000
  })

  let hiddenBounds = $derived(
    $autoHideDisplayStore === 'clock'
      ? { w: 128, h: 28, r: 14 }
      : { w: 112, h: 13, r: 6.5 }
  )

  const MINIMAL_MODE_INDICATOR_W = 28
  const MINIMAL_UPDATE_INDICATOR_W = 28

  let hasBattery = $derived($batteryDataStore.hasBattery)
  let hasMinimalModeIndicator = $derived(
    $activePageIdStore !== 'gamemode' &&
      (($gameModeEnabledStore && $gamingStateStore.active) ||
        $effectiveLowSpecStore)
  )
  let hasMinimalUpdateIndicator = $derived(
    $minimalUpdateIndicatorStore &&
      ($updateLifecycleStatusStore === 'ready' ||
        Boolean($updateInfoStore?.updateAvailable))
  )

  let gameModeMinimalW = $derived.by(() => {
    const stats = $gameModeMinimalStatsStore
    const isActive = $gameModeEnabledStore && $gamingStateStore.active
    if (!isActive) return islandConfig.minimal.w
    let width = 52
    if (
      stats.fps &&
      $gameModeShowFpsMinimalStore &&
      $gameModeFpsStore.available &&
      $gameModeFpsStore.fps > 0
    ) {
      width += 76
    }
    if (stats.cpu) width += 72
    if (stats.gpu) width += 72
    if (stats.ram) width += 72
    return Math.max(islandConfig.minimal.w, width)
  })

  let currentMinimalW = $derived(
    (activePage === HomePage
      ? calculateHomeMinimalWidth($homeWidgetsVisibilityStore, hasBattery)
      : $activePageIdStore === 'gamemode'
        ? gameModeMinimalW
        : islandConfig.minimal.w) +
      (hasMinimalModeIndicator ? MINIMAL_MODE_INDICATOR_W : 0) +
      (hasMinimalUpdateIndicator ? MINIMAL_UPDATE_INDICATOR_W : 0)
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

  let activeSplitSecondaryEntry = $derived.by(() => {
    void $pageRegistryRevision
    const splitId = $splitSecondaryPageIdStore
    if (!expanded || isHidden || $activeOverlayStore !== null || !splitId) {
      return undefined
    }
    const entry = PAGE_MAPPINGS[splitId]
    const activeId = activePage
      ? PAGE_ID_BY_COMPONENT.get(activePage as Component)
      : undefined
    if (
      !entry ||
      entry.config === islandConfig ||
      !isSplitCapablePageId(activeId)
    ) {
      return undefined
    }
    return entry
  })

  function ensureSplitSecondaryLoaded() {
    const splitId = $splitSecondaryPageIdStore
    if (!expanded || isHidden || $activeOverlayStore !== null || !splitId) {
      return
    }
    if (!PAGE_MAPPINGS[splitId]) {
      void loadPageEntry(splitId)
    }
  }
  $effect(ensureSplitSecondaryLoaded)

  let webAppExpandedBounds = $derived.by(() => {
    const preset =
      WEBAPP_SIZE_PRESETS[$webAppSizePresetStore] ??
      WEBAPP_SIZE_PRESETS.portrait
    const dpr = activeMonitor.dpiScale || 1
    const scale = effectiveUiScale || 1
    const splitReserve = activeSplitSecondaryEntry
      ? activeSplitSecondaryEntry.config.expanded.w + 1
      : 0
    const maxLogicalW = activeMonitor.width
      ? Math.max(
          340,
          Math.floor((activeMonitor.width / dpr - 32) / scale) - splitReserve
        )
      : preset.w
    const maxLogicalH = activeMonitor.height
      ? Math.max(320, Math.floor((activeMonitor.height / dpr - 72) / scale))
      : preset.h
    return {
      w: Math.min(preset.w, maxLogicalW),
      h: Math.min(preset.h, maxLogicalH)
    }
  })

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
        : activePage === WebAppPage
          ? webAppExpandedBounds.h
          : activePage === MediaPage && $isMediaDrawerOpenStore
            ? 335
            : islandConfig.expanded.h
    if ($activeOverlayStore !== null) return OVERLAY_DIMENSIONS.h
    return activeSplitSecondaryEntry
      ? Math.max(baseH, activeSplitSecondaryEntry.config.expanded.h)
      : baseH
  })

  let currentIslandW = $derived.by(() => {
    if (isHidden) return hiddenBounds.w
    const maxMonW = activeMonitor.width ? activeMonitor.width - 24 : 1920
    if (!expanded) {
      return Math.min(currentMinimalW, maxMonW)
    }
    if ($activeOverlayStore !== null) {
      return Math.min(OVERLAY_DIMENSIONS.w, maxMonW)
    }
    const baseW =
      activePage === WebAppPage
        ? webAppExpandedBounds.w
        : islandConfig.expanded.w
    const totalW = activeSplitSecondaryEntry
      ? baseW + 1 + activeSplitSecondaryEntry.config.expanded.w
      : baseW
    return Math.min(totalW, maxMonW)
  })

  let scaledIslandW = $derived(Math.round(currentIslandW * effectiveUiScale))
  let scaledIslandH = $derived(
    Math.round(
      (expanded ? currentExpandedH : islandConfig.minimal.h) * effectiveUiScale
    )
  )

  let virtualMaxY = $derived.by(() =>
    Math.max(
      0,
      Math.floor(
        displayLayout.virtualHeight / getWindowDpr() - scaledIslandH - 12
      )
    )
  )

  let allowedYRange = $derived.by(() =>
    computeAllowedYRange(scaledIslandH, activeMonitor, getWindowDpr())
  )

  let clampedOffsetY = $derived.by(() => {
    if (!$isUndockedStore) return 0
    if (gestures.isDragging || gestures.isInertia) {
      return currentLiveOffsetY
    }
    return Math.max(
      allowedYRange.min,
      Math.min(allowedYRange.max, currentLiveOffsetY)
    )
  })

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
    if (!$isUndockedStore && Math.abs(currentLiveOffsetX) < 3) return 0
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
        : 0.38
  )

  let activeOpacity = $derived(
    $reduceTransparencyStore
      ? 1.0
      : isHidden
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
  bounds.getLiveOffsetY = () => clampedOffsetY
  bounds.getUiScale = () => effectiveUiScale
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
    const isTargetOnboarding =
      config === onboardingConfig ||
      (config === islandConfig && isOnboardingActive)

    const effectiveConfig =
      !isExp &&
      !isHid &&
      !isTargetHome &&
      !isTargetMedia &&
      !isTargetNotif &&
      !isTargetOnboarding
        ? getFallbackPage().config
        : config

    const isEffectiveHome =
      effectiveConfig === homeConfig ||
      (effectiveConfig === islandConfig && activePage === HomePage)
    const isEffectiveWebApp =
      effectiveConfig === islandConfig && activePage === WebAppPage

    const rawBaseW = isHid
      ? hiddenBounds.w
      : isExp
        ? isEffectiveWebApp
          ? webAppExpandedBounds.w
          : effectiveConfig.expanded.w
        : (isEffectiveHome
            ? calculateHomeMinimalWidth($homeWidgetsVisibilityStore, hasBattery)
            : $activePageIdStore === 'gamemode'
              ? gameModeMinimalW
              : effectiveConfig.minimal.w) +
          (hasMinimalModeIndicator ? MINIMAL_MODE_INDICATOR_W : 0) +
          (hasMinimalUpdateIndicator ? MINIMAL_UPDATE_INDICATOR_W : 0)

    const splitSecondaryId = $splitSecondaryPageIdStore
    void $pageRegistryRevision
    const splitSecondaryEntry =
      !isHid && isExp && $activeOverlayStore === null && splitSecondaryId
        ? PAGE_MAPPINGS[splitSecondaryId]
        : undefined
    const isValidSplit =
      Boolean(splitSecondaryEntry) &&
      splitSecondaryEntry!.config !== effectiveConfig &&
      isSplitCapablePageId(
        PAGE_ID_BY_COMPONENT.get(activePage as Component)
      )

    const baseW = isValidSplit
      ? rawBaseW + 1 + splitSecondaryEntry!.config.expanded.w
      : !isHid && isExp && $activeOverlayStore !== null
        ? OVERLAY_DIMENSIONS.w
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
          : isEffectiveWebApp
            ? webAppExpandedBounds.h
            : effectiveConfig.expanded.h
        : effectiveConfig.minimal.h

    const baseH = isValidSplit
      ? Math.max(rawBaseH, splitSecondaryEntry!.config.expanded.h)
      : !isHid && isExp && $activeOverlayStore !== null
        ? OVERLAY_DIMENSIONS.h
        : rawBaseH

    const maxMonW = activeMonitor?.width ? activeMonitor.width - 24 : 1920
    const boundedBaseW = isHid ? baseW : Math.min(baseW, maxMonW)
    const w = boundedBaseW + extraDropdownW
    const h = baseH + extraDropdownH
    const r = isHid
      ? hiddenBounds.r
      : isExp
        ? $activeOverlayStore !== null
          ? OVERLAY_DIMENSIONS.r
          : effectiveConfig.expanded.r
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
    if (isOnboardingActive) return false
    if (activePage === Notification) return true
    if (activePage === HomePage) return $homeAutoHideStore
    if (activePage === MediaPage) {
      return !isMediaActive ? true : $mediaAutoHideStore
    }
    if (activePage === TimerPage) {
      return !isTimerActive
    }
    if (
      $activePageIdStore === 'gamemode' &&
      $gameModeEnabledStore &&
      $gamingStateStore.active
    ) {
      return $gameModeAutoHideMinimalStore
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

  function triggerDockSettle() {
    clearTimeout(dockSettleTimeout)
    isDockSettling = true
    dockSettleTimeout = window.setTimeout(() => {
      isDockSettling = false
      if ($isWebAppViewportOpenStore && !gestures.isDragging) {
        Events.Emit('vinta:webapp-drag-state', { dragging: false })
      }
    }, scaleAnimMs(500))
    triggerGlow()
  }

  function undockIsland(initialY?: number) {
    if (isHidden) {
      showWidget()
    }
    clearTimeout(hideTimeout)
    isTimeoutActive = false
    if ($isWebAppViewportOpenStore) {
      Events.Emit('vinta:webapp-drag-state', { dragging: true })
    }
    $isUndockedStore = true
    const targetY =
      initialY ?? Math.max(allowedYRange.min, $undockedPositionStore.y || 20)
    currentLiveOffsetY = Math.max(
      allowedYRange.min,
      Math.min(allowedYRange.max, targetY)
    )
    $undockedPositionStore = { x: clampedOffsetX, y: currentLiveOffsetY }
    islandAnim = formatIslandAnim(0.38)
    triggerGlow()
    bounds.startTrackingTransition(
      islandNode,
      scaleAnimMs(420),
      false,
      undefined,
      0,
      currentLiveOffsetY
    )
  }

  function dockIsland(animate: boolean = true) {
    if (animate && $isWebAppViewportOpenStore) {
      Events.Emit('vinta:webapp-drag-state', { dragging: true })
    }
    $isUndockedStore = false
    currentLiveOffsetY = 0
    islandAnim = animate ? formatIslandAnim(0.45) : '0s linear'
    triggerDockSettle()
    bounds.startTrackingTransition(islandNode, scaleAnimMs(480), false)
    if (!animate && $isWebAppViewportOpenStore) {
      requestAnimationFrame(() => {
        Events.Emit('vinta:webapp-sync-bounds')
      })
    }
    resetHideTimer()
  }

  function toggleDock() {
    if ($isUndockedStore) {
      dockIsland(true)
    } else {
      undockIsland()
    }
  }

  function nudgeIslandPosition(dx: number, dy: number) {
    if (!$isUndockedStore && dy > 0) {
      undockIsland(Math.max(allowedYRange.min, dy))
      return
    }
    const nextX = Math.max(
      allowedOffsets.min,
      Math.min(allowedOffsets.max, currentLiveOffsetX + dx)
    )
    currentLiveOffsetX = nextX
    $hiddenPillOffsetXStore = nextX
    if ($isUndockedStore) {
      const nextY = Math.max(
        allowedYRange.min,
        Math.min(allowedYRange.max, currentLiveOffsetY + dy)
      )
      currentLiveOffsetY = nextY
      $undockedPositionStore = { x: nextX, y: nextY }
    }
    bounds.syncBounds(getBoundsForState(), nextX, islandNode, false, isHidden)
  }

  function resetHideTimer() {
    clearTimeout(hideTimeout)
    isTimeoutActive = false

    if (
      $isUndockedStore ||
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
        '.ctx-menu, .context-menu, .editor-modal, .drawer-panel, .vinta-drawer-panel, [role="menu"]'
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
      $expandOnLastPageStore &&
      expanded &&
      activePage &&
      activePage !== HomePage &&
      activePage !== Notification &&
      !isOnboardingActive
    ) {
      lastPageBeforeMinimize = {
        page: activePage,
        config: islandConfig
      }
    }
    AppControls.doMinimize(navigateTo, undefined, activePage)
  }

  const shownPinnedHintScopes: Record<string, true> = {}

  function maybeShowPinnedOutsideClickHint() {
    if (
      !$pinnedHintBannerEnabledStore ||
      !expanded ||
      isHidden ||
      isQuitting ||
      !$clickOutsideMinimizeStore ||
      !$overlayPinnedStore ||
      hasProtectedInteractionOpen()
    ) {
      return
    }
    const scope = currentPinScope
    if (shownPinnedHintScopes[scope]) {
      return
    }
    shownPinnedHintScopes[scope] = true
    const id = `pinned-outside-click-hint:${scope}`
    pushBanner({
      id,
      variant: 'pinned-hint',
      icon: Info,
      message: get(tStore)('banner.pinned_outside_click_hint'),
      actionLabel: get(tStore)('banner.do_not_remind'),
      onAction: () => {
        pinnedHintBannerEnabledStore.set(false)
        dismissBanner(id)
      }
    })
  }

  function handleOutsideClick() {
    clearClickOutsideBlur()
    isOmniSearchOpen = false
    if (
      !expanded ||
      isHidden ||
      isQuitting ||
      !$clickOutsideMinimizeStore ||
      $overlayPinnedStore ||
      $devPinnedStore ||
      hasProtectedInteractionOpen()
    ) {
      if ($overlayPinnedStore) {
        maybeShowPinnedOutsideClickHint()
      }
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
      $isWebAppViewportOpenStore ||
      hasProtectedInteractionOpen()
    ) {
      if ($overlayPinnedStore) {
        maybeShowPinnedOutsideClickHint()
      }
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
        $isWebAppViewportOpenStore ||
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
  let authPinScope: string | null = null
  let lastAutoPinKey: string | null = null

  /**
   * Computes and applies per-page and per-condition pin state:
   * - Manual pin/unpin applies strictly to the active page or overlay and persists
   *   across page navigation and minimize/expand cycles until explicitly unpinned.
   * - File Shelf auto-pins while expanded for drag-and-drop.
   * - External browser sign-in flows temporarily pin the originating page until done.
   */
  $effect(function syncOverlayPinState() {
    const scope = currentPinScope
    const authActive = $authSignInActiveStore
    const overrides = $overlayPinOverrideStore

    if (!expanded) {
      lastAutoPinKey = null
      clearBannersByVariant('auto-pin')
      if (!authActive) {
        authPinScope = null
      }
      if (get(overlayPinnedStore)) {
        overlayPinnedStore.set(false)
      }
      return
    }

    if (authActive && authPinScope === null) {
      authPinScope = scope
    } else if (!authActive && authPinScope !== null) {
      authPinScope = null
    }

    const isShelfAutoPin =
      activePage === FileShelfPage &&
      $activeOverlayStore === null &&
      $clickOutsideMinimizeStore
    const isWebAppAutoPin =
      activePage === WebAppPage &&
      $activeOverlayStore === null &&
      $clickOutsideMinimizeStore
    const isAuthAutoPin = authActive && authPinScope === scope
    const isScreenPickAutoPin =
      $screenPickActiveStore && $clickOutsideMinimizeStore

    const hasScopedOverride = Object.prototype.hasOwnProperty.call(
      overrides,
      scope
    )
    const nextPinned =
      isAuthAutoPin ||
      isScreenPickAutoPin ||
      (hasScopedOverride ? overrides[scope] : isShelfAutoPin || isWebAppAutoPin)

    if (get(overlayPinnedStore) !== nextPinned) {
      overlayPinnedStore.set(nextPinned)
    }

    const autoPinReason = isAuthAutoPin
      ? 'auth'
      : !hasScopedOverride && isShelfAutoPin
        ? 'shelf'
        : !hasScopedOverride && isWebAppAutoPin
          ? 'webapp'
          : null

    if (nextPinned && autoPinReason && $activeOverlayStore === null) {
      const nextKey = `${scope}:${autoPinReason}`
      if (lastAutoPinKey !== nextKey) {
        lastAutoPinKey = nextKey
        if ($autoPinBannerEnabledStore) {
          const messageKey =
            autoPinReason === 'auth'
              ? 'banner.auto_pinned_auth'
              : autoPinReason === 'shelf'
                ? 'banner.auto_pinned_shelf'
                : 'banner.auto_pinned_webapp'
          const bannerId = `auto-pin:${nextKey}`
          pushBanner({
            id: bannerId,
            variant: 'auto-pin',
            icon: Pin,
            message: get(tStore)(messageKey),
            actionLabel: get(tStore)('banner.do_not_remind'),
            onAction: () => {
              autoPinBannerEnabledStore.set(false)
              dismissBanner(bannerId)
            }
          })
        }
      }
    } else {
      lastAutoPinKey = null
      clearBannersByVariant('auto-pin')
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
      skipAnimation?: boolean
    }
  ) {
    if (!overlay) {
      closeOverlay()
      return
    }
    skipOverlayAnimationStore.set(Boolean(options?.skipAnimation))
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
    triggerBlink()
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
    islandAnim = formatIslandAnim(0.28, 'cubic-bezier(0.22, 1, 0.36, 1)')
    bounds.startTrackingTransition(islandNode, scaleAnimMs(300), false, () =>
      recoverBoundsIfIdle()
    )
    triggerGlow()
  }

  function closeOverlay() {
    if ($activeOverlayStore === null) return
    skipOverlayAnimationStore.set(false)
    triggerBlink()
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
      islandAnim = formatIslandAnim(0.24, 'cubic-bezier(0.22, 1, 0.36, 1)')
      bounds.startTrackingTransition(islandNode, scaleAnimMs(260), false)
      resetHideTimer()
      return
    }
    const nextBounds = getBoundsForState(islandConfig, expanded, false)
    bounds.currentOSBounds = { ...nextBounds }
    islandAnim = formatIslandAnim(0.24, 'cubic-bezier(0.22, 1, 0.36, 1)')
    bounds.startTrackingTransition(islandNode, scaleAnimMs(260), false)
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
        skipAnimation: !expanded && activePage === Notification
      })
      return
    }
    if ($activeOverlayStore !== null) {
      $activeOverlayStore = null
      collapseOnOverlayClose = false
    }
    if (page === HomePage && isOnboardingActive) {
      if (!$hasCompletedOnboardingStore && onboardingComponent) {
        page = onboardingComponent
        pageConfig = onboardingConfig
      } else {
        hasCompletedOnboardingStore.set(true)
        try {
          localStorage.setItem(
            'vinta_has_completed_onboarding',
            JSON.stringify(true)
          )
          localStorage.removeItem('vinta_onboarding_step')
        } catch {}
        syncSettingsToDisk(true)
      }
    } else if (
      !$hasCompletedOnboardingStore &&
      page !== onboardingComponent &&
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
    if (activePage !== page && expanded === expand && page !== Notification) {
      triggerBlink()
    }
    const expandedChanged = expanded !== expand
    if (expand) {
      lastPageBeforeMinimize = null
    } else if (
      $expandOnLastPageStore &&
      expanded &&
      activePage &&
      activePage !== HomePage &&
      activePage !== Notification &&
      !isOnboardingActive
    ) {
      lastPageBeforeMinimize = {
        page: activePage,
        config: islandConfig
      }
    }
    if (
      !$expandOnLastPageStore &&
      $resumeBannerEnabledStore &&
      expanded &&
      !expand &&
      activePage &&
      activePage !== HomePage &&
      !isOnboardingActive &&
      page !== activePage
    ) {
      const prevId = PAGE_ID_BY_COMPONENT.get(activePage as Component)
      if (prevId && PAGE_MAPPINGS[prevId]) {
        resumeBannerTarget = {
          page: activePage as Component,
          config: PAGE_MAPPINGS[prevId].config,
          id: prevId
        }
      }
    } else if (
      $expandOnLastPageStore ||
      (resumeBannerTarget && page === resumeBannerTarget.page) ||
      (expanded &&
        expand &&
        resumeBannerTarget &&
        page !== resumeBannerTarget.page)
    ) {
      resumeBannerTarget = null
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
    openOverlay('apps', { appsTab: 'island' })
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

  const hasActiveAgentSession = $derived.by(() => {
    const sessions = $aiAgentHooksStore?.sessions ?? []
    return sessions.some((s) => s.status !== 'completed')
  })

  let hasRecentlyCompletedAgent = $state(false)
  let hadActiveAgentForHold = false

  $effect(function handleAIAgentCompletionHold() {
    if (hasActiveAgentSession) {
      hadActiveAgentForHold = true
      hasRecentlyCompletedAgent = false
      return
    }
    const sessions = $aiAgentHooksStore?.sessions ?? []
    if (hadActiveAgentForHold && sessions.length > 0) {
      hadActiveAgentForHold = false
      hasRecentlyCompletedAgent = true
      const timer = setTimeout(() => {
        hasRecentlyCompletedAgent = false
      }, 12000)
      return () => clearTimeout(timer)
    }
    if (sessions.length === 0) {
      hadActiveAgentForHold = false
      hasRecentlyCompletedAgent = false
    }
  })

  const hasLiveAgentSession = $derived(
    hasActiveAgentSession || hasRecentlyCompletedAgent
  )

  type MinimalModeItem = NavHistoryItem & {
    modeId: string
    onSelect?: () => void
  }

  let availableMinimalModes = $derived.by((): MinimalModeItem[] => [
    { modeId: 'home', page: HomePage, config: homeConfig },
    ...(isMediaActive && $pageVisibilityStore.media !== false
      ? [{ modeId: 'media', page: MediaPage, config: mediaConfig }]
      : []),
    ...(isTimerActive && $pageVisibilityStore.timer !== false
      ? [{ modeId: 'timer', page: TimerPage, config: timerConfig }]
      : []),
    ...($gameModeEnabledStore && $gamingStateStore.active && PAGE_MAPPINGS.gamemode
      ? [
          {
            modeId: 'gamemode',
            page: PAGE_MAPPINGS.gamemode.page,
            config: PAGE_MAPPINGS.gamemode.config
          }
        ]
      : []),
    ...($pageVisibilityStore.devhub !== false && hasLiveAgentSession
      ? [
          {
            modeId: 'devhub-ai',
            page: DevHubPage,
            config: devHubConfig,
            onSelect: () => devHubActiveTabStore.set('ai')
          }
        ]
      : []),
    ...($pageVisibilityStore.devhub !== false && $githubStatusStore?.connected
      ? [
          {
            modeId: 'devhub-github',
            page: DevHubPage,
            config: devHubConfig,
            onSelect: () => devHubActiveTabStore.set('github')
          }
        ]
      : [])
  ])

  function isMinimalModeActive(mode: MinimalModeItem): boolean {
    if (mode.page === DevHubPage) {
      return (
        activePage === DevHubPage &&
        mode.modeId ===
          ($devHubActiveTabStore === 'ai' ? 'devhub-ai' : 'devhub-github')
      )
    }
    return mode.page === activePage
  }

  let activeMinimalModeIndex = $derived.by(() => {
    const idx = availableMinimalModes.findIndex(isMinimalModeActive)
    return idx === -1 ? 0 : idx
  })

  function selectMinimalMode(index: number): void {
    if (!$minimalPillNavStore) return
    const target = availableMinimalModes[index]
    if (!target || isMinimalModeActive(target)) return
    target.onSelect?.()
    if (target.page !== activePage) {
      navigateTo(target.page, target.config, false, true)
    }
  }

  function cycleMinimalMode(direction: 1 | -1): void {
    if (!$minimalPillNavStore) return
    const modes = availableMinimalModes
    if (modes.length <= 1) return
    const currentIdx = modes.findIndex(isMinimalModeActive)
    const nextIdx =
      currentIdx === -1
        ? 0
        : (currentIdx + direction + modes.length) % modes.length
    const target = modes[nextIdx]
    target.onSelect?.()
    if (target.page !== activePage) {
      navigateTo(target.page, target.config, false, true)
    }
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
        (!$hasCompletedOnboardingStore || isOnboardingActive)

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
    if (isHidden || $isUndockedStore) {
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

  function clearDragVisualFlags() {
    isDockSnapReady = false
    isDockNearTop = false
    if (!islandNode) return
    islandNode.classList.remove('is-undock-pulling', 'is-dock-snap-ready')
    islandNode.style.removeProperty('--undock-pull')
    islandNode.style.removeProperty('transform')
  }

  function finishDragGesture() {
    clearDragVisualFlags()
    if (liveGlideOffsetX !== null) {
      currentLiveOffsetX = liveGlideOffsetX
      liveGlideOffsetX = null
    }
    if (liveGlideOffsetY !== null) {
      currentLiveOffsetY = liveGlideOffsetY
      liveGlideOffsetY = null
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
      let restingY = 0
      let signedDeltaY = 0
      let deltaY = 0
      if ($isUndockedStore) {
        if (currentLiveOffsetY <= 4) {
          $isUndockedStore = false
          signedDeltaY = -currentLiveOffsetY
          deltaY = Math.abs(signedDeltaY)
          currentLiveOffsetY = 0
          triggerDockSettle()
        } else {
          const monYRange = computeAllowedYRange(scaledIslandH, targetMon, dpr)
          restingY = Math.max(
            monYRange.min,
            Math.min(monYRange.max, currentLiveOffsetY)
          )
          signedDeltaY = restingY - currentLiveOffsetY
          deltaY = Math.abs(signedDeltaY)
          currentLiveOffsetY = restingY
          $undockedPositionStore = { x: resting, y: restingY }
        }
      }
      const delta = Math.abs(resting - currentLiveOffsetX)
      const needsSettle = delta > 2 || deltaY > 2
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
            islandWrapperNode.style.transform = `translate3d(${resting}px, ${restingY}px, 0)`
          }
          gestures.finishSettling()
          bounds.cancelPendingTransition()
          bounds.recoverRestingBounds(target, resting, islandNode, isHidden)
          if ($isWebAppViewportOpenStore) {
            Events.Emit('vinta:webapp-drag-state', { dragging: false })
          }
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
              if ($isWebAppViewportOpenStore) {
                Events.Emit('vinta:webapp-drag-state', { dragging: false })
              }
            },
            scaleAnimMs(480),
            signedDeltaY
          )
        }
      } else {
        bounds.syncBounds(target, resting, islandNode, false, isHidden)
        requestAnimationFrame(() =>
          bounds.syncPillBounds(islandNode, isHidden, true)
        )
        if ($isWebAppViewportOpenStore) {
          Events.Emit('vinta:webapp-drag-state', { dragging: false })
        }
      }
    })
  }

  async function handleExpand() {
    if (expanded) return
    if (gestures.isDragging || gestures.isInertia) finishDragGesture()
    if (activePage === Notification) {
      openOverlay('notifications', {
        tab: 'notifications',
        skipAnimation: true
      })
      return
    }
    if ($expandOnLastPageStore && lastPageBeforeMinimize) {
      const target = lastPageBeforeMinimize
      lastPageBeforeMinimize = null
      navigateTo(target.page, target.config, true)
      return
    }
    if (!$expandOnLastPageStore && lastPageBeforeMinimize) {
      lastPageBeforeMinimize = null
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
    const offsetDeltaX = targetOffset - currentLiveOffsetX
    if (targetOffset !== currentLiveOffsetX) {
      currentLiveOffsetX = targetOffset
      $hiddenPillOffsetXStore = targetOffset
    }
    bounds.cancelScheduledTrimMemory()
    bounds.currentOSBounds = { ...nextBounds }
    islandAnim = formatIslandAnim(0.65)
    bounds.startTrackingTransition(
      islandNode,
      scaleAnimMs(660),
      false,
      undefined,
      offsetDeltaX
    )
    expanded = true
  }

  function recoverBoundsIfIdle() {
    if (isHidden && !isPageDormant) return
    if (!isGestureBusy()) {
      bounds.recoverRestingBounds(
        getBoundsForState(),
        clampedOffsetX,
        islandNode,
        isHidden
      )
      if ($isWebAppViewportOpenStore) {
        Events.Emit('vinta:webapp-sync-bounds')
      }
    }
  }

  const { foldMinimizedNotification } = createNotificationPopupController({
    getActivePage: () => activePage,
    getExpanded: () => expanded,
    getWasHiddenBeforeNotif: () => wasHiddenBeforeNotif,
    setWasHiddenBeforeNotif: (val) => {
      wasHiddenBeforeNotif = val
    },
    clearHideTimeout: () => {
      clearTimeout(hideTimeout)
      isTimeoutActive = false
    },
    hideWidget,
    navigateTo
  })

  setContext('navigate', navigateTo)
  setContext('goBack', goBack)
  setContext('hidePill', hideWidget)
  setContext('openOverlay', openOverlay)
  setContext('closeOverlay', closeOverlay)
  setContext('foldMinimizedNotification', foldMinimizedNotification)

  // Reactive Effects
  $effect(function handleHiddenBodyClassEffect() {
    if (typeof document !== 'undefined') {
      document.body.classList.toggle('vinta-hidden', isHidden)
    }
  })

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
      ensureOnboardingLoaded()
      $activePageIdStore = 'onboarding'
      if (onboardingComponent && activePage !== onboardingComponent) {
        activePage = onboardingComponent
        islandConfig = onboardingConfig
        expanded = true
        isPageDormant = false
        isHidden = false
      }
    } else if (
      onboardingComponent !== null &&
      activePage === onboardingComponent
    ) {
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
    if ($isUndockedStore && !hasRestoredUndockedPos) {
      hasRestoredUndockedPos = true
      const saved = $undockedPositionStore
      const baseCenter = displayLayout.virtualLeft + displayLayout.primaryCenter
      const dpr = getWindowDpr()
      const targetMon =
        getMonitorForOffset(saved.x, displayLayout.monitors, baseCenter, dpr) ||
        activeMonitor
      const monAllowed = computeAllowedOffsets(
        scaledIslandW,
        targetMon,
        baseCenter,
        activeLeftSatelliteFootprint,
        activeRightSatelliteFootprint,
        dpr
      )
      const monYRange = computeAllowedYRange(scaledIslandH, targetMon, dpr)
      currentLiveOffsetX = Math.max(
        monAllowed.min,
        Math.min(monAllowed.max, saved.x)
      )
      $hiddenPillOffsetXStore = currentLiveOffsetX
      currentLiveOffsetY = Math.max(
        monYRange.min,
        Math.min(monYRange.max, saved.y || 24)
      )
      lastSyncedAlignment = $hiddenPillPositionStore
      return
    }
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
        applyAlignment(align, activeMonitor, isOnboardingActive)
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
      if (!expanded && activePage !== TimerPage) {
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

  let wasLiveAgent = false

  $effect(function handleAIAgentMinimalNavigation() {
    if (hasLiveAgentSession) {
      if (!wasLiveAgent) {
        wasLiveAgent = true
        untrack(() => {
          if (isHidden) showWidget()
          if (
            !expanded &&
            activePage === HomePage &&
            $pageVisibilityStore.devhub !== false
          ) {
            devHubActiveTabStore.set('ai')
            navigateTo(DevHubPage, devHubConfig, false)
          }
        })
      }
    } else if (wasLiveAgent) {
      wasLiveAgent = false
      untrack(() => {
        if (
          !expanded &&
          activePage === DevHubPage &&
          $devHubActiveTabStore === 'ai'
        ) {
          const fallback = getFallbackPage()
          navigateTo(fallback.page as Component, fallback.config, false)
        }
      })
    }
  })

  $effect(function handleDisconnectedDevHubMinimal() {
    if (
      !expanded &&
      activePage === DevHubPage &&
      $devHubActiveTabStore === 'github' &&
      !$githubStatusStore?.connected
    ) {
      untrack(() => {
        const fallback = getFallbackPage()
        navigateTo(fallback.page as Component, fallback.config, false)
      })
    }
  })

  $effect(function syncOSBounds() {
    if (isGestureBusy()) return
    const target = getBoundsForState()
    bounds.syncBounds(target, clampedOffsetX, islandNode, false, isHidden)
    if (activePage === WebAppPage && $isWebAppViewportOpenStore) {
      Events.Emit('vinta:webapp-sync-bounds')
    }
  })

  let lastTrackedPreset: string | null = null
  $effect(function trackWebAppPresetResizeEffect() {
    const preset = $webAppSizePresetStore
    if (lastTrackedPreset === null) {
      lastTrackedPreset = preset
      return
    }
    if (lastTrackedPreset === preset) return
    lastTrackedPreset = preset
    if (expanded && !isHidden && activePage === WebAppPage && !isGestureBusy()) {
      const nextBounds = getBoundsForState(islandConfig, expanded, isHidden)
      const targetOffset = calculateTargetOffsetForWidth(
        nextBounds.w,
        currentLiveOffsetX
      )
      if (targetOffset !== currentLiveOffsetX) {
        currentLiveOffsetX = targetOffset
        $hiddenPillOffsetXStore = targetOffset
      }
      bounds.startTrackingTransition(islandNode, scaleAnimMs(340), false)
    }
  })

  const GAME_MODE_AUTO_SWITCH_DELAY_MS = 3000
  let autoSwitchedGameKey = ''
  let autoSwitchTimer: ReturnType<typeof setTimeout> | null = null

  $effect(function autoSwitchGameModePillEffect() {
    const active = $gameModeEnabledStore && $gamingStateStore.active
    const wantSwitch = $gameModeAutoSwitchPageStore && !$gameModeHideVintaStore
    const gameKey = active
      ? ($gamingStateStore.exeName || $gamingStateStore.appName || 'active')
      : ''

    if (autoSwitchTimer) {
      clearTimeout(autoSwitchTimer)
      autoSwitchTimer = null
    }

    if (active && wantSwitch && gameKey !== autoSwitchedGameKey) {
      autoSwitchTimer = setTimeout(() => {
        autoSwitchTimer = null
        const stillActive = $gameModeEnabledStore && $gamingStateStore.active
        const stillWant = $gameModeAutoSwitchPageStore && !$gameModeHideVintaStore
        if (!stillActive || !stillWant || expanded) return
        const gm = PAGE_MAPPINGS.gamemode
        if (gm && $activePageIdStore !== 'gamemode') {
          autoSwitchedGameKey = gameKey
          navigateTo(gm.page, gm.config, false)
        }
      }, GAME_MODE_AUTO_SWITCH_DELAY_MS)
    } else if (!active && autoSwitchedGameKey) {
      autoSwitchedGameKey = ''
      if ($activePageIdStore === 'gamemode' && !expanded) {
        navigateTo(HomePage, homeConfig, false)
      }
    }

    return () => {
      if (autoSwitchTimer) {
        clearTimeout(autoSwitchTimer)
        autoSwitchTimer = null
      }
    }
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

  // DevTest Bridge (compile-time excluded from production builds)
  if (__VINTA_DEVTEST__) {
    void import('./devtest/debugConfig')
    registerDevTestBridge({
      navigateTo,
      openOverlay,
      getExpanded: () => expanded
    })
  }

  let isTestMode = $state(false)
  let isOmniSearchOpen = $state(false)

  Events.On('vinta:toggle-omni-search', () => {
    if (
      !get(hasCompletedOnboardingStore) ||
      get(activePageIdStore) === 'onboarding'
    ) {
      return
    }
    isOmniSearchOpen = !isOmniSearchOpen
  })

  // Mount & Window Lifecycle
  function handleSplitBoundsEffect() {
    void $splitSecondaryPageIdStore
    if (!expanded || isHidden || !islandNode) return
    const nextBounds = getBoundsForState(islandConfig, expanded, isHidden)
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
    const raf = requestAnimationFrame(() => {
      if (islandNode) {
        bounds.syncPillBounds(islandNode, false, true)
      }
    })
    bounds.startTrackingTransition(
      islandNode,
      scaleAnimMs(560),
      false,
      () => {
        if (islandNode && !isGestureBusy()) {
          bounds.syncPillBounds(islandNode, false, true)
        }
      }
    )
    return () => cancelAnimationFrame(raf)
  }
  $effect(handleSplitBoundsEffect)

  onMount(() => {
    initAIAgentHooksListener()
    const stopAutoBackupScheduler = initAutoCloudBackupScheduler()
    IsTestMode()
      .then((enabled) => {
        isTestMode = Boolean(enabled)
      })
      .catch(() => {})
    const unmountLifecycle = mountIslandLifecycle({
      bounds,
      gestures,
      getIslandNode: () => islandNode,
      getBoundsForState: () => getBoundsForState(),
      getActivePage: () => activePage,
      setActivePage: (page, cfg) => {
        activePage = page
        islandConfig = cfg
      },
      getExpanded: () => expanded,
      setExpanded: (val) => {
        expanded = val
      },
      getIsHidden: () => isHidden,
      getIsPageDormant: () => isPageDormant,
      getIsQuitting: () => isQuitting,
      setIsQuitting: (val) => {
        isQuitting = val
      },
      getDisplayLayout: () => displayLayout,
      setDisplayLayout: (layout) => {
        displayLayout = layout
      },
      setIsDisplayLayoutReady: (ready) => {
        isDisplayLayoutReady = ready
      },
      getActiveMonitor: () => activeMonitor,
      getAllowedOffsets: () => allowedOffsets,
      getCurrentLiveOffsetX: () => currentLiveOffsetX,
      setCurrentLiveOffsetX: (offset) => {
        currentLiveOffsetX = offset
      },
      setExtraDropdownSize: (w, h) => {
        extraDropdownW = w
        extraDropdownH = h
      },
      setCachedWindowDpr: (dpr) => {
        cachedWindowDpr = dpr
      },
      getWindowDpr,
      incrementHideTrigger: () => {
        hideTrigger++
      },
      setWasHiddenBeforeNotif: (val) => {
        wasHiddenBeforeNotif = val
      },
      isGestureBusy,
      finishDragGesture,
      applyAlignment,
      showWidget,
      hideWidget,
      navigateTo,
      openOverlay,
      closeOverlay,
      goBack,
      goForward,
      collapseMinimal: () => {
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
        bounds.syncBounds(nextBounds, targetOffset, islandNode, false, false)
        resetHideTimer()
      },
      syncMinimalBounds: () => {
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
      },
      triggerGlow,
      handleOutsideClick,
      collapseForOutsideClick,
      recoverBoundsIfIdle,
      toggleOmniSearch: () => {
        isOmniSearchOpen = !isOmniSearchOpen
      },
      clearTimersOnUnmount: () => {
        clearHoverGrace()
        clearTimeout(glowTimeout)
        clearTimeout(hideTimeout)
        clearClickOutsideBlur()
      }
    })
    return () => {
      stopAutoBackupScheduler()
      unmountLifecycle()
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
  style="position: absolute; left: {Math.round(
    displayLayout.primaryCenter / getWindowDpr()
  )}px; top: {Math.round(
    Math.max(0, (activeMonitor.top - displayLayout.virtualTop) / getWindowDpr())
  )}px; transform: translateX(-50%);"
>
  {#if $isUndockedStore && isDockNearTop}
    <div
      class="dock-bezel-target"
      class:is-ready={isDockSnapReady}
      style="width: {currentIslandW}px; transform: translateX({clampedOffsetX}px);"
      aria-hidden="true"
    ></div>
  {/if}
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
      transform: {clampedOffsetX === 0 &&
      clampedOffsetY === 0 &&
      !gestures.isDragging &&
      !gestures.isInertia
        ? 'none'
        : `translate3d(${Math.round(clampedOffsetX)}px, ${Math.round(clampedOffsetY)}px, 0)`};
      transition: {gestures.isDragging || gestures.isInertia
      ? 'none'
      : islandAnim};
    "
  >
    <div
      class="island-scale-box"
      class:is-scaled={Math.abs(effectiveUiScale - 1) > 0.001}
      style="--vinta-ui-scale: {effectiveUiScale};"
    >
      <MainIsland
        bind:islandNode
        {activePage}
        {expanded}
        {isHidden}
        isUndocked={$isUndockedStore}
        {isDockSettling}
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
        currentExpandedW={activePage === WebAppPage
          ? webAppExpandedBounds.w
          : islandConfig.expanded.w}
        {currentExpandedH}
        activeOverlay={$activeOverlayStore}
        onCloseOverlay={closeOverlay}
        {hiddenBounds}
        {activeOpacity}
        {glowOpacity}
        glowIntensity={$glowIntensityStore}
        {islandAnim}
        activeMonitorWidth={activeMonitor.width}
        {gestures}
        {virtualMinOffset}
        {virtualMaxOffset}
        {virtualMaxY}
        {monitorSnapOffsets}
        {currentLiveOffsetX}
        {currentLiveOffsetY}
        {wasExpandedBeforeHide}
        onStartDragRunway={() => {
          const { h, r } = getBoundsForState()
          bounds.currentOSBounds = { w: -1, h: Math.max(h, 200), r }
          bounds.captureDragBaseline(
            islandNode,
            currentLiveOffsetX,
            currentLiveOffsetY
          )
          if ($isWebAppViewportOpenStore) {
            Events.Emit('vinta:webapp-drag-state', { dragging: true })
          }
        }}
        onStartInertia={(start, target) => {
          bounds.syncGlideCorridor(islandNode, isHidden, start, target)
        }}
        onGlideStep={(liveX, liveY) => {
          liveGlideOffsetX = liveX
          liveGlideOffsetY = liveY
          // Apply transform directly during glide to avoid Svelte reactive updates every frame.
          if (islandWrapperNode) {
            islandWrapperNode.style.transform = `translate3d(${liveX}px, ${liveY}px, 0)`
          }
          bounds.syncDragOffset(liveX, liveY)
        }}
        onUpdatePosition={(nextX, nextY) => {
          liveGlideOffsetX = null
          liveGlideOffsetY = null
          currentLiveOffsetX = nextX
          currentLiveOffsetY = nextY
          if (islandWrapperNode) {
            islandWrapperNode.style.transform = `translate3d(${nextX}px, ${nextY}px, 0)`
          }
          if ($isUndockedStore) {
            isDockNearTop = nextY <= 40
            isDockSnapReady = nextY <= 4
            if (islandNode) {
              islandNode.classList.toggle('is-dock-snap-ready', isDockSnapReady)
            }
          }
          if (gestures.isDragging || gestures.isInertia) {
            bounds.syncDragOffset(nextX, nextY)
          }
        }}
        onUndockDrag={() => {
          clearDragVisualFlags()
          if (!$isUndockedStore) {
            if (isHidden) {
              showWidget()
            }
            $isUndockedStore = true
            clearTimeout(hideTimeout)
            isTimeoutActive = false
            triggerGlow()
          }
        }}
        onUndockPull={(progress) => {
          if (!islandNode) return
          if (progress > 0) {
            const rubber = Math.pow(progress, 0.78)
            islandNode.classList.add('is-undock-pulling')
            islandNode.style.setProperty('--undock-pull', rubber.toFixed(3))
            islandNode.style.transform = `translateY(${(rubber * 16).toFixed(1)}px) scaleY(${(1 + rubber * 0.14).toFixed(3)}) scaleX(${(1 - rubber * 0.04).toFixed(3)})`
          } else {
            islandNode.classList.remove('is-undock-pulling')
            islandNode.style.removeProperty('--undock-pull')
            islandNode.style.removeProperty('transform')
          }
        }}
        onToggleDock={toggleDock}
        onNudgePosition={nudgeIslandPosition}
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
        backTargetId={navHistory.length > 0
          ? (PAGE_ID_BY_COMPONENT.get(navHistory[navHistory.length - 1].page) ??
            null)
          : null}
        resumeBannerTargetId={resumeBannerTarget?.id ?? null}
        onGoBack={goBack}
        onResumeTarget={() => {
          if (!resumeBannerTarget) return
          const fresh = PAGE_MAPPINGS[resumeBannerTarget.id]
          navigateTo(
            fresh?.page ?? resumeBannerTarget.page,
            fresh?.config ?? resumeBannerTarget.config,
            true
          )
        }}
        onDismissResumeBanner={() => {
          resumeBannerTarget = null
        }}
      />

      {#if !isQuitting && !isHidden}
        <NotificationSatellite
          active={!isQuitting &&
            !isHidden &&
            !isOnboardingActive &&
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
      {#if !isQuitting}
        <OmniSearchSatellite
          isOpen={isOmniSearchOpen &&
            !isOnboardingActive &&
            $hasCompletedOnboardingStore}
          activeMonitorWidth={activeMonitor.width / getWindowDpr()}
          uiScale={effectiveUiScale}
          openWorkspace={(page, cfg) => navigateTo(page as Component, cfg, true)}
          {openOverlay}
          onClose={() => {
            isOmniSearchOpen = false
            isSatelliteHovering = false
          }}
          onmouseenter={handleSatelliteMouseEnter}
          onmouseleave={handleSatelliteMouseLeave}
        />
        <CapturePreviewSatellite
          active={!isQuitting &&
            !isHidden &&
            !isOnboardingActive &&
            $hasCompletedOnboardingStore}
          {expanded}
          onmouseenter={handleSatelliteMouseEnter}
          onmouseleave={handleSatelliteMouseLeave}
        />
        <AlarmSatellite
          active={!isQuitting &&
            !isHidden &&
            !isOnboardingActive &&
            $hasCompletedOnboardingStore &&
            expanded &&
            Boolean(ringingAlarm)}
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
{#if __VINTA_DEVTEST__ && $debugClassInspector}
  {#await import('./devtest/ClassInspectorOverlay.svelte') then { default: ClassInspectorOverlay }}
    <ClassInspectorOverlay />
  {/await}
{/if}
{#if __VINTA_DEVTEST__ && isTestMode}
  {#await import('./devtest/VirtualCursor.svelte') then { default: VirtualCursor }}
    <VirtualCursor
      primaryCenter={displayLayout.primaryCenter}
      {clampedOffsetX}
      monitorTop={Math.max(0, activeMonitor.top - displayLayout.virtualTop)}
      monitorWidth={activeMonitor.width}
    />
  {/await}
{/if}

<style src="./App.css"></style>
