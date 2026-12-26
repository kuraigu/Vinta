<!--
  @component CustomContextMenu
  @description Floating context menu positioned at cursor coordinates. Automatically flips
  orientation near viewport edges and closes on outside clicks or Escape key.
-->
<script lang="ts">
  import type { ComponentType } from 'svelte'
  import { Events } from '$lib/events'
  import { portal, getUiScale, clampToBounds } from '../utils/portal'

  export interface ContextMenuItem {
    label: string
    action: () => void
    icon?: ComponentType<any>
    iconUrl?: string
    danger?: boolean
    divider?: boolean
    disabled?: boolean
  }

  interface Props {
    x: number
    y: number
    items: ContextMenuItem[]
    preferAbove?: boolean
    instant?: boolean
    onclose: () => void
  }

  let {
    x,
    y,
    items,
    preferAbove = false,
    instant = false,
    onclose
  }: Props = $props()

  let adjustedX = $state(0)
  let adjustedY = $state(0)
  let menuNode = $state<HTMLElement>()
  let activeIndex = $state(-1)

  function getEnabledIndices(): number[] {
    const enabled: number[] = []
    for (let i = 0; i < items.length; i++) {
      if (!items[i].divider && !items[i].disabled) {
        enabled.push(i)
      }
    }
    return enabled
  }

  function focusItemAtIndex(itemIndex: number) {
    activeIndex = itemIndex
    const btn = menuNode?.querySelector<HTMLButtonElement>(
      `[data-ctx-index="${itemIndex}"]`
    )
    btn?.focus()
  }

  function syncCoordsFromProps() {
    adjustedX = x
    adjustedY = y
  }
  $effect(syncCoordsFromProps)

  function mountMenuPortal(node: HTMLElement) {
    return portal(node, {
      onMount: () => {
        requestAnimationFrame(() => {
          const scale = getUiScale()
          const naturalW = (node.offsetWidth || node.scrollWidth || 164) * scale
          const naturalH =
            (node.offsetHeight || node.scrollHeight || 160) * scale
          const targetY = preferAbove ? y - naturalH : y
          const clamped = clampToBounds(x, targetY, naturalW, naturalH)
          adjustedX = clamped.x
          adjustedY = clamped.y
          const enabled = getEnabledIndices()
          if (enabled.length > 0) {
            focusItemAtIndex(enabled[0])
          } else {
            node.focus()
          }
          requestAnimationFrame(() => {
            Events.Emit('vinta:resync-bounds')
          })
        })
      },
      resyncBounds: true
    })
  }

  function clickOutside(node: HTMLElement) {
    const handle = (e: MouseEvent) => {
      if (!node.contains(e.target as Node)) onclose()
    }
    const handleKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault()
        e.stopPropagation()
        onclose()
      }
    }
    const handleBlur = () => {
      onclose()
    }
    let destroyed = false
    const timer = setTimeout(() => {
      if (destroyed) return
      document.addEventListener('mousedown', handle)
      document.addEventListener('keydown', handleKey)
      window.addEventListener('blur', handleBlur)
    }, 0)
    return {
      destroy() {
        destroyed = true
        clearTimeout(timer)
        document.removeEventListener('mousedown', handle)
        document.removeEventListener('keydown', handleKey)
        window.removeEventListener('blur', handleBlur)
      }
    }
  }

  function handleMenuKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault()
      e.stopPropagation()
      onclose()
      return
    }

    const enabled = getEnabledIndices()
    if (enabled.length === 0) return

    const pos = enabled.indexOf(activeIndex)

    if (e.key === 'ArrowDown') {
      e.preventDefault()
      e.stopPropagation()
      const next = enabled[pos === -1 ? 0 : (pos + 1) % enabled.length]
      focusItemAtIndex(next)
      return
    }

    if (e.key === 'ArrowUp') {
      e.preventDefault()
      e.stopPropagation()
      const prev =
        enabled[
          pos === -1
            ? enabled.length - 1
            : (pos - 1 + enabled.length) % enabled.length
        ]
      focusItemAtIndex(prev)
      return
    }

    if (e.key === 'Home') {
      e.preventDefault()
      e.stopPropagation()
      focusItemAtIndex(enabled[0])
      return
    }

    if (e.key === 'End') {
      e.preventDefault()
      e.stopPropagation()
      focusItemAtIndex(enabled[enabled.length - 1])
      return
    }

    if (e.key === 'Enter' || e.key === ' ') {
      const target = items[activeIndex]
      if (target && !target.divider && !target.disabled) {
        e.preventDefault()
        e.stopPropagation()
        handleItemClick(target)
      }
    }
  }

  function handleItemClick(item: ContextMenuItem) {
    if (item.disabled) return
    onclose()
    item.action()
  }

  function stopPropagation(e: Event) {
    e.stopPropagation()
  }
</script>

<div
  bind:this={menuNode}
  use:mountMenuPortal
  use:clickOutside
  class="ctx-menu no-swipe"
  class:is-instant={instant}
  style="left: {adjustedX / getUiScale()}px; top: {adjustedY / getUiScale()}px;"
  onanimationend={() => Events.Emit('vinta:resync-bounds')}
  onmousedown={stopPropagation}
  onkeydown={handleMenuKeydown}
  role="menu"
  tabindex="-1"
>
  {#each items as item, idx (item.divider ? `div-${idx}` : item.label)}
    {#if item.divider}
      <div class="ctx-divider" role="separator"></div>
    {:else}
      <button
        type="button"
        data-ctx-index={idx}
        class="ctx-item"
        class:disabled={item.disabled}
        class:danger={item.danger}
        role="menuitem"
        disabled={Boolean(item.disabled)}
        aria-disabled={item.disabled ? 'true' : undefined}
        onmousedown={(e) => {
          e.preventDefault()
        }}
        onclick={() => handleItemClick(item)}
        onmouseenter={() => {
          if (!item.disabled) activeIndex = idx
        }}
        tabindex={!item.disabled && idx === activeIndex ? 0 : -1}
      >
        {#if item.iconUrl}
          <img src={item.iconUrl} alt="" class="ctx-item-img" />
        {:else if item.icon}
          {@const IconComp = item.icon}
          <IconComp size={14} class="ctx-item-icon" />
        {/if}
        <span>{item.label}</span>
      </button>
    {/if}
  {/each}
</div>

<style src="./styles/CustomContextMenu.css"></style>
