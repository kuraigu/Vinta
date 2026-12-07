<!--
  @component WidgetFrame
  @description Shared Home widget container providing Bento grid size presets (`1x1`, `2x1`, `2x2`),
  `data-vinta-widget` theme hooks, CSS layout/style containment, and optional hover menu trigger.
-->
<script lang="ts">
  import { getContext, type Snippet } from 'svelte'
  import { MoreHorizontal, GripVertical, EyeOff } from 'lucide-svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore, type WidgetSizePreset } from '../../store'

  interface HomeCustomizeContext {
    isCustomizing: () => boolean
    cycleSize: (id: string) => void
    hideWidget: (id: string) => void
    canResize: (id: string) => boolean
  }

  interface Props {
    id: string
    size?: WidgetSizePreset
    showMenuButton?: boolean
    reorderable?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
    children: Snippet
  }

  let {
    id,
    size = '2x1',
    showMenuButton = false,
    reorderable = true,
    onreorder = undefined,
    oncontextmenu = undefined,
    children
  }: Props = $props()

  const homeCustomize = getContext<HomeCustomizeContext | undefined>(
    'homeCustomize'
  )
  let isCustomizing = $derived(Boolean(homeCustomize?.isCustomizing()))
  let canShowDragHandle = $derived(
    isCustomizing && reorderable && Boolean(onreorder)
  )

  let frameEl = $state<HTMLDivElement | null>(null)
  let isDragging = $state(false)
  let isDropTarget = $state(false)

  function handleDragStart(e: DragEvent) {
    if (!reorderable || !onreorder) return
    if (e.dataTransfer) {
      e.dataTransfer.effectAllowed = 'move'
      e.dataTransfer.setData('text/vinta-widget', id)
      if (frameEl) {
        e.dataTransfer.setDragImage(
          frameEl,
          Math.round(frameEl.clientWidth / 2),
          20
        )
      }
    }
    isDragging = true
  }

  function handleDragOver(e: DragEvent) {
    if (!reorderable || !onreorder) return
    if (e.dataTransfer?.types?.includes('text/vinta-widget')) {
      e.preventDefault()
      if (e.dataTransfer) {
        e.dataTransfer.dropEffect = 'move'
      }
      isDropTarget = true
    }
  }

  function handleDragLeave() {
    isDropTarget = false
  }

  function handleDrop(e: DragEvent) {
    isDropTarget = false
    if (!reorderable || !onreorder) return
    const sourceId = e.dataTransfer?.getData('text/vinta-widget')
    if (sourceId && sourceId !== id) {
      e.preventDefault()
      onreorder(sourceId, id)
    }
  }

  function handleDragEnd() {
    isDragging = false
    isDropTarget = false
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  bind:this={frameEl}
  class="vinta-widget-frame span-{size}"
  class:has-drag-handle={canShowDragHandle}
  class:is-customizing={isCustomizing}
  class:is-dragging={isDragging}
  class:is-drop-target={isDropTarget}
  data-vinta-widget={id}
  data-widget-size={size}
  ondragover={handleDragOver}
  ondragleave={handleDragLeave}
  ondrop={handleDrop}
  {oncontextmenu}
>
  {@render children()}

  {#if canShowDragHandle}
    <span
      class="widget-drag-trigger no-swipe no-drag"
      draggable="true"
      aria-label={$tStore('home.widget_move_up')}
      ondragstart={handleDragStart}
      ondragend={handleDragEnd}
    >
      <GripVertical size={14} strokeWidth={2.2} />
    </span>
  {/if}

  {#if isCustomizing && homeCustomize}
    <div class="widget-customize-bar no-swipe no-drag">
      {#if homeCustomize.canResize(id)}
        <button
          type="button"
          class="widget-customize-pill"
          onclick={(e) => {
            e.stopPropagation()
            homeCustomize.cycleSize(id)
          }}
          use:islandTooltip={{
            text: $tStore('home.widget_options'),
            position: 'top'
          }}
        >
          <span>{size}</span>
        </button>
      {/if}
      <button
        type="button"
        class="widget-customize-hide"
        aria-label={$tStore('home.widget_hide')}
        use:islandTooltip={{
          text: $tStore('home.widget_hide'),
          position: 'top'
        }}
        onclick={(e) => {
          e.stopPropagation()
          homeCustomize.hideWidget(id)
        }}
      >
        <EyeOff size={12} />
      </button>
    </div>
  {:else if showMenuButton && oncontextmenu}
    <button
      type="button"
      class="widget-menu-trigger no-swipe no-drag"
      use:islandTooltip={{
        text: $tStore('home.widget_options'),
        position: 'top'
      }}
      aria-label={$tStore('home.widget_options')}
      onmousedown={(e) => e.stopPropagation()}
      onclick={(e) => {
        e.stopPropagation()
        oncontextmenu(e)
      }}
    >
      <MoreHorizontal size={14} />
    </button>
  {/if}
</div>

<style src="../styles/WidgetFrame.css"></style>
