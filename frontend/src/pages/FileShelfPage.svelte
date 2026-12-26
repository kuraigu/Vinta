<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 10, h: 10, r: 5 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 360, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  /**
   * @fileoverview Drag and drop file holding shelf.
   *
   * Serves as a temporary desktop holding area for files and folders dragged from
   * Windows Explorer or other apps, supporting batch removal and opening files in shell.
   */

  import { Events } from '$lib/events'
  import {
    CancelNativeFileDrag,
    ComputeFileSHA256,
    CopyShelfTextToClipboard
  } from '../../bindings/Vinta/backend/app'
  import {
    FolderDown,
    Plus,
    Trash2,
    Copy,
    Hash,
    Link2,
    X,
    Check,
    FileArchive,
    Image,
    FileText,
    Music,
    Film,
    FileCode,
    Folder,
    FolderOpen,
    File,
    Clipboard,
    ClipboardPaste,
    ExternalLink,
    AppWindow
  } from 'lucide-svelte'
  import ShelfToolbar from './fileshelf/ShelfToolbar.svelte'
  import SnippetsTab from './fileshelf/SnippetsTab.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import HorizontalTabSelection, {
    type TabItem
  } from '../components/HorizontalTabSelection.svelte'
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../components/CustomContextMenu.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import { hideTooltip } from '../stores/tooltip'
  import { activeOverlayStore, tStore } from '../store'
  import { showUndoToast } from '../stores/undoToastStore'
  import { isEditableEventTarget } from '../utils/keyboardGuard'
  import {
    clipboardStackStore,
    addClipboardSnippet,
    clearClipboardSnippets
  } from '../stores/clipboardStackStore'
  import {
    fileShelfStore,
    removeFilesFromShelf,
    promptChooseShelfFiles,
    clearFileShelf,
    dragFilesOut,
    copyShelfPaths,
    bundleShelfToZip,
    openShelfFile,
    openShelfFileWith,
    revealShelfFileInExplorer,
    formatFileSize,
    type ShelfFileItem
  } from '../stores/fileShelf'

  let { expanded = false }: { expanded?: boolean } = $props()

  let isDropActive = $state(false)
  let ctxOpen = $state(false)
  let ctxCoords = $state({ x: 0, y: 0 })
  let ctxItem = $state<ShelfFileItem | null>(null)
  let activeTab = $state<'files' | 'snippets'>('files')
  let copyFeedbackMsg = $state('')

  let shelfTabs = $derived<TabItem<'files' | 'snippets'>[]>([
    {
      id: 'files',
      label: $tStore('fileshelf.tab_files'),
      icon: Folder,
      badge:
        $fileShelfStore.items.length > 0
          ? $fileShelfStore.items.length
          : undefined
    },
    {
      id: 'snippets',
      label: $tStore('fileshelf.tab_snippets'),
      icon: Clipboard,
      badge:
        $clipboardStackStore.length > 0
          ? $clipboardStackStore.length
          : undefined
    }
  ])

  async function handleSaveFromClipboard() {
    try {
      const text = await navigator.clipboard?.readText()
      if (text && text.trim()) {
        addClipboardSnippet(text)
        activeTab = 'snippets'
      }
    } catch {
      activeTab = 'snippets'
    }
  }

  function handleTileContextMenu(e: MouseEvent, item: ShelfFileItem) {
    e.preventDefault()
    e.stopPropagation()
    ctxItem = item
    ctxCoords = { x: e.clientX, y: e.clientY }
    ctxOpen = true
  }

  async function handleCopyPlainPath(path: string) {
    try {
      await CopyShelfTextToClipboard(path)
    } catch {
      void navigator.clipboard?.writeText(path)
    }
  }

  async function handleCopySha256(path: string) {
    try {
      const digest = await ComputeFileSHA256(path)
      if (digest) {
        await CopyShelfTextToClipboard(digest)
      }
    } catch {
      // Ignore hash errors on inaccessible files
    }
  }

  function getShelfTileMenuItems(): ContextMenuItem[] {
    const item = ctxItem
    if (!item) return []
    const zipTargets =
      selectedPaths.length > 0 && selectedPaths.includes(item.path)
        ? [...selectedPaths]
        : [item.path]
    const menu: ContextMenuItem[] = [
      {
        label: $tStore('fileshelf.open_file'),
        icon: ExternalLink,
        action: () => void openShelfFile(item.path)
      }
    ]
    if (!item.isDir) {
      menu.push({
        label: $tStore('fileshelf.open_with'),
        icon: AppWindow,
        action: () => void openShelfFileWith(item.path)
      })
    }
    menu.push(
      { label: '', action: () => {}, divider: true },
      {
        label: $tStore('fileshelf.copy_file'),
        icon: Copy,
        action: () => void copyShelfPaths([item.path])
      },
      {
        label: $tStore('fileshelf.copy_path'),
        icon: Link2,
        action: () => void handleCopyPlainPath(item.path)
      }
    )
    if (!item.isDir) {
      menu.push({
        label: $tStore('fileshelf.copy_sha256'),
        icon: Hash,
        action: () => void handleCopySha256(item.path)
      })
    }
    menu.push(
      {
        label: $tStore('fileshelf.bundle_zip'),
        icon: FileArchive,
        action: () => void bundleShelfToZip(zipTargets)
      },
      {
        label: $tStore('fileshelf.reveal_explorer'),
        icon: FolderOpen,
        action: () => void revealShelfFileInExplorer(item.path)
      },
      { label: '', action: () => {}, divider: true },
      {
        label: $tStore('fileshelf.remove_from_shelf'),
        icon: Trash2,
        danger: true,
        action: () => removeItemsWithUndo([item.path])
      }
    )
    return menu
  }
  let dragDepth = 0
  let rawSelectedPaths = $state<string[]>([])

  /**
   * Derives active selected file paths by filtering against current shelf items.
   */
  function computeSelectedPaths(): string[] {
    const items = $fileShelfStore?.items ?? []
    const valid = new Set(items.map((i) => i.path))
    return rawSelectedPaths.filter((p) => valid.has(p))
  }

  let selectedPaths = $derived.by(computeSelectedPaths)

  if (__VINTA_DEVTEST__) {
    Events.On('devtest-fileshelf-select-all', () => {
      const items = $fileShelfStore?.items ?? []
      rawSelectedPaths = items.map((i) => i.path)
    })
  }

  /**
   * Extracts target filesystem paths from currently selected shelf tiles.
   *
   * @returns Array of absolute file path strings.
   */
  function computeTargetPaths(): string[] {
    const items = $fileShelfStore?.items ?? []
    if (selectedPaths.length > 0) {
      const selected = items.filter((i) => selectedPaths.includes(i.path))
      if (selected.length > 0) {
        return selected.map((i) => i.path)
      }
    }
    return items.map((i) => i.path)
  }

  let targetPaths = $derived.by(computeTargetPaths)

  /**
   * Evaluates whether any selected files are image formats that support metadata stripping.
   *
   * @returns True if strippable image files are selected.
   */
  function computeHasStrippableImages(): boolean {
    const targetSet = new Set(targetPaths)
    const items = $fileShelfStore?.items ?? []
    return items.some(
      (item) =>
        targetSet.has(item.path) &&
        (item.extension?.toLowerCase().replace(/^\./, '') === 'jpg' ||
          item.extension?.toLowerCase().replace(/^\./, '') === 'jpeg' ||
          item.extension?.toLowerCase().replace(/^\./, '') === 'png')
    )
  }

  let hasStrippableImages = $derived.by(computeHasStrippableImages)

  /**
   * Toggles selection state for an individual file tile.
   *
   * @param path - Filesystem path of the item.
   */
  function toggleItemSelection(path: string): void {
    if (selectedPaths.includes(path)) {
      rawSelectedPaths = selectedPaths.filter((p) => p !== path)
    } else {
      rawSelectedPaths = [...selectedPaths, path]
    }
  }

  /**
   * Selects all files currently on the shelf, or deselects all if already fully selected.
   */
  function toggleSelectAll(): void {
    if (selectedPaths.length === $fileShelfStore.items.length) {
      rawSelectedPaths = []
    } else {
      rawSelectedPaths = $fileShelfStore.items.map((item) => item.path)
    }
  }

  /**
   * Restores previously removed file shelf items and persists the updated paths.
   */
  function restoreShelfItems(itemsToRestore: ShelfFileItem[]): void {
    if (itemsToRestore.length === 0) return
    let nextItems: ShelfFileItem[] = []
    fileShelfStore.update((state) => {
      // eslint-disable-next-line svelte/prefer-svelte-reactivity
      const existingMap = new Map<string, ShelfFileItem>()
      for (const item of state.items) {
        existingMap.set(item.path.toLowerCase(), item)
      }
      for (const restored of itemsToRestore) {
        if (!existingMap.has(restored.path.toLowerCase())) {
          existingMap.set(restored.path.toLowerCase(), restored)
        }
      }
      nextItems = Array.from(existingMap.values()).sort(
        (a, b) => b.addedAt - a.addedAt
      )
      return {
        ...state,
        items: nextItems
      }
    })
    try {
      localStorage.setItem(
        'vinta_file_shelf_paths',
        JSON.stringify(nextItems.map((i) => i.path))
      )
    } catch {
      // Ignore storage quota errors
    }
  }

  /**
   * Removes the specified file paths from the shelf and offers an Undo toast.
   */
  function removeItemsWithUndo(paths: string[]): void {
    if (paths.length === 0) return
    const keySet = new Set(paths.map((p) => p.toLowerCase()))
    const removed = $fileShelfStore.items.filter((item) =>
      keySet.has(item.path.toLowerCase())
    )
    if (removed.length === 0) return

    rawSelectedPaths = selectedPaths.filter(
      (p) => !keySet.has(p.toLowerCase())
    )
    removeFilesFromShelf(paths)

    const message =
      removed.length === 1
        ? $tStore('fileshelf.removed_undo', { name: removed[0].name })
        : $tStore('fileshelf.removed_bulk_undo', { count: removed.length })
    showUndoToast(message, () => restoreShelfItems(removed))
  }

  /**
   * Clears all staged files from the shelf and offers an Undo toast.
   */
  function handleClearShelfWithUndo(): void {
    const removed = [...$fileShelfStore.items]
    if (removed.length === 0) return
    rawSelectedPaths = []
    clearFileShelf()
    const message =
      removed.length === 1
        ? $tStore('fileshelf.removed_undo', { name: removed[0].name })
        : $tStore('fileshelf.removed_bulk_undo', { count: removed.length })
    showUndoToast(message, () => restoreShelfItems(removed))
  }

  /**
   * Removes all currently selected items from the shelf.
   */
  function removeSelectedItems(): void {
    if (selectedPaths.length === 0) return
    removeItemsWithUndo([...selectedPaths])
  }

  /**
   * Handles keyboard actions on a focused shelf tile.
   */
  function handleTileKeyDown(e: KeyboardEvent, item: ShelfFileItem): void {
    if (e.target !== e.currentTarget) return
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      e.stopPropagation()
      void openShelfFile(item.path)
      return
    }
    if (e.key === 'Delete' || e.key === 'Backspace') {
      e.preventDefault()
      e.stopPropagation()
      removeItemsWithUndo([item.path])
    }
  }

  /**
   * Handles drag enter visual indicators over the drop target zone.
   *
   * @param e - Drag event.
   */
  function handleDragEnter(e: DragEvent): void {
    if (!e.dataTransfer?.types?.includes('Files')) return
    e.preventDefault()
    dragDepth += 1
    isDropActive = true
  }

  /**
   * Handles drag over events, verifying payload type and enabling copy drop effect.
   *
   * @param e - Drag event.
   */
  function handleDragOver(e: DragEvent): void {
    if (!e.dataTransfer?.types?.includes('Files')) return
    e.preventDefault()
    if (e.dataTransfer) {
      e.dataTransfer.dropEffect = 'copy'
    }
    isDropActive = true
  }

  /**
   * Clears drop highlight state once dragged files leave the shelf region.
   *
   * @param e - Drag event.
   */
  function handleDragLeave(e: DragEvent): void {
    if (!e.dataTransfer?.types?.includes('Files')) return
    e.preventDefault()
    dragDepth = Math.max(0, dragDepth - 1)
    if (dragDepth === 0) {
      isDropActive = false
    }
  }

  /**
   * Resets drop highlight state when files are dropped onto the shelf.
   * Wails native WindowFilesDropped handles the actual filesystem paths via `vinta-files-dropped`.
   */
  function handleDrop(): void {
    dragDepth = 0
    isDropActive = false
  }

  /**
   * Resets active drag-and-drop state indicators.
   */
  function cancelActiveDrag(): void {
    fileShelfStore.update((s) => ({
      ...s,
      isDraggingOut: false,
      isOverShelf: false,
      draggingPaths: []
    }))
    void CancelNativeFileDrag()
  }

  /**
   * Handles keyboard shortcuts on the file shelf (Delete, Ctrl+A).
   *
   * @param e - Keyboard event.
   */
  function handleWindowKeyDown(e: KeyboardEvent): void {
    if (!expanded || $activeOverlayStore !== null) return
    if (isEditableEventTarget(e.target)) return
    if (e.key === 'Escape') {
      if ($fileShelfStore.isDraggingOut) {
        cancelActiveDrag()
      } else if (selectedPaths.length > 0) {
        rawSelectedPaths = []
      }
      return
    }
    if ((e.ctrlKey || e.metaKey) && (e.key === 'a' || e.key === 'A')) {
      if ($fileShelfStore.items.length > 0) {
        e.preventDefault()
        rawSelectedPaths = $fileShelfStore.items.map((item) => item.path)
      }
      return
    }
    if (e.key === 'Delete' || e.key === 'Backspace') {
      if (selectedPaths.length > 0) {
        e.preventDefault()
        removeSelectedItems()
      }
    }
  }

  /**
   * Handles mouse down on a shelf tile:
   * Clicking toggles selection, while dragging starts authentic Windows Shell OLE drag
   * that drops directly into Windows File Explorer, Desktop, and conversation/chat boxes.
   */
  function handleTileMouseDown(e: MouseEvent, item: ShelfFileItem): void {
    if (e.button !== 0) return
    const targetEl = e.target as HTMLElement | null
    if (targetEl?.closest('button.tile-remove-badge')) return
    e.preventDefault()

    const dragPaths =
      selectedPaths.includes(item.path) && selectedPaths.length > 0
        ? targetPaths
        : [item.path]

    const startX = e.clientX
    const startY = e.clientY
    let dragInitiated = false

    function onMouseMove(moveEv: MouseEvent) {
      if (dragInitiated) return
      const dist = Math.hypot(moveEv.clientX - startX, moveEv.clientY - startY)
      if (dist > 4) {
        dragInitiated = true
        cleanup()
        hideTooltip()
        void dragFilesOut(dragPaths)
      }
    }

    function onMouseUp() {
      if (!dragInitiated) {
        toggleItemSelection(item.path)
      }
      cleanup()
    }

    function cleanup() {
      window.removeEventListener('mousemove', onMouseMove)
      window.removeEventListener('mouseup', onMouseUp)
    }

    window.addEventListener('mousemove', onMouseMove)
    window.addEventListener('mouseup', onMouseUp)
  }

  /**
   * Formats hover tooltip text displaying filename, size, and system path.
   *
   * @param item - Shelf file record.
   * @returns Formatted tooltip text.
   */
  import {
    formatTileTooltip,
    formatExtensionBadge
  } from './fileshelf/fileShelfFormatters'
</script>

<svelte:window onkeydown={handleWindowKeyDown} />

<div
  class="file-shelf-page"
  class:is-drop-active={isDropActive}
  data-vinta="file-shelf-page"
  role="region"
  aria-label={$tStore('fileshelf.title')}
  ondragenter={handleDragEnter}
  ondragover={handleDragOver}
  ondragleave={handleDragLeave}
  ondrop={handleDrop}
>
  <div class="shelf-tabs-bar no-swipe no-drag">
    <HorizontalTabSelection
      tabs={shelfTabs}
      bind:value={activeTab}
      ariaLabel={$tStore('fileshelf.title')}
    />
  </div>

  {#if activeTab === 'files' && $fileShelfStore.items.length > 0}
    <ShelfToolbar
      {selectedPaths}
      {targetPaths}
      {hasStrippableImages}
      onToggleSelectAll={toggleSelectAll}
      onRemoveSelected={removeSelectedItems}
      onCancelDrag={cancelActiveDrag}
      onClearAll={() => {
        rawSelectedPaths = []
      }}
    />
  {/if}

  <ScrollView class="shelf-scroll-area" enableSwipe={false}>
    {#if activeTab === 'snippets'}
      <SnippetsTab
        onSaveFromClipboard={handleSaveFromClipboard}
        onCopyFeedback={(msg) => {
          copyFeedbackMsg = msg
        }}
      />
    {:else}
      {#if $fileShelfStore.isDraggingOut && $fileShelfStore.isOverShelf}
        <div class="shelf-cancel-overlay" aria-live="polite">
          <div class="shelf-cancel-card">
            <div class="cancel-icon-ring">
              <X size={20} strokeWidth={2.5} />
            </div>
            <span class="cancel-card-title">
              {$tStore('fileshelf.release_to_cancel')}
            </span>
          </div>
        </div>
      {/if}

      {#if $fileShelfStore.items.length === 0}
        <EmptyState
          seamless={true}
          icon={FolderDown}
          title={$tStore('fileshelf.drop_prompt')}
          description={$tStore('fileshelf.empty_subtitle')}
          actionLabel={$tStore('fileshelf.choose_files')}
          onAction={() => void promptChooseShelfFiles()}
        />
      {:else}
        <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
        <div class="shelf-grid no-swipe no-drag" role="list">
          {#each $fileShelfStore.items as item (item.path)}
            {@const isSelected = selectedPaths.includes(item.path)}
            {@const isBeingDragged =
              $fileShelfStore.isDraggingOut &&
              $fileShelfStore.draggingPaths.includes(item.path)}
            <div
              class="shelf-tile no-swipe no-drag category-{item.category}"
              class:is-selected={isSelected}
              class:is-dragging={isBeingDragged}
              role="button"
              tabindex="0"
              aria-label={item.name}
              use:islandTooltip={{
                text: formatTileTooltip(item),
                align: 'left'
              }}
              onmousedown={(e) => handleTileMouseDown(e, item)}
              onkeydown={(e) => handleTileKeyDown(e, item)}
              oncontextmenu={(e) => handleTileContextMenu(e, item)}
              ondragstart={(e) => e.preventDefault()}
            >
              <div class="tile-stage">
                {#if item.previewData}
                  <img
                    class="tile-thumb-img"
                    class:is-native-icon={item.category !== 'image'}
                    src={item.previewData}
                    alt={item.name}
                    draggable="false"
                  />
                {:else if item.category === 'image'}
                  <Image size={24} />
                {:else if item.category === 'archive'}
                  <FileArchive size={24} />
                {:else if item.category === 'document'}
                  <FileText size={24} />
                {:else if item.category === 'audio'}
                  <Music size={24} />
                {:else if item.category === 'video'}
                  <Film size={24} />
                {:else if item.category === 'code'}
                  <FileCode size={24} />
                {:else if item.category === 'folder'}
                  <Folder size={24} />
                {:else}
                  <File size={24} />
                {/if}

                {#if !item.previewData || item.category !== 'image'}
                  <span class="tile-ext-tag">{formatExtensionBadge(item)}</span>
                {/if}

                <button
                  type="button"
                  class="tile-select-badge no-swipe no-drag"
                  class:checked={isSelected}
                  tabindex="-1"
                  aria-hidden="true"
                >
                  {#if isSelected}
                    <Check size={12} strokeWidth={3} />
                  {/if}
                </button>

                <button
                  type="button"
                  class="tile-remove-badge no-swipe no-drag"
                  aria-label={$tStore('fileshelf.remove_from_shelf')}
                  use:islandTooltip={$tStore('fileshelf.remove_from_shelf')}
                  onpointerdown={(e) => e.stopPropagation()}
                  onclick={(e) => {
                    e.stopPropagation()
                    removeItemsWithUndo([item.path])
                  }}
                >
                  <X size={12} strokeWidth={2.5} />
                </button>
              </div>

              <span class="tile-name">{item.name}</span>
              <span class="tile-meta">
                {formatFileSize(item.size, item.isDir)}
              </span>
            </div>
          {/each}
        </div>
      {/if}
    {/if}
  </ScrollView>

  <PageHeader position="bottom" title={$tStore('fileshelf.title')}>
    {#snippet center()}
      <span
        class="snippet-copy-status"
        class:visible={Boolean(copyFeedbackMsg)}
        role="status"
        aria-live="polite"
      >
        {copyFeedbackMsg}
      </span>
      {#if $fileShelfStore.statusMessage}
        <span class="shelf-status-pill">{$fileShelfStore.statusMessage}</span>
      {/if}
    {/snippet}

    {#snippet actions()}
      {#if activeTab === 'snippets'}
        <HeaderActionButton
          variant="ghost"
          tooltip={$tStore('fileshelf.save_clipboard')}
          onclick={() => void handleSaveFromClipboard()}
          ariaLabel={$tStore('fileshelf.save_clipboard')}
        >
          <ClipboardPaste size={14} />
        </HeaderActionButton>

        {#if $clipboardStackStore.length > 0}
          <HeaderActionButton
            variant="ghost"
            state="danger"
            tooltip={$tStore('fileshelf.clear_snippets')}
            onclick={clearClipboardSnippets}
            ariaLabel={$tStore('fileshelf.clear_snippets')}
          >
            <Trash2 size={14} />
          </HeaderActionButton>
        {/if}
      {:else}
        <HeaderActionButton
          variant="ghost"
          tooltip={$tStore('fileshelf.add_tooltip')}
          onclick={() => void promptChooseShelfFiles()}
          ariaLabel={$tStore('fileshelf.add_tooltip')}
        >
          <Plus size={16} />
        </HeaderActionButton>

        {#if $fileShelfStore.items.length > 0}
          <HeaderActionButton
            variant="ghost"
            state="danger"
            tooltip={$tStore('fileshelf.clear_tooltip')}
            onclick={handleClearShelfWithUndo}
            ariaLabel={$tStore('fileshelf.clear_tooltip')}
          >
            <Trash2 size={14} />
          </HeaderActionButton>
        {/if}
      {/if}
    {/snippet}
  </PageHeader>
</div>

{#if ctxOpen}
  <CustomContextMenu
    x={ctxCoords.x}
    y={ctxCoords.y}
    items={getShelfTileMenuItems()}
    onclose={() => {
      ctxOpen = false
    }}
  />
{/if}

<style src="./styles/FileShelfPage.css"></style>
