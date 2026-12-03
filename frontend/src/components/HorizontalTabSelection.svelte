<!--
  @component HorizontalTabSelection
  @description Segmented pill tab switcher with a compositor-only sliding indicator,
  roving keyboard focus, and a compact overflow menu when tabs exceed available width.
-->
<svelte:options />

<script module lang="ts">
  /**
   * Represents a selectable tab definition.
   */
  export interface TabItem<K extends string = string> {
    id: K
    label: string
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon?: any
    tooltip?: string
    badge?: number | string
  }
</script>

<script lang="ts" generics="T extends string = string">
  import { onMount } from 'svelte'
  import { MoreHorizontal } from 'lucide-svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import CustomContextMenu, {
    type ContextMenuItem
  } from './CustomContextMenu.svelte'
  import { tStore } from '../store'

  let {
    tabs,
    value = $bindable(),
    onchange,
    colorVariant = 'subtle',
    ariaLabel = 'Navigation tabs'
  }: {
    tabs: TabItem<T>[]
    value: T
    onchange?: (value: T) => void
    colorVariant?: 'subtle' | 'primary' | 'accent' | 'amber' | 'emerald'
    ariaLabel?: string
  } = $props()

  let wrapperEl = $state<HTMLDivElement | null>(null)
  let tablistEl = $state<HTMLDivElement | null>(null)
  let overflowBtnEl = $state<HTMLButtonElement | null>(null)
  let tabEls = $state<(HTMLButtonElement | null)[]>([])
  let measureEls = $state<(HTMLSpanElement | null)[]>([])

  let visibleCount = $state<number>(Infinity)
  let overflowOpen = $state(false)
  let menuCoords = $state({ x: 0, y: 0 })

  let indicatorX = $state(0)
  let indicatorW = $state(0)
  let hasIndicator = $state(false)

  let visibleTabs = $derived(
    visibleCount >= tabs.length ? tabs : tabs.slice(0, visibleCount)
  )
  let overflowTabs = $derived(
    visibleCount >= tabs.length ? [] : tabs.slice(visibleCount)
  )
  let isOverflowActive = $derived(overflowTabs.some((t) => t.id === value))

  let overflowMenuItems: ContextMenuItem[] = $derived(
    overflowTabs.map((tab) => ({
      label:
        tab.badge !== undefined && tab.badge !== '' && tab.badge !== 0
          ? `${tab.label} (${tab.badge})`
          : tab.label,
      icon: tab.icon,
      action: () => handleSelect(tab.id)
    }))
  )

  /**
   * Measures tab widths and computes how many tabs fit inline alongside the overflow button.
   */
  function recomputeOverflow(): void {
    if (!wrapperEl || !tablistEl) return
    const host = wrapperEl.parentElement
    const availableW = Math.floor(
      (host ? host.clientWidth : wrapperEl.clientWidth) - 8
    )
    if (availableW <= 0 || tabs.length === 0) {
      visibleCount = tabs.length
      return
    }

    const widths = tabs.map((_, i) => measureEls[i]?.offsetWidth ?? 0)
    if (widths.some((w) => w === 0)) {
      visibleCount = tabs.length
      return
    }

    const gap = 2
    const totalW =
      widths.reduce((sum, w) => sum + w, 0) + Math.max(0, tabs.length - 1) * gap
    if (totalW <= availableW) {
      visibleCount = tabs.length
      overflowOpen = false
      return
    }

    const overflowTriggerW = 30
    const budget = availableW - overflowTriggerW
    let used = 0
    let count = 0
    for (let i = 0; i < widths.length; i++) {
      const nextCost = widths[i] + (count > 0 ? gap : 0)
      if (used + nextCost <= budget) {
        used += nextCost
        count++
      } else {
        break
      }
    }
    visibleCount = Math.max(1, count)
  }

  /**
   * Measures the active tab element to position the compositor-only pill indicator.
   */
  function updateIndicator(): void {
    const activeIdx = visibleTabs.findIndex((t) => t.id === value)
    const activeBtn = activeIdx >= 0 ? tabEls[activeIdx] : null
    if (!activeBtn) {
      hasIndicator = false
      return
    }
    indicatorX = activeBtn.offsetLeft
    indicatorW = activeBtn.offsetWidth
    hasIndicator = indicatorW > 0
  }

  $effect(function syncActiveTabPosition() {
    void value
    void tabs
    const raf = requestAnimationFrame(() => {
      recomputeOverflow()
      requestAnimationFrame(() => {
        updateIndicator()
      })
    })
    return () => cancelAnimationFrame(raf)
  })

  onMount(() => {
    if (!wrapperEl || typeof ResizeObserver === 'undefined') return
    const ro = new ResizeObserver(() => {
      recomputeOverflow()
      requestAnimationFrame(() => updateIndicator())
    })
    ro.observe(wrapperEl)
    if (wrapperEl.parentElement) {
      ro.observe(wrapperEl.parentElement)
    }
    return () => ro.disconnect()
  })

  /**
   * Dispatches the tab selection event and updates the bound value.
   *
   * @param id The selected tab identifier.
   */
  function handleSelect(id: T): void {
    value = id
    overflowOpen = false
    if (onchange) {
      onchange(id)
    }
  }

  function toggleOverflowMenu(e: MouseEvent): void {
    e.stopPropagation()
    if (!overflowOpen && overflowBtnEl) {
      const r = overflowBtnEl.getBoundingClientRect()
      menuCoords = {
        x: r.left,
        y: r.bottom + 6
      }
    }
    overflowOpen = !overflowOpen
  }

  /**
   * Implements roving tabindex arrow, Home, and End navigation across the tablist.
   */
  function handleKeyDown(e: KeyboardEvent, index: number): void {
    if (visibleTabs.length === 0) return
    const isRtl =
      tablistEl !== null && getComputedStyle(tablistEl).direction === 'rtl'
    let nextIdx = -1

    if (e.key === 'ArrowRight') {
      nextIdx = isRtl
        ? (index - 1 + visibleTabs.length) % visibleTabs.length
        : (index + 1) % visibleTabs.length
    } else if (e.key === 'ArrowLeft') {
      nextIdx = isRtl
        ? (index + 1) % visibleTabs.length
        : (index - 1 + visibleTabs.length) % visibleTabs.length
    } else if (e.key === 'Home') {
      nextIdx = 0
    } else if (e.key === 'End') {
      nextIdx = visibleTabs.length - 1
    }

    if (nextIdx >= 0) {
      e.preventDefault()
      handleSelect(visibleTabs[nextIdx].id)
      tabEls[nextIdx]?.focus()
    }
  }
</script>

<div bind:this={wrapperEl} class="tabs-nav-wrap">
  <!-- Hidden measurement strip for exact inline tab widths -->
  <div class="tabs-measure-strip" aria-hidden="true">
    {#each tabs as tab, i (tab.id)}
      <span bind:this={measureEls[i]} class="tab-btn tab-measure-item">
        {#if tab.icon}
          <tab.icon size={12} />
        {/if}
        <span>{tab.label}</span>
        {#if tab.badge !== undefined && tab.badge !== '' && tab.badge !== 0}
          <span class="tab-badge">{tab.badge}</span>
        {/if}
      </span>
    {/each}
  </div>

  <div
    bind:this={tablistEl}
    class="tabs-nav variant-{colorVariant}"
    role="tablist"
    aria-label={ariaLabel}
  >
    <div
      class="tab-indicator"
      class:visible={hasIndicator}
      aria-hidden="true"
      style="transform: translate3d({indicatorX}px, 0, 0); width: {indicatorW}px;"
    ></div>

    {#each visibleTabs as tab, i (tab.id)}
      {@const isActive = value === tab.id}
      <button
        bind:this={tabEls[i]}
        type="button"
        class="tab-btn"
        class:active={isActive}
        tabindex={isActive ? 0 : -1}
        onclick={() => handleSelect(tab.id)}
        onkeydown={(e) => handleKeyDown(e, i)}
        role="tab"
        aria-selected={isActive}
        use:islandTooltip={tab.tooltip || ''}
      >
        {#if tab.icon}
          <tab.icon size={12} />
        {/if}
        <span>{tab.label}</span>
        {#if tab.badge !== undefined && tab.badge !== '' && tab.badge !== 0}
          <span class="tab-badge">{tab.badge}</span>
        {/if}
      </button>
    {/each}

    {#if overflowTabs.length > 0}
      <button
        bind:this={overflowBtnEl}
        type="button"
        class="tab-btn tab-overflow-btn"
        class:active={isOverflowActive}
        class:is-open={overflowOpen}
        onclick={toggleOverflowMenu}
        onmousedown={(e) => e.stopPropagation()}
        aria-haspopup="menu"
        aria-expanded={overflowOpen}
        aria-label={$tStore('common.more')}
        use:islandTooltip={$tStore('common.more')}
      >
        <MoreHorizontal size={14} />
      </button>
    {/if}
  </div>

  {#if overflowOpen && overflowTabs.length > 0}
    <CustomContextMenu
      x={menuCoords.x}
      y={menuCoords.y}
      items={overflowMenuItems}
      onclose={() => (overflowOpen = false)}
    />
  {/if}
</div>

<style src="./styles/HorizontalTabSelection.css"></style>
