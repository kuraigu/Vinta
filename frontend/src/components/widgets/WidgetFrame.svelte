<!--
  @component WidgetFrame
  @description Shared Home widget container providing Bento grid size presets (`1x1`, `1x2`, `2x1`, `2x2`, `3x1`),
  `data-vinta-widget` theme hooks, CSS layout/style containment, keyboard/drag reordering, and Widget Options access.
-->
<script lang="ts">
  import { getContext, type Snippet } from 'svelte'
  import { MoreHorizontal, GripVertical, EyeOff } from 'lucide-svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { moveHomeWidget, tStore, type WidgetSizePreset } from '../../store'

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
    onreorder?: (
      sourceId: string,
      targetId: string,
      position?: 'before' | 'after'
    ) => void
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
  let dropPosition = $state<'before' | 'after' | null>(null)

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
      if (frameEl) {
        const rect = frameEl.getBoundingClientRect()
        dropPosition =
          e.clientY < rect.top + rect.height / 2 ? 'before' : 'after'
      } else {
        dropPosition = 'before'
      }
    }
  }

  function handleDragLeave(e: DragEvent) {
    const related = e.relatedTarget as Node | null
    if (related && frameEl?.contains(related)) return
    dropPosition = null
  }

  function handleDrop(e: DragEvent) {
    const pos = dropPosition ?? undefined
    dropPosition = null
    if (!reorderable || !onreorder) return
    const sourceId = e.dataTransfer?.getData('text/vinta-widget')
    if (sourceId && sourceId !== id) {
      e.preventDefault()
      onreorder(sourceId, id, pos)
    }
  }

  function handleDragEnd() {
    isDragging = false
    dropPosition = null
  }

  function handleDragKeyDown(e: KeyboardEvent) {
    if (!reorderable) return
    if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') {
      e.preventDefault()
      e.stopPropagation()
      moveHomeWidget(id, 'up')
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowRight') {
      e.preventDefault()
      e.stopPropagation()
      moveHomeWidget(id, 'down')
    }
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  bind:this={frameEl}
  class="vinta-widget-frame span-{size}"
  class:has-drag-handle={canShowDragHandle}
  class:is-customizing={isCustomizing}
  class:is-dragging={isDragging}
  class:is-drop-target={dropPosition !== null}
  data-vinta-widget={id}
  data-widget-size={size}
  data-drop-position={dropPosition ?? undefined}
  ondragover={handleDragOver}
  ondragleave={handleDragLeave}
  ondrop={handleDrop}
  {oncontextmenu}
>
  {@render children()}

  {#if canShowDragHandle}
    <button
      type="button"
      class="widget-drag-trigger no-swipe no-drag"
      draggable="true"
      aria-label={$tStore('home.widget_drag_handle')}
      use:islandTooltip={{
        text: $tStore('home.widget_drag_handle'),
        position: 'top'
      }}
      onclick={(e) => e.stopPropagation()}
      ondragstart={handleDragStart}
      ondragend={handleDragEnd}
      onkeydown={handleDragKeyDown}
    >
      <GripVertical size={14} strokeWidth={2.2} />
    </button>
  {/if}

  {#if isCustomizing && homeCustomize}
    <div class="widget-customize-bar no-swipe no-drag">
      {#if homeCustomize.canResize(id)}
        <button
          type="button"
          class="widget-customize-pill"
          aria-label={$tStore('home.widget_options')}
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

      {#if oncontextmenu}
        <button
          type="button"
          class="widget-customize-btn"
          aria-label={$tStore('home.widget_options')}
          use:islandTooltip={{
            text: $tStore('home.widget_options'),
            position: 'top'
          }}
          onmousedown={(e) => e.stopPropagation()}
          onclick={(e) => {
            e.stopPropagation()
            oncontextmenu(e)
          }}
        >
          <MoreHorizontal size={12} />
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
