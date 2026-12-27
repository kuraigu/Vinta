<!--
  @fileoverview Overlay page hosting the searchable Apps launcher on top of the active workspace
  without resetting underlying workspace state.
-->
<script lang="ts">
  import { getContext, onMount } from 'svelte'
  import { get } from 'svelte/store'
  import { Events } from '$lib/events'
  import {
    Search,
    ArrowUpRight,
    AppWindow,
    Grid,
    Pin,
    PinOff,
    PanelTop,
    RefreshCw,
    FolderOpen,
    Copy,
    Trash2,
    ExternalLink,
    Calculator,
    Terminal
  } from 'lucide-svelte'
  import OverlayPage from '../../components/OverlayPage.svelte'
  import HorizontalTabSelection, {
    type TabItem
  } from '../../components/HorizontalTabSelection.svelte'
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../../components/CustomContextMenu.svelte'
  import SearchInput from '../../components/SearchInput.svelte'
  import ScrollView from '../../components/ScrollView.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    LaunchWindowsApp,
    CopyShelfTextToClipboard,
    RevealShelfFileInExplorer
  } from '../../../bindings/Vinta/backend/app.js'
  import {
    nativeIconsStore,
    requestNativeAppIcon
  } from '../../services/iconService'
  import {
    evaluateExpression,
    isCalculationError
  } from '../../utils/calculatorEngine'
  import {
    createBuiltInApps,
    createQuickCommands,
    type AppCategory,
    type DesktopAppItem
  } from './apps/appsRegistry'
  import {
    desktopAppsStore,
    desktopAppsLoadedStore,
    desktopAppsLoadingStore,
    loadDesktopApps,
    prewarmDesktopApps,
    ensureDesktopAppsEventSubscription,
    getDesktopAppIconTarget,
    getDesktopAppIconKey,
    hasRequestedDesktopIcon,
    markDesktopIconRequested
  } from './apps/desktopAppsCache'
  import { ALL_PINNABLE_DOCK_PAGES } from '../../controllers/pageRegistry'
  import AppTileCard from './apps/AppTileCard.svelte'
  import {
    notifData,
    activeOverlayStore,
    appsOverlayTabStore,
    dockPinnedAppsStore,
    pageVisibilityStore,
    updateInfoStore,
    launcherUsageStore,
    launcherPinnedIdsStore,
    recordLauncherUsage,
    tStore,
    type IslandConfig,
    type OverlayPageId,
    type AppsOverlayTab,
    type NotificationsOverlayTab
  } from '../../store'
  import { isEditableEventTarget } from '../../utils/keyboardGuard'

  interface Props {
    onClose: () => void
  }

  let { onClose }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  const openOverlay =
    getContext<
      (
        overlay: OverlayPageId,
        options?: { tab?: NotificationsOverlayTab }
      ) => void
    >('openOverlay')

  function openWorkspace(page: unknown, pageConfig: IslandConfig) {
    onClose()
    navigate(page, pageConfig, true)
  }

  const DESKTOP_BATCH_SIZE = 35
  const DESKTOP_SEARCH_LIMIT = 25

  let searchQuery = $state('')
  let selectedIndex = $state(-1)
  let visibleDesktopCount = $state(DESKTOP_BATCH_SIZE)
  let desktopSentinelEl = $state<HTMLDivElement | null>(null)
  let copiedMathFeedback = $state(false)
  let gridHostEl = $state<HTMLDivElement | null>(null)
  let searchInputRef = $state<{ focus: () => void } | null>(null)
  let ctxOpen = $state(false)
  let ctxCoords = $state({ x: 0, y: 0 })
  let ctxTileKey = $state<string | null>(null)

  const launcherTabs = $derived<TabItem<AppsOverlayTab>[]>([
    { id: 'island', label: $tStore('apps.tab_island'), icon: Grid },
    { id: 'desktop', label: $tStore('apps.tab_desktop'), icon: AppWindow }
  ])

  function recordLaunchUsage(tileKey: string) {
    recordLauncherUsage(tileKey)
  }

  function ensureDesktopAppsLoaded() {
    if (
      $appsOverlayTabStore === 'desktop' &&
      !$desktopAppsLoadedStore &&
      !$desktopAppsLoadingStore
    ) {
      void loadDesktopApps(false)
    }
  }
  $effect(ensureDesktopAppsLoaded)

  onMount(() => {
    ensureDesktopAppsEventSubscription()

    const focusSearch = () => {
      selectedIndex = -1
      requestAnimationFrame(() => {
        searchInputRef?.focus()
      })
    }
    focusSearch()

    let idleHandle: number | null = null
    let fallbackTimer: ReturnType<typeof setTimeout> | null = null
    const runPrewarm = () => {
      prewarmDesktopApps(get(launcherPinnedIdsStore))
    }
    if (get(appsOverlayTabStore) === 'desktop') {
      runPrewarm()
    } else if (typeof window !== 'undefined' && 'requestIdleCallback' in window) {
      idleHandle = window.requestIdleCallback(runPrewarm, { timeout: 1500 })
    } else {
      fallbackTimer = setTimeout(runPrewarm, 150)
    }

    const unsubFocus = Events.OnGlobal('vinta:focus-apps-search', focusSearch)
    return () => {
      unsubFocus()
      if (
        idleHandle !== null &&
        typeof window !== 'undefined' &&
        'cancelIdleCallback' in window
      ) {
        window.cancelIdleCallback(idleHandle)
      }
      if (fallbackTimer !== null) {
        clearTimeout(fallbackTimer)
      }
    }
  })

  const allApps = createBuiltInApps({ openWorkspace, openOverlay, onClose })
  const quickCommands = createQuickCommands({
    openWorkspace,
    openOverlay,
    onClose
  })

  let resolvedApps = $derived(
    allApps
      .map((app) => ({
        ...app,
        tileKey: `island:${app.id}`,
        name: $tStore(app.nameKey),
        desc: $tStore(app.descKey)
      }))
      .sort((a, b) => a.name.localeCompare(b.name))
  )

  const trimmedQuery = $derived(searchQuery.trim())
  const isCommandMode = $derived(trimmedQuery.startsWith('>'))
  const isWebSearchMode = $derived(trimmedQuery.startsWith('?'))
  const webSearchTerm = $derived(
    isWebSearchMode ? trimmedQuery.slice(1).trim() : ''
  )

  const mathEvaluation = $derived.by(() => {
    if (!trimmedQuery || isCommandMode || isWebSearchMode) return null
    const rawExpr = trimmedQuery.startsWith('=')
      ? trimmedQuery.slice(1).trim()
      : trimmedQuery
    if (!rawExpr) return null
    const looksLikeMath =
      trimmedQuery.startsWith('=') ||
      (/^[0-9(\s]/.test(rawExpr) && /[+\-*/%^()]/.test(rawExpr))
    if (!looksLikeMath) return null
    const res = evaluateExpression(rawExpr)
    if (!res || isCalculationError(res)) return null
    return { expr: rawExpr, result: res }
  })

  const filteredCommands = $derived.by(() => {
    if (!isCommandMode) return []
    const q = trimmedQuery.slice(1).trim().toLowerCase()
    const resolved = quickCommands.map((c) => ({
      ...c,
      title: $tStore(c.titleKey),
      desc: $tStore(c.descKey)
    }))
    if (!q) return resolved
    return resolved.filter(
      (c) =>
        c.title.toLowerCase().includes(q) ||
        c.desc.toLowerCase().includes(q) ||
        c.keywords.toLowerCase().includes(q)
    )
  })

  let filteredApps = $derived.by(() => {
    if (isCommandMode || isWebSearchMode) return []
    const q = trimmedQuery.toLowerCase()
    const matches = !q
      ? resolvedApps
      : resolvedApps.filter(
          (a) =>
            a.name.toLowerCase().includes(q) || a.desc.toLowerCase().includes(q)
        )
    return sortByPinAndUsage(matches, 'island:')
  })

  let filteredDesktopApps = $derived.by(() => {
    if (isCommandMode || isWebSearchMode) return []
    const q = trimmedQuery.toLowerCase()
    const matches = !q
      ? $desktopAppsStore
      : $desktopAppsStore.filter((a) => a.name.toLowerCase().includes(q))
    return sortByPinAndUsage(matches, 'desktop:')
  })

  const omniOffset = $derived(mathEvaluation ? 1 : 0)

  const pinnedSet = $derived(new Set($launcherPinnedIdsStore))

  function sortByPinAndUsage<T extends { id: string; name: string }>(
    list: T[],
    prefix: 'island:' | 'desktop:'
  ): T[] {
    return [...list].sort((a, b) => {
      const ka = `${prefix}${a.id}`
      const kb = `${prefix}${b.id}`
      const pa = pinnedSet.has(ka) ? 1 : 0
      const pb = pinnedSet.has(kb) ? 1 : 0
      if (pa !== pb) return pb - pa
      const la = $launcherUsageStore[ka]?.lastUsedAt ?? 0
      const lb = $launcherUsageStore[kb]?.lastUsedAt ?? 0
      if (la !== lb) return lb - la
      const ua = $launcherUsageStore[ka]?.count ?? 0
      const ub = $launcherUsageStore[kb]?.count ?? 0
      if (ua !== ub) return ub - ua
      return a.name.localeCompare(b.name)
    })
  }

  const pinnedIsland = $derived.by(() => {
    if (trimmedQuery) return []
    return sortByPinAndUsage(
      resolvedApps.filter((a) => pinnedSet.has(a.tileKey)),
      'island:'
    )
  })

  const recentIsland = $derived.by(() => {
    if (trimmedQuery) return []
    return sortByPinAndUsage(
      resolvedApps.filter(
        (a) =>
          !pinnedSet.has(a.tileKey) &&
          ($launcherUsageStore[a.tileKey]?.count ?? 0) > 0
      ),
      'island:'
    ).slice(0, 4)
  })

  const APP_CATEGORY_ORDER: AppCategory[] = [
    'productivity',
    'media',
    'developer',
    'system'
  ]

  const categorizedIslandApps = $derived.by(() => {
    const groups: {
      category: AppCategory
      labelKey: string
      items: typeof resolvedApps
    }[] = []
    for (const cat of APP_CATEGORY_ORDER) {
      const items = resolvedApps.filter((a) => a.category === cat)
      if (items.length > 0) {
        groups.push({
          category: cat,
          labelKey: `apps.cat_${cat}`,
          items
        })
      }
    }
    return groups
  })

  const orderedCategoryApps = $derived(
    categorizedIslandApps.flatMap((g) => g.items)
  )

  const orderedIndexById = $derived.by(() => {
    const map: Record<string, number> = {}
    orderedCategoryApps.forEach((app, idx) => {
      map[app.id] = idx
    })
    return map
  })

  const visibleDesktopApps = $derived(
    $desktopAppsStore.slice(0, visibleDesktopCount)
  )

  function resetDesktopBatchOnFilterOrTab() {
    void $appsOverlayTabStore
    void trimmedQuery
    visibleDesktopCount = DESKTOP_BATCH_SIZE
  }
  $effect(resetDesktopBatchOnFilterOrTab)

  function observeDesktopSentinel() {
    if (
      $appsOverlayTabStore !== 'desktop' ||
      trimmedQuery.length > 0 ||
      !desktopSentinelEl ||
      visibleDesktopCount >= $desktopAppsStore.length ||
      typeof IntersectionObserver === 'undefined'
    ) {
      return
    }
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries.some((entry) => entry.isIntersecting)) {
          visibleDesktopCount = Math.min(
            $desktopAppsStore.length,
            visibleDesktopCount + DESKTOP_BATCH_SIZE
          )
        }
      },
      { root: gridHostEl, rootMargin: '120px 0px' }
    )
    observer.observe(desktopSentinelEl)
    return () => observer.disconnect()
  }
  $effect(observeDesktopSentinel)

  const pinnedDesktop = $derived.by(() => {
    if (trimmedQuery) return []
    return sortByPinAndUsage(
      $desktopAppsStore.filter((a) => pinnedSet.has(`desktop:${a.id}`)),
      'desktop:'
    )
  })

  const recentDesktop = $derived.by(() => {
    if (trimmedQuery) return []
    return sortByPinAndUsage(
      $desktopAppsStore.filter((a) => {
        const k = `desktop:${a.id}`
        return !pinnedSet.has(k) && ($launcherUsageStore[k]?.count ?? 0) > 0
      }),
      'desktop:'
    ).slice(0, 4)
  })

  function launchDesktopApp(app: DesktopAppItem) {
    recordLaunchUsage(`desktop:${app.id}`)
    void LaunchWindowsApp(app.target)
    onClose()
    Events.Emit('vinta:collapse-island')
  }

  function launchIslandApp(app: (typeof resolvedApps)[number]) {
    recordLaunchUsage(app.tileKey)
    app.action()
  }

  const desktopAppById = $derived.by(() => {
    const map: Record<string, DesktopAppItem> = {}
    for (const app of $desktopAppsStore) {
      map[app.id] = app
    }
    return map
  })

  const desktopIconKeyById = $derived.by(() => {
    const map: Record<string, string> = {}
    for (const app of $desktopAppsStore) {
      map[app.id] = getDesktopAppIconKey(app)
    }
    return map
  })

  function getCachedDesktopAppIcon(app: DesktopAppItem): string {
    const k = desktopIconKeyById[app.id]
    return (k && $nativeIconsStore[k]) || ''
  }

  function observeVisibleDesktopIcons() {
    if (
      $appsOverlayTabStore !== 'desktop' ||
      !gridHostEl ||
      typeof IntersectionObserver === 'undefined'
    ) {
      return
    }
    void trimmedQuery
    void visibleDesktopCount
    void $desktopAppsStore
    void pinnedDesktop.length
    void recentDesktop.length

    const tileEls = gridHostEl.querySelectorAll<HTMLElement>(
      '[data-desktop-icon-id]'
    )
    if (tileEls.length === 0) return

    let cancelled = false
    let flushTimer: ReturnType<typeof setTimeout> | null = null
    const pendingQueue: DesktopAppItem[] = []
    const queuedKeys: Record<string, true> = Object.create(null)
    const batchSize = 12

    const flushBatch = () => {
      flushTimer = null
      if (cancelled || pendingQueue.length === 0) return
      const slice = pendingQueue.splice(0, batchSize)
      for (const app of slice) {
        const key = desktopIconKeyById[app.id]
        if (!key || hasRequestedDesktopIcon(key)) continue
        markDesktopIconRequested(key)
        requestNativeAppIcon(app.sourceApp, getDesktopAppIconTarget(app))
      }
      if (pendingQueue.length > 0 && !cancelled) {
        flushTimer = setTimeout(flushBatch, 16)
      }
    }

    const observer = new IntersectionObserver(
      (entries) => {
        if (cancelled) return
        const cachedIcons = get(nativeIconsStore)
        let added = false
        for (const entry of entries) {
          if (!entry.isIntersecting) continue
          const target = entry.target as HTMLElement
          observer.unobserve(target)
          const appId = target.dataset.desktopIconId
          if (!appId) continue
          const app = desktopAppById[appId]
          const key = desktopIconKeyById[appId]
          if (
            !app ||
            !key ||
            hasRequestedDesktopIcon(key) ||
            queuedKeys[key] ||
            cachedIcons[key]
          ) {
            continue
          }
          queuedKeys[key] = true
          pendingQueue.push(app)
          added = true
        }
        if (added && flushTimer === null) {
          flushBatch()
        }
      },
      { root: gridHostEl, rootMargin: '60px 0px', threshold: 0.01 }
    )

    const initialCachedIcons = get(nativeIconsStore)
    for (const el of tileEls) {
      const appId = el.dataset.desktopIconId
      if (!appId) continue
      const key = desktopIconKeyById[appId]
      if (!key || hasRequestedDesktopIcon(key) || initialCachedIcons[key]) {
        continue
      }
      observer.observe(el)
    }

    return () => {
      cancelled = true
      if (flushTimer !== null) {
        clearTimeout(flushTimer)
        flushTimer = null
      }
      observer.disconnect()
    }
  }
  $effect(observeVisibleDesktopIcons)

  function copyMathResult(val: string) {
    void CopyShelfTextToClipboard(val).catch(() =>
      navigator.clipboard?.writeText(val)
    )
    copiedMathFeedback = true
    setTimeout(() => {
      copiedMathFeedback = false
    }, 1200)
  }

  function openWebSearch(term: string) {
    if (!term) return
    window.open(
      `https://www.google.com/search?q=${encodeURIComponent(term)}`,
      '_blank',
      'noopener,noreferrer'
    )
    onClose()
  }

  $effect(function resetAppsSelectionOnFilterChange() {
    const hasQuery = trimmedQuery.length > 0
    void $appsOverlayTabStore
    selectedIndex = hasQuery ? 0 : -1
  })

  function focusAndScrollSelectedTile(index: number) {
    if (!gridHostEl) return
    const tiles = gridHostEl.querySelectorAll<HTMLElement>('[data-omni-item]')
    const el = tiles[index]
    if (!el) return
    el.focus({ preventScroll: true })
    el.scrollIntoView({ block: 'nearest' })
  }

  function moveSelection(nextIndex: number) {
    selectedIndex = nextIndex
    requestAnimationFrame(() => focusAndScrollSelectedTile(nextIndex))
  }

  function findVerticalNeighborIndex(
    itemEls: HTMLElement[],
    currentIdx: number,
    direction: -1 | 1
  ): number {
    if (itemEls.length <= 1) return 0
    const rows: { top: number; items: { idx: number; centerX: number }[] }[] = []
    let currentRowIdx = 0
    let targetCenterX = 0

    for (let i = 0; i < itemEls.length; i++) {
      const rect = itemEls[i].getBoundingClientRect()
      const centerX = rect.left + rect.width / 2
      const lastRow = rows[rows.length - 1]
      if (lastRow && Math.abs(rect.top - lastRow.top) <= 10) {
        lastRow.items.push({ idx: i, centerX })
      } else {
        rows.push({ top: rect.top, items: [{ idx: i, centerX }] })
      }
      if (i === currentIdx) {
        currentRowIdx = rows.length - 1
        targetCenterX = centerX
      }
    }

    const nextRowIdx = currentRowIdx + direction
    if (nextRowIdx < 0) return 0
    if (nextRowIdx >= rows.length) return itemEls.length - 1

    const targetRow = rows[nextRowIdx].items
    let bestIdx = targetRow[0].idx
    let bestDist = Math.abs(targetRow[0].centerX - targetCenterX)
    for (let j = 1; j < targetRow.length; j++) {
      const dist = Math.abs(targetRow[j].centerX - targetCenterX)
      if (dist < bestDist) {
        bestDist = dist
        bestIdx = targetRow[j].idx
      }
    }
    return bestIdx
  }

  function handleTileContextMenu(e: MouseEvent, tileKey: string) {
    e.preventDefault()
    e.stopPropagation()
    ctxTileKey = tileKey
    ctxCoords = { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  function getTileContextMenuItems(): ContextMenuItem[] {
    if (!ctxTileKey) return []
    const key = ctxTileKey
    const isPinned = pinnedSet.has(key)
    const hasUsage = ($launcherUsageStore[key]?.count ?? 0) > 0
    const isDesktop = key.startsWith('desktop:')
    const rawId = isDesktop
      ? key.slice('desktop:'.length)
      : key.slice('island:'.length)
    const desktopItem = isDesktop
      ? $desktopAppsStore.find((d) => d.id === rawId)
      : undefined
    const islandItem = !isDesktop
      ? resolvedApps.find((a) => a.id === rawId)
      : undefined

    const items: ContextMenuItem[] = []

    if (desktopItem || islandItem) {
      items.push({
        label: $tStore('common.open'),
        icon: ExternalLink,
        action: () => {
          if (desktopItem) launchDesktopApp(desktopItem)
          else if (islandItem) launchIslandApp(islandItem)
        }
      })
    }

    items.push({
      label: isPinned ? $tStore('apps.unpin') : $tStore('apps.pin'),
      icon: isPinned ? PinOff : Pin,
      action: () => {
        launcherPinnedIdsStore.update((prev) =>
          isPinned ? prev.filter((k) => k !== key) : [key, ...prev]
        )
      }
    })

    if (islandItem) {
      const dockPage = ALL_PINNABLE_DOCK_PAGES.find(
        (p) => p.id === islandItem.id
      )
      if (dockPage?.pinKey) {
        const pinKey = dockPage.pinKey
        const isDockPinned =
          pinKey === 'webapps'
            ? $dockPinnedAppsStore.webapps !== false
            : Boolean($dockPinnedAppsStore[pinKey])
        items.push({
          label: isDockPinned
            ? $tStore('dock.unpin_from_dock')
            : $tStore('dock.pin_to_dock'),
          icon: PanelTop,
          action: () => {
            dockPinnedAppsStore.update((prev) => ({
              ...prev,
              [pinKey]: !isDockPinned
            }))
          }
        })
      }
    }

    if (hasUsage) {
      items.push({
        label: $tStore('apps.ctx_remove_recent'),
        icon: Trash2,
        action: () => {
          launcherUsageStore.update((prev) => {
            const next = { ...prev }
            delete next[key]
            return next
          })
        }
      })
    }

    if (desktopItem) {
      if (desktopItem.kind === 'shortcut' && desktopItem.target) {
        items.push({
          label: $tStore('apps.ctx_open_location'),
          icon: FolderOpen,
          action: () => {
            void RevealShelfFileInExplorer(desktopItem.target)
          }
        })
      }
      items.push({
        label: $tStore('apps.ctx_copy_name'),
        icon: Copy,
        action: () => {
          void CopyShelfTextToClipboard(desktopItem.name).catch(() =>
            navigator.clipboard?.writeText(desktopItem.name)
          )
        }
      })
    }

    return items
  }

  function handleAppsKeyDown(e: KeyboardEvent) {
    if ($activeOverlayStore !== 'apps') return
    if (e.ctrlKey && !e.altKey && e.key === 'Tab') {
      e.preventDefault()
      $appsOverlayTabStore =
        $appsOverlayTabStore === 'island' ? 'desktop' : 'island'
      return
    }
    const isOverlayInput =
      e.target instanceof HTMLInputElement &&
      Boolean(e.target.closest('[data-vinta="apps-overlay-page"]'))

    if (isEditableEventTarget(e.target) && !isOverlayInput) {
      return
    }

    if (
      !isOverlayInput &&
      !ctxOpen &&
      !e.ctrlKey &&
      !e.metaKey &&
      !e.altKey
    ) {
      if (e.key.length === 1 && e.key !== '/' && e.key !== ' ') {
        e.preventDefault()
        searchQuery += e.key
        searchInputRef?.focus()
        return
      }
      if (e.key === 'Backspace' && searchQuery.length > 0) {
        e.preventDefault()
        searchQuery = searchQuery.slice(0, -1)
        searchInputRef?.focus()
        return
      }
    }

    const itemEls = gridHostEl
      ? Array.from(gridHostEl.querySelectorAll<HTMLElement>('[data-omni-item]'))
      : []
    const len = itemEls.length

    if (e.key === 'Enter') {
      if (
        mathEvaluation &&
        !trimmedQuery.startsWith('>') &&
        (isOverlayInput || selectedIndex <= 0)
      ) {
        e.preventDefault()
        copyMathResult(mathEvaluation.result.display)
        return
      }
      if (isWebSearchMode && webSearchTerm) {
        e.preventDefault()
        openWebSearch(webSearchTerm)
        return
      }
      const activeEl = document.activeElement
      if (
        activeEl instanceof HTMLElement &&
        activeEl.matches('button:not([data-omni-item]), [role="tab"]')
      ) {
        return
      }
      const focusedTile =
        activeEl instanceof HTMLElement &&
        activeEl.hasAttribute('data-omni-item')
          ? activeEl
          : null
      const target = focusedTile ?? itemEls[selectedIndex] ?? itemEls[0]
      if (target) {
        e.preventDefault()
        target.click()
      }
      return
    }

    if (len === 0) return

    const allowHorizontalInInput = isOverlayInput && searchQuery.length > 0

    if (e.key === 'ArrowRight') {
      if (allowHorizontalInInput) return
      e.preventDefault()
      moveSelection(selectedIndex < 0 ? 0 : (selectedIndex + 1) % len)
      return
    }
    if (e.key === 'ArrowLeft') {
      if (allowHorizontalInInput) return
      e.preventDefault()
      moveSelection(selectedIndex < 0 ? len - 1 : (selectedIndex - 1 + len) % len)
      return
    }
    if (e.key === 'Home') {
      if (allowHorizontalInInput) return
      e.preventDefault()
      moveSelection(0)
      return
    }
    if (e.key === 'End') {
      if (allowHorizontalInInput) return
      e.preventDefault()
      moveSelection(len - 1)
      return
    }
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      const next =
        selectedIndex < 0
          ? 0
          : findVerticalNeighborIndex(itemEls, selectedIndex, 1)
      moveSelection(next)
      return
    }
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      const next =
        selectedIndex < 0
          ? 0
          : findVerticalNeighborIndex(itemEls, selectedIndex, -1)
      moveSelection(next)
    }
  }
</script>

<svelte:window onkeydown={handleAppsKeyDown} />

<OverlayPage
  dataVinta="apps-overlay-page"
  title={$tStore('apps.title')}
  {onClose}
>
  {#snippet headerLeft()}
    <HorizontalTabSelection
      tabs={launcherTabs}
      bind:value={$appsOverlayTabStore}
      colorVariant="subtle"
      ariaLabel={$tStore('apps.title')}
    />
  {/snippet}

  {#snippet headerActions()}
    <SearchInput
      bind:this={searchInputRef}
      bind:value={searchQuery}
      placeholder={$tStore('apps.search_placeholder')}
      collapsible={true}
      shortcutHint="Ctrl+F"
      maxWidth="180px"
    />
    {#if $appsOverlayTabStore === 'desktop'}
      <button
        type="button"
        class="launcher-rescan-btn"
        class:is-spinning={$desktopAppsLoadingStore}
        disabled={$desktopAppsLoadingStore}
        use:islandTooltip={{
          text: $tStore('apps.rescan_desktop'),
          position: 'bottom'
        }}
        aria-label={$tStore('apps.rescan_desktop')}
        onclick={(e) => {
          e.stopPropagation()
          void loadDesktopApps(true)
        }}
      >
        <RefreshCw size={14} strokeWidth={2.1} />
      </button>
    {/if}
  {/snippet}

  <div class="apps-page in-overlay" bind:this={gridHostEl}>
    <ScrollView class="apps-scroll-area">
      {#if mathEvaluation}
        <button
          type="button"
          class="omni-action-card"
          data-omni-item
          onclick={() => copyMathResult(mathEvaluation.result.display)}
        >
          <div class="omni-action-icon">
            <Calculator size={18} />
          </div>
          <div class="omni-action-copy">
            <span class="omni-action-title">
              = {mathEvaluation.result.display}
            </span>
            <span class="omni-action-sub">
              {copiedMathFeedback
                ? $tStore('common.copied')
                : `${mathEvaluation.expr} · ${$tStore('apps.omni_copy_hint')}`}
            </span>
          </div>
        </button>
      {/if}

      {#if isWebSearchMode}
        {#if webSearchTerm}
          <button
            type="button"
            class="omni-action-card"
            data-omni-item
            onclick={() => openWebSearch(webSearchTerm)}
          >
            <div class="omni-action-icon">
              <Search size={18} />
            </div>
            <div class="omni-action-copy">
              <span class="omni-action-title">
                {$tStore('apps.omni_web_search', { query: webSearchTerm })}
              </span>
              <span class="omni-action-sub">Google</span>
            </div>
            <ArrowUpRight size={16} />
          </button>
        {:else}
          <div class="empty-state">
            <Search size={22} class="empty-icon" />
            <span class="empty-title">{$tStore('apps.omni_web_hint')}</span>
          </div>
        {/if}
      {:else if isCommandMode}
        {#if filteredCommands.length === 0}
          <div class="empty-state">
            <Terminal size={22} class="empty-icon" />
            <span class="empty-title">{$tStore('apps.no_apps_found')}</span>
          </div>
        {:else}
          <div class="omni-command-list">
            {#each filteredCommands as cmd, idx (cmd.id)}
              {@const CmdIcon = cmd.icon}
              <button
                type="button"
                class="omni-action-card"
                class:is-selected={idx === selectedIndex}
                data-omni-item
                onclick={() => cmd.action()}
              >
                <div class="omni-action-icon">
                  <CmdIcon width={16} height={16} />
                </div>
                <div class="omni-action-copy">
                  <span class="omni-action-title">{cmd.title}</span>
                  <span class="omni-action-sub">{cmd.desc}</span>
                </div>
              </button>
            {/each}
          </div>
        {/if}
      {:else if trimmedQuery}
        {@const activeFilteredCount =
          $appsOverlayTabStore === 'island'
            ? filteredApps.length
            : filteredDesktopApps.length}
        {#if activeFilteredCount === 0 && !mathEvaluation}
          <div class="empty-state">
            <Search size={22} class="empty-icon" />
            <span class="empty-title">{$tStore('apps.no_apps_found')}</span>
            <span class="empty-desc">
              {$tStore('apps.no_apps_match', { query: searchQuery })}
            </span>
          </div>
        {:else if $appsOverlayTabStore === 'island' && filteredApps.length > 0}
          <div class="apps-grid">
            {#each filteredApps as app, i (app.id)}
              {@const isEnabled =
                !app.visibilityKey || $pageVisibilityStore[app.visibilityKey]}
              {@const itemIndex = omniOffset + i}
              <AppTileCard
                variant="island"
                id={app.id}
                name={app.name}
                icon={app.icon}
                {isEnabled}
                isSelected={itemIndex === selectedIndex}
                isOmniItem={true}
                badgeCount={app.badge ? $notifData.length : 0}
                hasUpdateDot={app.id === 'updates' &&
                  Boolean($updateInfoStore?.updateAvailable)}
                onFocus={() => {
                  selectedIndex = itemIndex
                }}
                onContextMenu={(e) => handleTileContextMenu(e, app.tileKey)}
                onClick={(e) => {
                  e.stopPropagation()
                  if (isEnabled) launchIslandApp(app)
                }}
              />
            {/each}
          </div>
        {:else if $appsOverlayTabStore === 'desktop' && filteredDesktopApps.length > 0}
          <div class="apps-grid">
            {#each filteredDesktopApps.slice(0, DESKTOP_SEARCH_LIMIT) as dApp, j (dApp.id)}
              {@const itemIndex = omniOffset + j}
              <AppTileCard
                variant="desktop"
                id={dApp.id}
                name={dApp.name}
                desktopIconId={dApp.id}
                iconUri={getCachedDesktopAppIcon(dApp)}
                isSelected={itemIndex === selectedIndex}
                isOmniItem={true}
                tooltipText={dApp.name}
                onFocus={() => {
                  selectedIndex = itemIndex
                }}
                onContextMenu={(e) =>
                  handleTileContextMenu(e, `desktop:${dApp.id}`)}
                onClick={(e) => {
                  e.stopPropagation()
                  launchDesktopApp(dApp)
                }}
              />
            {/each}
          </div>
        {/if}
      {:else if $appsOverlayTabStore === 'island'}
        {#if pinnedIsland.length > 0}
          <div class="pinned-section">
            <div class="launcher-section-header">
              <Pin size={12} class="launcher-section-icon" />
              <div class="launcher-section-label">
                {$tStore('apps.section_pinned')}
              </div>
            </div>
            <div class="apps-grid">
              {#each pinnedIsland as app, pIdx (app.id)}
                {@const isEnabled =
                  !app.visibilityKey || $pageVisibilityStore[app.visibilityKey]}
                {@const itemIndex = omniOffset + pIdx}
                <AppTileCard
                  variant="island"
                  id={app.id}
                  name={app.name}
                  icon={app.icon}
                  {isEnabled}
                  isSelected={itemIndex === selectedIndex}
                  isOmniItem={true}
                  onFocus={() => {
                    selectedIndex = itemIndex
                  }}
                  onContextMenu={(e) => handleTileContextMenu(e, app.tileKey)}
                  onClick={(e) => {
                    e.stopPropagation()
                    if (isEnabled) launchIslandApp(app)
                  }}
                />
              {/each}
            </div>
          </div>
        {/if}

        {#if recentIsland.length > 0}
          <div class="launcher-section-label">
            {$tStore('apps.section_recent')}
          </div>
          <div class="apps-grid">
            {#each recentIsland as app, rIdx (app.id)}
              {@const isEnabled =
                !app.visibilityKey || $pageVisibilityStore[app.visibilityKey]}
              {@const itemIndex = omniOffset + pinnedIsland.length + rIdx}
              <AppTileCard
                variant="island"
                id={app.id}
                name={app.name}
                icon={app.icon}
                {isEnabled}
                isSelected={itemIndex === selectedIndex}
                isOmniItem={true}
                onFocus={() => {
                  selectedIndex = itemIndex
                }}
                onContextMenu={(e) => handleTileContextMenu(e, app.tileKey)}
                onClick={(e) => {
                  e.stopPropagation()
                  if (isEnabled) launchIslandApp(app)
                }}
              />
            {/each}
          </div>
        {/if}

        {#each categorizedIslandApps as group (group.category)}
          <div class="launcher-section-label">
            {$tStore(group.labelKey)}
          </div>
          <div class="apps-grid">
            {#each group.items as app (app.id)}
              {@const isEnabled =
                !app.visibilityKey || $pageVisibilityStore[app.visibilityKey]}
              {@const i = orderedIndexById[app.id] ?? -1}
              {@const itemIndex =
                i >= 0
                  ? omniOffset + pinnedIsland.length + recentIsland.length + i
                  : -1}
              <AppTileCard
                variant="island"
                id={app.id}
                name={app.name}
                icon={app.icon}
                {isEnabled}
                isSelected={itemIndex === selectedIndex}
                isOmniItem={true}
                badgeCount={app.badge ? $notifData.length : 0}
                hasUpdateDot={app.id === 'updates' &&
                  Boolean($updateInfoStore?.updateAvailable)}
                tooltipText={isEnabled
                  ? ''
                  : `${app.desc} (${$tStore('common.disabled')})`}
                onFocus={() => {
                  if (itemIndex >= 0) selectedIndex = itemIndex
                }}
                onPointerEnter={() => {
                  if (selectedIndex !== -1) selectedIndex = -1
                }}
                onContextMenu={(e) => handleTileContextMenu(e, app.tileKey)}
                onClick={(e) => {
                  e.stopPropagation()
                  if (isEnabled) {
                    launchIslandApp(app)
                  }
                }}
              />
            {/each}
          </div>
        {/each}
      {:else}
        {#if $desktopAppsLoadingStore && $desktopAppsStore.length === 0}
          <div class="empty-state">
            <AppWindow size={22} class="empty-icon" />
            <span class="empty-title">{$tStore('common.loading')}</span>
          </div>
        {:else if $desktopAppsStore.length === 0}
          <div class="empty-state">
            <AppWindow size={22} class="empty-icon" />
            <span class="empty-title">{$tStore('apps.no_apps_found')}</span>
          </div>
        {:else}
          {#if pinnedDesktop.length > 0}
            <div class="pinned-section">
              <div class="launcher-section-header">
                <Pin size={12} class="launcher-section-icon" />
                <div class="launcher-section-label">
                  {$tStore('apps.section_pinned')}
                </div>
              </div>
              <div class="apps-grid">
                {#each pinnedDesktop as dApp, pIdx (dApp.id)}
                  {@const itemIndex = omniOffset + pIdx}
                  <AppTileCard
                    variant="desktop"
                    id={dApp.id}
                    name={dApp.name}
                    desktopIconId={dApp.id}
                    iconUri={getCachedDesktopAppIcon(dApp)}
                    isSelected={itemIndex === selectedIndex}
                    isOmniItem={true}
                    tooltipText={dApp.name}
                    onFocus={() => {
                      selectedIndex = itemIndex
                    }}
                    onContextMenu={(e) =>
                      handleTileContextMenu(e, `desktop:${dApp.id}`)}
                    onClick={(e) => {
                      e.stopPropagation()
                      launchDesktopApp(dApp)
                    }}
                  />
                {/each}
              </div>
            </div>
          {/if}

          {#if recentDesktop.length > 0}
            <div class="launcher-section-label">
              {$tStore('apps.section_recent')}
            </div>
            <div class="apps-grid">
              {#each recentDesktop as dApp, rIdx (dApp.id)}
                {@const itemIndex = omniOffset + pinnedDesktop.length + rIdx}
                <AppTileCard
                  variant="desktop"
                  id={dApp.id}
                  name={dApp.name}
                  desktopIconId={dApp.id}
                  iconUri={getCachedDesktopAppIcon(dApp)}
                  isSelected={itemIndex === selectedIndex}
                  isOmniItem={true}
                  tooltipText={dApp.name}
                  onFocus={() => {
                    selectedIndex = itemIndex
                  }}
                  onContextMenu={(e) =>
                    handleTileContextMenu(e, `desktop:${dApp.id}`)}
                  onClick={(e) => {
                    e.stopPropagation()
                    launchDesktopApp(dApp)
                  }}
                />
              {/each}
            </div>
          {/if}

          <div class="launcher-section-label">
            {$tStore('apps.section_desktop_apps')}
          </div>
          <div class="apps-grid">
            {#each visibleDesktopApps as dApp, i (dApp.id)}
              {@const itemIndex =
                omniOffset + pinnedDesktop.length + recentDesktop.length + i}
              <AppTileCard
                variant="desktop"
                id={dApp.id}
                name={dApp.name}
                desktopIconId={dApp.id}
                iconUri={getCachedDesktopAppIcon(dApp)}
                isSelected={itemIndex === selectedIndex}
                isOmniItem={true}
                tooltipText={dApp.name}
                onFocus={() => {
                  selectedIndex = itemIndex
                }}
                onContextMenu={(e) =>
                  handleTileContextMenu(e, `desktop:${dApp.id}`)}
                onClick={(e) => {
                  e.stopPropagation()
                  launchDesktopApp(dApp)
                }}
              />
            {/each}
          </div>
          {#if visibleDesktopCount < $desktopAppsStore.length}
            <div
              bind:this={desktopSentinelEl}
              class="desktop-grid-sentinel"
              aria-hidden="true"
            ></div>
          {/if}
        {/if}
      {/if}
    </ScrollView>
  </div>
</OverlayPage>

{#if ctxOpen}
  <CustomContextMenu
    x={ctxCoords.x}
    y={ctxCoords.y}
    items={getTileContextMenuItems()}
    onclose={() => {
      ctxOpen = false
    }}
  />
{/if}

<style src="../styles/AppsOverlayPage.css"></style>
