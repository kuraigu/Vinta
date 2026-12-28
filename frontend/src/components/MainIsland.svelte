<!--
  @component MainIsland
  @description Core adaptive island capsule. Handles expansion and collapse animations,
  drag-to-reposition mechanics, island auto-hide timers, backdrop blur effects, and
  switching between the compact glance view and expanded full application pages.
-->
<script lang="ts">
  import { getContext, onMount, type Component } from 'svelte'
  import {
    ArrowLeftRight,
    Bookmark,
    BookmarkCheck,
    Gamepad2,
    X,
    Zap
  } from 'lucide-svelte'
  import ArrowDownload from '~icons/fluent/arrow-download-16-filled'
  import ArrowSync from '~icons/fluent/arrow-sync-16-filled'
  import { Events } from '$lib/events'
  import {
    PAGE_ID_BY_COMPONENT,
    PAGE_MAPPINGS,
    PAGE_META_BY_ID
  } from '../controllers/pageRegistry'
  import {
    closeSplit,
    isSplitCapablePageId,
    openSplit,
    pairMatches,
    savedSplitGroupsStore,
    splitSecondaryPageIdStore,
    toggleSaveSplitGroup
  } from '../stores/splitView'
  import { islandTooltip } from '../services/islandTooltip'
  import { AppControls } from '../utils/navigation'
  import Dock from './Dock.svelte'
  import FileDropIndicator from './FileDropIndicator.svelte'
  import IslandHiddenPill from './island/IslandHiddenPill.svelte'
  import IslandContextMenu from './island/IslandContextMenu.svelte'
  import UndoToast from './UndoToast.svelte'
  import IslandBanner from './IslandBanner.svelte'
  import { buildIslandContextMenuItems } from './island/islandContextMenu'
  import { createIslandFileDropController } from './island/islandFileDrop'
  import HomePage from '../pages/HomePage.svelte'
  import MediaPage from '../pages/MediaPage.svelte'
  import TimerPage from '../pages/TimerPage.svelte'
  import FileShelfPage, {
    config as fileShelfConfig
  } from '../pages/FileShelfPage.svelte'
  import {
    type OverlayPageId,
    allowDragPositionStore,
    minimalPillNavStore,
    minimalUpdateIndicatorStore,
    updateInfoStore,
    updateLifecycleStatusStore,
    triggerApplyUpdate,
    activeSettingsTabStore,
    autoHideDelayStore,
    dndStore,
    effectiveDndStore,
    privacyModeStore,
    pageVisibilityStore,
    animScaleStore,
    effectiveLowSpecStore,
    gameModeEnabledStore,
    gamingStateStore,
    tStore,
    OVERLAY_DIMENSIONS,
    type IslandConfig
  } from '../store'
  import type { IslandGestureController } from '../services/islandGestures'
  import type { NavFn } from '../utils/navigation'
  import PageDeck from './PageDeck.svelte'

  /**
   * Component properties for MainIsland.
   */
  interface Props {
    activePage: Component | null
    expanded?: boolean
    isHidden?: boolean
    isUndocked?: boolean
    isDockSettling?: boolean
    isQuitting?: boolean
    isTransitionGlow?: boolean
    isBlinking?: boolean
    isPageDormant?: boolean
    isDockVisible?: boolean
    isTimeoutActive?: boolean
    shouldCurrentPageAutoHide?: boolean
    isMediaActive?: boolean
    isTimerActive?: boolean
    hideTrigger?: number
    islandConfig: IslandConfig
    currentMinimalW: number
    currentExpandedW?: number
    currentExpandedH?: number
    activeOverlay?: OverlayPageId
    onCloseOverlay?: () => void
    hiddenBounds: { w: number; h: number; r: number }
    activeOpacity?: number
    glowOpacity?: number
    glowIntensity?: 'disabled' | 'subtle' | 'vibrant'
    islandAnim?: string
    activeMonitorWidth?: number
    gestures: IslandGestureController
    virtualMinOffset?: number
    virtualMaxOffset?: number
    virtualMaxY?: number
    monitorSnapOffsets?: number[]
    currentLiveOffsetX?: number
    currentLiveOffsetY?: number
    wasExpandedBeforeHide?: boolean
    islandNode?: HTMLDivElement
    onStartDragRunway?: () => void
    onUpdatePosition?: (offsetX: number, offsetY: number) => void
    onGlideStep?: (liveX: number, liveY: number) => void
    onUndockDrag?: () => void
    onUndockPull?: (progress: number) => void
    onToggleDock?: () => void
    onNudgePosition?: (dx: number, dy: number) => void
    onStartInertia?: (
      startOffset: number,
      targetOffset: number,
      velocity: number
    ) => void
    onFinishDrag?: () => void
    onExpand?: () => void
    onShowWidget?: () => void
    onHideWidget?: () => void
    onMouseEnter?: () => void
    onMouseLeave?: () => void
    onWindowBlur?: () => void
    onRecoverBounds?: () => void
    onAnimationDone?: () => void
    onCycleMinimalMode?: (direction: 1 | -1) => void
    minimalModesCount?: number
    activeMinimalModeIndex?: number
    onSelectMinimalMode?: (index: number) => void
    canGoBack?: boolean
    backTargetId?: string | null
    resumeBannerTargetId?: string | null
    onGoBack?: () => void
    onResumeTarget?: () => void
    onDismissResumeBanner?: () => void
  }

  let {
    activePage,
    expanded = false,
    isHidden = false,
    isUndocked = false,
    isDockSettling = false,
    isQuitting = false,
    isTransitionGlow = false,
    isBlinking = false,
    isPageDormant = false,
    isDockVisible = true,
    isTimeoutActive = false,
    shouldCurrentPageAutoHide = false,
    isMediaActive = false,
    isTimerActive = false,
    hideTrigger = 0,
    islandConfig,
    currentMinimalW,
    currentExpandedW,
    currentExpandedH,
    activeOverlay = null,
    onCloseOverlay = () => {},
    hiddenBounds,
    activeOpacity = 1,
    glowOpacity = 0.38,
    glowIntensity = 'subtle',
    islandAnim = '0.32s cubic-bezier(0.22, 1, 0.36, 1)',
    activeMonitorWidth = 1920,
    gestures,
    virtualMinOffset = -960,
    virtualMaxOffset = 960,
    virtualMaxY = 900,
    monitorSnapOffsets = [0],
    currentLiveOffsetX = 0,
    currentLiveOffsetY = 0,
    wasExpandedBeforeHide = false,
    islandNode = $bindable(),
    onStartDragRunway,
    onUpdatePosition,
    onGlideStep,
    onUndockDrag,
    onUndockPull,
    onToggleDock,
    onNudgePosition,
    onStartInertia,
    onFinishDrag,
    onExpand,
    onShowWidget,
    onHideWidget,
    onMouseEnter,
    onMouseLeave,
    onWindowBlur,
    onRecoverBounds,
    onAnimationDone,
    onCycleMinimalMode,
    minimalModesCount = 1,
    activeMinimalModeIndex = 0,
    onSelectMinimalMode,
    canGoBack = false,
    backTargetId = null,
    resumeBannerTargetId = null,
    onGoBack,
    onResumeTarget,
    onDismissResumeBanner
  }: Props = $props()

  let isMorphing = $state(false)
  let morphTimer: ReturnType<typeof setTimeout> | null = null
  let isHiddenNudging = $state(false)
  let prevExpandedState = $state(false)
  let prevHiddenState = $state(false)
  let prevActivePage = $state<unknown>(undefined)
  let prevMinimalW = $state<number | undefined>(undefined)
  let prevExpandedH = $state<number | undefined>(undefined)

  let isGamingNow = $derived($gameModeEnabledStore && $gamingStateStore.active)
  let showModeIndicator = $derived(isGamingNow || $effectiveLowSpecStore)
  let showUpdateIndicator = $derived(
    $minimalUpdateIndicatorStore &&
      ($updateLifecycleStatusStore === 'ready' ||
        Boolean($updateInfoStore?.updateAvailable))
  )
  let modeTooltip = $derived.by(() => {
    if (!isGamingNow) return $tStore('gamemode.low_spec_active')
    const base =
      $gamingStateStore.appName || $tStore('gamemode.status_game_fallback')
    const extra = Math.max(0, $gamingStateStore.games.length - 1)
    return $tStore('gamemode.status_gaming', {
      app: extra > 0 ? `${base} (+${extra})` : base
    })
  })

  $effect(function trackIslandMorphState() {
    const targetMinimalW = expanded ? undefined : currentMinimalW
    const targetExpandedH = expanded
      ? (currentExpandedH ?? islandConfig.expanded.h)
      : undefined
    const initialized = prevActivePage !== undefined
    const changed =
      expanded !== prevExpandedState ||
      isHidden !== prevHiddenState ||
      (initialized &&
        (activePage !== prevActivePage ||
          targetMinimalW !== prevMinimalW ||
          targetExpandedH !== prevExpandedH))

    prevExpandedState = expanded
    prevHiddenState = isHidden
    prevActivePage = activePage
    prevMinimalW = targetMinimalW
    prevExpandedH = targetExpandedH

    if (changed) {
      const scale = $animScaleStore
      if (morphTimer) {
        clearTimeout(morphTimer)
        morphTimer = null
      }
      if (scale <= 0) {
        isMorphing = false
        return
      }
      isMorphing = true
      morphTimer = setTimeout(
        () => {
          isMorphing = false
          morphTimer = null
        },
        Math.round(650 * scale)
      )
    }
  })

  $effect(function runHiddenArrowNudgeEffect() {
    if (!isHidden || $animScaleStore <= 0) {
      isHiddenNudging = false
      return
    }
    let resetTimer: ReturnType<typeof setTimeout> | null = null
    const initialTimer = setTimeout(() => {
      isHiddenNudging = true
      resetTimer = setTimeout(() => {
        isHiddenNudging = false
      }, 550)
    }, 900)
    return () => {
      clearTimeout(initialTimer)
      if (resetTimer) clearTimeout(resetTimer)
      isHiddenNudging = false
    }
  })

  let splitSecondaryMeta = $derived.by(() => {
    const id = $splitSecondaryPageIdStore
    if (!id || !expanded || activeOverlay !== null) return null
    const activeId = activePage ? PAGE_ID_BY_COMPONENT.get(activePage) : undefined
    if (!activeId || !isSplitCapablePageId(activeId)) return null
    const meta = PAGE_META_BY_ID.get(id)
    if (!meta || meta.page === activePage) return null
    return meta
  })

  let secondarySplitW = $derived(
    splitSecondaryMeta
      ? splitSecondaryMeta.id === 'webapps'
        ? (currentExpandedW ?? splitSecondaryMeta.config.expanded.w)
        : splitSecondaryMeta.config.expanded.w
      : 0
  )

  let targetViewW = $derived(
    Math.min(
      expanded
        ? splitSecondaryMeta
          ? (currentExpandedW ?? islandConfig.expanded.w) +
            1 +
            secondarySplitW
          : activeOverlay !== null
            ? OVERLAY_DIMENSIONS.w
            : (currentExpandedW ?? islandConfig.expanded.w)
        : currentMinimalW,
      activeMonitorWidth ? activeMonitorWidth - 24 : 1920
    )
  )

  let targetViewH = $derived(
    expanded
      ? splitSecondaryMeta
        ? Math.max(
            currentExpandedH ?? islandConfig.expanded.h,
            splitSecondaryMeta.config.expanded.h
          )
        : activeOverlay !== null
          ? OVERLAY_DIMENSIONS.h
          : (currentExpandedH ?? islandConfig.expanded.h)
      : islandConfig.minimal.h
  )

  function handleTransitionEnd(e: TransitionEvent): void {
    if (e.target !== islandNode) return
    if (
      e.propertyName === 'width' ||
      e.propertyName === 'height' ||
      e.propertyName === 'border-radius' ||
      e.propertyName === 'border-bottom-left-radius' ||
      e.propertyName === 'border-bottom-right-radius' ||
      e.propertyName === 'transform'
    ) {
      if (morphTimer) {
        clearTimeout(morphTimer)
        morphTimer = null
      }
      isMorphing = false
      onAnimationDone?.()
      onRecoverBounds?.()
    }
  }

  let lastMinimalWheelSwitchAt = 0
  let minimalSwipeStart: { x: number; y: number } | null = null
  let suppressNextSwipeClick = false

  function handleMinimalWheel(e: WheelEvent) {
    if (
      !$minimalPillNavStore ||
      expanded ||
      isHidden ||
      gestures.isDragging ||
      gestures.isInertia ||
      activeOverlay !== null
    ) {
      return
    }
    const delta = Math.abs(e.deltaX) > Math.abs(e.deltaY) ? e.deltaX : e.deltaY
    if (Math.abs(delta) < 4) return
    e.preventDefault()
    const now = Date.now()
    if (now - lastMinimalWheelSwitchAt < 220) return
    lastMinimalWheelSwitchAt = now
    onCycleMinimalMode?.(delta > 0 ? 1 : -1)
  }

  function handlePointerDown(e: PointerEvent) {
    if (gestures.isInertia) {
      gestures.interruptInertia()
      onFinishDrag?.()
    }

    if (!gestures.canInitiateDrag(e, $allowDragPositionStore, expanded)) {
      if (
        $minimalPillNavStore &&
        !expanded &&
        !isHidden &&
        activeOverlay === null &&
        e.button === 0
      ) {
        minimalSwipeStart = { x: e.clientX, y: e.clientY }
        const onSwipeEnd = (ev: PointerEvent) => {
          window.removeEventListener('pointerup', onSwipeEnd)
          window.removeEventListener('pointercancel', onSwipeCancel)
          if (!minimalSwipeStart) return
          const dx = ev.clientX - minimalSwipeStart.x
          const dy = ev.clientY - minimalSwipeStart.y
          minimalSwipeStart = null
          if (Math.abs(dx) >= 32 && Math.abs(dx) > Math.abs(dy) * 1.4) {
            suppressNextSwipeClick = true
            setTimeout(() => {
              suppressNextSwipeClick = false
            }, 150)
            onCycleMinimalMode?.(dx < 0 ? 1 : -1)
          }
        }
        const onSwipeCancel = () => {
          minimalSwipeStart = null
          window.removeEventListener('pointerup', onSwipeEnd)
          window.removeEventListener('pointercancel', onSwipeCancel)
        }
        window.addEventListener('pointerup', onSwipeEnd)
        window.addEventListener('pointercancel', onSwipeCancel)
      }
      return
    }

    if (gestures.canInitiateDrag(e, $allowDragPositionStore, expanded)) {
      try {
        ;(e.currentTarget as HTMLElement)?.setPointerCapture?.(e.pointerId)
      } catch {}
    }

    gestures.startDrag(
      e,
      currentLiveOffsetX,
      currentLiveOffsetY,
      isUndocked,
      () => onStartDragRunway?.(),
      () => onFinishDrag?.()
    )

    const handleGlobalPointerMove = (ev: PointerEvent) => {
      handlePointerMove(ev)
    }

    const handleGlobalPointerUp = (ev: PointerEvent) => {
      window.removeEventListener('pointermove', handleGlobalPointerMove)
      window.removeEventListener('pointerup', handleGlobalPointerUp)
      window.removeEventListener('pointercancel', handleGlobalPointerUp)
      try {
        ;(e.currentTarget as HTMLElement)?.releasePointerCapture?.(ev.pointerId)
      } catch {}
      handlePointerUp(ev)
    }

    window.addEventListener('pointermove', handleGlobalPointerMove)
    window.addEventListener('pointerup', handleGlobalPointerUp)
    window.addEventListener('pointercancel', handleGlobalPointerUp)
  }

  function handlePointerMove(e: PointerEvent) {
    gestures.handlePointerMove(
      e,
      virtualMinOffset,
      virtualMaxOffset,
      virtualMaxY,
      monitorSnapOffsets,
      (nextX, nextY) => onUpdatePosition?.(nextX, nextY),
      (upEv) => handlePointerUp(upEv),
      () => onUndockDrag?.(),
      (progress) => onUndockPull?.(progress)
    )
  }

  function handlePointerUp(e: PointerEvent) {
    if (
      !gestures.isDragging &&
      !gestures.isTrackRegionActive &&
      !gestures.isInertia
    )
      return
    gestures.handlePointerUp(
      e,
      currentLiveOffsetX,
      currentLiveOffsetY,
      virtualMinOffset,
      virtualMaxOffset,
      virtualMaxY,
      monitorSnapOffsets,
      (nextX, nextY) => onUpdatePosition?.(nextX, nextY),
      () => onFinishDrag?.(),
      (start, target, vel) => onStartInertia?.(start, target, vel),
      (liveX, liveY) => onGlideStep?.(liveX, liveY)
    )
  }

  let islandCtxOpen = $state(false)

  function handleSwapSplit(e: MouseEvent) {
    e.stopPropagation()
    const currentPrimaryId = activePage
      ? PAGE_ID_BY_COMPONENT.get(activePage)
      : undefined
    const secondaryId = $splitSecondaryPageIdStore
    if (!currentPrimaryId || !secondaryId) return
    const nextPrimary = PAGE_MAPPINGS[secondaryId]
    if (!nextPrimary) return
    openSplit(currentPrimaryId, secondaryId)
    navigate?.(nextPrimary.page, nextPrimary.config, true)
  }

  let activePrimaryId = $derived(
    activePage ? PAGE_ID_BY_COMPONENT.get(activePage) ?? null : null
  )
  let isCurrentSplitSaved = $derived.by(() => {
    const sec = splitSecondaryMeta?.id
    if (!activePrimaryId || !sec) return false
    return $savedSplitGroupsStore.some((g) =>
      pairMatches(g, activePrimaryId, sec)
    )
  })

  function handleToggleSaveSplit(e: MouseEvent) {
    e.stopPropagation()
    if (!activePrimaryId || !splitSecondaryMeta) return
    toggleSaveSplitGroup(activePrimaryId, splitSecondaryMeta.id)
  }

  function handleCloseSplit(e: MouseEvent) {
    e.stopPropagation()
    closeSplit()
  }
  let islandCtxCoords = $state({ x: 0, y: 0 })

  $effect(function closeContextMenuOnExpand() {
    if (expanded && islandCtxOpen) {
      islandCtxOpen = false
    }
  })

  function handleContextMenu(e: MouseEvent) {
    if (gestures.isDragging || gestures.isInertia) {
      if (gestures.isInertia) {
        gestures.interruptInertia()
        onFinishDrag?.()
      }
      e.preventDefault()
      e.stopPropagation()
      return
    }
    if (expanded) return

    e.preventDefault()
    e.stopPropagation()
    onMouseEnter?.()
    const rect = islandNode?.getBoundingClientRect()
    const minY = rect ? Math.round(rect.bottom + 8) : e.clientY
    islandCtxCoords = {
      x: e.clientX,
      y: Math.max(e.clientY, minY)
    }
    islandCtxOpen = true
  }

  function getIslandContextMenuItems() {
    return buildIslandContextMenuItems({
      isHidden,
      isUndocked,
      isDnd: $effectiveDndStore,
      isPrivacy: $privacyModeStore,
      currentLiveOffsetX,
      t: $tStore,
      onShowWidget,
      onExpand,
      onHideWidget,
      onToggleDock,
      onToggleDnd: () => dndStore.update((v) => !v),
      onTogglePrivacy: () => privacyModeStore.update((v) => !v),
      openOverlay,
      navigate
    })
  }

  function handleIslandClick(e: MouseEvent) {
    if (gestures.dragMovedDistance > 4 || suppressNextSwipeClick) {
      suppressNextSwipeClick = false
      e.preventDefault()
      e.stopPropagation()
      return
    }
    if (isHidden) {
      onShowWidget?.()
      return
    }
    if (!expanded) {
      onExpand?.()
    }
  }

  let moveAnnouncement = $state('')
  let moveAnnouncementTimer: ReturnType<typeof setTimeout> | null = null

  function announceMove(text: string) {
    moveAnnouncement = text
    if (moveAnnouncementTimer) clearTimeout(moveAnnouncementTimer)
    moveAnnouncementTimer = setTimeout(() => {
      moveAnnouncement = ''
      moveAnnouncementTimer = null
    }, 1000)
  }

  function handleDragHandleDblClick(e: MouseEvent) {
    e.stopPropagation()
    if (isUndocked) {
      onToggleDock?.()
    } else {
      onRecoverBounds?.()
    }
  }

  function handleDragHandleKeyDown(e: KeyboardEvent) {
    const step = 15
    if (e.key === 'ArrowLeft') {
      e.preventDefault()
      onNudgePosition?.(-step, 0)
      announceMove($tStore('context_menu.moved_announcement'))
    } else if (e.key === 'ArrowRight') {
      e.preventDefault()
      onNudgePosition?.(step, 0)
      announceMove($tStore('context_menu.moved_announcement'))
    } else if (e.key === 'ArrowUp' && isUndocked) {
      e.preventDefault()
      onNudgePosition?.(0, -step)
      announceMove($tStore('context_menu.moved_announcement'))
    } else if (e.key === 'ArrowDown') {
      e.preventDefault()
      onNudgePosition?.(0, step)
      announceMove($tStore('context_menu.moved_announcement'))
    }
  }

  const navigate = getContext<NavFn | undefined>('navigate')
  const openOverlay =
    getContext<(overlay: OverlayPageId) => void>('openOverlay')

  let isHoldingFilesOverIsland = $state(false)
  let fileHoldProgress = $state(0)

  const {
    stopFileHoldTimer,
    handleIslandDragEnter,
    handleIslandDragOver,
    handleIslandDragLeave,
    handleIslandDrop
  } = createIslandFileDropController({
    isFileShelfEnabled: () => $pageVisibilityStore.fileshelf !== false,
    isHidden: () => isHidden,
    isOnFileShelfExpanded: () => expanded && activePage === FileShelfPage,
    getIslandNode: () => islandNode,
    onMouseEnter: () => onMouseEnter?.(),
    onMouseLeave: () => onMouseLeave?.(),
    onShowWidget: () => onShowWidget?.(),
    onOpenFileShelf: () => navigate?.(FileShelfPage, fileShelfConfig, true),
    onStateChange: (active, progress) => {
      isHoldingFilesOverIsland = active
      fileHoldProgress = progress
    }
  })

  onMount(() => {
    const handleDocumentPointerLeave = (e: PointerEvent) => {
      if (!e.relatedTarget && onMouseLeave) {
        onMouseLeave()
      }
    }

    const handleWindowBlur = () => {
      islandCtxOpen = false
      const wasHoldingFiles = isHoldingFilesOverIsland
      stopFileHoldTimer()
      if (onMouseLeave) {
        onMouseLeave()
      }
      if (!wasHoldingFiles) {
        onWindowBlur?.()
      }
    }

    const handleDevFileHold = (ev: any) => {
      const detail = (ev?.data ?? ev) as
        { active?: boolean; progress?: number } | undefined
      isHoldingFilesOverIsland = !!detail?.active
      fileHoldProgress = detail?.progress ?? 0
    }

    document.documentElement.addEventListener(
      'pointerleave',
      handleDocumentPointerLeave
    )
    window.addEventListener('blur', handleWindowBlur)
    const unsubFileHold = __VINTA_DEVTEST__
      ? Events.OnGlobal('devtest:file-hold', handleDevFileHold)
      : () => {}

    return () => {
      stopFileHoldTimer()
      document.documentElement.removeEventListener(
        'pointerleave',
        handleDocumentPointerLeave
      )
      window.removeEventListener('blur', handleWindowBlur)
      unsubFileHold()
    }
  })
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  bind:this={islandNode}
  data-vinta="main-island"
  data-file-drop-target
  data-glow-intensity={glowIntensity}
  class="island {expanded ? 'expanded' : ''} {isUndocked
    ? 'is-undocked'
    : ''} {isDockSettling ? 'is-dock-settling' : ''} {isTransitionGlow
    ? 'is-transition-glow'
    : ''} {isMorphing ? 'is-transitioning' : ''} {isHidden
    ? 'is-hidden'
    : ''} {isQuitting ? 'is-quitting' : ''}"
  onmouseenter={onMouseEnter}
  onmouseleave={onMouseLeave}
  onpointerdown={handlePointerDown}
  onwheel={handleMinimalWheel}
  oncontextmenu={handleContextMenu}
  onclick={handleIslandClick}
  ondragenter={handleIslandDragEnter}
  ondragover={handleIslandDragOver}
  ondragleave={handleIslandDragLeave}
  ondrop={handleIslandDrop}
  ontransitionend={handleTransitionEnd}
  ontransitioncancel={handleTransitionEnd}
  style="
    opacity: {isQuitting ? 0 : activeOpacity};
    filter: {isQuitting ? 'blur(12px)' : 'none'};
    width: {isHidden ? hiddenBounds.w : targetViewW}px;
    height: {isHidden ? hiddenBounds.h : targetViewH}px;
    --island-target-w: {targetViewW}px;
    --island-target-h: {targetViewH}px;
    --island-r: {isHidden
    ? hiddenBounds.r
    : expanded
      ? activeOverlay !== null
        ? OVERLAY_DIMENSIONS.r
        : islandConfig.expanded.r
      : islandConfig.minimal.r}px;
    border-radius: {isUndocked
    ? 'var(--island-r)'
    : '0 0 var(--island-r) var(--island-r)'};
    --island-border-color: {isHidden
    ? 'var(--vinta-border)'
    : islandConfig.borderColor || 'var(--vinta-island-border-idle)'};
    --island-glow-color: {isHidden
    ? 'transparent'
    : islandConfig.glowColor && islandConfig.glowColor !== 'transparent'
      ? islandConfig.glowColor
      : 'var(--vinta-island-glow-idle)'};
    --island-hidden-glow: {islandConfig.glowColor &&
  islandConfig.glowColor !== 'transparent'
    ? islandConfig.glowColor
    : 'var(--vinta-island-glow-idle)'};
    --island-glow-opacity: {glowOpacity};
    --island-anim: {islandAnim};
  "
>
  <FileDropIndicator
    active={isHoldingFilesOverIsland}
    progress={fileHoldProgress}
    isCompact={!expanded}
  />

  {#if isHidden}
    <IslandHiddenPill {wasExpandedBeforeHide} {isHiddenNudging} />
  {/if}

  {#if !isHidden && expanded && $allowDragPositionStore}
    <button
      type="button"
      class="island-drag-handle"
      aria-label={$tStore('context_menu.drag_handle_label')}
      ondblclick={handleDragHandleDblClick}
      onkeydown={handleDragHandleKeyDown}
    >
      <div class="drag-pill-bar"></div>
    </button>
  {/if}
  <div class="visually-hidden" aria-live="polite">{moveAnnouncement}</div>

  <div
    class="content"
    style="opacity: {isHidden ? 0 : 1}; pointer-events: {isHidden
      ? 'none'
      : 'auto'}; transition: opacity calc(0.42s * var(--vinta-anim-scale, 1)) cubic-bezier(0.18, 0.9, 0.32, 1);"
  >
    {#if !isPageDormant}
      <div
        class="view"
        class:has-minimal-mode={!expanded &&
          !isHidden &&
          (showModeIndicator || showUpdateIndicator)}
        style="width: {targetViewW}px; height: {targetViewH}px; opacity: {isBlinking
          ? 0
          : 1}; transition: opacity {isBlinking
          ? '0s'
          : 'calc(0.42s * var(--vinta-anim-scale, 1)) cubic-bezier(0.18, 0.9, 0.32, 1)'};"
      >
        <div
          class="page-deck-host"
          class:is-split={expanded && activeOverlay === null && Boolean(splitSecondaryMeta)}
          inert={expanded && activeOverlay !== null}
        >
          {#if expanded && activeOverlay === null && splitSecondaryMeta}
            {@const SecondaryPage = splitSecondaryMeta.page}
            {@const primarySplitW = currentExpandedW ?? islandConfig.expanded.w}
            <div class="island-split-layout">
              <div
                class="island-split-pane"
                style="flex: {primarySplitW} 1 0;"
              >
                <PageDeck activePage={activePage ?? undefined} {expanded} />
              </div>
              <div class="island-split-divider" aria-hidden="true"></div>
              <div
                class="island-split-pane"
                style="flex: {splitSecondaryMeta.config.expanded.w} 1 0;"
              >
                <SecondaryPage expanded={true} />
              </div>
              <div
                class="island-split-controls"
                style="left: calc({(primarySplitW /
                  (primarySplitW +
                    1 +
                    splitSecondaryMeta.config.expanded.w)) *
                  100}%);"
              >
                <button
                  type="button"
                  class="island-split-btn"
                  aria-label={$tStore(
                    isCurrentSplitSaved
                      ? 'dock.split_unsave'
                      : 'dock.split_save'
                  )}
                  use:islandTooltip={{
                    text: $tStore(
                      isCurrentSplitSaved
                        ? 'dock.split_unsave'
                        : 'dock.split_save'
                    ),
                    position: 'bottom'
                  }}
                  onclick={handleToggleSaveSplit}
                >
                  {#if isCurrentSplitSaved}
                    <BookmarkCheck size={12} />
                  {:else}
                    <Bookmark size={12} />
                  {/if}
                </button>
                <button
                  type="button"
                  class="island-split-btn"
                  aria-label={$tStore('dock.split_swap')}
                  use:islandTooltip={{
                    text: $tStore('dock.split_swap'),
                    position: 'bottom'
                  }}
                  onclick={handleSwapSplit}
                >
                  <ArrowLeftRight size={12} />
                </button>
                <button
                  type="button"
                  class="island-split-btn"
                  aria-label={$tStore('dock.split_close')}
                  use:islandTooltip={{
                    text: $tStore('dock.split_close'),
                    position: 'bottom'
                  }}
                  onclick={handleCloseSplit}
                >
                  <X size={12} />
                </button>
              </div>
            </div>
          {:else}
            <PageDeck activePage={activePage ?? undefined} {expanded} />
          {/if}
        </div>
        {#if !expanded && !isHidden && showModeIndicator && activePrimaryId !== 'gamemode'}
          <div
            class="global-minimal-mode-indicator"
            use:islandTooltip={{ text: modeTooltip, position: 'bottom' }}
            aria-label={modeTooltip}
          >
            {#if isGamingNow}
              <Gamepad2 size={16} />
            {:else}
              <Zap size={16} />
            {/if}
          </div>
        {/if}
        {#if !expanded && !isHidden && showUpdateIndicator && activeOverlay === null}
          {@const isUpdateReady = $updateLifecycleStatusStore === 'ready'}
          <button
            type="button"
            class="minimal-update-btn vinta-interactive"
            class:is-ready={isUpdateReady}
            aria-label={isUpdateReady
              ? $tStore('update_alerts.card_ready_title')
              : $tStore('update_alerts.minimal_dot_tooltip', {
                  version: $updateInfoStore?.latestVersion || ''
                })}
            use:islandTooltip={{
              text: isUpdateReady
                ? $tStore('update_alerts.card_ready_title')
                : $tStore('update_alerts.minimal_dot_tooltip', {
                    version: $updateInfoStore?.latestVersion || ''
                  }),
              position: 'bottom'
            }}
            onclick={(e) => {
              e.stopPropagation()
              if (isUpdateReady) {
                void triggerApplyUpdate()
              } else {
                activeSettingsTabStore.set('updates')
                AppControls.goSettings(navigate, e)
              }
            }}
          >
            {#if isUpdateReady}
              <ArrowSync width="16" height="16" />
            {:else}
              <ArrowDownload width="16" height="16" />
            {/if}
          </button>
        {/if}
      </div>
    {/if}

    {#if !isPageDormant}
      <div
        class="dock-overlay-wrapper"
        class:is-visible={expanded && isDockVisible && activeOverlay === null}
        aria-hidden={!(expanded && isDockVisible && activeOverlay === null)}
        inert={expanded && activeOverlay !== null}
      >
        <Dock
          {activePage}
          {islandConfig}
          {canGoBack}
          {backTargetId}
          {onGoBack}
        />
      </div>
    {/if}
  </div>

  {#if expanded && !isHidden && !isPageDormant && activeOverlay === 'notifications'}
    {#await import('../pages/overlays/NotificationsOverlayPage.svelte') then { default: NotificationsOverlayPage }}
      <NotificationsOverlayPage onClose={onCloseOverlay} />
    {/await}
  {:else if expanded && !isHidden && !isPageDormant && activeOverlay === 'apps'}
    {#await import('../pages/overlays/AppsOverlayPage.svelte') then { default: AppsOverlayPage }}
      <AppsOverlayPage onClose={onCloseOverlay} />
    {/await}
  {:else if expanded && !isHidden && !isPageDormant && activeOverlay === 'feedback'}
    {#await import('../pages/overlays/FeedbackOverlayPage.svelte') then { default: FeedbackOverlayPage }}
      <FeedbackOverlayPage onClose={onCloseOverlay} />
    {/await}
  {/if}

  <!-- Shrinking Timeout Bar -->
  {#if isTimeoutActive && (shouldCurrentPageAutoHide || (activePage !== HomePage && (activePage !== MediaPage || !isMediaActive) && (activePage !== TimerPage || !isTimerActive) && (activePrimaryId !== 'gamemode' || !isGamingNow))) && !expanded && !isHidden}
    {#key hideTrigger}
      <div
        class="timeout-bar"
        style="animation-duration: {$autoHideDelayStore || 5}s;"
      ></div>
    {/key}
  {/if}

  {#if !expanded && !isHidden && $minimalPillNavStore && minimalModesCount > 1 && activeOverlay === null}
    <div
      class="minimal-pill-dots"
      role="tablist"
      aria-label={$tStore('settings.minimal_pill_nav_label')}
    >
      {#each Array.from({ length: minimalModesCount }, (_, idx) => idx) as idx (idx)}
        <button
          type="button"
          role="tab"
          aria-selected={idx === activeMinimalModeIndex}
          aria-label="Minimal view {idx + 1}"
          class="minimal-pill-dot"
          class:active={idx === activeMinimalModeIndex}
          onclick={(e) => {
            e.stopPropagation()
            onSelectMinimalMode?.(idx)
          }}
        ></button>
      {/each}
    </div>
  {/if}

  {#if isTransitionGlow && glowIntensity !== 'disabled'}
    <div class="transition-glow-ring" aria-hidden="true"></div>
  {/if}

  {#if expanded && !isHidden}
    <UndoToast />
    {#if activeOverlay === null}
      <IslandBanner
        targetId={resumeBannerTargetId}
        onResume={onResumeTarget}
        onDismiss={onDismissResumeBanner}
      />
    {/if}
  {/if}
</div>

<IslandContextMenu
  open={islandCtxOpen && !expanded}
  x={islandCtxCoords.x}
  y={islandCtxCoords.y}
  items={getIslandContextMenuItems()}
  onClose={() => {
    islandCtxOpen = false
  }}
/>

<style src="./styles/MainIsland.css"></style>
