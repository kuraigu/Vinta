<!--
  @fileoverview Vinta Web Apps page. Lets users add websites and run them
  inside a Vinta-owned embedded WebviewWindow viewport.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 148, h: 34, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.wide, h: 495, r: 28 }
  }
</script>

<script lang="ts">
  import { onDestroy, tick } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { Events } from '$lib/events'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    Check,
    ChevronLeft,
    ChevronRight,
    Copy,
    EllipsisVertical,
    ExternalLink,
    Globe,
    Info,
    Minus,
    Monitor,
    Pencil,
    Plus,
    RectangleHorizontal,
    RotateCw,
    Smartphone,
    Square,
    Trash2,
    Volume2,
    VolumeX,
    X,
    ZoomIn
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../components/CustomContextMenu.svelte'
  import AppTileCard from './overlays/apps/AppTileCard.svelte'
  import WebAppModal from './overlays/apps/WebAppModal.svelte'
  import {
    OpenWebAppViewport,
    SyncWebAppViewportBounds,
    SetWebAppViewportVisible,
    SetWebAppViewportTransientVisible,
    SetWebAppCutoutRects,
    SetWebAppViewportZoom,
    ReloadWebAppViewport,
    WebAppGoBack,
    WebAppGoForward,
    SetWebAppMuted,
    GetWebAppCurrentURL,
    CopyShelfTextToClipboard,
    CloseWebAppByID,
    CloseWebAppViewport,
    ClearWebAppSiteData,
    OpenWebAppInExternalBrowser,
    FetchWebAppFavicon
  } from '../../bindings/Vinta/backend/app.js'
  import type { WebAppCutoutRect } from '../../bindings/Vinta/backend/models.js'
  import {
    activeOverlayStore,
    isIslandHiddenStore,
    isWebAppViewportOpenStore,
    tStore,
    webAppSizePresetStore,
    webAppsStore,
    type WebAppItem,
    type WebAppSizePreset
  } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let activeWebApp = $state<WebAppItem | null>(null)
  let openWebAppIds = $state<string[]>([])
  let mutedWebAppIds = $state<string[]>([])
  let viewportEl = $state<HTMLDivElement | null>(null)
  let zoomGroupEl = $state<HTMLDivElement | null>(null)
  let modalOpen = $state(false)
  let editingApp = $state<WebAppItem | null>(null)
  let ctxOpen = $state(false)
  let ctxCoords = $state({ x: 0, y: 0 })
  let ctxPreferAbove = $state(false)
  let ctxApp = $state<WebAppItem | null>(null)
  let ctxMode = $state<'tile' | 'tab' | 'picker' | 'size' | 'more'>('tile')
  const requestedFaviconIds = new SvelteSet<string>()

  $effect(function hydrateStarterFaviconsEffect() {
    if (!expanded) return
    for (const app of $webAppsStore) {
      if (app.iconDataUrl || requestedFaviconIds.has(app.id)) continue
      requestedFaviconIds.add(app.id)
      const targetId = app.id
      const targetUrl = app.url
      void FetchWebAppFavicon(targetUrl)
        .then((iconDataUrl) => {
          if (!iconDataUrl) return
          webAppsStore.update((prev) =>
            prev.map((a) =>
              a.id === targetId && a.url === targetUrl && !a.iconDataUrl
                ? { ...a, iconDataUrl }
                : a
            )
          )
        })
        .catch(() => {})
    }
  })
  let lastClosedMenuMode: typeof ctxMode | null = null
  let lastClosedMenuAt = 0
  let activeViewportId = $state('')
  let zoomExpanded = $state(false)
  let isDraggingIsland = $state(false)
  let isDragFallbackHidden = $state(false)
  let isSettlingViewport = $state(false)
  let draggingTabId = $state<string | null>(null)
  let dragOverTabId = $state<string | null>(null)
  let lastCutoutSig = ''
  let settleOpSeq = 0
  let settleRaf: number | undefined

  let openWebApps = $derived.by(() => {
    const byId = new Map($webAppsStore.map((a) => [a.id, a]))
    return openWebAppIds
      .map((id) => byId.get(id))
      .filter((a): a is WebAppItem => Boolean(a))
  })
  let closedWebApps = $derived(
    $webAppsStore.filter((a) => !openWebAppIds.includes(a.id))
  )

  let isViewportObscured = $derived(modalOpen || $activeOverlayStore !== null)

  const FLOATING_CUTOUT_SELECTOR =
    '.ctx-menu, .custom-tooltip, .resume-banner, .undo-toast, [data-vinta-cutout]'

  function getScreenBounds(el: HTMLElement) {
    const rect = el.getBoundingClientRect()
    const dpr =
      typeof window !== 'undefined' && window.devicePixelRatio > 0
        ? window.devicePixelRatio
        : 1
    const borderL = el.clientLeft || 0
    const borderT = el.clientTop || 0
    const innerW = el.clientWidth > 0 ? el.clientWidth : rect.width
    const innerH = el.clientHeight > 0 ? el.clientHeight : rect.height
    return {
      x: Math.round((rect.left + borderL) * dpr),
      y: Math.round((rect.top + borderT) * dpr),
      w: Math.max(200, Math.round(innerW * dpr)),
      h: Math.max(160, Math.round(innerH * dpr))
    }
  }

  function syncViewportCutouts(force: boolean = false) {
    if (
      !activeViewportId ||
      !viewportEl ||
      !expanded ||
      $isIslandHiddenStore ||
      isViewportObscured ||
      isDragFallbackHidden ||
      isSettlingViewport ||
      typeof SetWebAppCutoutRects !== 'function'
    ) {
      return
    }
    const vpRect = viewportEl.getBoundingClientRect()
    if (vpRect.width <= 0 || vpRect.height <= 0) return

    const vpLeft = vpRect.left + (viewportEl.clientLeft || 0)
    const vpTop = vpRect.top + (viewportEl.clientTop || 0)
    const vpRight = vpLeft + (viewportEl.clientWidth || vpRect.width)
    const vpBottom = vpTop + (viewportEl.clientHeight || vpRect.height)

    const dpr =
      typeof window !== 'undefined' && window.devicePixelRatio > 0
        ? window.devicePixelRatio
        : 1
    const computedRadius = parseFloat(
      getComputedStyle(viewportEl).borderTopLeftRadius || '14'
    )
    const cornerRadius = Math.max(
      0,
      Math.round(
        Math.max(0, (Number.isFinite(computedRadius) ? computedRadius : 14) - 1) *
          dpr
      )
    )

    const cutouts: WebAppCutoutRect[] = []
    const nodes = document.querySelectorAll<HTMLElement>(
      FLOATING_CUTOUT_SELECTOR
    )
    for (const node of nodes) {
      const r = node.getBoundingClientRect()
      if (r.width <= 0 || r.height <= 0) continue
      const left = Math.max(vpLeft, r.left)
      const top = Math.max(vpTop, r.top)
      const right = Math.min(vpRight, r.right)
      const bottom = Math.min(vpBottom, r.bottom)
      if (right <= left || bottom <= top) continue
      const rawRadius = parseFloat(
        getComputedStyle(node).borderTopLeftRadius || '0'
      )
      const radiusPx = Math.max(
        0,
        Math.round((Number.isFinite(rawRadius) ? rawRadius : 0) * dpr)
      )
      const x = Math.floor((left - vpLeft) * dpr)
      const y = Math.floor((top - vpTop) * dpr)
      const x2 = Math.ceil((right - vpLeft) * dpr)
      const y2 = Math.ceil((bottom - vpTop) * dpr)
      cutouts.push({
        x,
        y,
        w: Math.max(1, x2 - x),
        h: Math.max(1, y2 - y),
        r: radiusPx
      })
    }

    const sig = `${cornerRadius}|${cutouts
      .map((c) => `${c.x},${c.y},${c.w},${c.h},${c.r}`)
      .join(';')}`
    if (!force && sig === lastCutoutSig) return
    lastCutoutSig = sig
    void SetWebAppCutoutRects(cutouts, cornerRadius)
  }

  function cancelPendingSettle() {
    ++settleOpSeq
    isSettlingViewport = false
    if (settleRaf !== undefined) {
      cancelAnimationFrame(settleRaf)
      settleRaf = undefined
    }
  }

  function hideTransientViewport() {
    if (!activeViewportId) return
    if (typeof SetWebAppViewportTransientVisible === 'function') {
      void SetWebAppViewportTransientVisible(false)
    } else {
      void SetWebAppViewportVisible(false)
    }
  }

  function waitForViewportStableAndShow(maxWaitMs: number = 650) {
    if (!activeViewportId || !viewportEl) return
    cancelPendingSettle()
    const seq = ++settleOpSeq
    isSettlingViewport = true
    const startTime = performance.now()
    let prev = getScreenBounds(viewportEl)
    let stableFrames = 0

    const finishReveal = async (el: HTMLElement) => {
      if (seq !== settleOpSeq || !activeViewportId || isViewportObscured || isDraggingIsland) {
        return
      }
      const finalBounds = getScreenBounds(el)
      await SyncWebAppViewportBounds(
        finalBounds.x,
        finalBounds.y,
        finalBounds.w,
        finalBounds.h
      )
      if (seq !== settleOpSeq || !activeViewportId || isViewportObscured || isDraggingIsland) {
        return
      }
      isSettlingViewport = false
      syncViewportCutouts(true)
      if (typeof SetWebAppViewportTransientVisible === 'function') {
        void SetWebAppViewportTransientVisible(true)
      } else {
        void SetWebAppViewportVisible(true)
      }
    }

    const checkFrame = () => {
      settleRaf = undefined
      if (seq !== settleOpSeq || !activeViewportId || !viewportEl || isViewportObscured || isDraggingIsland) {
        isSettlingViewport = false
        return
      }
      const cur = getScreenBounds(viewportEl)
      if (
        cur.x === prev.x &&
        cur.y === prev.y &&
        cur.w === prev.w &&
        cur.h === prev.h
      ) {
        stableFrames += 1
      } else {
        prev = cur
        stableFrames = 0
      }

      if (stableFrames >= 3 || performance.now() - startTime >= maxWaitMs) {
        void finishReveal(viewportEl)
        return
      }
      settleRaf = requestAnimationFrame(checkFrame)
    }

    settleRaf = requestAnimationFrame(checkFrame)
  }

  function hideEmbeddedViewport() {
    cancelPendingSettle()
    lastCutoutSig = ''
    isDraggingIsland = false
    zoomExpanded = false
    if (activeViewportId) {
      void SetWebAppViewportVisible(false)
    }
    $isWebAppViewportOpenStore = false
  }

  function shouldToggleCloseMenu(mode: typeof ctxMode): boolean {
    if (ctxOpen && ctxMode === mode) {
      ctxOpen = false
      return true
    }
    if (
      lastClosedMenuMode === mode &&
      performance.now() - lastClosedMenuAt < 250
    ) {
      lastClosedMenuMode = null
      return true
    }
    return false
  }

  function openAddTabMenu(e: MouseEvent) {
    e.preventDefault()
    e.stopPropagation()
    zoomExpanded = false
    if (!activeWebApp) {
      openAddModal()
      return
    }
    if (shouldToggleCloseMenu('picker')) return
    const target = e.currentTarget as HTMLElement | null
    const rect = target?.getBoundingClientRect()
    ctxMode = 'picker'
    ctxPreferAbove = true
    ctxApp = null
    ctxCoords = rect
      ? { x: Math.round(rect.left), y: Math.round(rect.top - 6) }
      : { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  function openWebApp(app: WebAppItem) {
    if (!openWebAppIds.includes(app.id)) {
      openWebAppIds = [...openWebAppIds, app.id]
    }
    activeWebApp = app
  }

  function closeOpenWebApp(appId: string) {
    openWebAppIds = openWebAppIds.filter((id) => id !== appId)
    mutedWebAppIds = mutedWebAppIds.filter((id) => id !== appId)
    if (activeViewportId === appId) {
      activeViewportId = ''
    }
    void CloseWebAppByID(appId)
    if (activeWebApp?.id === appId) {
      const nextApp =
        openWebAppIds
          .map((id) => $webAppsStore.find((a) => a.id === id))
          .find((a): a is WebAppItem => Boolean(a)) ?? null
      activeWebApp = nextApp
      if (!nextApp) {
        $isWebAppViewportOpenStore = false
      }
    }
  }

  function closeOtherWebApps(keepApp: WebAppItem) {
    const toClose = openWebAppIds.filter((id) => id !== keepApp.id)
    openWebAppIds = [keepApp.id]
    mutedWebAppIds = mutedWebAppIds.filter((id) => id === keepApp.id)
    for (const id of toClose) {
      if (activeViewportId === id) {
        activeViewportId = ''
      }
      void CloseWebAppByID(id)
    }
    activeWebApp = keepApp
  }

  function closeAllWebApps() {
    const toClose = [...openWebAppIds]
    openWebAppIds = []
    mutedWebAppIds = []
    activeViewportId = ''
    activeWebApp = null
    $isWebAppViewportOpenStore = false
    for (const id of toClose) {
      void CloseWebAppByID(id)
    }
  }

  function toggleMuteWebApp(appId: string) {
    const isMuted = mutedWebAppIds.includes(appId)
    const nextMuted = !isMuted
    mutedWebAppIds = nextMuted
      ? [...mutedWebAppIds, appId]
      : mutedWebAppIds.filter((id) => id !== appId)
    if (typeof SetWebAppMuted === 'function') {
      void SetWebAppMuted(appId, nextMuted)
    }
  }

  async function copyWebAppUrl(app: WebAppItem) {
    let url = app.url
    if (
      app.id === activeWebApp?.id &&
      typeof GetWebAppCurrentURL === 'function'
    ) {
      try {
        const liveUrl = await GetWebAppCurrentURL()
        if (liveUrl) url = liveUrl
      } catch {
        // Fallback to saved URL
      }
    }
    if (url && typeof CopyShelfTextToClipboard === 'function') {
      void CopyShelfTextToClipboard(url)
    }
  }

  function handleTabPointerDown(e: PointerEvent, appId: string) {
    if (e.button !== 0 || openWebAppIds.length < 2) return
    const target = e.target as HTMLElement | null
    if (target?.closest('button.webapp-open-pill-close, button.webapp-open-pill-mute')) {
      return
    }
    const startX = e.clientX
    let lastSwapX = startX
    let moved = false

    const onMove = (ev: PointerEvent) => {
      if (!moved && Math.abs(ev.clientX - startX) < 8) return
      moved = true
      draggingTabId = appId
      const deltaFromLast = ev.clientX - lastSwapX
      if (Math.abs(deltaFromLast) < 8) return
      const movingRight = deltaFromLast > 0
      const fromIdx = openWebAppIds.indexOf(appId)
      if (fromIdx < 0) return

      const pills = document.querySelectorAll<HTMLElement>(
        '.webapp-open-pill[data-tab-id]'
      )
      let hoverId: string | null = null
      for (const pill of pills) {
        const id = pill.dataset.tabId
        if (!id || id === appId) continue
        const toIdx = openWebAppIds.indexOf(id)
        if (movingRight && toIdx <= fromIdx) continue
        if (!movingRight && toIdx >= fromIdx) continue
        const r = pill.getBoundingClientRect()
        const mid = r.left + r.width / 2
        if (
          (movingRight && ev.clientX >= mid && ev.clientX <= r.right + 6) ||
          (!movingRight && ev.clientX <= mid && ev.clientX >= r.left - 6)
        ) {
          hoverId = id
          break
        }
      }
      dragOverTabId = hoverId
      if (hoverId) {
        const toIdx = openWebAppIds.indexOf(hoverId)
        if (toIdx >= 0 && fromIdx !== toIdx) {
          const next = [...openWebAppIds]
          const [item] = next.splice(fromIdx, 1)
          next.splice(toIdx, 0, item)
          openWebAppIds = next
          lastSwapX = ev.clientX
          dragOverTabId = null
        }
      }
    }

    const onUp = () => {
      draggingTabId = null
      dragOverTabId = null
      window.removeEventListener('pointermove', onMove, true)
      window.removeEventListener('pointerup', onUp, true)
      window.removeEventListener('pointercancel', onUp, true)
    }

    window.addEventListener('pointermove', onMove, true)
    window.addEventListener('pointerup', onUp, true)
    window.addEventListener('pointercancel', onUp, true)
  }

  $effect(function syncOverlayViewportVisibility() {
    if (!activeViewportId || !expanded || $isIslandHiddenStore || !activeWebApp)
      return
    if (isViewportObscured) {
      cancelPendingSettle()
      void SetWebAppViewportVisible(false)
    } else if (!isDraggingIsland && !isSettlingViewport) {
      void SetWebAppViewportVisible(true)
      requestAnimationFrame(() => syncViewportCutouts(true))
    }
  })

  $effect(function syncContextMenuCutoutEffect() {
    void ctxOpen
    void ctxCoords
    void zoomExpanded
    if (!activeViewportId || !expanded || $isIslandHiddenStore) return
    let cancelled = false
    void tick().then(() => {
      if (!cancelled) {
        syncViewportCutouts(true)
      }
    })
    return () => {
      cancelled = true
    }
  })

  $effect(function collapseZoomOnOutsidePointerEffect() {
    if (!zoomExpanded) return
    const onPointerDown = (e: PointerEvent) => {
      if (zoomGroupEl && !zoomGroupEl.contains(e.target as Node)) {
        zoomExpanded = false
      }
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        zoomExpanded = false
      }
    }
    window.addEventListener('pointerdown', onPointerDown, true)
    window.addEventListener('keydown', onKeyDown)
    return () => {
      window.removeEventListener('pointerdown', onPointerDown, true)
      window.removeEventListener('keydown', onKeyDown)
    }
  })

  function updateActiveZoom(nextZoom: number) {
    if (!activeWebApp) return
    const clamped =
      Math.round(Math.max(0.5, Math.min(1.5, nextZoom)) * 100) / 100
    const targetId = activeWebApp.id
    activeWebApp = { ...activeWebApp, zoom: clamped }
    webAppsStore.update((prev) =>
      prev.map((a) => (a.id === targetId ? { ...a, zoom: clamped } : a))
    )
    void SetWebAppViewportZoom(clamped)
  }

  $effect(function syncEmbeddedViewportEffect() {
    if (!expanded || $isIslandHiddenStore) {
      hideEmbeddedViewport()
      return
    }
    const app = activeWebApp
    const el = viewportEl
    if (!app || !el) {
      hideEmbeddedViewport()
      return
    }

    let cancelled = false
    let resizeRaf: number | undefined
    let lastSyncedBounds: {
      x: number
      y: number
      w: number
      h: number
    } | null = null

    const syncBoundsDedup = (targetEl: HTMLElement) => {
      if (!activeViewportId || !expanded || $isIslandHiddenStore) return
      const b = getScreenBounds(targetEl)
      if (
        lastSyncedBounds &&
        lastSyncedBounds.x === b.x &&
        lastSyncedBounds.y === b.y &&
        lastSyncedBounds.w === b.w &&
        lastSyncedBounds.h === b.h
      ) {
        return
      }
      lastSyncedBounds = b
      void SyncWebAppViewportBounds(b.x, b.y, b.w, b.h)
    }

    const timer = setTimeout(() => {
      if (cancelled) return
      const b = getScreenBounds(el)
      lastSyncedBounds = b
      lastCutoutSig = ''
      activeViewportId = app.id
      $isWebAppViewportOpenStore = true
      void OpenWebAppViewport(
        app.id,
        app.name,
        app.url,
        b.x,
        b.y,
        b.w,
        b.h,
        app.zoom ?? 0.85
      ).then(() => {
        if (!cancelled) {
          requestAnimationFrame(() => syncViewportCutouts(true))
        }
      })
    }, 60)

    const ro = new ResizeObserver(() => {
      if (!activeViewportId || !viewportEl || resizeRaf !== undefined) return
      resizeRaf = requestAnimationFrame(() => {
        resizeRaf = undefined
        if (
          viewportEl &&
          !isViewportObscured &&
          !isDraggingIsland &&
          !isSettlingViewport
        ) {
          syncBoundsDedup(viewportEl)
          syncViewportCutouts()
        }
      })
    })
    ro.observe(el)

    const cutoutResizeObserver = new ResizeObserver(() => {
      if (!isViewportObscured && !isDraggingIsland && !isSettlingViewport) {
        syncViewportCutouts()
      }
    })
    const observeCutouts = () => {
      cutoutResizeObserver.disconnect()
      for (const node of document.querySelectorAll<HTMLElement>(
        FLOATING_CUTOUT_SELECTOR
      )) {
        cutoutResizeObserver.observe(node)
      }
    }

    let cutoutRaf: number | undefined
    const scheduleCutoutSync = () => {
      observeCutouts()
      if (cutoutRaf !== undefined) return
      cutoutRaf = requestAnimationFrame(() => {
        cutoutRaf = undefined
        if (!isViewportObscured && !isDraggingIsland && !isSettlingViewport) {
          syncViewportCutouts()
        }
      })
    }

    const mo = new MutationObserver(scheduleCutoutSync)
    const islandContent = el.closest('.island-content') ?? el.closest('.island')
    if (islandContent) {
      mo.observe(islandContent, { childList: true })
    }
    mo.observe(document.body, { childList: true })
    observeCutouts()

    const unsubResync = Events.OnGlobal('vinta:resync-bounds', () => {
      if (!activeViewportId || !viewportEl || isViewportObscured || isDraggingIsland) {
        return
      }
      observeCutouts()
      syncViewportCutouts(true)
    })

    const unsubMove = Events.OnGlobal('vinta:webapp-sync-bounds', () => {
      if (
        !activeViewportId ||
        !viewportEl ||
        isDraggingIsland ||
        isSettlingViewport
      ) {
        return
      }
      syncBoundsDedup(viewportEl)
      syncViewportCutouts()
    })

    let dragSyncRaf: number | undefined
    let lastDragFrameMs = 0
    let slowDragFrames = 0

    const stopDragSync = () => {
      if (dragSyncRaf !== undefined) {
        cancelAnimationFrame(dragSyncRaf)
        dragSyncRaf = undefined
      }
      lastDragFrameMs = 0
      slowDragFrames = 0
    }

    const runDragSyncFrame = () => {
      if (
        !isDraggingIsland ||
        isDragFallbackHidden ||
        !activeViewportId ||
        !viewportEl
      ) {
        dragSyncRaf = undefined
        return
      }
      const now = performance.now()
      if (lastDragFrameMs > 0 && now - lastDragFrameMs > 48) {
        slowDragFrames += 1
      } else {
        slowDragFrames = 0
      }
      lastDragFrameMs = now

      if (slowDragFrames >= 3) {
        isDragFallbackHidden = true
        stopDragSync()
        hideTransientViewport()
        return
      }

      if (!isViewportObscured && !$isIslandHiddenStore) {
        syncBoundsDedup(viewportEl)
        syncViewportCutouts()
      }
      dragSyncRaf = requestAnimationFrame(runDragSyncFrame)
    }

    let postBounceTimer: ReturnType<typeof setTimeout> | undefined

    const unsubDrag = Events.OnGlobal(
      'vinta:webapp-drag-state',
      (rawEv: unknown) => {
        if (!activeViewportId) return
        const payload =
          (rawEv as { data?: { dragging?: boolean } })?.data ??
          (rawEv as { dragging?: boolean })
        const dragging = Boolean(payload?.dragging)
        if (dragging) {
          if (postBounceTimer !== undefined) {
            clearTimeout(postBounceTimer)
            postBounceTimer = undefined
          }
          cancelPendingSettle()
          if (!isDraggingIsland) {
            isDraggingIsland = true
            isDragFallbackHidden = false
            slowDragFrames = 0
            lastDragFrameMs = 0
            dragSyncRaf = requestAnimationFrame(runDragSyncFrame)
          }
        } else {
          const usedFallback = isDragFallbackHidden
          isDraggingIsland = false
          isDragFallbackHidden = false
          stopDragSync()
          lastSyncedBounds = null
          if (usedFallback) {
            if (!isViewportObscured) {
              waitForViewportStableAndShow(350)
            }
          } else {
            requestAnimationFrame(() => {
              if (!activeViewportId || !viewportEl || isViewportObscured) return
              syncBoundsDedup(viewportEl)
              syncViewportCutouts(true)
            })
            postBounceTimer = setTimeout(() => {
              postBounceTimer = undefined
              if (!activeViewportId || !viewportEl || isViewportObscured) return
              lastSyncedBounds = null
              syncBoundsDedup(viewportEl)
              syncViewportCutouts(true)
            }, 40)
          }
        }
      }
    )

    return () => {
      cancelled = true
      clearTimeout(timer)
      if (postBounceTimer !== undefined) {
        clearTimeout(postBounceTimer)
      }
      stopDragSync()
      cancelPendingSettle()
      if (resizeRaf !== undefined) {
        cancelAnimationFrame(resizeRaf)
        resizeRaf = undefined
      }
      if (cutoutRaf !== undefined) {
        cancelAnimationFrame(cutoutRaf)
        cutoutRaf = undefined
      }
      ro.disconnect()
      cutoutResizeObserver.disconnect()
      mo.disconnect()
      unsubResync()
      unsubMove()
      unsubDrag()
    }
  })

  onDestroy(() => {
    activeViewportId = ''
    $isWebAppViewportOpenStore = false
    void CloseWebAppViewport()
  })

  function openAddModal() {
    editingApp = null
    modalOpen = true
  }

  function openEditModal(app: WebAppItem) {
    editingApp = app
    modalOpen = true
  }

  function removeWebApp(appId: string) {
    if (openWebAppIds.includes(appId)) {
      closeOpenWebApp(appId)
    }
    webAppsStore.update((prev) => prev.filter((a) => a.id !== appId))
  }

  function handleSaveWebApp(data: { name: string; url: string }) {
    const targetId =
      editingApp?.id ??
      (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
        ? crypto.randomUUID()
        : `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`)

    if (editingApp) {
      const urlChanged = editingApp.url !== data.url
      webAppsStore.update((prev) =>
        prev.map((a) =>
          a.id === targetId
            ? {
                ...a,
                name: data.name,
                url: data.url,
                iconDataUrl: urlChanged ? undefined : a.iconDataUrl
              }
            : a
        )
      )
    } else {
      const newApp: WebAppItem = {
        id: targetId,
        name: data.name,
        url: data.url,
        createdAt: Date.now()
      }
      webAppsStore.update((prev) => [...prev, newApp])
      if (activeWebApp) {
        openWebApp(newApp)
      }
    }

    modalOpen = false
    editingApp = null

    void FetchWebAppFavicon(data.url)
      .then((iconDataUrl) => {
        if (!iconDataUrl) return
        webAppsStore.update((prev) =>
          prev.map((a) =>
            a.id === targetId && a.url === data.url ? { ...a, iconDataUrl } : a
          )
        )
      })
      .catch(() => {})
  }

  function handleTileContextMenu(e: MouseEvent, app: WebAppItem) {
    e.preventDefault()
    e.stopPropagation()
    ctxMode = 'tile'
    ctxPreferAbove = false
    ctxApp = app
    ctxCoords = { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  function handleTabContextMenu(e: MouseEvent, app: WebAppItem) {
    e.preventDefault()
    e.stopPropagation()
    ctxMode = 'tab'
    ctxPreferAbove = true
    ctxApp = app
    ctxCoords = { x: e.clientX, y: Math.max(8, e.clientY - 6) }
    ctxOpen = true
  }

  function openSizePresetMenu(e: MouseEvent) {
    e.preventDefault()
    e.stopPropagation()
    zoomExpanded = false
    if (shouldToggleCloseMenu('size')) return
    const target = e.currentTarget as HTMLElement | null
    const rect = target?.getBoundingClientRect()
    ctxMode = 'size'
    ctxPreferAbove = true
    ctxApp = null
    ctxCoords = rect
      ? { x: Math.round(rect.left), y: Math.round(rect.top - 6) }
      : { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  function openMoreActionsMenu(e: MouseEvent) {
    e.preventDefault()
    e.stopPropagation()
    zoomExpanded = false
    if (shouldToggleCloseMenu('more')) return
    const target = e.currentTarget as HTMLElement | null
    const rect = target?.getBoundingClientRect()
    ctxMode = 'more'
    ctxPreferAbove = true
    ctxApp = activeWebApp
    ctxCoords = rect
      ? { x: Math.round(rect.left), y: Math.round(rect.top - 6) }
      : { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  function selectSizePreset(preset: WebAppSizePreset) {
    if ($webAppSizePresetStore === preset) return
    if (activeViewportId && viewportEl && !isViewportObscured) {
      hideTransientViewport()
    }
    $webAppSizePresetStore = preset
    if (activeViewportId && viewportEl && !isViewportObscured) {
      waitForViewportStableAndShow(700)
    }
  }

  function getContextMenuItems(): ContextMenuItem[] {
    if (ctxMode === 'picker') {
      const items: ContextMenuItem[] = closedWebApps.map((app) => ({
        label: app.name,
        icon: Globe,
        iconUrl: app.iconDataUrl,
        action: () => openWebApp(app)
      }))
      if (items.length > 0) {
        items.push({
          label: '',
          divider: true,
          action: () => {}
        })
      }
      items.push({
        label: $tStore('apps.add_web_app'),
        icon: Plus,
        action: () => openAddModal()
      })
      return items
    }
    if (ctxMode === 'size') {
      const active = $webAppSizePresetStore
      return [
        {
          label: $tStore('apps.web_size_wide'),
          icon: active === 'wide' ? Check : Monitor,
          action: () => selectSizePreset('wide')
        },
        {
          label: $tStore('apps.web_size_compact'),
          icon: active === 'compact' ? Check : Square,
          action: () => selectSizePreset('compact')
        },
        {
          label: $tStore('apps.web_size_portrait'),
          icon: active === 'portrait' ? Check : Smartphone,
          action: () => selectSizePreset('portrait')
        },
        {
          label: $tStore('apps.web_size_cinema'),
          icon: active === 'cinema' ? Check : RectangleHorizontal,
          action: () => selectSizePreset('cinema')
        }
      ]
    }
    if (ctxMode === 'more' && activeWebApp) {
      const current = activeWebApp
      return [
        {
          label: $tStore('apps.web_copy_url'),
          icon: Copy,
          action: () => void copyWebAppUrl(current)
        },
        {
          label: $tStore('apps.web_open_browser'),
          icon: ExternalLink,
          action: () => void OpenWebAppInExternalBrowser(current.url)
        },
        {
          label: $tStore('apps.web_edit'),
          icon: Pencil,
          action: () => openEditModal(current)
        },
        {
          label: $tStore('apps.web_clear_data'),
          icon: Trash2,
          action: () => void ClearWebAppSiteData(current.id, current.url)
        },
        {
          label: '',
          divider: true,
          action: () => {}
        },
        {
          label: $tStore('apps.web_close_all'),
          icon: Trash2,
          danger: true,
          action: () => closeAllWebApps()
        }
      ]
    }
    if (!ctxApp) return []
    const target = ctxApp
    if (ctxMode === 'tab') {
      const isMuted = mutedWebAppIds.includes(target.id)
      const items: ContextMenuItem[] = [
        {
          label: isMuted
            ? $tStore('apps.web_unmute')
            : $tStore('apps.web_mute'),
          icon: isMuted ? Volume2 : VolumeX,
          action: () => toggleMuteWebApp(target.id)
        },
        {
          label: $tStore('apps.web_copy_url'),
          icon: Copy,
          action: () => void copyWebAppUrl(target)
        },
        {
          label: $tStore('apps.web_open_browser'),
          icon: ExternalLink,
          action: () => void OpenWebAppInExternalBrowser(target.url)
        },
        {
          label: $tStore('apps.web_edit'),
          icon: Pencil,
          action: () => openEditModal(target)
        },
        {
          label: $tStore('apps.web_clear_data'),
          icon: Trash2,
          action: () => void ClearWebAppSiteData(target.id, target.url)
        },
        {
          label: '',
          divider: true,
          action: () => {}
        },
        {
          label: $tStore('common.close'),
          icon: X,
          danger: true,
          action: () => closeOpenWebApp(target.id)
        }
      ]
      if (openWebApps.length > 1) {
        items.push(
          {
            label: $tStore('apps.web_close_others'),
            icon: X,
            action: () => closeOtherWebApps(target)
          },
          {
            label: $tStore('apps.web_close_all'),
            icon: Trash2,
            danger: true,
            action: () => closeAllWebApps()
          }
        )
      }
      if (target.id === activeWebApp?.id) {
        items.unshift({
          label: $tStore('apps.web_reload'),
          icon: RotateCw,
          action: () => void ReloadWebAppViewport()
        })
      }
      return items
    }
    const tileItems: ContextMenuItem[] = [
      {
        label: $tStore('apps.ctx_open'),
        icon: Globe,
        action: () => openWebApp(target)
      }
    ]
    if (openWebAppIds.includes(target.id)) {
      tileItems.push({
        label: $tStore('common.close'),
        icon: X,
        action: () => closeOpenWebApp(target.id)
      })
    }
    tileItems.push(
      {
        label: $tStore('apps.web_edit'),
        icon: Pencil,
        action: () => openEditModal(target)
      },
      {
        label: $tStore('apps.web_clear_data'),
        icon: Trash2,
        action: () => void ClearWebAppSiteData(target.id, target.url)
      },
      {
        label: $tStore('apps.web_remove'),
        icon: Trash2,
        danger: true,
        action: () => removeWebApp(target.id)
      }
    )
    return tileItems
  }
</script>

<div class="webapp-page" data-vinta="webapp-page">
  <IslandPage {expanded}>
    {#snippet minimal()}
      <div class="webapp-minimal-pill">
        <Globe size={14} class="webapp-minimal-icon" />
        <span class="webapp-minimal-label">
          {activeWebApp ? activeWebApp.name : $tStore('apps.tab_web')}
        </span>
      </div>
    {/snippet}

    {#snippet expandedContent()}
      {@const activeMuted = activeWebApp
        ? mutedWebAppIds.includes(activeWebApp.id)
        : false}
      <div class="webapp-viewer">
        {#if activeWebApp}
          <div
            class="webapp-viewport"
            class:is-live={Boolean(activeViewportId)}
            bind:this={viewportEl}
          >
            <div class="webapp-loading" aria-live="polite">
              <span class="webapp-loading-spinner" aria-hidden="true"></span>
              <span>{$tStore('common.loading')}</span>
            </div>
          </div>
        {:else}
          <div class="webapp-viewport is-start-page">
            <ScrollView class="webapp-scroll">
              <BentoCard
                variant="announcement"
                color="amber"
                class="webapp-notice"
              >
                <div class="webapp-notice-row">
                  <Info size={16} class="webapp-notice-icon" />
                  <div class="webapp-notice-copy">
                    <strong class="webapp-notice-title">
                      {$tStore('apps.web_warning_title')}
                    </strong>
                    <p class="webapp-notice-desc">
                      {$tStore('apps.web_warning_desc')}
                    </p>
                  </div>
                </div>
              </BentoCard>
              {#if $webAppsStore.length === 0}
                <div class="webapp-empty">
                  <Globe size={24} class="webapp-empty-icon" />
                  <span class="webapp-empty-title">
                    {$tStore('apps.web_empty_title')}
                  </span>
                  <span class="webapp-empty-desc">
                    {$tStore('apps.web_empty_desc')}
                  </span>
                  <HeaderActionButton variant="hero" onclick={openAddModal}>
                    <Plus size={14} strokeWidth={2.2} />
                    <span>{$tStore('apps.add_web_app')}</span>
                  </HeaderActionButton>
                </div>
              {:else}
                <div class="webapp-grid">
                  {#each $webAppsStore as wApp (wApp.id)}
                    <AppTileCard
                      variant="web"
                      id={wApp.id}
                      name={wApp.name}
                      iconUri={wApp.iconDataUrl ?? null}
                      hasUpdateDot={openWebAppIds.includes(wApp.id)}
                      tooltipText={wApp.url}
                      onContextMenu={(e) => handleTileContextMenu(e, wApp)}
                      onClick={() => openWebApp(wApp)}
                    />
                  {/each}
                  <button
                    type="button"
                    class="webapp-add-tile"
                    aria-label={$tStore('apps.add_web_app')}
                    use:islandTooltip={{
                      text: $tStore('apps.add_web_app'),
                      position: 'top'
                    }}
                    onclick={openAddModal}
                  >
                    <Plus size={20} />
                  </button>
                </div>
              {/if}
            </ScrollView>
          </div>
        {/if}

        <div class="webapp-bottom-dock">
          <div class="webapp-controls-row">
            <div class="webapp-controls-group">
              <HeaderActionButton
                variant="ghost"
                disabled={!activeWebApp}
                onclick={() => void WebAppGoBack()}
                tooltip={{
                  text: $tStore('apps.web_nav_back'),
                  position: 'top'
                }}
                ariaLabel={$tStore('apps.web_nav_back')}
              >
                <ChevronLeft size={14} />
              </HeaderActionButton>
              <HeaderActionButton
                variant="ghost"
                disabled={!activeWebApp}
                onclick={() => void WebAppGoForward()}
                tooltip={{
                  text: $tStore('apps.web_nav_forward'),
                  position: 'top'
                }}
                ariaLabel={$tStore('apps.web_nav_forward')}
              >
                <ChevronRight size={14} />
              </HeaderActionButton>
              <HeaderActionButton
                variant="ghost"
                disabled={!activeWebApp}
                onclick={() => void ReloadWebAppViewport()}
                tooltip={{
                  text: $tStore('apps.web_reload'),
                  position: 'top'
                }}
                ariaLabel={$tStore('apps.web_reload')}
              >
                <RotateCw size={14} />
              </HeaderActionButton>
              <HeaderActionButton
                variant="ghost"
                disabled={!activeWebApp}
                onclick={() => activeWebApp && toggleMuteWebApp(activeWebApp.id)}
                tooltip={{
                  text: activeMuted
                    ? $tStore('apps.web_unmute')
                    : $tStore('apps.web_mute'),
                  position: 'top'
                }}
                ariaLabel={activeMuted
                  ? $tStore('apps.web_unmute')
                  : $tStore('apps.web_mute')}
              >
                {#if activeMuted}
                  <VolumeX size={14} />
                {:else}
                  <Volume2 size={14} />
                {/if}
              </HeaderActionButton>
            </div>

            <div class="webapp-controls-group">
              {#if activeWebApp}
                <div class="webapp-zoom-anchor" bind:this={zoomGroupEl}>
                  <button
                    type="button"
                    class="webapp-zoom-badge"
                    class:is-open={zoomExpanded}
                    onclick={(e) => {
                      e.stopPropagation()
                      ctxOpen = false
                      zoomExpanded = !zoomExpanded
                    }}
                    use:islandTooltip={{
                      text: $tStore('apps.web_zoom_toggle'),
                      position: 'top'
                    }}
                    aria-expanded={zoomExpanded}
                    aria-label={$tStore('apps.web_zoom_toggle')}
                  >
                    <ZoomIn size={12} />
                    <span>{Math.round((activeWebApp.zoom ?? 0.85) * 100)}%</span>
                  </button>
                  {#if zoomExpanded}
                    <div
                      class="webapp-zoom-popover no-swipe"
                      data-vinta-cutout="true"
                      role="group"
                      aria-label={$tStore('apps.web_zoom_toggle')}
                      onclick={(e) => e.stopPropagation()}
                    >
                      <button
                        type="button"
                        class="webapp-zoom-pop-btn"
                        disabled={(activeWebApp.zoom ?? 0.85) >= 1.5}
                        onclick={() =>
                          updateActiveZoom((activeWebApp?.zoom ?? 0.85) + 0.1)}
                        aria-label={$tStore('apps.web_zoom_in')}
                      >
                        <Plus size={14} />
                      </button>
                      <button
                        type="button"
                        class="webapp-zoom-pop-reset"
                        onclick={() => updateActiveZoom(0.85)}
                        aria-label={$tStore('apps.web_zoom_reset')}
                      >
                        {Math.round((activeWebApp.zoom ?? 0.85) * 100)}%
                      </button>
                      <button
                        type="button"
                        class="webapp-zoom-pop-btn"
                        disabled={(activeWebApp.zoom ?? 0.85) <= 0.5}
                        onclick={() =>
                          updateActiveZoom((activeWebApp?.zoom ?? 0.85) - 0.1)}
                        aria-label={$tStore('apps.web_zoom_out')}
                      >
                        <Minus size={14} />
                      </button>
                    </div>
                  {/if}
                </div>
              {/if}
              <HeaderActionButton
                variant="ghost"
                onclick={openSizePresetMenu}
                tooltip={{
                  text: $tStore('apps.web_size_preset'),
                  position: 'top'
                }}
                ariaLabel={$tStore('apps.web_size_preset')}
              >
                {#if $webAppSizePresetStore === 'portrait'}
                  <Smartphone size={14} />
                {:else if $webAppSizePresetStore === 'compact'}
                  <Square size={14} />
                {:else if $webAppSizePresetStore === 'cinema'}
                  <RectangleHorizontal size={14} />
                {:else}
                  <Monitor size={14} />
                {/if}
              </HeaderActionButton>
              {#if activeWebApp}
                <HeaderActionButton
                  variant="ghost"
                  onclick={openMoreActionsMenu}
                  tooltip={{ text: $tStore('common.more'), position: 'top' }}
                  ariaLabel={$tStore('common.more')}
                >
                  <EllipsisVertical size={14} />
                </HeaderActionButton>
              {/if}
            </div>
          </div>

          <div class="webapp-tabs-row">
            <div
              class="webapp-open-tabs"
              role="tablist"
              onwheel={(e) => {
                if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) {
                  e.currentTarget.scrollLeft += e.deltaY
                  e.preventDefault()
                }
              }}
            >
              {#each openWebApps as openApp (openApp.id)}
                {@const isTabActive = openApp.id === activeWebApp?.id}
                {@const isTabMuted = mutedWebAppIds.includes(openApp.id)}
                <div
                  class="webapp-open-pill"
                  class:is-active={isTabActive}
                  class:is-icon-only={!isTabActive}
                  class:is-dragging={draggingTabId === openApp.id}
                  class:is-drag-over={dragOverTabId === openApp.id}
                  data-tab-id={openApp.id}
                  onpointerdown={(e) => handleTabPointerDown(e, openApp.id)}
                  use:islandTooltip={isTabActive
                    ? undefined
                    : { text: openApp.name, position: 'top' }}
                  oncontextmenu={(e) => handleTabContextMenu(e, openApp)}
                >
                  <button
                    type="button"
                    role="tab"
                    aria-selected={isTabActive}
                    aria-label={openApp.name}
                    class="webapp-open-pill-trigger"
                    onclick={() => openWebApp(openApp)}
                  >
                    {#if openApp.iconDataUrl}
                      <img
                        src={openApp.iconDataUrl}
                        alt=""
                        class="webapp-viewer-favicon"
                      />
                    {:else}
                      <Globe size={12} class="webapp-viewer-icon" />
                    {/if}
                    {#if isTabActive}
                      <span class="webapp-open-pill-name">
                        {openApp.name}
                      </span>
                    {/if}
                  </button>
                  {#if isTabMuted && isTabActive}
                    <button
                      type="button"
                      class="webapp-open-pill-mute"
                      aria-label={$tStore('apps.web_unmute')}
                      use:islandTooltip={{
                        text: $tStore('apps.web_unmute'),
                        position: 'top'
                      }}
                      onclick={(e) => {
                        e.stopPropagation()
                        toggleMuteWebApp(openApp.id)
                      }}
                    >
                      <VolumeX size={12} />
                    </button>
                  {/if}
                  {#if isTabActive}
                    <button
                      type="button"
                      class="webapp-open-pill-close"
                      aria-label={$tStore('common.close')}
                      onclick={(e) => {
                        e.stopPropagation()
                        closeOpenWebApp(openApp.id)
                      }}
                    >
                      <X size={12} />
                    </button>
                  {/if}
                </div>
              {/each}
              <div class="webapp-add-group">
                <HeaderActionButton
                  variant="ghost"
                  onclick={openAddTabMenu}
                  tooltip={{
                    text: $tStore('apps.add_web_app'),
                    position: 'top'
                  }}
                  ariaLabel={$tStore('apps.add_web_app')}
                >
                  <Plus size={14} />
                </HeaderActionButton>
              </div>
            </div>

            <div class="webapp-tabs-meta">
              <span class="webapp-tabs-count">
                {openWebApps.length > 0
                  ? `${openWebApps.length} ${$tStore('apps.web_open_count')}`
                  : $tStore('apps.web_ready_label')}
              </span>
              {#if openWebApps.length > 0}
                <HeaderActionButton
                  variant="ghost"
                  onclick={closeAllWebApps}
                  tooltip={{
                    text: $tStore('apps.web_close_all'),
                    position: 'top'
                  }}
                  ariaLabel={$tStore('apps.web_close_all')}
                >
                  <Trash2 size={14} />
                </HeaderActionButton>
              {/if}
            </div>
          </div>
        </div>
      </div>
      <WebAppModal
        isOpen={modalOpen}
        {editingApp}
        onClose={() => {
          modalOpen = false
          editingApp = null
        }}
        onSave={handleSaveWebApp}
      />
    {/snippet}
  </IslandPage>
</div>

{#if ctxOpen}
  <CustomContextMenu
    x={ctxCoords.x}
    y={ctxCoords.y}
    preferAbove={ctxPreferAbove}
    instant={Boolean(activeWebApp)}
    items={getContextMenuItems()}
    onclose={() => {
      lastClosedMenuMode = ctxMode
      lastClosedMenuAt = performance.now()
      ctxOpen = false
    }}
  />
{/if}

<style src="./styles/WebAppPage.css"></style>
