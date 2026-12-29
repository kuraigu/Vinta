<!--
  @fileoverview Desktop scratchpad and quick notes manager.

  Provides a color-coded sticky note board and rich text editor with auto-save,
  markdown shortcuts, and inline image pasting.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 10, h: 10, r: 5 },
    expanded: { w: ISLAND_WIDTH_TIERS.wide, h: 495, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }

  export type StickyColor =
    'yellow' | 'green' | 'pink' | 'purple' | 'blue' | 'charcoal'

  export interface VNote {
    id: string
    title: string
    fileName: string
    color: StickyColor
    content: string
    pinned?: boolean
    order?: number
    createdAt: number
    modTime: number
  }
</script>

<script lang="ts">
  import { onMount, tick } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import { Events } from '$lib/events'
  import { Trash2, Pin, Pencil, Copy, CopyPlus, X, Check } from 'lucide-svelte'
  import NotesBoardView from './notes/NotesBoardView.svelte'
  import NoteEditorPane from './notes/NoteEditorPane.svelte'
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../components/CustomContextMenu.svelte'
  import { buildTextEditMenuItems } from '../utils/textContextMenu'
  import { tStore, pinnedHomeNoteFileStore } from '../store'
  import { showUndoToast } from '../stores/undoToastStore'
  import { compareNotes } from './notes/notesUtils'
  import {
    ListNotes,
    ReadNote,
    SaveNote,
    DeleteNote,
    OpenNotesFolder,
    RenameNote
  } from '../../bindings/Vinta/backend/app.js'

  let notes = $state<VNote[]>([])
  let activeIndex = $state<number>(0)
  let viewMode = $state<'board' | 'editor'>('board')
  let drawerSearchQuery = $state('')
  let isDraggingOver = $state(false)
  let saveStatus = $state<'saved' | 'saving' | ''>('')
  let saveTimer: ReturnType<typeof setTimeout> | null = null
  let renameTimer: ReturnType<typeof setTimeout> | null = null

  let editorRef = $state<HTMLDivElement | null>(null)
  let titleInputRef = $state<HTMLInputElement | null>(null)
  let fileInputRef = $state<HTMLInputElement | null>(null)
  let noteCtxMenu = $state<{ x: number; y: number; index: number } | null>(null)
  let textCtxMenu = $state<{
    x: number
    y: number
    items: ContextMenuItem[]
  } | null>(null)
  let selectedNoteIds = new SvelteSet<string>()
  let draggedNoteId = $state<string | null>(null)
  let dragOverNoteId = $state<string | null>(null)

  const colorPaletteCycle: StickyColor[] = [
    'yellow',
    'green',
    'pink',
    'purple',
    'blue',
    'charcoal'
  ]

  let activeNote = $derived(
    notes.length > 0 && activeIndex >= 0 && activeIndex < notes.length
      ? notes[activeIndex]
      : null
  )

  let filteredDrawerNotes = $derived(
    notes
      .filter((n) => {
        const q = drawerSearchQuery.toLowerCase().trim()
        if (!q) return true
        const snippet = n.content.replace(/<[^>]*>/g, '').toLowerCase()
        return n.title.toLowerCase().includes(q) || snippet.includes(q)
      })
      .sort(compareNotes)
  )

  let allSelectedPinned = $derived.by(() => {
    if (selectedNoteIds.size === 0) return false
    const selected = notes.filter((n) => selectedNoteIds.has(n.id))
    return selected.length > 0 && selected.every((n) => Boolean(n.pinned))
  })

  /**
   * Loads all .vnote files from disk and populates the in-memory notes store.
   */
  async function loadNotesFromBackend() {
    try {
      const fileList = await ListNotes()
      if (fileList && Array.isArray(fileList) && fileList.length > 0) {
        const loaded = await Promise.all(
          fileList.map(async (f): Promise<VNote> => {
            let raw = ''
            try {
              raw = await ReadNote(f.fileName)
            } catch {
              raw = ''
            }

            if (raw) {
              try {
                const parsed = JSON.parse(raw)
                if (parsed && typeof parsed === 'object') {
                  return {
                    id: f.id,
                    title: parsed.title || f.title || 'Untitled',
                    fileName: f.fileName,
                    color: parsed.color || 'yellow',
                    content: parsed.content || '',
                    pinned: Boolean(parsed.pinned),
                    order:
                      typeof parsed.order === 'number'
                        ? parsed.order
                        : undefined,
                    createdAt: parsed.createdAt || f.modTime || Date.now(),
                    modTime: parsed.modTime || f.modTime || Date.now()
                  }
                }
              } catch {
                // Plaintext fallback
              }
            }

            return {
              id: f.id,
              title: f.title || 'Untitled',
              fileName: f.fileName,
              color: 'yellow',
              content: raw || '',
              pinned: false,
              createdAt: f.modTime || Date.now(),
              modTime: f.modTime || Date.now()
            }
          })
        )

        loaded.sort(compareNotes)
        notes = loaded
        activeIndex = 0
        syncEditorContent()
        return
      }
    } catch {
      // Fallback
    }

    notes = []
  }

  const ALLOWED_NOTE_TAGS = new Set([
    'P',
    'BR',
    'DIV',
    'SPAN',
    'B',
    'STRONG',
    'I',
    'EM',
    'U',
    'S',
    'STRIKE',
    'UL',
    'OL',
    'LI',
    'H1',
    'H2',
    'H3',
    'H4',
    'H5',
    'H6',
    'BLOCKQUOTE',
    'PRE',
    'CODE',
    'HR',
    'IMG',
    'A',
    'INPUT',
    'LABEL'
  ])

  function sanitizeNoteHtml(raw: string): string {
    if (!raw) return ''
    const doc = new DOMParser().parseFromString(raw, 'text/html')
    const walk = (node: Node): void => {
      for (const child of Array.from(node.childNodes)) {
        if (child.nodeType === Node.COMMENT_NODE) {
          child.remove()
          continue
        }
        if (child.nodeType !== Node.ELEMENT_NODE) continue
        const el = child as HTMLElement
        const tag = el.tagName.toUpperCase()
        if (!ALLOWED_NOTE_TAGS.has(tag)) {
          if (tag === 'SCRIPT' || tag === 'STYLE' || tag === 'IFRAME' || tag === 'OBJECT' || tag === 'EMBED') {
            el.remove()
          } else {
            walk(el)
            while (el.firstChild) {
              el.parentNode?.insertBefore(el.firstChild, el)
            }
            el.remove()
          }
          continue
        }
        for (const attr of Array.from(el.attributes)) {
          const name = attr.name.toLowerCase()
          const value = attr.value.trim()
          if (name.startsWith('on')) {
            el.removeAttribute(attr.name)
            continue
          }
          if (name === 'class' || name === 'alt' || name === 'checked' || name === 'disabled') {
            continue
          }
          if (tag === 'INPUT' && name === 'type' && value.toLowerCase() === 'checkbox') {
            continue
          }
          if (tag === 'A' && name === 'href') {
            try {
              const u = new URL(value)
              if (u.protocol === 'http:' || u.protocol === 'https:') continue
            } catch {
              // Invalid URL
            }
            el.removeAttribute(attr.name)
            continue
          }
          if (tag === 'IMG' && name === 'src') {
            const isDataImage = /^data:image\/(png|jpe?g|gif|webp|bmp);base64,/i.test(value)
            let isHttp = false
            try {
              const u = new URL(value)
              isHttp = u.protocol === 'http:' || u.protocol === 'https:'
            } catch {
              isHttp = false
            }
            if (isDataImage || isHttp) continue
            el.removeAttribute(attr.name)
            continue
          }
          el.removeAttribute(attr.name)
        }
        walk(el)
      }
    }
    walk(doc.body)
    return doc.body.innerHTML
  }

  /**
   * Populates the contenteditable node with the current active note's sanitized HTML.
   */
  function syncEditorContent() {
    void tick().then(() => {
      if (editorRef && activeNote) {
        editorRef.innerHTML = sanitizeNoteHtml(activeNote.content || '')
      }
    })
  }

  /**
   * Creates a new note and focuses it immediately in editor mode.
   */
  function createNewNote() {
    const existingTitles = new Set(notes.map((n) => n.title.toLowerCase()))
    const baseUntitled = $tStore('notes.untitled')
    let newTitle = baseUntitled
    if (existingTitles.has(baseUntitled.toLowerCase())) {
      let counter = 2
      while (existingTitles.has(`${baseUntitled.toLowerCase()} (${counter})`)) {
        counter++
      }
      newTitle = `${baseUntitled} (${counter})`
    }

    const nextColor = colorPaletteCycle[notes.length % colorPaletteCycle.length]
    const newFileName = `${newTitle}.vnote`
    const now = Date.now()

    const nextOrder =
      notes
        .filter((n) => typeof n.order === 'number')
        .reduce((min, n) => Math.min(min, n.order!), 0) - 1

    const newNote: VNote = {
      id: newTitle,
      title: newTitle,
      fileName: newFileName,
      color: nextColor,
      content: '',
      pinned: false,
      order: nextOrder,
      createdAt: now,
      modTime: now
    }

    notes = [newNote, ...notes]
    activeIndex = 0
    viewMode = 'editor'
    persistNote(newNote)
    syncEditorContent()
  }

  /**
   * Persists the given note document to disk as formatted JSON.
   *
   * @param note - Target note object.
   * @param touchModTime - Whether to bump modTime to current epoch.
   */
  function persistNote(note: VNote, touchModTime = true) {
    if (touchModTime) {
      note.modTime = Date.now()
    }
    const payload = {
      id: note.id,
      title: note.title,
      fileName: note.fileName,
      color: note.color || 'yellow',
      content: note.content || '',
      pinned: Boolean(note.pinned),
      ...(typeof note.order === 'number' ? { order: note.order } : {}),
      createdAt: note.createdAt || Date.now(),
      modTime: note.modTime || Date.now()
    }

    try {
      SaveNote(note.fileName, JSON.stringify(payload, null, 2))
        .then(() =>
          Events.Emit('vinta:notes-changed', { fileName: note.fileName })
        )
        .catch(() => {})
    } catch {
      // Fallback
    }
  }

  /**
   * Schedules a debounced auto-save operation.
   */
  function triggerAutoSave() {
    saveStatus = 'saving'
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      if (editorRef && activeNote) {
        activeNote.content = editorRef.innerHTML
        persistNote(activeNote)
        saveStatus = 'saved'
        setTimeout(() => {
          if (saveStatus === 'saved') saveStatus = ''
        }, 1500)
      }
    }, 400)
  }

  /**
   * Handles note title change and debounced rename on disk.
   */
  async function flushPendingRename(target: VNote | null) {
    if (!renameTimer) return
    clearTimeout(renameTimer)
    renameTimer = null
    if (!target) return
    const cleanTitle = target.title.trim() || $tStore('notes.untitled')
    const oldFileName = target.fileName
    try {
      const updatedFileName = await RenameNote(oldFileName, cleanTitle)
      target.fileName = updatedFileName
      target.id = updatedFileName.replace(/\.vnote$/i, '')
      if ($pinnedHomeNoteFileStore === oldFileName) {
        $pinnedHomeNoteFileStore = updatedFileName
      }
    } catch {
      // Ignore rename error and persist current note state
    }
  }

  function handleTitleChange() {
    triggerAutoSave()
    if (renameTimer) clearTimeout(renameTimer)
    const target = activeNote
    renameTimer = setTimeout(async () => {
      renameTimer = null
      if (!target) return
      const cleanTitle = target.title.trim() || $tStore('notes.untitled')
      const oldFileName = target.fileName
      try {
        const updatedFileName = await RenameNote(oldFileName, cleanTitle)
        target.fileName = updatedFileName
        target.id = updatedFileName.replace(/\.vnote$/i, '')
        if ($pinnedHomeNoteFileStore === oldFileName) {
          $pinnedHomeNoteFileStore = updatedFileName
        }
        persistNote(target)
      } catch {
        persistNote(target)
      }
    }, 600)
  }

  /**
   * Changes the color theme of the active note.
   *
   * @param color - The chosen sticky note color theme.
   */
  function handleSelectColor(color: StickyColor) {
    if (!activeNote) return
    activeNote.color = color
    triggerAutoSave()
  }

  /**
   * Deletes the active note from disk.
   */
  async function handleDeleteActiveNote() {
    if (!activeNote) return
    const target = activeNote
    const currentIdx = activeIndex

    notes = notes.filter((_, idx) => idx !== currentIdx)
    activeIndex = Math.max(0, currentIdx - 1)

    try {
      await DeleteNote(target.fileName)
      if ($pinnedHomeNoteFileStore === target.fileName) {
        $pinnedHomeNoteFileStore = null
      }
      Events.Emit('vinta:notes-changed', { fileName: target.fileName })
    } catch {
      // Fallback
    }

    viewMode = 'board'
    showUndoToast(
      $tStore('notes.deleted_undo', {
        title: target.title || $tStore('notes.untitled')
      }),
      () => {
        if (!notes.some((n) => n.id === target.id)) {
          const next = [...notes]
          next.splice(Math.min(currentIdx, next.length), 0, target)
          notes = next
          persistNote(target, false)
        }
      }
    )
  }

  /**
   * Executes rich text formatting commands on selection.
   *
   * @param command - The action identifier.
   */
  function applyFormat(command: string) {
    if (!editorRef) return
    editorRef.focus()
    document.execCommand(command, false)
    triggerAutoSave()
  }

  /**
   * Inserts an interactive checklist row into the active note editor.
   */
  function insertChecklistItem() {
    if (!editorRef) return
    editorRef.focus()
    const html =
      '<div class="vinta-check-item"><input type="checkbox" class="vinta-note-checkbox" contenteditable="false" /> <span></span></div>'
    document.execCommand('insertHTML', false, html)
    triggerAutoSave()
  }

  /**
   * Syncs checkbox checked attribute into DOM markup so innerHTML saves toggle state.
   */
  function handleEditorClick(e: MouseEvent) {
    const target = e.target
    if (
      target instanceof HTMLInputElement &&
      target.classList.contains('vinta-note-checkbox')
    ) {
      if (target.checked) {
        target.setAttribute('checked', 'checked')
      } else {
        target.removeAttribute('checked')
      }
      triggerAutoSave()
    }
  }

  /**
   * Inserts an image directly into the text editor at the cursor position.
   *
   * @param dataUrl - Base64 image data URL.
   * @param name - Image filename.
   */
  function insertInlineImage(dataUrl: string, name?: string) {
    if (!editorRef) return
    if (!/^data:image\/(png|jpe?g|gif|webp|bmp);base64,/i.test(dataUrl)) return
    editorRef.focus()
    const wrapper = document.createElement('p')
    const img = document.createElement('img')
    img.src = dataUrl
    img.className = 'note-attached-image'
    img.alt = name || 'attachment'
    wrapper.appendChild(img)
    const spacer = document.createElement('p')
    spacer.appendChild(document.createElement('br'))
    const sel = window.getSelection()
    if (sel && sel.rangeCount > 0 && editorRef.contains(sel.anchorNode)) {
      const range = sel.getRangeAt(0)
      range.deleteContents()
      range.insertNode(spacer)
      range.insertNode(wrapper)
      range.setStartAfter(spacer)
      range.collapse(true)
      sel.removeAllRanges()
      sel.addRange(range)
    } else {
      editorRef.appendChild(wrapper)
      editorRef.appendChild(spacer)
    }
    triggerAutoSave()
  }

  /**
   * Reads an image file as base64 data URL and attaches it inline.
   *
   * @param file - Target image file.
   */
  function processImageFile(file: File) {
    if (!file.type.startsWith('image/')) return
    const reader = new FileReader()
    reader.onload = (e) => {
      const dataUrl = e.target?.result as string
      if (dataUrl) {
        insertInlineImage(dataUrl, file.name)
      }
    }
    reader.readAsDataURL(file)
  }

  /**
   * Handles native file picker change.
   *
   * @param e - Input change event.
   */
  function handleFileInputChange(e: Event) {
    const target = e.target as HTMLInputElement
    if (target.files && target.files.length > 0) {
      for (let i = 0; i < target.files.length; i++) {
        processImageFile(target.files[i])
      }
      target.value = ''
    }
  }

  /**
   * Handles clipboard paste events to embed copied images.
   *
   * @param e - Clipboard paste event.
   */
  function handlePaste(e: ClipboardEvent) {
    const items = e.clipboardData?.items
    if (items) {
      for (let i = 0; i < items.length; i++) {
        if (items[i].type.startsWith('image/')) {
          const file = items[i].getAsFile()
          if (file) {
            e.preventDefault()
            processImageFile(file)
            return
          }
        }
      }
    }
    triggerAutoSave()
  }

  /**
   * Handles keyboard shortcuts inside the editor surface.
   *
   * @param e - Keyboard event.
   */
  function handleKeyDown(e: KeyboardEvent) {
    if (e.ctrlKey || e.metaKey) {
      if (e.key === 'b' || e.key === 'B') {
        e.preventDefault()
        applyFormat('bold')
      } else if (e.key === 'i' || e.key === 'I') {
        e.preventDefault()
        applyFormat('italic')
      } else if (e.key === 'u' || e.key === 'U') {
        e.preventDefault()
        applyFormat('underline')
      } else if (e.key === 's' || e.key === 'S') {
        e.preventDefault()
        if (editorRef && activeNote) {
          activeNote.content = editorRef.innerHTML
          persistNote(activeNote)
          saveStatus = 'saved'
          setTimeout(() => {
            if (saveStatus === 'saved') saveStatus = ''
          }, 1500)
        }
      }
    }
  }

  /**
   * Handles dragover for dropping image files.
   *
   * @param e - Drag event.
   */
  function handleDragOver(e: DragEvent) {
    if (
      draggedNoteId ||
      viewMode !== 'editor' ||
      !e.dataTransfer?.types?.includes('Files')
    ) {
      return
    }
    e.preventDefault()
    isDraggingOver = true
  }

  /**
   * Handles dragleave.
   */
  function handleDragLeave() {
    isDraggingOver = false
  }

  /**
   * Handles drop of image files.
   *
   * @param e - Drag event.
   */
  function handleDrop(e: DragEvent) {
    if (draggedNoteId || viewMode !== 'editor') {
      isDraggingOver = false
      return
    }
    e.preventDefault()
    isDraggingOver = false
    if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
      for (let i = 0; i < e.dataTransfer.files.length; i++) {
        processImageFile(e.dataTransfer.files[i])
      }
    }
  }

  /**
   * Opens the Vinta notes folder in Windows File Explorer.
   */
  function handleOpenFolder() {
    try {
      OpenNotesFolder().catch(() => {})
    } catch {
      // Fallback
    }
  }

  /**
   * Opens the chosen note in the editor view.
   *
   * @param idx - Index of note to open.
   */
  function openNoteEditor(idx: number) {
    activeIndex = idx
    viewMode = 'editor'
    syncEditorContent()
  }

  /**
   * Returns from editor view back to the main note cards screen.
   */
  async function handleBackToBoard() {
    const target = activeNote
    if (editorRef && target) {
      target.content = editorRef.innerHTML
    }
    await flushPendingRename(target)
    if (target) {
      persistNote(target)
    }
    viewMode = 'board'
  }

  /**
   * Toggles the pinned status of a note directly from the card board.
   *
   * @param e - Mouse event.
   * @param idx - Index of note to pin or unpin.
   */
  function togglePinByIndex(e: MouseEvent, idx: number) {
    e.stopPropagation()
    const target = notes[idx]
    if (!target) return
    target.pinned = !target.pinned
    persistNote(target)
  }

  /**
   * Deletes a note directly from the card board.
   *
   * @param e - Mouse event.
   * @param idx - Index of note to remove.
   */
  async function deleteNoteByIndex(e: MouseEvent | null, idx: number) {
    if (e) e.stopPropagation()
    const target = notes[idx]
    if (!target) return
    selectedNoteIds.delete(target.id)
    notes = notes.filter((_, i) => i !== idx)
    if (activeIndex >= notes.length) {
      activeIndex = Math.max(0, notes.length - 1)
    }
    try {
      await DeleteNote(target.fileName)
      if ($pinnedHomeNoteFileStore === target.fileName) {
        $pinnedHomeNoteFileStore = null
      }
      Events.Emit('vinta:notes-changed', { fileName: target.fileName })
    } catch {
      // Fallback
    }
    showUndoToast(
      $tStore('notes.deleted_undo', {
        title: target.title || $tStore('notes.untitled')
      }),
      () => {
        if (!notes.some((n) => n.id === target.id)) {
          const next = [...notes]
          next.splice(Math.min(idx, next.length), 0, target)
          notes = next
          persistNote(target, false)
        }
      }
    )
  }

  /**
   * Toggles selection state of a note card.
   */
  function toggleNoteSelection(noteId: string) {
    if (selectedNoteIds.has(noteId)) {
      selectedNoteIds.delete(noteId)
    } else {
      selectedNoteIds.add(noteId)
    }
  }

  function clearSelection() {
    selectedNoteIds.clear()
  }

  function bulkTogglePin() {
    if (selectedNoteIds.size === 0) return
    const nextPinned = !allSelectedPinned
    for (const note of notes) {
      if (selectedNoteIds.has(note.id)) {
        note.pinned = nextPinned
        persistNote(note)
      }
    }
  }

  function bulkChangeColor(color: StickyColor) {
    if (selectedNoteIds.size === 0) return
    for (const note of notes) {
      if (selectedNoteIds.has(note.id)) {
        note.color = color
        persistNote(note)
      }
    }
  }

  async function bulkDeleteSelected() {
    if (selectedNoteIds.size === 0) return
    const targets = notes.filter((n) => selectedNoteIds.has(n.id))
    notes = notes.filter((n) => !selectedNoteIds.has(n.id))
    selectedNoteIds.clear()
    if (activeIndex >= notes.length) {
      activeIndex = Math.max(0, notes.length - 1)
    }
    await Promise.allSettled(targets.map((t) => DeleteNote(t.fileName)))
    if (
      $pinnedHomeNoteFileStore &&
      targets.some((t) => t.fileName === $pinnedHomeNoteFileStore)
    ) {
      $pinnedHomeNoteFileStore = null
    }
    Events.Emit('vinta:notes-changed', { fileName: '' })
    showUndoToast(
      $tStore('notes.deleted_bulk_undo', { count: targets.length }),
      () => {
        const existing = new Set(notes.map((n) => n.id))
        const restored = targets.filter((t) => !existing.has(t.id))
        if (restored.length > 0) {
          notes = [...restored, ...notes]
          for (const item of restored) {
            persistNote(item, false)
          }
        }
      }
    )
  }

  function handleCardClick(e: MouseEvent, noteId: string, idx: number) {
    if (e.ctrlKey || e.metaKey || selectedNoteIds.size > 0) {
      e.preventDefault()
      toggleNoteSelection(noteId)
      return
    }
    openNoteEditor(idx)
  }

  function handleNoteDragStart(e: DragEvent, noteId: string) {
    draggedNoteId = noteId
    dragOverNoteId = null
    if (e.dataTransfer) {
      e.dataTransfer.effectAllowed = 'move'
      e.dataTransfer.setData('text/plain', noteId)
    }
  }

  function handleNoteDragOver(e: DragEvent, targetId: string) {
    if (!draggedNoteId || draggedNoteId === targetId) return
    const src = notes.find((n) => n.id === draggedNoteId)
    const dst = notes.find((n) => n.id === targetId)
    if (!src || !dst || Boolean(src.pinned) !== Boolean(dst.pinned)) return
    e.preventDefault()
    if (e.dataTransfer) {
      e.dataTransfer.dropEffect = 'move'
    }
    dragOverNoteId = targetId
  }

  function handleNoteDragLeave(targetId: string) {
    if (dragOverNoteId === targetId) {
      dragOverNoteId = null
    }
  }

  function handleNoteDrop(e: DragEvent, targetId: string) {
    e.preventDefault()
    e.stopPropagation()
    const sourceId = draggedNoteId
    draggedNoteId = null
    dragOverNoteId = null
    if (!sourceId || sourceId === targetId) return

    const sorted = [...notes].sort(compareNotes)
    const srcNote = sorted.find((n) => n.id === sourceId)
    const dstNote = sorted.find((n) => n.id === targetId)
    if (
      !srcNote ||
      !dstNote ||
      Boolean(srcNote.pinned) !== Boolean(dstNote.pinned)
    ) {
      return
    }

    const srcIdx = sorted.findIndex((n) => n.id === sourceId)
    const [moved] = sorted.splice(srcIdx, 1)
    const dstIdx = sorted.findIndex((n) => n.id === targetId)
    sorted.splice(dstIdx, 0, moved)

    sorted.forEach((n, index) => {
      if (n.order !== index) {
        n.order = index
        persistNote(n, false)
      }
    })
    notes = sorted
  }

  function handleNoteDragEnd() {
    draggedNoteId = null
    dragOverNoteId = null
  }

  /**
   * Opens a note in the editor and focuses its title field for renaming.
   */
  async function renameNoteByIndex(idx: number) {
    if (!notes[idx]) return
    openNoteEditor(idx)
    await tick()
    titleInputRef?.focus()
    titleInputRef?.select()
  }

  /**
   * Duplicates a note with a unique copy title and persists it to disk.
   */
  function duplicateNoteByIndex(idx: number) {
    const source = notes[idx]
    if (!source) return
    const existingTitles = new Set(notes.map((n) => n.title.toLowerCase()))
    const copyWord = $tStore('common.copy')
    const baseName = `${source.title || $tStore('notes.untitled')} (${copyWord})`
    let copyTitle = baseName
    let counter = 2
    while (existingTitles.has(copyTitle.toLowerCase())) {
      copyTitle = `${source.title || $tStore('notes.untitled')} (${copyWord} ${counter})`
      counter++
    }
    const now = Date.now()
    const nextOrder =
      notes
        .filter((n) => typeof n.order === 'number')
        .reduce((min, n) => Math.min(min, n.order!), 0) - 1
    const duplicated: VNote = {
      id: copyTitle,
      title: copyTitle,
      fileName: `${copyTitle}.vnote`,
      color: source.color || 'yellow',
      content: source.content || '',
      pinned: false,
      order: nextOrder,
      createdAt: now,
      modTime: now
    }
    notes = [duplicated, ...notes]
    persistNote(duplicated)
  }

  /**
   * Copies plain text content of a note to the system clipboard.
   */
  async function copyNoteContentByIndex(idx: number) {
    const target = notes[idx]
    if (!target) return
    const doc = new DOMParser().parseFromString(target.content || '', 'text/html')
    const plain = (doc.body.textContent || '').trim()
    if (!plain && !target.title) return
    try {
      await navigator.clipboard.writeText(plain || target.title)
    } catch {
      // Clipboard write unavailable
    }
  }

  function openNoteContextMenu(e: MouseEvent, idx: number) {
    e.preventDefault()
    e.stopPropagation()
    textCtxMenu = null
    noteCtxMenu = { x: e.clientX, y: e.clientY, index: idx }
  }

  function openTextContextMenu(e: MouseEvent, target: HTMLElement | null) {
    e.preventDefault()
    e.stopPropagation()
    noteCtxMenu = null
    textCtxMenu = {
      x: e.clientX,
      y: e.clientY,
      items: buildTextEditMenuItems(target, {
        cut: $tStore('context_menu.cut'),
        copy: $tStore('common.copy'),
        paste: $tStore('context_menu.paste'),
        selectAll: $tStore('context_menu.select_all')
      })
    }
  }

  function getNoteContextMenuItems(): ContextMenuItem[] {
    if (!noteCtxMenu) return []
    const idx = noteCtxMenu.index
    const target = notes[idx]
    if (!target) return []
    return [
      {
        label: selectedNoteIds.has(target.id)
          ? $tStore('notes.deselect')
          : $tStore('notes.select'),
        icon: selectedNoteIds.has(target.id) ? X : Check,
        action: () => toggleNoteSelection(target.id)
      },
      {
        label: target.pinned ? $tStore('notes.unpin') : $tStore('notes.pin'),
        icon: Pin,
        action: () => {
          target.pinned = !target.pinned
          persistNote(target)
        }
      },
      {
        label:
          $pinnedHomeNoteFileStore === target.fileName
            ? $tStore('notes.unpin_home')
            : $tStore('notes.pin_home'),
        icon: Pin,
        action: () => {
          const nextPinnedFile =
            $pinnedHomeNoteFileStore === target.fileName
              ? null
              : target.fileName
          $pinnedHomeNoteFileStore = nextPinnedFile
          if (nextPinnedFile) {
            persistNote(target, false)
          } else {
            Events.Emit('vinta:notes-changed', { fileName: target.fileName })
          }
        }
      },
      {
        label: $tStore('notes.rename'),
        icon: Pencil,
        action: () => void renameNoteByIndex(idx)
      },
      {
        label: $tStore('notes.duplicate'),
        icon: CopyPlus,
        action: () => duplicateNoteByIndex(idx)
      },
      {
        label: $tStore('notes.copy'),
        icon: Copy,
        action: () => void copyNoteContentByIndex(idx)
      },
      { label: '', action: () => {}, divider: true },
      {
        label: $tStore('notes.delete'),
        icon: Trash2,
        danger: true,
        action: () => void deleteNoteByIndex(null, idx)
      }
    ]
  }

  onMount(() => {
    loadNotesFromBackend()
  })
</script>

<div
  data-vinta="notes-page"
  class="notes-page-container {viewMode === 'editor'
    ? `color-${activeNote?.color || 'yellow'}`
    : ''}"
  ondragover={handleDragOver}
  ondragleave={handleDragLeave}
  ondrop={handleDrop}
  role="region"
  aria-label={$tStore('notes.title')}
>
  {#if isDraggingOver}
    <div class="drag-drop-overlay">
      <span>{$tStore('notes.drop_image')}</span>
    </div>
  {/if}

  <input
    type="file"
    accept="image/*"
    multiple
    bind:this={fileInputRef}
    onchange={handleFileInputChange}
    style="display: none;"
  />

  {#if viewMode === 'board'}
    <NotesBoardView
      {notes}
      filteredNotes={filteredDrawerNotes}
      bind:searchQuery={drawerSearchQuery}
      {selectedNoteIds}
      {dragOverNoteId}
      {draggedNoteId}
      {allSelectedPinned}
      pinnedHomeFileName={$pinnedHomeNoteFileStore}
      {colorPaletteCycle}
      onCreateNote={createNewNote}
      onOpenFolder={handleOpenFolder}
      onClearSelection={clearSelection}
      onToggleSelection={toggleNoteSelection}
      onOpenEditor={openNoteEditor}
      onCardClick={handleCardClick}
      onContextMenu={openNoteContextMenu}
      onDragStart={handleNoteDragStart}
      onDragOver={handleNoteDragOver}
      onDragLeave={handleNoteDragLeave}
      onDrop={handleNoteDrop}
      onDragEnd={handleNoteDragEnd}
      onTogglePin={togglePinByIndex}
      onDeleteNote={deleteNoteByIndex}
      onBulkChangeColor={bulkChangeColor}
      onBulkTogglePin={bulkTogglePin}
      onBulkDelete={bulkDeleteSelected}
    />
  {:else}
    <NoteEditorPane
      {activeNote}
      bind:editorRef
      bind:titleInputRef
      {saveStatus}
      {colorPaletteCycle}
      onEditorClick={handleEditorClick}
      onEditorInput={triggerAutoSave}
      onEditorPaste={handlePaste}
      onEditorKeyDown={handleKeyDown}
      onOpenTextContextMenu={openTextContextMenu}
      onApplyFormat={applyFormat}
      onInsertChecklistItem={insertChecklistItem}
      onTriggerImageUpload={() => fileInputRef?.click()}
      onBackToBoard={handleBackToBoard}
      onCreateNewNote={createNewNote}
      onTitleChange={handleTitleChange}
      onSelectColor={handleSelectColor}
      onOpenFolder={handleOpenFolder}
      onDeleteActiveNote={handleDeleteActiveNote}
    />
  {/if}

  {#if noteCtxMenu}
    <CustomContextMenu
      x={noteCtxMenu.x}
      y={noteCtxMenu.y}
      items={getNoteContextMenuItems()}
      onclose={() => (noteCtxMenu = null)}
    />
  {/if}

  {#if textCtxMenu}
    <CustomContextMenu
      x={textCtxMenu.x}
      y={textCtxMenu.y}
      items={textCtxMenu.items}
      onclose={() => (textCtxMenu = null)}
    />
  {/if}
</div>

<style src="./styles/NotesPage.css"></style>
