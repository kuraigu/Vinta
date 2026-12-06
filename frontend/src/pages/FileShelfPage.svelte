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

  import { onDestroy } from 'svelte'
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
    ShieldCheck,
    Image,
    FileText,
    Music,
    Film,
    FileCode,
    Folder,
    FolderOpen,
    File,
    Clipboard,
    ClipboardPaste
  } from 'lucide-svelte'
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
  import { activeOverlayStore, t, tStore } from '../store'
  import { isEditableEventTarget } from '../utils/keyboardGuard'
  import {
    clipboardStackStore,
    addClipboardSnippet,
    removeClipboardSnippet,
    clearClipboardSnippets
  } from '../stores/clipboardStackStore'
  import {
    fileShelfStore,
    removeFileFromShelf,
    removeFilesFromShelf,
    promptChooseShelfFiles,
    clearFileShelf,
    dragFilesOut,
    copyShelfPaths,
    bundleShelfToZip,
    stripShelfExif,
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
  let snippetDraft = $state('')
  let copiedSnippetId = $state<string | null>(null)
  let copyFeedbackMsg = $state('')
  let copyFeedbackTimer: ReturnType<typeof setTimeout> | null = null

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

  onDestroy(() => {
    if (copyFeedbackTimer) {
      clearTimeout(copyFeedbackTimer)
      copyFeedbackTimer = null
    }
  })

  function setSnippetCopyFeedback(message: string, snippetId: string | null) {
    copiedSnippetId = snippetId
    copyFeedbackMsg = message
    if (copyFeedbackTimer) clearTimeout(copyFeedbackTimer)
    copyFeedbackTimer = setTimeout(() => {
      copiedSnippetId = null
      copyFeedbackMsg = ''
      copyFeedbackTimer = null
    }, 1800)
  }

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

  function handleAddSnippetDraft() {
    if (!snippetDraft.trim()) return
    addClipboardSnippet(snippetDraft)
    snippetDraft = ''
  }

  async function handleCopySnippet(id: string, text: string) {
    try {
      await CopyShelfTextToClipboard(text)
      setSnippetCopyFeedback(t('fileshelf.copied_status'), id)
    } catch {
      try {
        await navigator.clipboard.writeText(text)
        setSnippetCopyFeedback(t('fileshelf.copied_status'), id)
      } catch {
        setSnippetCopyFeedback(t('fileshelf.copy_failed_status'), null)
      }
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
        label: $tStore('fileshelf.copy_file'),
        icon: Copy,
        action: () => void copyShelfPaths([item.path])
      },
      {
        label: $tStore('fileshelf.copy_path'),
        icon: Link2,
        action: () => void handleCopyPlainPath(item.path)
      }
    ]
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
        action: () => removeFileFromShelf(item.path)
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

  Events.On('devtest-fileshelf-select-all', () => {
    const items = $fileShelfStore?.items ?? []
    rawSelectedPaths = items.map((i) => i.path)
  })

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
   * Removes all currently selected items from the shelf.
   */
  function removeSelectedItems(): void {
    if (selectedPaths.length === 0) return
    const toRemove = [...selectedPaths]
    rawSelectedPaths = []
    removeFilesFromShelf(toRemove)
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
  aria-label="File Holding Shelf"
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
          onclick={cancelActiveDrag}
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
                : `${$fileShelfStore.draggingPaths.length} files`} · Drag back here
              or Esc to cancel
            </span>
          {/if}
        </button>
      {:else}
        <button
          type="button"
          class="select-toggle-pill no-swipe no-drag"
          data-action="select-all"
          class:has-selection={selectedPaths.length > 0}
          onclick={toggleSelectAll}
        >
          <span class="select-check-dot">
            {#if selectedPaths.length > 0}
              <Check size={12} strokeWidth={3} />
            {/if}
          </span>
          <span>
            {selectedPaths.length > 0
              ? `${selectedPaths.length} chosen`
              : 'Select All'}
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
              <span>Copy</span>
            </button>

            {#if targetPaths.length > 0}
              <button
                type="button"
                class="inline-icon-btn"
                disabled={$fileShelfStore.busyAction !== null}
                use:islandTooltip={'Reveal in Explorer'}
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
              onclick={removeSelectedItems}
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
              onclick={clearFileShelf}
            >
              <Trash2 size={12} />
            </button>
          {/if}
        </div>
      {/if}
    </div>
  {/if}

  <ScrollView class="shelf-scroll-area" enableSwipe={false}>
    {#if activeTab === 'snippets'}
      <div class="snippets-stack-container no-swipe no-drag">
        <div class="snippet-composer-row">
          <input
            type="text"
            class="snippet-draft-input"
            bind:value={snippetDraft}
            placeholder={$tStore('fileshelf.snippet_placeholder')}
            onkeydown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                handleAddSnippetDraft()
              }
            }}
          />
          <button
            type="button"
            class="snippet-action-btn"
            onclick={handleAddSnippetDraft}
            aria-label={$tStore('fileshelf.add_snippet')}
            use:islandTooltip={$tStore('fileshelf.add_snippet')}
          >
            <Plus size={14} />
          </button>
          <button
            type="button"
            class="snippet-action-btn"
            onclick={() => void handleSaveFromClipboard()}
            aria-label={$tStore('fileshelf.save_clipboard')}
            use:islandTooltip={$tStore('fileshelf.save_clipboard')}
          >
            <ClipboardPaste size={14} />
          </button>
        </div>

        {#if $clipboardStackStore.length === 0}
          <EmptyState
            seamless={true}
            icon={Clipboard}
            title={$tStore('fileshelf.snippets_empty')}
            actionLabel={$tStore('fileshelf.save_clipboard')}
            onAction={() => void handleSaveFromClipboard()}
          />
        {:else}
          <div class="snippets-list" role="list">
            {#each $clipboardStackStore as snippet (snippet.id)}
              {@const isCopied = copiedSnippetId === snippet.id}
              <div class="snippet-row-card" role="listitem">
                <span class="snippet-preview-text" title={snippet.text}>
                  {snippet.text}
                </span>
                <button
                  type="button"
                  class="snippet-action-btn"
                  class:is-copied={isCopied}
                  onclick={() =>
                    void handleCopySnippet(snippet.id, snippet.text)}
                  aria-label={$tStore('fileshelf.copy_snippet')}
                  use:islandTooltip={isCopied
                    ? $tStore('fileshelf.copied_status')
                    : $tStore('fileshelf.copy_snippet')}
                >
                  {#if isCopied}
                    <Check size={14} />
                  {:else}
                    <Copy size={14} />
                  {/if}
                </button>
                <button
                  type="button"
                  class="snippet-action-btn danger-btn"
                  onclick={() => removeClipboardSnippet(snippet.id)}
                  aria-label={$tStore('common.delete')}
                  use:islandTooltip={$tStore('common.delete')}
                >
                  <X size={14} />
                </button>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      {#if $fileShelfStore.isDraggingOut && $fileShelfStore.isOverShelf}
        <div class="shelf-cancel-overlay" aria-live="polite">
          <div class="shelf-cancel-card">
            <div class="cancel-icon-ring">
              <X size={20} strokeWidth={2.5} />
            </div>
            <span class="cancel-card-title">Release to Cancel</span>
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
              role="listitem"
              use:islandTooltip={{
                text: formatTileTooltip(item),
                align: 'left'
              }}
              onmousedown={(e) => handleTileMouseDown(e, item)}
              oncontextmenu={(e) => handleTileContextMenu(e, item)}
              ondragstart={(e) => e.preventDefault()}
              ondblclick={() => void revealShelfFileInExplorer(item.path)}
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
                  use:islandTooltip={'Remove from shelf'}
                  onpointerdown={(e) => e.stopPropagation()}
                  onclick={(e) => {
                    e.stopPropagation()
                    rawSelectedPaths = selectedPaths.filter(
                      (p) => p !== item.path
                    )
                    removeFileFromShelf(item.path)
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
            onclick={() => {
              rawSelectedPaths = []
              clearFileShelf()
            }}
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
