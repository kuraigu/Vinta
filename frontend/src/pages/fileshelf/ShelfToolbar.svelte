<!--
  @component ShelfToolbar
  @description Inline action toolbar and active drag-cancel banner for FileShelfPage.
-->
<script lang="ts">
  import {
    X,
    Check,
    Copy,
    FolderOpen,
    FileArchive,
    ShieldCheck,
    Trash2
  } from 'lucide-svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore } from '../../store'
  import {
    fileShelfStore,
    clearFileShelf,
    copyShelfPaths,
    bundleShelfToZip,
    stripShelfExif,
    revealShelfFileInExplorer
  } from '../../stores/fileShelf'

  interface Props {
    selectedPaths: string[]
    targetPaths: string[]
    hasStrippableImages: boolean
    onToggleSelectAll: () => void
    onRemoveSelected: () => void
    onCancelDrag: () => void
    onClearAll: () => void
  }

  let {
    selectedPaths,
    targetPaths,
    hasStrippableImages,
    onToggleSelectAll,
    onRemoveSelected,
    onCancelDrag,
    onClearAll
  }: Props = $props()
</script>

<div
  class="shelf-inline-bar"
  class:is-dragging-banner={$fileShelfStore.isDraggingOut}
  class:is-cancel-hover={$fileShelfStore.isDraggingOut &&
    $fileShelfStore.isOverShelf}
>
  {#if $fileShelfStore.isDraggingOut}
    <button
      type="button"
      class="dragging-banner-btn no-swipe no-drag"
      class:is-cancel-hover={$fileShelfStore.isOverShelf}
      onclick={onCancelDrag}
      use:islandTooltip={$fileShelfStore.isOverShelf
        ? 'Release mouse to cancel drag'
        : 'Click or Esc to cancel drag'}
    >
      {#if $fileShelfStore.isOverShelf}
        <span class="cancel-banner-icon">
          <X size={12} strokeWidth={3} />
        </span>
        <span class="dragging-live-text cancel-text">
          Release to cancel drag
        </span>
      {:else}
        <span class="dragging-live-text">
          Dragging {$fileShelfStore.draggingPaths.length === 1
            ? '1 file'
            : `${$fileShelfStore.draggingPaths.length} files`} · Drag back here or
          Esc to cancel
        </span>
      {/if}
    </button>
  {:else}
    <button
      type="button"
      class="select-toggle-pill no-swipe no-drag"
      data-action="select-all"
      class:has-selection={selectedPaths.length > 0}
      onclick={onToggleSelectAll}
    >
      <span class="select-check-dot">
        {#if selectedPaths.length > 0}
          <Check size={12} strokeWidth={3} />
        {/if}
      </span>
      <span>
        {selectedPaths.length > 0
          ? `${selectedPaths.length} chosen`
          : $tStore('fileshelf.select_all')}
      </span>
    </button>

    <div class="inline-actions-row">
      {#if selectedPaths.length > 0}
        <button
          type="button"
          class="inline-pill-btn"
          disabled={$fileShelfStore.busyAction !== null}
          onclick={() => void copyShelfPaths([...selectedPaths])}
        >
          <Copy size={12} />
          <span>{$tStore('common.copy')}</span>
        </button>

        {#if targetPaths.length > 0}
          <button
            type="button"
            class="inline-icon-btn"
            disabled={$fileShelfStore.busyAction !== null}
            use:islandTooltip={$tStore('fileshelf.reveal_explorer')}
            onclick={() => {
              if (targetPaths.length > 0) {
                void revealShelfFileInExplorer(targetPaths[0])
              }
            }}
          >
            <FolderOpen size={12} />
          </button>
        {/if}

        <button
          type="button"
          class="inline-icon-btn"
          disabled={$fileShelfStore.busyAction !== null}
          use:islandTooltip={'Bundle to ZIP'}
          onclick={() => void bundleShelfToZip(targetPaths)}
        >
          <FileArchive size={12} />
        </button>

        {#if hasStrippableImages}
          <button
            type="button"
            class="inline-icon-btn"
            disabled={$fileShelfStore.busyAction !== null}
            use:islandTooltip={'Strip EXIF metadata'}
            onclick={() => void stripShelfExif(targetPaths)}
          >
            <ShieldCheck size={12} />
          </button>
        {/if}

        <button
          type="button"
          class="inline-icon-btn danger-pill"
          use:islandTooltip={'Remove selected'}
          onclick={onRemoveSelected}
        >
          <X size={12} />
        </button>
      {:else}
        <button
          type="button"
          class="inline-pill-btn"
          disabled={$fileShelfStore.busyAction !== null}
          onclick={() => void bundleShelfToZip(targetPaths)}
        >
          <FileArchive size={12} />
          <span>
            {$fileShelfStore.busyAction === 'zip'
              ? 'Bundling...'
              : 'Bundle ZIP'}
          </span>
        </button>

        <button
          type="button"
          class="inline-icon-btn danger-pill"
          use:islandTooltip={$tStore('fileshelf.clear_shelf')}
          onclick={() => {
            onClearAll()
            clearFileShelf()
          }}
        >
          <Trash2 size={12} />
        </button>
      {/if}
    </div>
  {/if}
</div>

<style src="../styles/fileshelf/ShelfToolbar.css"></style>
