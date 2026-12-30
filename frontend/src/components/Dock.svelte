<!--
  @component Dock
  @description Top launcher bar with fixed Core/Settings anchors, a scrollable middle track
  with edge fades, active capsule indicators, and right-click quick actions.
-->
<script lang="ts">
  import { getContext, onMount, type Component } from 'svelte'
  import {
    ArrowLeft,
    ArrowLeftRight,
    Bell as BellOutline,
    BellOff,
    EyeOff,
    PanelTop,
    Pause,
    Play,
    SlidersHorizontal,
    Trash2,
    X
  } from 'lucide-svelte'
  import Bell from '~icons/fluent/alert-24-filled'
  import Columns2 from '~icons/fluent/layout-column-two-24-filled'
  import Gamepad2 from '~icons/fluent/games-24-filled'
  import Grid from '~icons/fluent/grid-24-filled'
  import House from '~icons/fluent/home-24-filled'
  import Music from '~icons/fluent/music-note-1-24-filled'
  import Search from '~icons/fluent/search-24-filled'
  import Settings from '~icons/fluent/settings-24-filled'
  import ArrowSync from '~icons/fluent/arrow-sync-24-filled'
  import ArrowDownload from '~icons/fluent/arrow-download-24-filled'
  import Zap from '~icons/fluent/flash-24-filled'
  import { Events } from '$lib/events'
  import { SendMediaControl } from '../../bindings/Vinta/backend/app.js'
  import { AppControls } from '../utils/navigation'
  import DockButton from './DockButton.svelte'
  import CustomContextMenu, {
    type ContextMenuItem
  } from './CustomContextMenu.svelte'
  import HomePage from '../pages/HomePage.svelte'
  import MediaPage from '../pages/MediaPage.svelte'
  import Notification from './Notification.svelte'
  import SettingsPage from '../pages/SettingsPage.svelte'
  import GameModePage, {
    config as gameModeConfig
  } from '../pages/GameModePage.svelte'
  import {
    DYNAMIC_DOCK_PAGE_LIST,
    PAGE_ID_BY_COMPONENT,
    PAGE_META_BY_ID,
    navigateToPageById
  } from '../controllers/pageRegistry'
  import {
    closeSplit,
    isSplitCapablePageId,
    openSplit,
    savedSplitGroupsStore,
    splitPairStore,
    splitSecondaryPageIdStore
  } from '../stores/splitView'
  import { fileShelfStore } from '../stores/fileShelf'
  import {
    notifData,
    dndStore,
    effectiveDndStore,
    activeOverlayStore,
    pageVisibilityStore,
    dockPinnedAppsStore,
    globalMediaStore,
    timerAppStore,
    updateInfoStore,
    updateLifecycleStatusStore,
    triggerApplyUpdate,
    activeSettingsTabStore,
    effectiveLowSpecStore,
    gameModeEnabledStore,
    gamingStateStore,
    isAnyTimerRunning,
    pauseCountdown,
    startCountdown,
    pauseStopwatch,
    startStopwatch,
    pauseFocus,
    startFocus,
    tStore,
    type IslandConfig,
    type DockPinnedApps,
    type PageVisibility
  } from '../store'

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  const openOverlay =
    getContext<
      (
        overlay: 'notifications' | 'apps' | null,
        options?: { appsTab?: 'island' | 'desktop' }
      ) => void
    >('openOverlay')
  const closeOverlay = getContext<() => void>('closeOverlay')

  let {
    activePage,
    canGoBack = false,
    backTargetId,
    onGoBack
  }: {
    activePage: unknown
    islandConfig?: IslandConfig
    canGoBack?: boolean
    backTargetId?: string | null
    onGoBack?: () => void
  } = $props()

  interface DockItem {
    id: string
    tooltip: string
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon: any
    active: boolean
    badge?: number
    group: 'pinned' | 'dynamic'
    pinKey?: keyof DockPinnedApps
    visibilityKey?: keyof PageVisibility
    onclick: (e: MouseEvent) => void
  }

  let dockEl = $state<HTMLDivElement | null>(null)
  let dockWidth = $state(480)
  let overflowOpen = $state(false)
  let overflowWrapEl = $state<HTMLDivElement | null>(null)
  let ctxOpen = $state(false)
  let ctxCoords = $state({ x: 0, y: 0 })
  let ctxItem = $state<DockItem | null>(null)

  const checkTimerRunning = () => isAnyTimerRunning($timerAppStore)
  const isTimerRunning = $derived.by(checkTimerRunning)

  const showMedia = $derived(
    Boolean(
      $pageVisibilityStore.media !== false &&
      (Boolean($globalMediaStore?.isPlaying) ||
        activePage === MediaPage ||
        backTargetId === 'media')
    )
  )

  const showNotifs = $derived(
    Boolean(
      $pageVisibilityStore.notifications !== false &&
      ($notifData.length > 0 ||
        activePage === Notification ||
        $activeOverlayStore === 'notifications' ||
        backTargetId === 'notifications')
    )
  )

  function isPinKeyPinned(pinKey?: keyof DockPinnedApps): boolean {
    if (!pinKey) return false
    if (pinKey === 'webapps') return $dockPinnedAppsStore.webapps !== false
    return Boolean($dockPinnedAppsStore[pinKey])
  }

  function hasExtraDynamicActivity(id: string): boolean {
    if (id === 'timer') return isTimerRunning
    if (id === 'fileshelf') return $fileShelfStore.items.length > 0
    return false
  }

  function getDynamicBadge(id: string): number | undefined {
    if (id === 'fileshelf' && $fileShelfStore.items.length > 0) {
      return $fileShelfStore.items.length
    }
    return undefined
  }

  function computeMiddleItems(): DockItem[] {
    const items: DockItem[] = []

    for (const def of DYNAMIC_DOCK_PAGE_LIST) {
      if (!isPinKeyPinned(def.pinKey)) continue
      if (
        def.visibilityKey &&
        $pageVisibilityStore[def.visibilityKey] === false
      ) {
        continue
      }
      items.push({
        id: def.id,
        tooltip: $tStore(def.labelKey),
        icon: def.icon,
        active: activePageId === def.id,
        badge: getDynamicBadge(def.id),
        group: 'pinned',
        pinKey: def.pinKey,
        visibilityKey: def.visibilityKey,
        onclick: (e: MouseEvent) => {
          e.stopPropagation()
          navigateToPageById(def.id, navigate, true)
        }
      })
    }

    if (isPinKeyPinned('media') && $pageVisibilityStore.media !== false) {
      items.push({
        id: 'media',
        tooltip: $tStore('dock.now_playing'),
        icon: Music,
        active: activePage === MediaPage,
        group: 'pinned',
        pinKey: 'media',
        visibilityKey: 'media',
        onclick: (e: MouseEvent) => AppControls.goMedia(navigate, e)
      })
    }

    for (const def of DYNAMIC_DOCK_PAGE_LIST) {
      if (isPinKeyPinned(def.pinKey)) continue
      if (
        def.visibilityKey &&
        $pageVisibilityStore[def.visibilityKey] === false
      ) {
        continue
      }
      const isVisible =
        activePageId === def.id ||
        backTargetId === def.id ||
        hasExtraDynamicActivity(def.id)
      if (!isVisible) continue
      items.push({
        id: `${def.id}-dynamic`,
        tooltip: $tStore(def.labelKey),
        icon: def.icon,
        active: activePageId === def.id,
        badge: getDynamicBadge(def.id),
        group: 'dynamic',
        pinKey: def.pinKey,
        visibilityKey: def.visibilityKey,
        onclick: (e: MouseEvent) => {
          e.stopPropagation()
          navigateToPageById(def.id, navigate, true)
        }
      })
    }

    if (showMedia && !isPinKeyPinned('media')) {
      items.push({
        id: 'media',
        tooltip: $tStore('dock.now_playing'),
        icon: Music,
        active: activePage === MediaPage,
        group: 'dynamic',
        pinKey: 'media',
        visibilityKey: 'media',
        onclick: (e: MouseEvent) => AppControls.goMedia(navigate, e)
      })
    }

    if (showNotifs) {
      items.push({
        id: 'notifications',
        tooltip: $tStore('dock.notifications'),
        icon: Bell,
        active:
          activePage === Notification ||
          $activeOverlayStore === 'notifications',
        badge: $notifData.length > 0 ? $notifData.length : undefined,
        group: 'dynamic',
        visibilityKey: 'notifications',
        onclick: (e: MouseEvent) => AppControls.goNotif(navigate, e)
      })
    }

    return items
  }

  const middleItems = $derived.by(computeMiddleItems)

  let splitMenuOpen = $state(false)
  let activePageId = $derived(
    activePage ? PAGE_ID_BY_COMPONENT.get(activePage as Component) ?? null : null
  )
  let canSplitActivePage = $derived(
    isSplitCapablePageId(activePageId) && $activeOverlayStore === null
  )
  let isSplitActiveOnCurrentPage = $derived.by(() => {
    const id = $splitSecondaryPageIdStore
    return (
      Boolean(id) &&
      Boolean(activePageId) &&
      isSplitCapablePageId(activePageId) &&
      id !== activePageId &&
      Boolean(PAGE_META_BY_ID.get(id!))
    )
  })
  let resolvedSplitPair = $derived.by((): [string, string] | null => {
    if (isSplitActiveOnCurrentPage && activePageId && $splitSecondaryPageIdStore) {
      return [activePageId, $splitSecondaryPageIdStore]
    }
    const persisted = $splitPairStore
    if (
      persisted &&
      persisted[0] !== persisted[1] &&
      PAGE_META_BY_ID.get(persisted[0]) &&
      PAGE_META_BY_ID.get(persisted[1])
    ) {
      return [persisted[0], persisted[1]]
    }
    return null
  })
  let splitPrimaryMeta = $derived(
    resolvedSplitPair ? PAGE_META_BY_ID.get(resolvedSplitPair[0]) ?? null : null
  )
  let splitSecondaryMeta = $derived(
    resolvedSplitPair ? PAGE_META_BY_ID.get(resolvedSplitPair[1]) ?? null : null
  )
  let splitChoices = $derived.by(() => {
    if (!activePageId) return []
    return DYNAMIC_DOCK_PAGE_LIST.filter(
      (def) =>
        isSplitCapablePageId(def.id) &&
        def.id !== activePageId &&
        (!def.visibilityKey || $pageVisibilityStore[def.visibilityKey] !== false)
    )
  })
  let groupedPairIds = $derived(
    resolvedSplitPair
      ? new Set([resolvedSplitPair[0], resolvedSplitPair[1]])
      : new Set<string>()
  )

  function restoreSplitGroup(e: MouseEvent) {
    e.stopPropagation()
    if (!splitPrimaryMeta || !splitSecondaryMeta) return
    openSplit(splitSecondaryMeta.id, splitPrimaryMeta.id)
    navigateToPageById(splitPrimaryMeta.id, navigate, true)
  }

  const partitionedMiddle = $derived.by(() => {
    const fixedButtons = (canGoBack ? 3 : 2) + 2 + (canSplitActivePage ? 1 : 0)
    const splitGroupExtraW = splitPrimaryMeta && splitSecondaryMeta ? 64 : 0
    const fixedW = fixedButtons * 32 + 28 + splitGroupExtraW
    const availableMiddleW = Math.max(0, dockWidth - fixedW)
    const rawMaxMiddle = Math.max(1, Math.floor((availableMiddleW + 3) / 32))

    if (middleItems.length <= rawMaxMiddle) {
      return { visible: middleItems, overflow: [] as DockItem[] }
    }

    const maxVisible = Math.max(1, Math.floor((availableMiddleW - 42 + 3) / 32))
    const chosenIds: Record<string, boolean> = {}
    let chosenCount = 0

    const pickItem = (id: string) => {
      if (chosenIds[id]) return
      chosenIds[id] = true
      chosenCount++
    }

    for (const item of middleItems) {
      if (chosenCount >= maxVisible) break
      if (item.active) pickItem(item.id)
    }
    for (const item of middleItems) {
      if (chosenCount >= maxVisible) break
      if (item.group === 'dynamic') pickItem(item.id)
    }
    for (const item of middleItems) {
      if (chosenCount >= maxVisible) break
      pickItem(item.id)
    }

    const visible: DockItem[] = []
    const overflow: DockItem[] = []
    for (const item of middleItems) {
      if (chosenIds[item.id]) {
        visible.push(item)
      } else {
        overflow.push(item)
      }
    }
    return { visible, overflow }
  })

  const visiblePinnedItems = $derived(
    partitionedMiddle.visible.filter((i) => i.group === 'pinned')
  )
  const visibleDynamicItems = $derived(
    partitionedMiddle.visible.filter((i) => i.group === 'dynamic')
  )
  const overflowItems = $derived(partitionedMiddle.overflow)
  const overflowHasActive = $derived(overflowItems.some((i) => i.active))

  $effect(function closeOverflowWhenEmpty() {
    if (overflowItems.length === 0 && overflowOpen) {
      overflowOpen = false
    }
  })

  function handleDockItemContextMenu(e: MouseEvent, item: DockItem) {
    e.preventDefault()
    e.stopPropagation()
    ctxItem = item
    ctxCoords = { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  function toggleTimerQuickState() {
    const state = $timerAppStore
    if (state.focus.isRunning) {
      pauseFocus()
      return
    }
    if (state.timer.isRunning) {
      pauseCountdown()
      return
    }
    if (state.stopwatch.isRunning) {
      pauseStopwatch()
      return
    }
    if (state.activeTab === 'focus') {
      startFocus()
    } else if (state.activeTab === 'stopwatch') {
      startStopwatch()
    } else {
      startCountdown()
    }
  }

  function getDockContextMenuItems(): ContextMenuItem[] {
    const item = ctxItem
    if (!item) return []
    const menu: ContextMenuItem[] = []

    if (item.id === 'media') {
      const playing = Boolean($globalMediaStore?.isPlaying)
      menu.push(
        {
          label: playing ? $tStore('common.pause') : $tStore('media.play'),
          icon: playing ? Pause : Play,
          action: () => {
            SendMediaControl(playing ? 'pause' : 'play').catch(() => {})
          }
        },
        {
          label: $tStore('dock.open_audio_mixer'),
          icon: SlidersHorizontal,
          action: () => {
            AppControls.goMedia(navigate)
            setTimeout(() => Events.Emit('vinta:open-audio-mixer'), 60)
          }
        }
      )
    } else if (item.id === 'timer' || item.id === 'timer-dynamic') {
      menu.push({
        label: isTimerRunning
          ? $tStore('dock.pause_timer')
          : $tStore('dock.resume_timer'),
        icon: isTimerRunning ? Pause : Play,
        action: toggleTimerQuickState
      })
    } else if (item.id === 'notifications') {
      menu.push({
        label: $effectiveDndStore
          ? $tStore('notification.dnd_on')
          : $tStore('notification.dnd_off'),
        icon: $effectiveDndStore ? BellOff : BellOutline,
        action: () => dndStore.update((v) => !v)
      })
      if ($notifData.length > 0) {
        menu.push({
          label: $tStore('notification.clear_all'),
          icon: Trash2,
          danger: true,
          action: () => notifData.set([])
        })
      }
    }

    if (item.pinKey) {
      if (menu.length > 0) {
        menu.push({ label: '', action: () => {}, divider: true })
      }
      const key = item.pinKey
      const isPinned = isPinKeyPinned(key)
      menu.push({
        label: isPinned
          ? $tStore('dock.unpin_from_dock')
          : $tStore('dock.pin_to_dock'),
        icon: PanelTop,
        action: () => {
          dockPinnedAppsStore.update((prev) => ({
            ...prev,
            [key]: !isPinned
          }))
        }
      })
    }

    if (item.visibilityKey) {
      const visKey = item.visibilityKey
      menu.push({
        label: $tStore('dock.hide_module'),
        icon: EyeOff,
        action: () => {
          pageVisibilityStore.update((prev) => ({
            ...prev,
            [visKey]: false
          }))
        }
      })
    }

    return menu
  }

  onMount(() => {
    let ro: ResizeObserver | null = null
    if (dockEl && typeof ResizeObserver !== 'undefined') {
      dockWidth = dockEl.clientWidth || 480
      ro = new ResizeObserver((entries) => {
        for (const entry of entries) {
          dockWidth = entry.contentRect.width
        }
      })
      ro.observe(dockEl)
    }

    const handleDocPointerDown = (e: PointerEvent) => {
      if (!overflowOpen) return
      const target = e.target as Node | null
      if (target && overflowWrapEl?.contains(target)) return
      if (target instanceof HTMLElement && target.closest('.ctx-menu')) return
      overflowOpen = false
    }

    const handleDocKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && overflowOpen) {
        e.preventDefault()
        overflowOpen = false
      }
    }

    document.addEventListener('pointerdown', handleDocPointerDown)
    document.addEventListener('keydown', handleDocKeyDown)

    const unsubJump = Events.OnGlobal('vinta:dock-jump', (ev: unknown) => {
      const data = ((ev as { data?: unknown })?.data ?? ev) as
        { index?: number } | undefined
      const idx = data?.index
      if (typeof idx !== 'number' || idx < 0) return

      const targets: Array<() => void> = [
        () =>
          $activeOverlayStore === 'apps'
            ? closeOverlay?.()
            : openOverlay?.('apps', { appsTab: 'island' }),
        () => AppControls.goHome(navigate),
        ...middleItems.map(
          (item) => () => item.onclick(new MouseEvent('click'))
        ),
        () => AppControls.goSettings(navigate)
      ]
      targets[idx]?.()
    })
    return () => {
      ro?.disconnect()
      document.removeEventListener('pointerdown', handleDocPointerDown)
      document.removeEventListener('keydown', handleDocKeyDown)
      unsubJump()
    }
  })
</script>

<div class="dock-container" class:is-media={activePage === MediaPage}>
  <div
    bind:this={dockEl}
    class="dock"
    role="toolbar"
    aria-label={$tStore('dock.dock_aria')}
  >
    <!-- Core Anchors -->
    <div class="dock-group core-group">
      {#if canGoBack}
        <DockButton
          tooltip={backTargetId === 'webapps'
            ? $tStore('dock.back_to_webapps')
            : $tStore('common.back')}
          tooltipPosition="bottom"
          onclick={(e: MouseEvent) => {
            e.stopPropagation()
            onGoBack?.()
          }}
        >
          <ArrowLeft size={16} />
        </DockButton>
      {/if}

      <DockButton
        tooltip={$tStore('dock.apps')}
        tooltipPosition="bottom"
        active={$activeOverlayStore === 'apps'}
        onclick={(e: MouseEvent) =>
          AppControls.goApps(
            () =>
              $activeOverlayStore === 'apps'
                ? closeOverlay?.()
                : openOverlay?.('apps', { appsTab: 'island' }),
            e
          )}
      >
        <Grid width={24} height={24} />
      </DockButton>

      <DockButton
        tooltip={$tStore('dock.home')}
        tooltipPosition="bottom"
        active={activePage === HomePage}
        onclick={(e: MouseEvent) => AppControls.goHome(navigate, e)}
      >
        <House width={24} height={24} />
      </DockButton>
    </div>

    <!-- Middle Items + Labeled Overflow Pill -->
    {#if middleItems.length > 0 || (splitPrimaryMeta && splitSecondaryMeta)}
      <div class="dock-middle">
        {#if splitPrimaryMeta && splitSecondaryMeta}
          {@const PrimaryIcon = splitPrimaryMeta.icon}
          {@const SecondaryIcon = splitSecondaryMeta.icon}
          <div
            class="dock-split-group"
            class:is-active={isSplitActiveOnCurrentPage}
          >
            <DockButton
              tooltip={$tStore(splitPrimaryMeta.labelKey)}
              tooltipPosition="bottom"
              active={isSplitActiveOnCurrentPage}
              onclick={restoreSplitGroup}
            >
              <PrimaryIcon width={24} height={24} />
            </DockButton>
            <div class="dock-split-group-divider" aria-hidden="true"></div>
            <DockButton
              tooltip={$tStore(splitSecondaryMeta.labelKey)}
              tooltipPosition="bottom"
              active={isSplitActiveOnCurrentPage}
              onclick={restoreSplitGroup}
            >
              <SecondaryIcon width={24} height={24} />
            </DockButton>
          </div>
        {/if}

        {#if visiblePinnedItems.length > 0}
          <div class="dock-group pinned-group">
            {#each visiblePinnedItems.filter((it) => !groupedPairIds.has(it.id)) as item (item.id)}
              {@const Icon = item.icon}
              <DockButton
                tooltip={item.tooltip}
                tooltipPosition="bottom"
                active={item.active}
                badge={item.badge}
                onclick={item.onclick}
                oncontextmenu={(e) => handleDockItemContextMenu(e, item)}
              >
                <Icon width={24} height={24} />
              </DockButton>
            {/each}
          </div>
        {/if}

        {#if visiblePinnedItems.length > 0 && visibleDynamicItems.length > 0}
          <div class="dock-divider" aria-hidden="true"></div>
        {/if}

        {#if visibleDynamicItems.length > 0}
          <div class="dock-group dynamic-group">
            {#each visibleDynamicItems.filter((it) => !groupedPairIds.has(it.id.replace(/-dynamic$/, ''))) as item (item.id)}
              {@const Icon = item.icon}
              <DockButton
                tooltip={item.tooltip}
                tooltipPosition="bottom"
                active={item.active}
                badge={item.badge}
                onclick={item.onclick}
                oncontextmenu={(e) => handleDockItemContextMenu(e, item)}
              >
                <Icon width={24} height={24} />
              </DockButton>
            {/each}
          </div>
        {/if}

        {#if overflowItems.length > 0}
          <div class="dock-overflow-wrap" bind:this={overflowWrapEl}>
            <button
              type="button"
              class="dock-overflow-pill"
              class:active={overflowOpen || overflowHasActive}
              aria-expanded={overflowOpen}
              aria-label={$tStore('dock.more')}
              onclick={(e: MouseEvent) => {
                e.stopPropagation()
                overflowOpen = !overflowOpen
              }}
            >
              <span>+{overflowItems.length}</span>
            </button>

            {#if overflowOpen}
              <div class="dock-overflow-popover" role="menu">
                {#each overflowItems as item (item.id)}
                  {@const Icon = item.icon}
                  <button
                    type="button"
                    class="dock-overflow-item"
                    class:active={item.active}
                    role="menuitem"
                    onclick={(e: MouseEvent) => {
                      overflowOpen = false
                      item.onclick(e)
                    }}
                    oncontextmenu={(e) => handleDockItemContextMenu(e, item)}
                  >
                    <Icon width={24} height={24} />
                    <span class="dock-overflow-label">{item.tooltip}</span>
                    {#if item.badge && item.badge > 0}
                      <span class="dock-overflow-badge">
                        {item.badge > 99 ? '99+' : item.badge}
                      </span>
                    {/if}
                  </button>
                {/each}
              </div>
            {/if}
          </div>
        {/if}
      </div>
    {/if}

    <!-- Trailing Settings Anchor -->
    <div class="dock-group settings-group">
      {#if canSplitActivePage}
        <div class="dock-overflow-wrap">
          <DockButton
            tooltip={$tStore('dock.split_view')}
            tooltipPosition="bottom"
            active={Boolean(splitSecondaryMeta) || splitMenuOpen}
            onclick={(e: MouseEvent) => {
              e.stopPropagation()
              splitMenuOpen = !splitMenuOpen
            }}
          >
            <Columns2 width={24} height={24} />
          </DockButton>
          {#if splitMenuOpen}
            <div class="dock-overflow-popover" role="menu">
              {#if isSplitActiveOnCurrentPage && splitSecondaryMeta && activePageId}
                <button
                  type="button"
                  class="dock-overflow-item"
                  role="menuitem"
                  onclick={(e: MouseEvent) => {
                    e.stopPropagation()
                    splitMenuOpen = false
                    const nextMeta = PAGE_META_BY_ID.get(splitSecondaryMeta.id)
                    if (nextMeta) {
                      openSplit(activePageId, nextMeta.id)
                      navigateToPageById(nextMeta.id, navigate, true)
                    }
                  }}
                >
                  <ArrowLeftRight size={14} />
                  <span class="dock-overflow-label">
                    {$tStore('dock.split_swap')}
                  </span>
                </button>
                <button
                  type="button"
                  class="dock-overflow-item"
                  role="menuitem"
                  onclick={(e: MouseEvent) => {
                    e.stopPropagation()
                    splitMenuOpen = false
                    closeSplit()
                  }}
                >
                  <X size={14} />
                  <span class="dock-overflow-label">
                    {$tStore('dock.split_close')}
                  </span>
                </button>
                <div class="dock-split-menu-sep" aria-hidden="true"></div>
              {/if}
              {#if $savedSplitGroupsStore.length > 0 && !isSplitActiveOnCurrentPage}
                <div class="dock-split-menu-header">
                  {$tStore('dock.split_saved_groups')}
                </div>
                {#each $savedSplitGroupsStore as group (group[0] + '+' + group[1])}
                  {@const leftMeta = PAGE_META_BY_ID.get(group[0])}
                  {@const rightMeta = PAGE_META_BY_ID.get(group[1])}
                  {#if leftMeta && rightMeta}
                    <button
                      type="button"
                      class="dock-overflow-item"
                      role="menuitem"
                      onclick={(e: MouseEvent) => {
                        e.stopPropagation()
                        splitMenuOpen = false
                        openSplit(rightMeta.id, leftMeta.id)
                        navigateToPageById(leftMeta.id, navigate, true)
                      }}
                    >
                      <Columns2 width={14} height={14} />
                      <span class="dock-overflow-label">
                        {$tStore(leftMeta.labelKey)} + {$tStore(rightMeta.labelKey)}
                      </span>
                    </button>
                  {/if}
                {/each}
                <div class="dock-split-menu-sep" aria-hidden="true"></div>
              {/if}
              {#each splitChoices as choice (choice.id)}
                {@const ChoiceIcon = choice.icon}
                <button
                  type="button"
                  class="dock-overflow-item"
                  role="menuitem"
                  onclick={(e: MouseEvent) => {
                    e.stopPropagation()
                    splitMenuOpen = false
                    openSplit(choice.id, activePageId ?? undefined)
                  }}
                >
                  <ChoiceIcon width={24} height={24} />
                  <span class="dock-overflow-label">
                    {$tStore(choice.labelKey)}
                  </span>
                </button>
              {/each}
            </div>
          {/if}
        </div>
      {/if}
      <DockButton
        tooltip={$tStore('dock.omni_search')}
        tooltipPosition="bottom"
        onclick={(e: MouseEvent) => {
          e.stopPropagation()
          Events.Emit('vinta:toggle-omni-search')
        }}
      >
        <Search width={24} height={24} />
      </DockButton>
      {#if $updateLifecycleStatusStore === 'ready' || $updateInfoStore?.updateAvailable}
        {@const isUpdateReady = $updateLifecycleStatusStore === 'ready'}
        <DockButton
          tooltip={isUpdateReady
            ? $tStore('update_alerts.card_ready_title')
            : $tStore('update_alerts.card_available_sub')}
          tooltipPosition="bottom"
          onclick={(e: MouseEvent) => {
            e.stopPropagation()
            if (isUpdateReady) {
              void triggerApplyUpdate()
            } else {
              $activeSettingsTabStore = 'updates'
              AppControls.goSettings(navigate, e)
            }
          }}
        >
          <span class="dock-update-icon" class:is-ready={isUpdateReady}>
            {#if isUpdateReady}
              <ArrowSync width={20} height={20} />
            {:else}
              <ArrowDownload width={20} height={20} />
            {/if}
          </span>
        </DockButton>
      {/if}
      <DockButton
        tooltip={$tStore('dock.settings')}
        tooltipPosition="bottom"
        active={activePage === SettingsPage}
        onclick={(e: MouseEvent) => AppControls.goSettings(navigate, e)}
      >
        <Settings width={24} height={24} />
      </DockButton>
      {#if ($gameModeEnabledStore && $gamingStateStore.active) || $effectiveLowSpecStore}
        {@const gamingNow = $gameModeEnabledStore && $gamingStateStore.active}
        {@const gameModeInStrip =
          visiblePinnedItems.some(
            (it) => it.id.replace(/-dynamic$/, '') === 'gamemode'
          ) ||
          visibleDynamicItems.some(
            (it) => it.id.replace(/-dynamic$/, '') === 'gamemode'
          )}
        {#if !gamingNow || !gameModeInStrip}
          {@const extraGames = Math.max(0, $gamingStateStore.games.length - 1)}
          {@const primaryGameName =
            $gamingStateStore.appName ||
            $tStore('gamemode.status_game_fallback')}
          <DockButton
            tooltip={gamingNow
              ? $tStore('gamemode.status_gaming', {
                  app:
                    extraGames > 0
                      ? `${primaryGameName} (+${extraGames})`
                      : primaryGameName
                })
              : $tStore('gamemode.low_spec_active')}
            tooltipPosition="bottom"
            active={activePage === GameModePage}
            onclick={(e: MouseEvent) => {
              e.stopPropagation()
              navigate(GameModePage, gameModeConfig, true)
            }}
          >
            {#if gamingNow}
              <Gamepad2 width={24} height={24} />
            {:else}
              <Zap width={24} height={24} />
            {/if}
          </DockButton>
        {/if}
      {/if}
    </div>
  </div>
</div>

{#if ctxOpen}
  <CustomContextMenu
    x={ctxCoords.x}
    y={ctxCoords.y}
    items={getDockContextMenuItems()}
    onclose={() => {
      ctxOpen = false
    }}
  />
{/if}

<style src="./styles/Dock.css"></style>
