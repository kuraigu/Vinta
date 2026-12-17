<!--
  @component OmniSearchSatellite
  @description Global floating search bar docked below the island. Provides instant access
  to Island apps, Settings sections, quick commands, installed desktop apps, math, and web search
  without replacing the active island view.
-->
<script lang="ts">
  import { tick } from 'svelte'
  import {
    Search,
    X,
    Calculator,
    Globe,
    SlidersHorizontal,
    AppWindow,
    ArrowUpRight
  } from 'lucide-svelte'
  import SatelliteHost from './SatelliteHost.svelte'
  import {
    createBuiltInApps,
    createQuickCommands,
    type DesktopAppItem
  } from '../pages/overlays/apps/appsRegistry'
  import {
    SETTINGS_DEEP_LINKS,
    navigateToTarget
  } from '../utils/deepLink'
  import {
    evaluateExpression,
    isCalculationError
  } from '../utils/calculatorEngine'
  import {
    tStore,
    recordLauncherUsage,
    type IslandConfig,
    type AppsOverlayTab,
    type NotificationsOverlayTab,
    type OverlayPageId
  } from '../store'
  import {
    GetInstalledWindowsApps,
    LaunchWindowsApp,
    CopyShelfTextToClipboard
  } from '../../bindings/Vinta/backend/app.js'
  import {
    nativeIconsStore,
    requestNativeAppIcon
  } from '../services/iconService'

  interface Props {
    isOpen: boolean
    activeMonitorWidth?: number
    uiScale?: number
    openWorkspace: (page: unknown, pageConfig: IslandConfig) => void
    openOverlay: (
      overlay: OverlayPageId,
      options?: {
        tab?: NotificationsOverlayTab
        appsTab?: AppsOverlayTab
      }
    ) => void
    onClose: () => void
    onmouseenter?: (e: MouseEvent) => void
    onmouseleave?: (e: MouseEvent) => void
  }

  let {
    isOpen = false,
    activeMonitorWidth = 1920,
    uiScale = 1,
    openWorkspace,
    openOverlay,
    onClose,
    onmouseenter,
    onmouseleave
  }: Props = $props()

  interface OmniResultItem {
    id: string
    title: string
    subtitle: string
    badge: string
    kind: 'math' | 'web' | 'app' | 'command' | 'settings' | 'desktop'
    brandId?: string
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon?: any
    desktopApp?: DesktopAppItem
    run: () => void
  }

  function getDesktopAppIconTarget(app: DesktopAppItem): string {
    return app.appId || (app.kind === 'shortcut' ? app.target : '')
  }

  function getCachedDesktopAppIcon(app: DesktopAppItem): string {
    const target = getDesktopAppIconTarget(app)
    const k = `${app.sourceApp.toLowerCase()}|${target.toLowerCase()}`
    return nativeIcons[k] || ''
  }

  let query = $state('')
  let selectedIndex = $state(0)
  let inputEl: HTMLInputElement | null = $state(null)
  let shellEl: HTMLElement | null = $state(null)
  let desktopApps = $state<DesktopAppItem[]>([])
  let desktopAppsLoaded = $state(false)
  let copiedMath = $state(false)
  let measuredHeight = $state(52)

  let nativeIcons = $derived($nativeIconsStore)

  const panelWidth = $derived(
    Math.min(368, Math.max(280, Math.round(activeMonitorWidth / uiScale) - 32))
  )

  const builtInApps = createBuiltInApps({
    openWorkspace: (page, cfg) => openWorkspace(page, cfg),
    openOverlay: (overlay, opts) => openOverlay(overlay, opts),
    onClose: () => onClose()
  })

  const quickCommands = createQuickCommands({
    openWorkspace: (page, cfg) => openWorkspace(page, cfg),
    openOverlay: (overlay, opts) => openOverlay(overlay, opts),
    onClose: () => onClose()
  })

  function closeAndReset() {
    query = ''
    selectedIndex = 0
    copiedMath = false
    onClose()
  }

  function handleFocusAndLoad() {
    if (!isOpen) {
      query = ''
      selectedIndex = 0
      copiedMath = false
      return
    }

    void tick().then(() => {
      inputEl?.focus()
      inputEl?.select()
    })

    if (!desktopAppsLoaded) {
      desktopAppsLoaded = true
      void GetInstalledWindowsApps(false)
        .then((list) => {
          desktopApps = Array.isArray(list) ? list : []
        })
        .catch(() => {
          desktopApps = []
        })
    }
  }

  $effect(handleFocusAndLoad)

  function syncShellHeight() {
    if (!isOpen || !shellEl) return
    const ro = new ResizeObserver((entries) => {
      const entry = entries[0]
      if (!entry) return
      const nextH = Math.max(52, Math.ceil(entry.contentRect.height + 16))
      if (nextH !== measuredHeight) {
        measuredHeight = nextH
      }
    })
    ro.observe(shellEl)
    return () => ro.disconnect()
  }

  $effect(syncShellHeight)

  const trimmedQuery = $derived(query.trim())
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

  const MAX_RESULTS = 8

  interface IndexedEntry {
    searchText: string
    item: OmniResultItem
  }

  const indexedCommands = $derived<IndexedEntry[]>(
    quickCommands.map((cmd) => {
      const title = $tStore(cmd.titleKey)
      const subtitle = $tStore(cmd.descKey)
      return {
        searchText: `${title} ${subtitle} ${cmd.keywords}`.toLowerCase(),
        item: {
          id: `cmd:${cmd.id}`,
          title,
          subtitle,
          badge: $tStore('omni_search.badge_command'),
          kind: 'command',
          icon: cmd.icon,
          run: () => {
            cmd.action()
            closeAndReset()
          }
        }
      }
    })
  )

  const indexedApps = $derived<IndexedEntry[]>(
    builtInApps.map((app) => {
      const title = $tStore(app.nameKey)
      const subtitle = $tStore(app.descKey)
      return {
        searchText: `${title} ${subtitle}`.toLowerCase(),
        item: {
          id: `app:${app.id}`,
          title,
          subtitle,
          badge: $tStore('omni_search.badge_app'),
          kind: 'app',
          brandId: app.id,
          icon: app.icon,
          run: () => {
            recordLauncherUsage(`island:${app.id}`)
            app.action()
            closeAndReset()
          }
        }
      }
    })
  )

  const indexedSettings = $derived<IndexedEntry[]>(
    SETTINGS_DEEP_LINKS.map((entry) => {
      const title = $tStore(entry.titleKey)
      return {
        searchText: `${title} ${entry.keywords}`.toLowerCase(),
        item: {
          id: entry.id,
          title,
          subtitle: $tStore('omni_search.settings_subtitle'),
          badge: $tStore('omni_search.badge_settings'),
          kind: 'settings',
          brandId: 'settings',
          icon: SlidersHorizontal,
          run: () => {
            navigateToTarget(`settings:${entry.tab}`, {
              openWorkspace,
              openOverlay
            })
            closeAndReset()
          }
        }
      }
    })
  )

  const indexedDesktopApps = $derived<IndexedEntry[]>(
    desktopApps.map((dApp) => ({
      searchText: dApp.name.toLowerCase(),
      item: {
        id: `desktop:${dApp.id}`,
        title: dApp.name,
        subtitle: $tStore('omni_search.desktop_subtitle'),
        badge: $tStore('omni_search.badge_desktop'),
        kind: 'desktop',
        icon: AppWindow,
        desktopApp: dApp,
        run: () => {
          recordLauncherUsage(`desktop:${dApp.id}`)
          void LaunchWindowsApp(dApp.target)
          closeAndReset()
        }
      }
    }))
  )

  const results = $derived.by<OmniResultItem[]>(() => {
    const items: OmniResultItem[] = []

    if (mathEvaluation) {
      items.push({
        id: 'omni-math',
        title: `= ${mathEvaluation.result.display}`,
        subtitle: copiedMath
          ? $tStore('common.copied')
          : `${mathEvaluation.expr} · ${$tStore('apps.omni_copy_hint')}`,
        badge: $tStore('omni_search.badge_math'),
        kind: 'math',
        brandId: 'calculator',
        icon: Calculator,
        run: () => {
          const val = mathEvaluation.result.display
          void CopyShelfTextToClipboard(val).catch(() =>
            navigator.clipboard?.writeText(val)
          )
          copiedMath = true
          setTimeout(() => {
            closeAndReset()
          }, 350)
        }
      })
    }

    if (isWebSearchMode) {
      if (webSearchTerm) {
        items.push({
          id: 'omni-web-search',
          title: webSearchTerm,
          subtitle: $tStore('omni_search.web_search_hint'),
          badge: $tStore('omni_search.badge_web'),
          kind: 'web',
          brandId: 'webapps',
          icon: Globe,
          run: () => {
            window.open(
              `https://www.google.com/search?q=${encodeURIComponent(webSearchTerm)}`,
              '_blank',
              'noopener,noreferrer'
            )
            closeAndReset()
          }
        })
      }
      return items
    }

    const q = (isCommandMode ? trimmedQuery.slice(1).trim() : trimmedQuery).toLowerCase()

    if (isCommandMode) {
      for (const entry of indexedCommands) {
        if (!q || entry.searchText.includes(q)) {
          items.push(entry.item)
          if (items.length >= MAX_RESULTS) return items
        }
      }
      return items
    }

    if (!q) {
      return items
    }

    const groups = [indexedApps, indexedSettings, indexedCommands, indexedDesktopApps]
    for (const group of groups) {
      for (const entry of group) {
        if (entry.searchText.includes(q)) {
          items.push(entry.item)
          if (items.length >= MAX_RESULTS) return items
        }
      }
    }

    return items
  })

  function prefetchDesktopIcons() {
    if (!isOpen) return
    for (const item of results) {
      if (item.kind !== 'desktop' || !item.desktopApp) continue
      const app = item.desktopApp
      const target = getDesktopAppIconTarget(app)
      const k = `${app.sourceApp.toLowerCase()}|${target.toLowerCase()}`
      if (!nativeIcons[k]) {
        requestNativeAppIcon(app.sourceApp, target)
      }
    }
  }

  $effect(prefetchDesktopIcons)

  function clampSelection() {
    if (results.length === 0) {
      selectedIndex = 0
    } else if (selectedIndex >= results.length) {
      selectedIndex = 0
    }
  }

  $effect(clampSelection)

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault()
      e.stopPropagation()
      closeAndReset()
      return
    }
    if (e.key === 'ArrowDown') {
      if (results.length === 0) return
      e.preventDefault()
      selectedIndex = (selectedIndex + 1) % results.length
      return
    }
    if (e.key === 'ArrowUp') {
      if (results.length === 0) return
      e.preventDefault()
      selectedIndex = (selectedIndex - 1 + results.length) % results.length
      return
    }
    if (e.key === 'Enter') {
      const target = results[selectedIndex]
      if (target) {
        e.preventDefault()
        target.run()
      }
    }
  }
</script>

<SatelliteHost
  id="omni-search"
  anchor="bottom"
  width={panelWidth}
  height={measuredHeight}
  radius={16}
  gap={10}
  active={isOpen}
  {onmouseenter}
  {onmouseleave}
>
  <div class="omni-search-shell" bind:this={shellEl} role="search">
    <div class="omni-search-input-row">
      <span class="omni-search-icon" aria-hidden="true">
        <Search size={14} strokeWidth={2.2} />
      </span>
      <input
        bind:this={inputEl}
        bind:value={query}
        type="text"
        class="omni-search-input"
        placeholder={$tStore('omni_search.placeholder')}
        aria-label={$tStore('omni_search.placeholder')}
        onkeydown={handleKeydown}
      />
      <button
        type="button"
        class="omni-search-clear"
        onclick={closeAndReset}
        aria-label={$tStore('omni_search.close_label')}
      >
        <X size={14} strokeWidth={2} />
      </button>
    </div>

    {#if results.length > 0}
      <div class="omni-search-results" role="listbox">
        {#each results as item, idx (item.id)}
          {@const IconComponent = item.icon}
          {@const desktopIconUri = item.desktopApp
            ? getCachedDesktopAppIcon(item.desktopApp)
            : ''}
          <button
            type="button"
            role="option"
            aria-selected={selectedIndex === idx}
            class="omni-search-item"
            class:selected={selectedIndex === idx}
            onmouseenter={() => (selectedIndex = idx)}
            onclick={item.run}
          >
            <span
              class={item.brandId
                ? `omni-item-icon app-brand app-${item.brandId}`
                : 'omni-item-icon'}
              class:is-desktop={item.kind === 'desktop'}
              aria-hidden="true"
            >
              {#if desktopIconUri}
                <img
                  src={desktopIconUri}
                  alt=""
                  decoding="async"
                  class="omni-item-native-icon"
                />
              {:else if IconComponent}
                <IconComponent size={18} strokeWidth={2} />
              {:else}
                <ArrowUpRight size={18} strokeWidth={2} />
              {/if}
            </span>
            <span class="omni-item-copy">
              <span class="omni-item-title">{item.title}</span>
              {#if item.subtitle}
                <span class="omni-item-subtitle">{item.subtitle}</span>
              {/if}
            </span>
            <span class="omni-item-badge">{item.badge}</span>
          </button>
        {/each}
      </div>
    {:else if trimmedQuery}
      <div class="omni-search-empty">
        {$tStore('omni_search.no_results')}
      </div>
    {/if}
  </div>
</SatelliteHost>

<style src="./styles/OmniSearchSatellite.css"></style>
