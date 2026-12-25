<!--
  @component ReleaseNotesGlance
  @description Preview card highlighting new features after a Vinta version update.
-->
<script lang="ts">
  import { onMount, getContext } from 'svelte'
  import { ScrollText, ChevronRight, ChevronDown } from 'lucide-svelte'
  import BentoCard from './BentoCard.svelte'
  import IconBadge from './IconBadge.svelte'
  import { getReleaseNotes } from '../services/announcementsService'
  import { appInfoStore, tStore } from '../store'

  let {
    onClick
  }: {
    onClick?: () => void
  } = $props()

  const openOverlay =
    getContext<
      (
        overlay: 'notifications' | 'apps' | null,
        opts?: { tab?: 'notifications' | 'announcements' | 'releases' }
      ) => void
    >('openOverlay')

  let rawNotes = $state('')
  let isExpanded = $state(true)

  function formatVersion(ver: string | undefined): string {
    if (!ver) return 'v0.1.0'
    const clean = ver.trim().replace(/^v+/i, '')
    return `v${clean}`
  }

  /**
   * Extracts up to 3 clean bullet highlights from raw release notes markdown.
   */
  function extractHighlights(raw: string): string[] {
    if (!raw) {
      return [
        $tStore('release_notes.fallback_highlight_1'),
        $tStore('release_notes.fallback_highlight_2'),
        $tStore('release_notes.fallback_highlight_3')
      ]
    }

    const cleanInlineMarkdown = (input: string) =>
      input
        .replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
        .replace(/\*\*([^*]+)\*\*/g, '$1')
        .replace(/__([^_]+)__/g, '$1')
        .replace(/(?<!\*)\*([^*\s][^*]*?)\*(?!\*)/g, '$1')
        .replace(/~~([^~]+)~~/g, '$1')
        .replace(/`([^`]+)`/g, '$1')
        .trim()

    const lines = raw
      .replace(/<!--[\s\S]*?-->/g, '')
      .replace(/<details[\s\S]*?<\/details>/gi, '')
      .replace(/!\[.*?\]\([^)]+\)/g, '')
      .replace(/<img[^>]*>/gi, '')
      .split(/\r?\n/)

    const bullets: string[] = []
    for (const rawLine of lines) {
      const line = rawLine.trim()
      if (!line) continue
      const match = line.match(/^[-*•]\s+(.+)/)
      if (match) {
        const cleaned = cleanInlineMarkdown(match[1])
          .replace(/\s*\(#\d+\)/g, '')
          .replace(/\s+by\s+@\S+.*/i, '')
          .trim()
        if (
          cleaned.length > 6 &&
          !cleaned.toLowerCase().startsWith('full changelog')
        ) {
          bullets.push(cleaned)
        }
      }
      if (bullets.length >= 3) break
    }

    if (bullets.length > 0) return bullets

    const plainParagraphs = lines
      .filter(
        (l) =>
          l.trim().length > 12 &&
          !l.trim().startsWith('#') &&
          !l.trim().startsWith('---')
      )
      .slice(0, 2)
      .map((l) => cleanInlineMarkdown(l))

    return plainParagraphs.length > 0
      ? plainParagraphs
      : [$tStore('release_notes.fallback_summary')]
  }

  let highlights = $derived(extractHighlights(rawNotes))

  onMount(async () => {
    try {
      const ver = $appInfoStore?.version || '0.1.0'
      const raw = await getReleaseNotes(ver)
      if (raw) {
        rawNotes = raw
      }
    } catch {
      // Ignore background fetch error
    }
  })

  function handleOpen() {
    if (onClick) {
      onClick()
    } else if (typeof openOverlay === 'function') {
      openOverlay('notifications', { tab: 'releases' })
    }
  }
</script>

<div class="release-notes-glance-wrap">
  <BentoCard variant="bento" class="release-notes-glance-card">
    <div class="glance-top-row">
      <button
        type="button"
        class="glance-toggle-btn"
        aria-expanded={isExpanded}
        onclick={() => (isExpanded = !isExpanded)}
      >
        <div class="glance-brand-group">
          <IconBadge icon={ScrollText} color="surface" size="sm" />
          <div class="glance-heading-col">
            <div class="glance-title-line">
              <span class="glance-brand-name">{$tStore('release_notes.whats_new_title')}</span>
              <span class="glance-version-pill">
                {formatVersion($appInfoStore?.version)}
              </span>
            </div>
            <span class="glance-subtitle">{$tStore('release_notes.title')}</span>
          </div>
        </div>
        <ChevronDown
          size={14}
          class="glance-chevron {isExpanded ? 'is-open' : ''}"
        />
      </button>

      <button
        type="button"
        class="glance-open-cta"
        onclick={handleOpen}
      >
        <span>{$tStore('common.view')}</span>
        <ChevronRight size={14} />
      </button>
    </div>

    <div class="vinta-collapse" class:is-open={isExpanded}>
      <div class="vinta-collapse-inner">
        <ul class="glance-highlights-list">
          {#each highlights as bullet, idx (idx)}
            <li class="glance-highlight-item">
              <span class="highlight-dot"></span>
              <span class="highlight-text">{bullet}</span>
            </li>
          {/each}
        </ul>
      </div>
    </div>
  </BentoCard>
</div>

<style src="./styles/ReleaseNotesGlance.css"></style>
