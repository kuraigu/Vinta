<script lang="ts">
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
      class="tool-action-btn"
      use:islandTooltip={{
        text: $tStore('notes.format_bold'),
        position: 'top'
      }}
      onclick={() => onApplyFormat('bold')}
    >
      <Bold size={14} />
    </button>

    <button
      class="tool-action-btn"
      use:islandTooltip={{
        text: $tStore('notes.format_italic'),
        position: 'top'
      }}
      onclick={() => onApplyFormat('italic')}
    >
      <Italic size={14} />
    </button>

    <button
      class="tool-action-btn"
      use:islandTooltip={{
        text: $tStore('notes.format_underline'),
        position: 'top'
      }}
      onclick={() => onApplyFormat('underline')}
    >
      <Underline size={14} />
    </button>

    <button
      class="tool-action-btn"
      use:islandTooltip={{
        text: $tStore('notes.format_strike'),
        position: 'top'
      }}
      onclick={() => onApplyFormat('strikeThrough')}
    >
      <Strikethrough size={14} />
    </button>

    <button
      class="tool-action-btn"
      use:islandTooltip={{
        text: $tStore('notes.format_list'),
        position: 'top'
      }}
      onclick={() => onApplyFormat('insertUnorderedList')}
    >
      <List size={14} />
    </button>

    <button
      class="tool-action-btn"
      use:islandTooltip={{
        text: $tStore('notes.format_checklist'),
        position: 'top'
      }}
      onclick={onInsertChecklistItem}
    >
      <CheckSquare size={14} />
    </button>

    <button
      class="tool-action-btn"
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
      <span class="state-saved-text">{$tStore('notes.saved')}</span>
    {/if}
  </div>
</div>

<!-- Subtle Banner Header (Positioned at bottom, swapped with top Dock) -->
<div class="banner-header">
  <div class="banner-left-group">
    <BackButton onback={onBackToBoard} title={$tStore('notes.back_to_notes')} />

    <button
      class="banner-btn"
      use:islandTooltip={{
        text: $tStore('notes.all_notes'),
        position: 'top'
      }}
      onclick={onBackToBoard}
    >
      <List size={16} />
    </button>

    <button
      class="banner-btn"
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
      class="banner-btn"
      use:islandTooltip={{
        text: $tStore('notes.open_folder'),
        position: 'top'
      }}
      onclick={onOpenFolder}
    >
      <FolderOpen size={16} />
    </button>

    <button
      class="banner-btn"
      use:islandTooltip={{ text: $tStore('notes.delete'), position: 'top' }}
      onclick={onDeleteActiveNote}
    >
      <Trash2 size={16} />
    </button>
  </div>
</div>

<style src="../styles/notes/NoteEditorPane.css"></style>
