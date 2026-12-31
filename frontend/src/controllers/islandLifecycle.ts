/**
 * @fileoverview Mount and window lifecycle orchestrator for App.svelte.
 */

import type { Component } from 'svelte'
import { get } from 'svelte/store'
import { Events } from '$lib/events'
import { GetDisplayLayout, Quit } from '../../bindings/Vinta/backend/app.js'
import type {
  DisplayLayout,
  MonitorInfo
} from '../../bindings/Vinta/backend/models.js'
import { playNotifChime } from '../services/audioService'
import { getDeveloperAnnouncements } from '../services/announcementsService'
import { startGameModeSync } from '../services/gameModeSync'
import { initIslandEvents } from '../services/islandEvents'
import { getMonitorForOffset } from '../services/islandGestures'
import type { IslandGestureController } from '../services/islandGestures'
import type { WindowBoundsManager } from '../services/windowBounds'
import { resyncAllSatellites } from '../stores/satellites'
import {
  activeOverlayStore,
  devPinnedStore,
  displayLayoutStore,
  effectiveLowSpecStore,
  hiddenPillOffsetXStore,
  hiddenPillPositionStore,
  notifSoundStore,
  notifVolumeStore,
  simulatedClockStore,
  type AppsOverlayTab,
  type HiddenPillPosition,
  type IslandConfig,
  type OverlayPageId
} from '../store'
import { unwrapEventData } from './devTestBridge'
import {
  createIslandHotkeyHandlers,
  createWindowKeydownHandler,
  disableBrowserShortcuts
} from './islandShortcuts'
import { loadPageEntry } from './pageRegistry'

export interface IslandLifecycleContext {
  bounds: WindowBoundsManager
  gestures: IslandGestureController
  getIslandNode: () => HTMLElement | undefined
  getBoundsForState: () => { w: number; h: number; r: number }
  getActivePage: () => Component
  setActivePage: (page: Component, config: IslandConfig) => void
  getExpanded: () => boolean
  setExpanded: (expanded: boolean) => void
  getIsHidden: () => boolean
  getIsPageDormant: () => boolean
  getIsQuitting: () => boolean
  setIsQuitting: (val: boolean) => void
  getDisplayLayout: () => DisplayLayout
  setDisplayLayout: (layout: DisplayLayout) => void
  setIsDisplayLayoutReady: (ready: boolean) => void
  getActiveMonitor: () => MonitorInfo | undefined
  getAllowedOffsets: () => { min: number; max: number }
  getCurrentLiveOffsetX: () => number
  setCurrentLiveOffsetX: (offset: number) => void
  setExtraDropdownSize: (w: number, h: number) => void
  setCachedWindowDpr: (dpr: number) => void
  getWindowDpr: () => number
  incrementHideTrigger: () => void
  setWasHiddenBeforeNotif: (val: boolean) => void
  isGestureBusy: () => boolean
  finishDragGesture: () => void
  applyAlignment: (
    alignment: HiddenPillPosition,
    monitor: MonitorInfo | undefined,
    animate: boolean
  ) => void
  showWidget: () => void
  hideWidget: (reason?: 'manual' | 'auto') => void
  navigateTo: (page: Component, config: IslandConfig, expand?: boolean) => void
  openOverlay: (
    overlay: OverlayPageId,
    options?: { appsTab?: AppsOverlayTab; skipAnimation?: boolean }
  ) => void
  closeOverlay: () => void
  goBack: () => void
  goForward: () => void
  collapseMinimal: () => void
  syncMinimalBounds: () => void
  toggleOmniSearch?: () => void
  triggerGlow: (color?: string, duration?: number) => void
  handleOutsideClick: () => void
  collapseForOutsideClick: () => void
  recoverBoundsIfIdle: () => void
  clearTimersOnUnmount: () => void
}

/**
 * Registers global window listeners, display sync, Wails event subscriptions,
 * and returns a cleanup callback for `onMount`.
 */
export function mountIslandLifecycle(ctx: IslandLifecycleContext): () => void {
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

  window.addEventListener('contextmenu', disableGlobalContextMenu)
  window.addEventListener('dragstart', disableDefaultBrowserDrag, true)
  window.addEventListener('mousedown', disableMiddleClickScroll, true)
  window.addEventListener('keydown', disableBrowserShortcuts)

  hiddenPillOffsetXStore.set(0)
  ctx.setCurrentLiveOffsetX(0)
  requestAnimationFrame(() => {
    requestAnimationFrame(() => {
      const b = ctx.getBoundsForState()
      const node = ctx.getIslandNode()
      const hidden = ctx.getIsHidden()
      ctx.bounds.syncBounds(b, 0, node, false, hidden)
      ctx.bounds.syncPillBounds(node, hidden, true)
    })
  })

  const initSyncTimer1 = window.setTimeout(() => {
    ctx.bounds.syncPillBounds(ctx.getIslandNode(), ctx.getIsHidden(), true)
    resyncAllSatellites()
  }, 120)

  const initSyncTimer2 = window.setTimeout(() => {
    ctx.bounds.syncPillBounds(ctx.getIslandNode(), ctx.getIsHidden(), true)
    resyncAllSatellites()
  }, 320)

  const handleOverlayChange = (ev: unknown) => {
    const detail = unwrapEventData<
      | { open: boolean; x?: number; y?: number; w?: number; h?: number }
      | undefined
    >(ev)
    if (!detail?.open) {
      ctx.setExtraDropdownSize(0, 0)
      return
    }
    const { x = 0, y = 0, w = 0, h = 0 } = detail
    const margin = 8
    ctx.setExtraDropdownSize(
      Math.max(0, x + w - window.innerWidth + margin),
      Math.max(0, y + h - window.innerHeight + margin)
    )
  }

  const handleQuit = () => {
    if (ctx.getIsQuitting()) return
    ctx.setIsQuitting(true)
    if (get(notifSoundStore)) {
      playNotifChime(get(notifVolumeStore) * 0.4)
    }
    window.setTimeout(() => {
      Quit().catch(() => {})
    }, 120)
  }

  const handleResyncBounds = () => {
    ctx.bounds.syncPillBounds(ctx.getIslandNode(), ctx.getIsHidden())
  }

  const handleApplyAlignment = (ev: unknown) => {
    const data = unwrapEventData<{
      alignment?: HiddenPillPosition
      monitorId?: number | string
      animate?: boolean
    }>(ev)
    const alignment =
      data?.alignment || get(hiddenPillPositionStore) || 'center'
    const layout = ctx.getDisplayLayout()
    const targetMon =
      data?.monitorId !== undefined
        ? layout.monitors?.find(
            (m) => String(m.id) === String(data.monitorId)
          ) || ctx.getActiveMonitor()
        : ctx.getActiveMonitor()
    ctx.applyAlignment(alignment, targetMon, data?.animate !== false)
  }

  const handleSwitchMonitor = (ev: unknown) => {
    const data = unwrapEventData<{
      monitorId?: number | string
      alignment?: HiddenPillPosition
    }>(ev)
    if (data?.monitorId === undefined) return
    const layout = ctx.getDisplayLayout()
    const targetMon = layout.monitors?.find(
      (m) => String(m.id) === String(data.monitorId)
    )
    if (!targetMon) return
    const alignment = data.alignment || get(hiddenPillPositionStore) || 'center'
    ctx.applyAlignment(alignment, targetMon, true)
  }

  const refreshDisplay = async () => {
    try {
      const layout = await GetDisplayLayout()
      if (layout && layout.virtualWidth > 0) {
        ctx.setDisplayLayout(layout)
        displayLayoutStore.set(layout)
        ctx.setIsDisplayLayoutReady(true)
        const allowed = ctx.getAllowedOffsets()
        let offset = ctx.getCurrentLiveOffsetX()
        const clamped = Math.max(allowed.min, Math.min(allowed.max, offset))
        if (clamped !== offset) {
          offset = clamped
          ctx.setCurrentLiveOffsetX(clamped)
          hiddenPillOffsetXStore.set(clamped)
        }
        const node = ctx.getIslandNode()
        const hidden = ctx.getIsHidden()
        ctx.bounds.syncBounds(
          ctx.getBoundsForState(),
          offset,
          node,
          false,
          hidden
        )
        resyncAllSatellites()
        requestAnimationFrame(() => {
          ctx.bounds.syncPillBounds(
            ctx.getIslandNode(),
            ctx.getIsHidden(),
            true
          )
          resyncAllSatellites()
        })
      }
    } catch {}
  }
  void refreshDisplay()

  const handleResize = () => {
    if (typeof window !== 'undefined' && window.devicePixelRatio > 0) {
      ctx.setCachedWindowDpr(window.devicePixelRatio)
    }
    void refreshDisplay()
    const node = ctx.getIslandNode()
    const hidden = ctx.getIsHidden()
    ctx.bounds.syncPillBounds(node, hidden, true)
    resyncAllSatellites()
    requestAnimationFrame(() => {
      ctx.bounds.syncPillBounds(ctx.getIslandNode(), ctx.getIsHidden(), true)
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
      if (ctx.gestures.isDragging) ctx.finishDragGesture()
      return
    }
    if (e?.type === 'pointercancel') {
      if (e instanceof PointerEvent && e.buttons === 1) return
      if (ctx.gestures.isDragging) ctx.finishDragGesture()
      return
    }
    if (ctx.gestures.isDragging) ctx.finishDragGesture()
  }

  const handleWindowKeydownFailsafe = createWindowKeydownHandler({
    getActivePage: ctx.getActivePage,
    getExpanded: ctx.getExpanded,
    getIsHidden: ctx.getIsHidden,
    isGestureBusy: () => ctx.gestures.isDragging || ctx.gestures.isInertia,
    finishDragGesture: ctx.finishDragGesture,
    showWidget: ctx.showWidget,
    navigateTo: ctx.navigateTo,
    openOverlay: ctx.openOverlay,
    closeOverlay: ctx.closeOverlay,
    goBack: ctx.goBack,
    goForward: ctx.goForward,
    collapseMinimal: ctx.collapseMinimal,
    toggleOmniSearch: ctx.toggleOmniSearch
  })

  const handleWindowFocus = () => {
    ctx.recoverBoundsIfIdle()
  }

  const {
    handleHotkeyToggle,
    handleQuickNotesHotkey,
    handleAppsLauncherHotkey,
    handleDesktopAppsHotkey,
    handleModeSwitchHotkey,
    handleOmniSearchHotkey
  } = createIslandHotkeyHandlers({
    getActivePage: ctx.getActivePage,
    setActivePage: ctx.setActivePage,
    getExpanded: ctx.getExpanded,
    setExpanded: ctx.setExpanded,
    getIsHidden: ctx.getIsHidden,
    showWidget: ctx.showWidget,
    hideWidget: ctx.hideWidget,
    navigateTo: ctx.navigateTo,
    openOverlay: ctx.openOverlay,
    closeOverlay: ctx.closeOverlay,
    syncMinimalBounds: ctx.syncMinimalBounds,
    toggleOmniSearch: ctx.toggleOmniSearch
  })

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
    ctx.handleOutsideClick
  )

  const handleWindowMouseUp = (e: MouseEvent) => {
    if (
      !ctx.getExpanded() ||
      ctx.getIsHidden() ||
      get(activeOverlayStore) !== null
    ) {
      return
    }
    if (e.button === 3) {
      e.preventDefault()
      ctx.goBack()
    } else if (e.button === 4) {
      e.preventDefault()
      ctx.goForward()
    }
  }

  window.addEventListener('resize', handleResize)
  window.addEventListener('blur', handleGlobalDragFailsafe)
  window.addEventListener('pointercancel', handleGlobalDragFailsafe)
  window.addEventListener('keydown', handleWindowKeydownFailsafe)
  window.addEventListener('mouseup', handleWindowMouseUp)
  window.addEventListener('focus', handleWindowFocus)

  const stopIdleReconciler = ctx.bounds.startIdleReconciler(
    () => ctx.getIslandNode(),
    () => ctx.getBoundsForState(),
    () => ctx.getIsHidden()
  )
  const stopGameModeSync = startGameModeSync({
    onHideVinta: () => ctx.hideWidget('auto'),
    onShowVinta: () => ctx.showWidget()
  })

  const unsubStateTrim = Events.OnGlobal('vinta:state-change', () => {
    if (ctx.getExpanded() && !ctx.getIsHidden()) {
      ctx.bounds.cancelScheduledTrimMemory()
    } else {
      const lowSpec = get(effectiveLowSpecStore)
      const delayMs = ctx.getIsHidden()
        ? lowSpec
          ? 20000
          : 45000
        : lowSpec
          ? 120000
          : 180000
      ctx.bounds.scheduleTrimMemory(delayMs)
    }
  })
  const unsubCollapseIsland = Events.OnGlobal(
    'vinta:collapse-island',
    ctx.collapseForOutsideClick
  )
  const unsubHideIsland = Events.OnGlobal('vinta:hide-island', () => {
    ctx.hideWidget('manual')
  })

  const cleanupEvents = initIslandEvents({
    showWidget: ctx.showWidget,
    hideWidget: ctx.hideWidget,
    navigateTo: ctx.navigateTo,
    triggerGlow: () => ctx.triggerGlow(),
    getIsHidden: ctx.getIsHidden,
    getIsExpanded: ctx.getExpanded,
    getActivePage: ctx.getActivePage,
    getIsPageDormant: ctx.getIsPageDormant,
    onHideTrigger: ctx.incrementHideTrigger,
    onMonitorChanged: (mon) => {
      const layout = ctx.getDisplayLayout()
      ctx.setDisplayLayout({
        ...layout,
        currentMonitor: mon
      })
    },
    onRefreshDisplay: refreshDisplay,
    onRelocateOffset: (offset) => {
      ctx.setCurrentLiveOffsetX(offset)
      hiddenPillOffsetXStore.set(offset)
      const layout = ctx.getDisplayLayout()
      const baseCenter = layout.virtualLeft + layout.primaryCenter
      const targetMon = getMonitorForOffset(
        offset,
        layout.monitors,
        baseCenter,
        ctx.getWindowDpr()
      )
      if (targetMon && layout.currentMonitor?.id !== targetMon.id) {
        const nextLayout = { ...layout, currentMonitor: targetMon }
        ctx.setDisplayLayout(nextLayout)
        displayLayoutStore.set(nextLayout)
      }
      const node = ctx.getIslandNode()
      const hidden = ctx.getIsHidden()
      ctx.bounds.syncBounds(
        ctx.getBoundsForState(),
        offset,
        node,
        false,
        hidden
      )
      requestAnimationFrame(() =>
        ctx.bounds.syncPillBounds(ctx.getIslandNode(), ctx.getIsHidden(), true)
      )
      ctx.bounds.startLiveTracking(node, 400)
    },
    onNotificationWake: () => {
      if (ctx.getIsHidden()) {
        ctx.setWasHiddenBeforeNotif(true)
      }
    },
    onHotkeyToggle: handleHotkeyToggle,
    onQuickNotesHotkey: handleQuickNotesHotkey,
    onModeSwitchHotkey: handleModeSwitchHotkey,
    onAppsLauncherHotkey: handleAppsLauncherHotkey,
    onDesktopAppsHotkey: handleDesktopAppsHotkey,
    onOmniSearchHotkey: handleOmniSearchHotkey
  })

  try {
    const savedDevReload = sessionStorage.getItem('vinta_devtest_reload_state')
    if (savedDevReload) {
      sessionStorage.removeItem('vinta_devtest_reload_state')
      const parsed = JSON.parse(savedDevReload) as {
        mode?: string
        expand?: boolean
        pinned?: boolean
      }
      if (typeof parsed.pinned === 'boolean') {
        devPinnedStore.set(parsed.pinned)
      }
      if (parsed.mode) {
        void loadPageEntry(parsed.mode).then((match) => {
          if (match) {
            ctx.navigateTo(match.page, match.config, Boolean(parsed.expand))
          }
        })
      }
    }
  } catch {}

  const ANNOUNCEMENTS_POLL_INTERVAL_MS = 6 * 60 * 60 * 1000
  const announcementsBootTimer = setTimeout(() => {
    void getDeveloperAnnouncements()
  }, 30000)
  const announcementsInterval = setInterval(() => {
    void getDeveloperAnnouncements()
  }, ANNOUNCEMENTS_POLL_INTERVAL_MS)

  return () => {
    clearTimeout(initSyncTimer1)
    clearTimeout(initSyncTimer2)
    clearTimeout(announcementsBootTimer)
    clearInterval(announcementsInterval)
    stopIdleReconciler()
    stopGameModeSync()
    unsubStateTrim()
    ctx.finishDragGesture()
    cleanupEvents()
    ctx.bounds.cleanup()
    ctx.gestures.cleanup()
    simulatedClockStore.set(null)
    ctx.clearTimersOnUnmount()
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
    unsubHideIsland()
    window.removeEventListener('resize', handleResize)
    window.removeEventListener('blur', handleGlobalDragFailsafe)
    window.removeEventListener('pointercancel', handleGlobalDragFailsafe)
    window.removeEventListener('keydown', handleWindowKeydownFailsafe)
    window.removeEventListener('mouseup', handleWindowMouseUp)
    window.removeEventListener('focus', handleWindowFocus)
  }
}
