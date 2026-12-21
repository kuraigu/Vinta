<!--
  @component LowSpecInfoPopover
  @description Compact inline info button and portaled popover explaining what Low Spec Mode
  turns off and why it is currently active (off, manual Low Spec, or automatic via Game Mode).
-->
<script lang="ts">
  import { Info } from 'lucide-svelte'
  import { LOW_SPEC_EFFECTS } from '../data/lowSpecEffects'
  import { portal, getUiScale } from '../utils/portal'
  import {
    effectiveLowSpecStore,
    gameModeEnabledStore,
    gameModeLowSpecStore,
    gamingStateStore,
    lowSpecModeStore,
    tStore
  } from '../store'

  let isOpen = $state(false)
  let wrapperNode = $state<HTMLElement>()
  let popoverNode = $state<HTMLElement>()
  let popoverPos = $state({ top: 0, left: 0, uiScale: 1 })

  let statusKey = $derived.by(() => {
    if (!$effectiveLowSpecStore) return 'gamemode.low_spec_state_off'
    if ($lowSpecModeStore) return 'gamemode.low_spec_state_manual'
    if (
      $gameModeEnabledStore &&
      $gameModeLowSpecStore &&
      $gamingStateStore.active
    ) {
      return 'gamemode.low_spec_state_gamemode'
    }
    return 'gamemode.low_spec_state_manual'
  })

  function updatePosition() {
    if (!wrapperNode) return
    const rect = wrapperNode.getBoundingClientRect()
    const uiScale = getUiScale() || 1
    const popWidth = 244
    const popHeight = 170
    const viewW = window.innerWidth
    const viewH = window.innerHeight

    let left = rect.right - popWidth * uiScale
    if (left < 8) left = 8
    if (left + popWidth * uiScale > viewW - 8) {
      left = Math.max(8, viewW - popWidth * uiScale - 8)
    }

    let top = rect.bottom + 8 * uiScale
    if (top + popHeight * uiScale > viewH - 8) {
      top = Math.max(8, rect.top - popHeight * uiScale - 8 * uiScale)
    }

    popoverPos = { top, left, uiScale }
  }

  function togglePopover(e: MouseEvent) {
    e.preventDefault()
    e.stopPropagation()
    if (!isOpen) {
      updatePosition()
    }
    isOpen = !isOpen
  }

  function handleOutsideClick(e: PointerEvent) {
    if (!isOpen) return
    const target = e.target as Node
    if (wrapperNode?.contains(target) || popoverNode?.contains(target)) {
      return
    }
    isOpen = false
  }

  function mountPopoverPortal(node: HTMLElement) {
    return portal(node, {
      onMount: () => updatePosition()
    })
  }

  $effect(function bindOutsideListener() {
    if (!isOpen) return
    window.addEventListener('pointerdown', handleOutsideClick, true)
    window.addEventListener('resize', updatePosition, true)
    return () => {
      window.removeEventListener('pointerdown', handleOutsideClick, true)
      window.removeEventListener('resize', updatePosition, true)
    }
  })
</script>

<div class="low-spec-info-wrap" bind:this={wrapperNode}>
  <button
    type="button"
    class="low-spec-info-btn"
    aria-label={$tStore('gamemode.low_spec_info_aria')}
    aria-expanded={isOpen}
    onclick={togglePopover}
  >
    <Info size={14} />
  </button>

  {#if isOpen}
    <div
      use:mountPopoverPortal
      bind:this={popoverNode}
      class="low-spec-popover no-swipe no-drag"
      role="dialog"
      aria-label={$tStore('gamemode.low_spec_info_title')}
      style="
        position: fixed;
        top: {popoverPos.top / popoverPos.uiScale}px;
        left: {popoverPos.left / popoverPos.uiScale}px;
        zoom: {popoverPos.uiScale};
        z-index: 999999;
      "
    >
      <div class="low-spec-popover-header">
        <span class="low-spec-popover-title">
          {$tStore('gamemode.low_spec_info_title')}
        </span>
        <span
          class="low-spec-state-pill"
          class:is-active={$effectiveLowSpecStore}
        >
          {$tStore(statusKey)}
        </span>
      </div>
      <ul class="low-spec-effect-list">
        {#each LOW_SPEC_EFFECTS as effect (effect.id)}
          <li>{$tStore(effect.labelKey)}</li>
        {/each}
      </ul>
    </div>
  {/if}
</div>

<style src="./styles/LowSpecInfoPopover.css"></style>
