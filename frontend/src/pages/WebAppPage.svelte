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
  import { onDestroy } from 'svelte'
  import { Events } from '$lib/events'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    ArrowLeft,
    ChevronDown,
    ExternalLink,
    Globe,
    Info,
    Minus,
    Pencil,
    Plus,
    RotateCw,
    Trash2,
    X
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import DrawerPanel from '../components/DrawerPanel.svelte'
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
    SetWebAppViewportZoom,
    ReloadWebAppViewport,
    CloseWebAppByID,
    CloseWebAppViewport,
    ClearWebAppSiteData,
    OpenWebAppInExternalBrowser,
    FetchWebAppFavicon
  } from '../../bindings/Vinta/backend/app.js'
  import {
    activeOverlayStore,
    isIslandHiddenStore,
    isWebAppViewportOpenStore,
    tStore,
    webAppsStore,
    type WebAppItem
  } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let activeWebApp = $state<WebAppItem | null>(null)
  let openWebAppIds = $state<string[]>([])
  let viewportEl = $state<HTMLDivElement | null>(null)
  let modalOpen = $state(false)
  let editingApp = $state<WebAppItem | null>(null)
  let ctxOpen = $state(false)
  let ctxCoords = $state({ x: 0, y: 0 })
  let ctxApp = $state<WebAppItem | null>(null)
  let ctxMode = $state<'tile' | 'tab' | 'picker'>('tile')
  let activeViewportId = $state('')

  let openWebApps = $derived(
    $webAppsStore.filter((a) => openWebAppIds.includes(a.id))
  )
  let closedWebApps = $derived(
    $webAppsStore.filter((a) => !openWebAppIds.includes(a.id))
  )

  let pickerOpen = $state(false)
  let isViewportObscured = $derived(
    modalOpen || pickerOpen || $activeOverlayStore !== null
  )
  let isTransientlyObscured = $derived(ctxOpen && ctxMode === 'tab')

  function getScreenBounds(el: HTMLElement) {
    const rect = el.getBoundingClientRect()
    const dpr =
      typeof window !== 'undefined' && window.devicePixelRatio > 0
        ? window.devicePixelRatio
        : 1
    return {
      x: Math.round(rect.left * dpr),
      y: Math.round(rect.top * dpr),
      w: Math.max(200, Math.round(rect.width * dpr)),
      h: Math.max(160, Math.round(rect.height * dpr))
    }
  }

  function hideEmbeddedViewport() {
    if (activeViewportId) {
      void SetWebAppViewportVisible(false)
    }
    $isWebAppViewportOpenStore = false
  }

  function returnToLibrary() {
    activeWebApp = null
    hideEmbeddedViewport()
  }

  function openWebApp(app: WebAppItem) {
    if (!openWebAppIds.includes(app.id)) {
      openWebAppIds = [...openWebAppIds, app.id]
    }
    activeWebApp = app
  }

  function closeOpenWebApp(appId: string) {
    openWebAppIds = openWebAppIds.filter((id) => id !== appId)
    if (activeViewportId === appId) {
      activeViewportId = ''
    }
    void CloseWebAppByID(appId)
    if (activeWebApp?.id === appId) {
      const nextApp =
        $webAppsStore.find((a) => openWebAppIds.includes(a.id)) ?? null
      activeWebApp = nextApp
      if (!nextApp) {
        $isWebAppViewportOpenStore = false
      }
    }
  }

  function closeOtherWebApps(keepApp: WebAppItem) {
    const toClose = openWebAppIds.filter((id) => id !== keepApp.id)
    openWebAppIds = [keepApp.id]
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
    activeViewportId = ''
    activeWebApp = null
    $isWebAppViewportOpenStore = false
    for (const id of toClose) {
      void CloseWebAppByID(id)
    }
  }

  $effect(function syncOverlayViewportVisibility() {
    if (!activeViewportId || !expanded || $isIslandHiddenStore || !activeWebApp)
      return
    if (isViewportObscured) {
      void SetWebAppViewportVisible(false)
    } else if (isTransientlyObscured) {
      if (typeof SetWebAppViewportTransientVisible === 'function') {
        void SetWebAppViewportTransientVisible(false)
      } else {
        void SetWebAppViewportVisible(false)
      }
    } else {
      void SetWebAppViewportVisible(true)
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
      )
    }, 60)

    const ro = new ResizeObserver(() => {
      if (!activeViewportId || !viewportEl || resizeRaf !== undefined) return
      resizeRaf = requestAnimationFrame(() => {
        resizeRaf = undefined
        if (viewportEl && !isViewportObscured) {
          syncBoundsDedup(viewportEl)
        }
      })
    })
    ro.observe(el)

    const unsubMove = Events.OnGlobal('vinta:webapp-sync-bounds', () => {
      if (!activeViewportId || !viewportEl) return
      syncBoundsDedup(viewportEl)
    })

    let dragSyncRaf: number | undefined
    let isDraggingSync = false

    const stopDragSync = () => {
      isDraggingSync = false
      if (dragSyncRaf !== undefined) {
        cancelAnimationFrame(dragSyncRaf)
        dragSyncRaf = undefined
      }
    }

    const runDragSyncFrame = () => {
      if (!isDraggingSync || !activeViewportId || !viewportEl) {
        dragSyncRaf = undefined
        return
      }
      if (!isViewportObscured && !isTransientlyObscured && !$isIslandHiddenStore) {
        syncBoundsDedup(viewportEl)
      }
      dragSyncRaf = requestAnimationFrame(runDragSyncFrame)
    }

    const unsubDrag = Events.OnGlobal(
      'vinta:webapp-drag-state',
      (rawEv: unknown) => {
        if (!activeViewportId) return
        const payload =
          (rawEv as { data?: { dragging?: boolean } })?.data ??
          (rawEv as { dragging?: boolean })
        const dragging = Boolean(payload?.dragging)
        if (dragging) {
          if (!isDraggingSync) {
            isDraggingSync = true
            dragSyncRaf = requestAnimationFrame(runDragSyncFrame)
          }
        } else {
          stopDragSync()
          requestAnimationFrame(() => {
            if (!activeViewportId || !viewportEl) return
            syncBoundsDedup(viewportEl)
          })
        }
      }
    )

    return () => {
      cancelled = true
      clearTimeout(timer)
      stopDragSync()
      if (resizeRaf !== undefined) {
        cancelAnimationFrame(resizeRaf)
        resizeRaf = undefined
      }
      ro.disconnect()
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
    ctxApp = app
    ctxCoords = { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  function handleTabContextMenu(e: MouseEvent, app: WebAppItem) {
    e.preventDefault()
    e.stopPropagation()
    ctxMode = 'tab'
    ctxApp = app
    ctxCoords = { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  function openPickerMenu(e: MouseEvent) {
    e.preventDefault()
    e.stopPropagation()
    ctxOpen = false
    pickerOpen = !pickerOpen
  }

  function getContextMenuItems(): ContextMenuItem[] {
    if (ctxMode === 'picker') {
      return closedWebApps.map((app) => ({
        label: app.name,
        icon: Globe,
        iconUrl: app.iconDataUrl,
        action: () => openWebApp(app)
      }))
    }
    if (!ctxApp) return []
    const target = ctxApp
    if (ctxMode === 'tab') {
      const items: ContextMenuItem[] = [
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
      {#if activeWebApp}
        <div class="webapp-viewer">
          <div class="webapp-viewer-bar">
            <div class="webapp-viewer-left">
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
                  {@const isTabActive = openApp.id === activeWebApp.id}
                  <div
                    class="webapp-open-pill"
                    class:is-active={isTabActive}
                    class:is-icon-only={!isTabActive}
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
              </div>
              <div class="webapp-add-group">
                <HeaderActionButton
                  variant="ghost"
                  onclick={openAddModal}
                  tooltip={{
                    text: $tStore('apps.add_web_app'),
                    position: 'top'
                  }}
                  ariaLabel={$tStore('apps.add_web_app')}
                >
                  <Plus size={14} />
                </HeaderActionButton>
                {#if closedWebApps.length > 0}
                  <span class="webapp-add-divider" aria-hidden="true"></span>
                  <HeaderActionButton
                    variant="ghost"
                    onclick={openPickerMenu}
                    tooltip={{
                      text: $tStore('apps.ctx_open'),
                      position: 'top'
                    }}
                    ariaLabel={$tStore('apps.ctx_open')}
                  >
                    <ChevronDown size={12} />
                  </HeaderActionButton>
                {/if}
              </div>
            </div>

            <div class="webapp-viewer-actions">
              <div class="webapp-zoom-group">
                <HeaderActionButton
                  variant="ghost"
                  disabled={(activeWebApp.zoom ?? 0.85) <= 0.5}
                  onclick={() =>
                    updateActiveZoom((activeWebApp?.zoom ?? 0.85) - 0.1)}
                  tooltip={{
                    text: $tStore('apps.web_zoom_out'),
                    position: 'top'
                  }}
                  ariaLabel={$tStore('apps.web_zoom_out')}
                >
                  <Minus size={14} />
                </HeaderActionButton>
                <button
                  type="button"
                  class="webapp-zoom-badge"
                  onclick={() => updateActiveZoom(0.85)}
                  aria-label={$tStore('apps.web_zoom_reset')}
                >
                  {Math.round((activeWebApp.zoom ?? 0.85) * 100)}%
                </button>
                <HeaderActionButton
                  variant="ghost"
                  disabled={(activeWebApp.zoom ?? 0.85) >= 1.5}
                  onclick={() =>
                    updateActiveZoom((activeWebApp?.zoom ?? 0.85) + 0.1)}
                  tooltip={{
                    text: $tStore('apps.web_zoom_in'),
                    position: 'top'
                  }}
                  ariaLabel={$tStore('apps.web_zoom_in')}
                >
                  <Plus size={14} />
                </HeaderActionButton>
              </div>
              <span class="webapp-viewer-divider" aria-hidden="true"></span>
              <HeaderActionButton
                variant="ghost"
                onclick={returnToLibrary}
                tooltip={{ text: $tStore('common.back'), position: 'top' }}
                ariaLabel={$tStore('common.back')}
              >
                <ArrowLeft size={14} />
              </HeaderActionButton>
              <HeaderActionButton
                variant="ghost"
                onclick={() => void ReloadWebAppViewport()}
                tooltip={{ text: $tStore('apps.web_reload'), position: 'top' }}
                ariaLabel={$tStore('apps.web_reload')}
              >
                <RotateCw size={14} />
              </HeaderActionButton>
              <HeaderActionButton
                variant="ghost"
                onclick={() =>
                  activeWebApp &&
                  void OpenWebAppInExternalBrowser(activeWebApp.url)}
                tooltip={{
                  text: $tStore('apps.web_open_browser'),
                  position: 'top'
                }}
                ariaLabel={$tStore('apps.web_open_browser')}
              >
                <ExternalLink size={14} />
              </HeaderActionButton>
              <HeaderActionButton
                variant="ghost"
                onclick={closeAllWebApps}
                tooltip={{
                  text: $tStore('apps.web_close_all'),
                  position: 'top'
                }}
                ariaLabel={$tStore('apps.web_close_all')}
              >
                <X size={16} />
              </HeaderActionButton>
            </div>
          </div>

          <div class="webapp-viewport" bind:this={viewportEl}>
            <div class="webapp-loading" aria-live="polite">
              <span class="webapp-loading-spinner" aria-hidden="true"></span>
              <span>{$tStore('common.loading')}</span>
            </div>
          </div>
        </div>
      {:else}
        <div class="webapp-library">
          <ScrollView class="webapp-scroll">
            <PageHeader title={$tStore('apps.tab_web')}>
              {#snippet actions()}
                {#if openWebApps.length > 0}
                  <HeaderActionButton variant="pill" onclick={closeAllWebApps}>
                    <X size={14} />
                    <span>{$tStore('apps.web_close_all')}</span>
                  </HeaderActionButton>
                {/if}
                {#if $webAppsStore.length > 0}
                  <HeaderActionButton variant="hero" onclick={openAddModal}>
                    <Plus size={14} strokeWidth={2.2} />
                    <span>{$tStore('apps.add_web_app')}</span>
                  </HeaderActionButton>
                {/if}
              {/snippet}
            </PageHeader>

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
      <WebAppModal
        isOpen={modalOpen}
        {editingApp}
        onClose={() => {
          modalOpen = false
          editingApp = null
        }}
        onSave={handleSaveWebApp}
      />
      {#if pickerOpen}
        <DrawerPanel
          variant="overlay"
          title={$tStore('apps.ctx_open')}
          closeTooltip={$tStore('apps.web_cancel')}
          onClose={() => {
            pickerOpen = false
          }}
        >
          <div class="webapp-grid">
            {#each closedWebApps as wApp (wApp.id)}
              <AppTileCard
                variant="web"
                id={wApp.id}
                name={wApp.name}
                iconUri={wApp.iconDataUrl ?? null}
                hasUpdateDot={false}
                tooltipText={wApp.url}
                onContextMenu={(e) => handleTileContextMenu(e, wApp)}
                onClick={() => {
                  pickerOpen = false
                  openWebApp(wApp)
                }}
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
              onclick={() => {
                pickerOpen = false
                openAddModal()
              }}
            >
              <Plus size={20} />
            </button>
          </div>
        </DrawerPanel>
      {/if}
    {/snippet}
  </IslandPage>
</div>

{#if ctxOpen}
  <CustomContextMenu
    x={ctxCoords.x}
    y={ctxCoords.y}
    items={getContextMenuItems()}
    onclose={() => {
      ctxOpen = false
    }}
  />
{/if}

<style src="./styles/WebAppPage.css"></style>
