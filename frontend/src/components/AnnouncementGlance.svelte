<!--
  @component AnnouncementGlance
  @description Compact home card showing the latest announcement subject with a quick link
  to the Announcements tab, plus direct Bug Report and Feature Request buttons below it.
-->
<script lang="ts">
  import { onMount, getContext } from 'svelte'
  import { Bug, ChevronRight, Lightbulb, Megaphone, RefreshCw } from 'lucide-svelte'
  import BentoCard from './BentoCard.svelte'
  import IconBadge from './IconBadge.svelte'
  import SettingActionButton from './settings/SettingActionButton.svelte'
  import {
    getCachedAnnouncements,
    getDeveloperAnnouncements,
    announcementsUnreadStore,
    announcementsUnreadCountStore,
    announcementsFetchErrorStore,
    targetAnnouncementIdStore,
    extractFirstAnnouncementImage,
    formatRelativeAnnouncementDate,
    type AnnouncementItem
  } from '../services/announcementsService'
  import { tStore, type FeedbackOverlayKind, type OverlayPageId } from '../store'

  let {
    onClick
  }: {
    onClick?: () => void
  } = $props()

  const openOverlay =
    getContext<
      (
        overlay: OverlayPageId,
        options?: {
          tab?: 'notifications' | 'announcements' | 'releases'
          feedbackKind?: FeedbackOverlayKind
        }
      ) => void
    >('openOverlay')

  const initialCached = getCachedAnnouncements()
  let latestItem = $state<AnnouncementItem | null>(
    initialCached?.items?.[0] ?? null
  )
  let hasUnread = $derived($announcementsUnreadStore)
  let unreadCount = $derived($announcementsUnreadCountStore)
  let fetchError = $derived($announcementsFetchErrorStore)
  let isRetrying = $state(false)
  let previewFailed = $state(false)

  let previewImage = $derived(
    extractFirstAnnouncementImage(latestItem?.body)
  )
  let relativeTime = $derived(
    formatRelativeAnnouncementDate(latestItem?.publishedAt)
  )

  function resetPreviewState() {
    void previewImage
    previewFailed = false
  }
  $effect(resetPreviewState)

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

  async function handleRetry(e: MouseEvent) {
    e.stopPropagation()
    if (isRetrying) return
    isRetrying = true
    try {
      const payload = await getDeveloperAnnouncements(true)
      if (payload && Array.isArray(payload.items) && payload.items.length > 0) {
        latestItem = payload.items[0]
      }
    } finally {
      isRetrying = false
    }
  }

  function handleOpenAnnouncements() {
    targetAnnouncementIdStore.set(latestItem?.id ?? null)
    if (onClick) {
      onClick()
    } else if (typeof openOverlay === 'function') {
      openOverlay('notifications', { tab: 'announcements' })
    }
  }

  function handleOpenFeedback(kind: FeedbackOverlayKind) {
    openOverlay?.('feedback', { feedbackKind: kind })
  }
</script>

<div class="announcement-glance-wrap">
  <BentoCard variant="bento" class="announcement-glance-card">
    <div class="glance-top-row">
      <div class="glance-brand-group">
        <IconBadge icon={Megaphone} color="surface" size="sm" />
        <span class="glance-brand-name">{$tStore('announcements.title')}</span>
        {#if relativeTime}
          <span class="glance-relative-time">{relativeTime}</span>
        {/if}
      </div>

      {#if hasUnread}
        <span class="glance-unread-pill">
          {unreadCount > 1
            ? $tStore('announcements.badge_new_count', { count: unreadCount })
            : $tStore('announcements.badge_new')}
        </span>
      {/if}
    </div>

    {#if fetchError && !latestItem}
      <div class="glance-offline-row">
        <span class="glance-offline-text">
          {$tStore('announcements.offline_hint')}
        </span>
        <button
          type="button"
          class="glance-retry-btn"
          onclick={handleRetry}
          disabled={isRetrying}
        >
          <RefreshCw size={12} class={isRetrying ? 'is-spinning' : ''} />
          <span>{$tStore('announcements.retry')}</span>
        </button>
      </div>
    {:else}
      <button
        type="button"
        class="glance-subject-link"
        onclick={handleOpenAnnouncements}
      >
        <span class="glance-title">
          {latestItem?.title || $tStore('announcements.default_title')}
        </span>
        <ChevronRight size={14} class="glance-nav-chevron" />
      </button>

      {#if previewImage && !previewFailed}
        <button
          type="button"
          class="glance-preview-frame"
          onclick={handleOpenAnnouncements}
          aria-label={latestItem?.title || $tStore('announcements.title')}
        >
          <img
            src={previewImage}
            alt=""
            class="glance-preview-img"
            loading="lazy"
            decoding="async"
            onerror={() => (previewFailed = true)}
          />
        </button>
      {/if}
    {/if}

    <div class="glance-actions-row">
      <SettingActionButton
        onclick={() => handleOpenFeedback('bug')}
        fullWidth={true}
      >
        <Bug size={14} />
        <span>{$tStore('about.feedback_type_bug')}</span>
      </SettingActionButton>
      <SettingActionButton
        onclick={() => handleOpenFeedback('feature')}
        fullWidth={true}
      >
        <Lightbulb size={14} />
        <span>{$tStore('about.feedback_type_feature')}</span>
      </SettingActionButton>
    </div>
  </BentoCard>
</div>

<style src="./styles/AnnouncementGlance.css"></style>
