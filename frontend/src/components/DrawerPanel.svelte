<!--
  @component DrawerPanel
  @description Slide-over drawer for secondary detail views (audio mixer, alarm editors,
  media sources). Slides in from the edge with a backdrop scrim and auto-focuses on open.
-->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import { X } from 'lucide-svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import { tStore } from '../store'

  interface Props {
    title: string
    tag?: string | number
    closeTooltip?: string
    variant?: 'overlay' | 'embedded'
    class?: string
    onClose: () => void
    headerActions?: Snippet
    children?: Snippet
  }

  let {
    title,
    tag,
    closeTooltip,
    variant = 'embedded',
    class: className = '',
    onClose,
    headerActions,
    children
  }: Props = $props()

  let effectiveCloseLabel = $derived(closeTooltip || $tStore('common.close'))

  function handleWindowKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.stopPropagation()
      onClose()
    }
  }
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<div
  class="vinta-drawer-panel variant-{variant} {className}"
  role="dialog"
  aria-label={title}
>
  <header class="vinta-drawer-header">
    <div class="vinta-drawer-title-group">
      <span class="vinta-drawer-title">{title}</span>
      {#if tag !== undefined}
        <span class="vinta-drawer-tag">{tag}</span>
      {/if}
    </div>
    <div class="vinta-drawer-header-actions">
      {#if headerActions}
        {@render headerActions()}
      {/if}
      <button
        type="button"
        class="vinta-drawer-close-btn"
        use:islandTooltip={{ text: effectiveCloseLabel, align: 'right' }}
        aria-label={effectiveCloseLabel}
        onclick={(e) => {
          e.stopPropagation()
          onClose()
        }}
      >
        <X size={14} />
      </button>
    </div>
  </header>

  <div class="vinta-drawer-body">
    {#if children}
      {@render children()}
    {/if}
  </div>
</div>

<style src="./styles/DrawerPanel.css"></style>
