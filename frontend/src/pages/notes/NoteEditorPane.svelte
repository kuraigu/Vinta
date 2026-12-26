<script lang="ts">
  import { onMount } from 'svelte'
  import {
    Bold,
    CheckSquare,
    FolderOpen,
    Image as ImageIcon,
    Italic,
    List,
    Plus,
    Strikethrough,
    Trash2,
    Underline
  } from 'lucide-svelte'
  import { tStore } from '../../store'
  import { islandTooltip } from '../../services/islandTooltip'
  import BackButton from '../../components/BackButton.svelte'
  import ScrollView from '../../components/ScrollView.svelte'
  import type { StickyColor, VNote } from '../NotesPage.svelte'

  interface Props {
    activeNote: VNote | undefined
    editorRef: HTMLElement | null
    titleInputRef: HTMLInputElement | null
    saveStatus: '' | 'idle' | 'saving' | 'saved'
    colorPaletteCycle: StickyColor[]
    onEditorClick: (e: MouseEvent) => void
    onEditorInput: () => void
    onEditorPaste: (e: ClipboardEvent) => void
    onEditorKeyDown: (e: KeyboardEvent) => void
    onOpenTextContextMenu: (e: MouseEvent, target: HTMLElement | null) => void
    onApplyFormat: (command: string) => void
    onInsertChecklistItem: () => void
    onTriggerImageUpload: () => void
    onBackToBoard: () => void
    onCreateNewNote: () => void
    onTitleChange: () => void
    onSelectColor: (color: StickyColor) => void
    onOpenFolder: () => void
    onDeleteActiveNote: () => void
  }

  let {
    activeNote,
    editorRef = $bindable(null),
    titleInputRef = $bindable(null),
    saveStatus,
    colorPaletteCycle,
    onEditorClick,
    onEditorInput,
    onEditorPaste,
    onEditorKeyDown,
    onOpenTextContextMenu,
    onApplyFormat,
    onInsertChecklistItem,
    onTriggerImageUpload,
    onBackToBoard,
    onCreateNewNote,
    onTitleChange,
    onSelectColor,
    onOpenFolder,
    onDeleteActiveNote
  }: Props = $props()

  let activeFormats = $state({
    bold: false,
    italic: false,
    underline: false,
    strikeThrough: false,
    insertUnorderedList: false
  })

  function syncActiveFormats() {
    if (typeof document === 'undefined' || !editorRef) return
    const sel = document.getSelection()
    if (!sel || !sel.anchorNode || !editorRef.contains(sel.anchorNode)) {
      return
    }
    try {
      activeFormats = {
        bold: document.queryCommandState('bold'),
        italic: document.queryCommandState('italic'),
        underline: document.queryCommandState('underline'),
        strikeThrough: document.queryCommandState('strikeThrough'),
        insertUnorderedList: document.queryCommandState('insertUnorderedList')
      }
    } catch {
      // Ignore queryCommandState errors in restricted contexts
    }
  }

  function applyFormatAndSync(command: string) {
    onApplyFormat(command)
    syncActiveFormats()
  }

  onMount(() => {
    document.addEventListener('selectionchange', syncActiveFormats)
    return () => {
      document.removeEventListener('selectionchange', syncActiveFormats)
    }
  })
</script>

<!-- Active Note Editor (Sticky canvas with bottom toolbar & banner header) -->
<div class="notes-main-canvas">
  <ScrollView>
    <div
      bind:this={editorRef}
      class="editor-surface"
      data-placeholder={$tStore('notes.editor_placeholder')}
      contenteditable="true"
      onclick={onEditorClick}
      oninput={onEditorInput}
      onpaste={onEditorPaste}
      onkeydown={onEditorKeyDown}
      oncontextmenu={(e) => onOpenTextContextMenu(e, editorRef)}
      role="textbox"
      tabindex="0"
    ></div>
  </ScrollView>
</div>

<!-- Compact Formatting Toolbar -->
<div class="notes-toolbar">
  <div class="toolbar-actions-group">
    <button
      type="button"
      class="tool-action-btn"
      class:is-active={activeFormats.bold}
      aria-pressed={activeFormats.bold}
      aria-label={$tStore('notes.format_bold')}
      use:islandTooltip={{
        text: $tStore('notes.format_bold'),
        position: 'top'
      }}
      onclick={() => applyFormatAndSync('bold')}
    >
      <Bold size={14} />
    </button>

    <button
      type="button"
      class="tool-action-btn"
      class:is-active={activeFormats.italic}
      aria-pressed={activeFormats.italic}
      aria-label={$tStore('notes.format_italic')}
      use:islandTooltip={{
        text: $tStore('notes.format_italic'),
        position: 'top'
      }}
      onclick={() => applyFormatAndSync('italic')}
    >
      <Italic size={14} />
    </button>

    <button
      type="button"
      class="tool-action-btn"
      class:is-active={activeFormats.underline}
      aria-pressed={activeFormats.underline}
      aria-label={$tStore('notes.format_underline')}
      use:islandTooltip={{
        text: $tStore('notes.format_underline'),
        position: 'top'
      }}
      onclick={() => applyFormatAndSync('underline')}
    >
      <Underline size={14} />
    </button>

    <button
      type="button"
      class="tool-action-btn"
      class:is-active={activeFormats.strikeThrough}
      aria-pressed={activeFormats.strikeThrough}
      aria-label={$tStore('notes.format_strike')}
      use:islandTooltip={{
        text: $tStore('notes.format_strike'),
        position: 'top'
      }}
      onclick={() => applyFormatAndSync('strikeThrough')}
    >
      <Strikethrough size={14} />
    </button>

    <button
      type="button"
      class="tool-action-btn"
      class:is-active={activeFormats.insertUnorderedList}
      aria-pressed={activeFormats.insertUnorderedList}
      aria-label={$tStore('notes.format_list')}
      use:islandTooltip={{
        text: $tStore('notes.format_list'),
        position: 'top'
      }}
      onclick={() => applyFormatAndSync('insertUnorderedList')}
    >
      <List size={14} />
    </button>

    <button
      type="button"
      class="tool-action-btn"
      aria-label={$tStore('notes.format_checklist')}
      use:islandTooltip={{
        text: $tStore('notes.format_checklist'),
        position: 'top'
      }}
      onclick={onInsertChecklistItem}
    >
      <CheckSquare size={14} />
    </button>

    <button
      type="button"
      class="tool-action-btn"
      aria-label={$tStore('notes.format_image')}
      use:islandTooltip={{
        text: $tStore('notes.format_image'),
        position: 'top'
      }}
      onclick={onTriggerImageUpload}
    >
      <ImageIcon size={14} />
    </button>
  </div>

  <div class="save-state-tag">
    {#if saveStatus === 'saving'}
      <span>{$tStore('notes.saving')}</span>
    {:else if saveStatus === 'saved'}
      <span class="state-saved-text">{$tStore('common.saved')}</span>
    {/if}
  </div>
</div>

<!-- Subtle Banner Header (Positioned at bottom, swapped with top Dock) -->
<div class="banner-header">
  <div class="banner-left-group">
    <BackButton onback={onBackToBoard} title={$tStore('notes.back_to_notes')} />

    <button
      type="button"
      class="banner-btn"
      aria-label={$tStore('notes.new_note')}
      use:islandTooltip={{
        text: $tStore('notes.new_note'),
        position: 'top'
      }}
      onclick={onCreateNewNote}
    >
      <Plus size={16} />
    </button>
  </div>

  <!-- Center: Note Title right in the subtle banner -->
  <div class="banner-center-title">
    {#if activeNote}
      <input
        bind:this={titleInputRef}
        type="text"
        class="banner-title-input"
        bind:value={activeNote.title}
        oninput={onTitleChange}
        oncontextmenu={(e) => onOpenTextContextMenu(e, titleInputRef)}
        placeholder={$tStore('notes.title_placeholder')}
      />
    {/if}
  </div>

  <!-- Right: Colors, Folder, Delete -->
  <div class="banner-right-group">
    <div class="banner-color-picker">
      {#each colorPaletteCycle as c (c)}
        <button
          type="button"
          class="swatch-dot-btn dot-{c} {activeNote?.color === c
            ? 'selected'
            : ''}"
          use:islandTooltip={{
            text: $tStore('notes.color_label', { color: c }),
            position: 'top'
          }}
          aria-label={$tStore('notes.color_label', { color: c })}
          onclick={() => onSelectColor(c)}
        ></button>
      {/each}
    </div>

    <button
      type="button"
      class="banner-btn"
      aria-label={$tStore('notes.open_folder')}
      use:islandTooltip={{
        text: $tStore('notes.open_folder'),
        position: 'top'
      }}
      onclick={onOpenFolder}
    >
      <FolderOpen size={16} />
    </button>

    <button
      type="button"
      class="banner-btn"
      aria-label={$tStore('notes.delete')}
      use:islandTooltip={{ text: $tStore('notes.delete'), position: 'top' }}
      onclick={onDeleteActiveNote}
    >
      <Trash2 size={16} />
    </button>
  </div>
</div>

<style src="../styles/notes/NoteEditorPane.css"></style>
