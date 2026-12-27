<!--
  @component PinnedNoteWidget
  @description Compact Home Bento widget displaying the note pinned to Home (with quick launch to Notes).
-->
<script lang="ts">
  import { getContext, onMount, onDestroy } from 'svelte'
  import { Events } from '$lib/events'
  import { ChevronRight } from 'lucide-svelte'
  import FileText from '~icons/fluent/document-text-20-filled'
  import Pin from '~icons/fluent/pin-20-filled'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import EmptyState from '../EmptyState.svelte'
  import IconBadge from '../IconBadge.svelte'
  import NotesPage, {
    config as notesConfig
  } from '../../pages/NotesPage.svelte'
  import { ListNotes, ReadNote } from '../../../bindings/Vinta/backend/app.js'
  import {
    pinnedHomeNoteFileStore,
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface Props {
    size?: WidgetSizePreset
    showMenuButton?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
  }

  let {
    size = '2x1',
    showMenuButton = false,
    onreorder = undefined,
    oncontextmenu = undefined
  }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  let noteTitle = $state('')
  let notePreview = $state('')
  let hasPinnedNote = $state(false)

  function stripHtml(html: string): string {
    return html
      .replace(/<br\s*\/?>/gi, ' ')
      .replace(/<[^>]*>/g, ' ')
      .replace(/&nbsp;/g, ' ')
      .replace(/\s+/g, ' ')
      .trim()
  }

  async function refreshPinnedNote(fileName: string | null) {
    try {
      let targetFile = fileName
      let raw = ''

      if (targetFile && typeof ReadNote === 'function') {
        raw = await ReadNote(targetFile)
      }

      // Fall back to the first note marked `pinned: true` if no explicit Home pin is set
      if (
        !raw &&
        typeof ListNotes === 'function' &&
        typeof ReadNote === 'function'
      ) {
        const files = await ListNotes()
        if (Array.isArray(files)) {
          for (const f of files) {
            if (!f?.fileName) continue
            try {
              const candidateRaw = await ReadNote(f.fileName)
              if (!candidateRaw) continue
              const candidate = JSON.parse(candidateRaw) as {
                pinned?: boolean
              }
              if (candidate.pinned) {
                targetFile = f.fileName
                raw = candidateRaw
                break
              }
            } catch {
              // ignore malformed note
            }
          }
        }
      }

      if (!raw) {
        hasPinnedNote = false
        noteTitle = ''
        notePreview = ''
        return
      }

      const fallbackTitle = (targetFile || '').replace(/\.vnote$/i, '').trim()
      hasPinnedNote = true
      try {
        const parsed = JSON.parse(raw) as { title?: string; content?: string }
        const content = parsed.content || ''
        const stripped = stripHtml(content)
        noteTitle =
          parsed.title?.trim() || fallbackTitle || $tStore('notes.untitled')
        notePreview =
          stripped ||
          (/<img\b/i.test(content) ? $tStore('notes.contains_image') : '')
      } catch {
        noteTitle = fallbackTitle || $tStore('notes.untitled')
        notePreview = stripHtml(raw)
      }
    } catch {
      hasPinnedNote = false
      noteTitle = ''
      notePreview = ''
    }
  }

  $effect(function loadPinnedHomeNoteEffect() {
    void refreshPinnedNote($pinnedHomeNoteFileStore)
  })

  const offNotesChanged = Events.On('vinta:notes-changed', () => {
    void refreshPinnedNote($pinnedHomeNoteFileStore)
  })

  onMount(() => {
    void refreshPinnedNote($pinnedHomeNoteFileStore)
  })

  onDestroy(() => {
    offNotesChanged()
  })

  const canOpen = $derived($pageVisibilityStore.notes !== false)
</script>

<WidgetFrame
  id="pinnedNote"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  <BentoCard
    variant="bento"
    class="pn-glance-card"
    disabled={!canOpen}
    onclick={() => {
      if (canOpen) navigate(NotesPage, notesConfig, true)
    }}
  >
    <div class="glance-header">
      <div class="glance-title-group">
        <IconBadge
          icon={hasPinnedNote ? Pin : FileText}
          color="surface"
          size="sm"
        />
        <span class="glance-title-text">
          {hasPinnedNote ? noteTitle : $tStore('notes.pinned_home_title')}
        </span>
      </div>
      {#if canOpen}
        <ChevronRight size={14} class="glance-nav-chevron" />
      {/if}
    </div>
    {#if hasPinnedNote}
      <p class="pn-preview">
        {notePreview || $tStore('notes.empty_note')}
      </p>
    {:else}
      <EmptyState
        icon={Pin}
        title={$tStore('widgets.pinned_note_empty')}
        seamless={true}
      />
    {/if}
  </BentoCard>
</WidgetFrame>

<style src="./styles/PinnedNoteWidget.css"></style>
