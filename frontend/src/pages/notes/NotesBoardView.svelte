<script lang="ts">
  import {
    Plus,
    FolderOpen,
    Trash2,
    Heart,
    Home,
    LayoutGrid,
    List,
    X,
    Image as ImageIcon
  } from 'lucide-svelte'
  import { tStore } from '../../store'
  import { islandTooltip } from '../../services/islandTooltip'
  import ScrollView from '../../components/ScrollView.svelte'
  import SearchInput from '../../components/SearchInput.svelte'
  import type { StickyColor, VNote } from '../NotesPage.svelte'
  import { extractSnippet, formatTimeAgo, hasImage } from './notesUtils'

  interface Props {
    notes: VNote[]
    filteredNotes: VNote[]
    searchQuery: string
    selectedNoteIds: Set<string>
    dragOverNoteId: string | null
    draggedNoteId: string | null
    allSelectedPinned: boolean
    pinnedHomeFileName?: string | null
    colorPaletteCycle: StickyColor[]
    onCreateNote: () => void
    onOpenFolder: () => void
    onClearSelection: () => void
    onToggleSelection: (id: string) => void
    onOpenEditor: (index: number) => void
    onCardClick: (e: MouseEvent, id: string, index: number) => void
    onContextMenu: (e: MouseEvent, index: number) => void
    onDragStart: (e: DragEvent, id: string) => void
    onDragOver: (e: DragEvent, id: string) => void
    onDragLeave: (id: string) => void
    onDrop: (e: DragEvent, id: string) => void
    onDragEnd: () => void
    onTogglePin: (e: MouseEvent, index: number) => void
    onDeleteNote: (e: MouseEvent, index: number) => void
    onBulkChangeColor: (color: StickyColor) => void
    onBulkTogglePin: () => void
    onBulkDelete: () => void
  }

  let {
    notes,
    filteredNotes,
    searchQuery = $bindable(''),
    selectedNoteIds,
    dragOverNoteId,
    draggedNoteId,
    allSelectedPinned,
    pinnedHomeFileName = null,
    colorPaletteCycle,
    onCreateNote,
    onOpenFolder,
    onClearSelection,
    onToggleSelection,
    onOpenEditor,
    onCardClick,
    onContextMenu,
    onDragStart,
    onDragOver,
    onDragLeave,
    onDrop,
    onDragEnd,
    onTogglePin,
    onDeleteNote,
    onBulkChangeColor,
    onBulkTogglePin,
    onBulkDelete
  }: Props = $props()

  let viewMode = $state<'grid' | 'list'>(
    typeof localStorage !== 'undefined' &&
      localStorage.getItem('vinta.notesViewMode') === 'list'
      ? 'list'
      : 'grid'
  )

  function toggleViewMode() {
    viewMode = viewMode === 'grid' ? 'list' : 'grid'
    if (typeof localStorage !== 'undefined') {
      try {
        localStorage.setItem('vinta.notesViewMode', viewMode)
      } catch {
        // Quota exceeded or storage unavailable
      }
    }
  }

  let burstNoteKey = $state<string | null>(null)
  let burstCounter = $state(0)
  let settleNoteKey = $state<string | null>(null)
  let burstTimer: ReturnType<typeof setTimeout> | null = null
  let settleTimer: ReturnType<typeof setTimeout> | null = null

  const HEART_BURST_VECTORS = [
    { tx: '0px', ty: '-22px' },
    { tx: '16px', ty: '-16px' },
    { tx: '22px', ty: '0px' },
    { tx: '16px', ty: '16px' },
    { tx: '0px', ty: '22px' },
    { tx: '-16px', ty: '16px' },
    { tx: '-22px', ty: '0px' },
    { tx: '-16px', ty: '-16px' }
  ]

  function handleFavoriteClick(
    e: MouseEvent,
    targetIndex: number,
    noteKey: string,
    wasPinned: boolean
  ) {
    if (!wasPinned) {
      burstCounter++
      burstNoteKey = noteKey
      if (burstTimer) clearTimeout(burstTimer)
      burstTimer = setTimeout(() => {
        if (burstNoteKey === noteKey) burstNoteKey = null
      }, 620)
    } else {
      settleNoteKey = noteKey
      if (settleTimer) clearTimeout(settleTimer)
      settleTimer = setTimeout(() => {
        if (settleNoteKey === noteKey) settleNoteKey = null
      }, 220)
    }
    onTogglePin(e, targetIndex)
  }
</script>

<!-- Main Notes Screen (Displays all note cards) -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  class="notes-board-view"
  onkeydown={(e) => {
    if (e.key === 'Escape' && selectedNoteIds.size > 0) {
      e.stopPropagation()
      onClearSelection()
    }
  }}
>
  <!-- Notes Grid inside ScrollView -->
  <div class="board-grid-wrapper">
    <ScrollView>
      {#if filteredNotes.length === 0}
        <div class="empty-board-state">
          {#if searchQuery}
            <p>
              {$tStore('notes.no_matching_notes', {
                query: searchQuery
              })}
            </p>
          {:else}
            <p>{$tStore('notes.no_notes_yet')}</p>
            <button class="board-create-btn" onclick={onCreateNote}>
              <Plus size={14} />
              {$tStore('notes.new_note')}
            </button>
          {/if}
        </div>
      {:else}
        <div class="notes-cards-grid" class:is-list={viewMode === 'list'}>
          {#each filteredNotes as n, idx (n.id)}
            {@const realIndex = notes.findIndex((item) => item.id === n.id)}
            {@const targetIndex = realIndex >= 0 ? realIndex : idx}
            <div
              class="note-card card-{n.color || 'yellow'}"
              class:is-selected={selectedNoteIds.has(n.id)}
              class:is-drag-target={dragOverNoteId === n.id}
              class:is-dragging={draggedNoteId === n.id}
              draggable="true"
              onclick={(e) => onCardClick(e, n.id, targetIndex)}
              oncontextmenu={(e) => onContextMenu(e, targetIndex)}
              ondragstart={(e) => onDragStart(e, n.id)}
              ondragover={(e) => onDragOver(e, n.id)}
              ondragleave={() => onDragLeave(n.id)}
              ondrop={(e) => onDrop(e, n.id)}
              ondragend={onDragEnd}
              role="button"
              tabindex="0"
              onkeydown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  if (selectedNoteIds.size > 0) {
                    e.preventDefault()
                    onToggleSelection(n.id)
                  } else {
                    onOpenEditor(targetIndex)
                  }
                }
              }}
            >
              <div class="note-card-band"></div>
              <button
                type="button"
                class="note-card-pin-btn"
                class:is-pinned={n.pinned}
                class:pop={burstNoteKey === (n.fileName || String(targetIndex))}
                class:is-settling={settleNoteKey ===
                  (n.fileName || String(targetIndex))}
                use:islandTooltip={n.pinned
                  ? $tStore('notes.unpin')
                  : $tStore('notes.pin')}
                aria-label={n.pinned
                  ? $tStore('notes.unpin')
                  : $tStore('notes.pin')}
                onclick={(e) =>
                  handleFavoriteClick(
                    e,
                    targetIndex,
                    n.fileName || String(targetIndex),
                    Boolean(n.pinned)
                  )}
              >
                <Heart size={14} class="note-heart-icon" />
                {#if burstNoteKey === (n.fileName || String(targetIndex))}
                  {#key burstCounter}
                    <span class="note-heart-burst" aria-hidden="true">
                      {#each HEART_BURST_VECTORS as vec, i (i)}
                        <span
                          class="note-heart-particle"
                          style="--tx: {vec.tx}; --ty: {vec.ty};"
                        ></span>
                      {/each}
                    </span>
                  {/key}
                {/if}
              </button>
              <button
                type="button"
                class="note-card-delete-btn"
                use:islandTooltip={$tStore('notes.delete')}
                onclick={(e) => onDeleteNote(e, targetIndex)}
              >
                <Trash2 size={14} />
              </button>

              <div class="note-card-body">
                <span class="note-card-title">
                  {n.title || $tStore('notes.untitled')}
                </span>
                <p class="note-card-snippet">
                  {extractSnippet(n.content, $tStore('notes.empty_note'))}
                </p>
              </div>

              <div class="note-card-footer">
                <span class="note-card-date">
                  {formatTimeAgo(n.modTime || n.createdAt, $tStore)}
                </span>
                <div class="note-card-badges">
                  {#if pinnedHomeFileName && n.fileName === pinnedHomeFileName}
                    <span
                      class="note-card-home-badge"
                      use:islandTooltip={$tStore('notes.pinned_home_title')}
                    >
                      <Home size={12} />
                    </span>
                  {/if}
                  {#if hasImage(n.content)}
                    <span
                      class="note-card-has-img"
                      use:islandTooltip={$tStore('notes.contains_image')}
                    >
                      <ImageIcon size={12} />
                    </span>
                  {/if}
                </div>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </ScrollView>
  </div>

  {#if selectedNoteIds.size > 0}
    <div class="notes-bulk-bar">
      <span class="bulk-count">
        {$tStore('notes.selected_count', {
          count: selectedNoteIds.size
        })}
      </span>
      <div class="bulk-colors">
        {#each colorPaletteCycle as c (c)}
          <button
            type="button"
            class="bulk-color-dot card-{c}"
            onclick={() => onBulkChangeColor(c)}
            use:islandTooltip={$tStore('notes.color_label', { color: c })}
            aria-label={$tStore('notes.color_label', { color: c })}
          ></button>
        {/each}
      </div>
      <div class="bulk-actions">
        <button
          type="button"
          class="board-action-btn"
          onclick={onBulkTogglePin}
          use:islandTooltip={{
            text: allSelectedPinned
              ? $tStore('notes.unpin')
              : $tStore('notes.pin'),
            position: 'top'
          }}
          aria-label={allSelectedPinned
            ? $tStore('notes.unpin')
            : $tStore('notes.pin')}
        >
          <Heart size={14} class="note-heart-icon" />
        </button>
        <button
          type="button"
          class="board-action-btn bulk-delete-btn"
          onclick={onBulkDelete}
          use:islandTooltip={{
            text: $tStore('notes.delete'),
            position: 'top'
          }}
          aria-label={$tStore('notes.delete')}
        >
          <Trash2 size={14} />
        </button>
        <button
          type="button"
          class="board-action-btn"
          onclick={onClearSelection}
          use:islandTooltip={{
            text: $tStore('notes.clear_selection'),
            position: 'top'
          }}
          aria-label={$tStore('notes.clear_selection')}
        >
          <X size={14} />
        </button>
      </div>
    </div>
  {/if}

  <div class="board-header">
    <div class="board-header-left">
      <span class="board-title">{$tStore('notes.title')}</span>
      {#if notes.length > 0}
        <span class="board-count-pill">{notes.length}</span>
      {/if}
    </div>

    <div class="board-header-right">
      <SearchInput
        bind:value={searchQuery}
        placeholder={$tStore('notes.search_placeholder')}
        collapsible={true}
        shortcutHint="Ctrl+F"
        maxWidth="210px"
      />
      <button
        type="button"
        class="board-action-btn"
        onclick={toggleViewMode}
        aria-label={viewMode === 'grid'
          ? $tStore('common.list_view')
          : $tStore('common.grid_view')}
        use:islandTooltip={{
          text:
            viewMode === 'grid'
              ? $tStore('common.list_view')
              : $tStore('common.grid_view'),
          position: 'top'
        }}
      >
        {#if viewMode === 'grid'}
          <List size={16} />
        {:else}
          <LayoutGrid size={16} />
        {/if}
      </button>
      <button
        class="board-action-btn"
        use:islandTooltip={{
          text: $tStore('notes.open_folder'),
          position: 'top'
        }}
        onclick={onOpenFolder}
      >
        <FolderOpen size={16} />
      </button>
      <button
        class="board-action-btn new-note-action"
        use:islandTooltip={{
          text: $tStore('notes.new_note'),
          position: 'top'
        }}
        onclick={onCreateNote}
      >
        <Plus size={16} />
      </button>
    </div>
  </div>
</div>

<style src="../styles/notes/NotesBoardView.css"></style>
