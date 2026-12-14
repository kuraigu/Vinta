<!--
  @component AnnouncementGlance
  @description Minimized glance strip that alerts the user when a new system announcement
  or release update is available.
-->
<script lang="ts">
  import { onMount, getContext } from 'svelte'
  import { Megaphone, ChevronRight } from 'lucide-svelte'
  import BentoCard from './BentoCard.svelte'
  import IconBadge from './IconBadge.svelte'
  import {
    getCachedAnnouncements,
    getDeveloperAnnouncements,
    announcementsUnreadStore,
    type AnnouncementItem
  } from '../services/announcementsService'
  import { tStore, type OverlayPageId } from '../store'

  let {
    onClick
  }: {
    onClick?: () => void
  } = $props()

  const openOverlay =
    getContext<
      (
        overlay: OverlayPageId,
        options?: { tab?: 'notifications' | 'announcements' | 'releases' }
      ) => void
    >('openOverlay')

  const initialCached = getCachedAnnouncements()
  let latestItem = $state<AnnouncementItem | null>(
    initialCached?.items?.[0] ?? null
  )
  let hasUnread = $derived($announcementsUnreadStore)

  /**
   * Scans markdown text to find the first valid non-badge preview image.
   */
  function extractFirstImage(text: string | undefined): string | null {
    if (!text) return null
    const mdRegex = /!\[.*?\]\((https?:\/\/[^\s)"]+)(?:\s+["'][^"']*["'])?\)/g
    let match: RegExpExecArray | null
    while ((match = mdRegex.exec(text)) !== null) {
      const url = match[1]
      if (!url.includes('shields.io') && !url.includes('badge')) {
        return url
      }
    }
    const htmlRegex = /<img[^>]+src=["'](https?:\/\/[^"']+)["']/gi
    while ((match = htmlRegex.exec(text)) !== null) {
      const url = match[1]
      if (!url.includes('shields.io') && !url.includes('badge')) {
        return url
      }
    }
    return null
  }

  /**
   * Cleans and converts inline markdown to lightweight styled HTML for the glance card
   * without leaving broken raw markdown tokens when truncated.
   */
  function renderGlanceSnippet(raw: string | undefined, maxLen = 110): string {
    if (!raw) return ''

    let text = raw
      .replace(/<!--[\s\S]*?-->/g, '')
      .replace(/!\[.*?\]\((https?:\/\/[^\s)"]+)(?:\s+["'][^"']*["'])?\)/g, '')
      .replace(/<img[^>]*>/gi, '')
      .replace(/<details[\s\S]*?<\/details>/gi, '')
      .replace(/```[^\n]*\n?/g, ' ')
      .replace(/^#+\s+/gm, '')
      .replace(/^>\s*/gm, '')
      .replace(/^\s*[-*+]\s+/gm, '')
      .replace(/^\s*\d+\.\s+/gm, '')
      .replace(/^---+$/gm, '')
      .replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, '$1')
      .replace(/~~([^~]+)~~/g, '$1')
      .replace(/\r?\n+/g, ' ')
      .replace(/\s{2,}/g, ' ')
      .trim()

    const tokenRegex =
      /(\*\*([^*]+)\*\*|__([^_]+)__|(?<!\*)\*([^*\s][^*]*?)\*(?!\*)|`([^`]+)`)/g
    let out = ''
    let visibleLen = 0
    let lastIndex = 0
    let truncated = false

    const escapeHtml = (s: string) =>
      s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

    const appendPlain = (segment: string, tag?: 'strong' | 'em' | 'code') => {
      if (!segment || truncated) return
      const remaining = maxLen - visibleLen
      if (remaining <= 0) {
        truncated = true
        return
      }
      const slice =
        segment.length > remaining
          ? segment.slice(0, remaining).trimEnd()
          : segment
      if (segment.length > remaining) truncated = true
      visibleLen += slice.length
      const escaped = escapeHtml(slice)
      if (tag === 'strong') out += `<strong>${escaped}</strong>`
      else if (tag === 'em') out += `<em>${escaped}</em>`
      else if (tag === 'code')
        out += `<code class="glance-inline-code">${escaped}</code>`
      else out += escaped
    }

    let m: RegExpExecArray | null
    while ((m = tokenRegex.exec(text)) !== null && !truncated) {
      if (m.index > lastIndex) {
        appendPlain(text.slice(lastIndex, m.index))
      }
      if (truncated) break
      if (m[2] || m[3]) {
        appendPlain(m[2] || m[3], 'strong')
      } else if (m[4]) {
        appendPlain(m[4], 'em')
      } else if (m[5]) {
        appendPlain(m[5], 'code')
      }
      lastIndex = tokenRegex.lastIndex
    }
    if (!truncated && lastIndex < text.length) {
      appendPlain(text.slice(lastIndex))
    }

    return truncated ? `${out.trimEnd()}...` : out
  }

  function getPreviewImage(): string | null {
    return extractFirstImage(latestItem?.body)
  }

  function getSnippetHtml(): string {
    if (!latestItem?.body) return $tStore('announcements.default_desc')
    return renderGlanceSnippet(latestItem.body, previewImage ? 85 : 120)
  }

  let previewImage = $derived(getPreviewImage())
  let snippetHtml = $derived(getSnippetHtml())

  onMount(async () => {
    try {
      const payload = await getDeveloperAnnouncements()
      if (payload && Array.isArray(payload.items) && payload.items.length > 0) {
        latestItem = payload.items[0]
      }
    } catch {
      // Ignore background fetch error
    }
  })

  function handleOpen() {
    if (onClick) {
      onClick()
    } else if (typeof openOverlay === 'function') {
      openOverlay('notifications', { tab: 'announcements' })
    }
  }
</script>

<div
  class="announcement-glance-wrap"
  role="button"
  tabindex="0"
  onclick={handleOpen}
  onkeydown={(e) => e.key === 'Enter' && handleOpen()}
>
  <BentoCard variant="bento" class="announcement-glance-card">
    <div class="glance-top-row">
      <div class="glance-brand-group">
        <IconBadge icon={Megaphone} color="surface" size="sm" />
        <span class="glance-brand-name">{$tStore('announcements.title')}</span>
      </div>

      <div class="glance-actions-group">
        {#if hasUnread}
          <span class="glance-unread-pill">
            {$tStore('announcements.badge_new')}
          </span>
        {/if}
        <ChevronRight size={14} class="glance-nav-chevron" />
      </div>
    </div>

    <div class="glance-content-preview" class:has-image={!!previewImage}>
      <div class="glance-text-col">
        <h4 class="glance-title">
          {latestItem?.title || $tStore('announcements.default_title')}
        </h4>
        <p class="glance-message">
          <!-- eslint-disable-next-line svelte/no-at-html-tags -->
          {@html snippetHtml}
        </p>
      </div>

      {#if previewImage}
        <div class="glance-thumb-wrapper">
          <img
            src={previewImage}
            alt=""
            class="glance-thumb-image"
            onerror={(e) => {
              const target = e.currentTarget as HTMLImageElement
              if (target.parentElement)
                target.parentElement.style.display = 'none'
            }}
          />
        </div>
      {/if}
    </div>
  </BentoCard>
</div>

<style src="./styles/AnnouncementGlance.css"></style>
