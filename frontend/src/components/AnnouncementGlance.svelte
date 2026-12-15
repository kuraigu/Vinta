<!--
  @component AnnouncementGlance
  @description Compact home card showing the latest announcement subject with a quick link
  to the Announcements tab, plus direct Bug Report and Feature Request buttons below it.
-->
<script lang="ts">
  import { onMount, getContext } from 'svelte'
  import { Bug, ChevronRight, Lightbulb, Megaphone } from 'lucide-svelte'
  import BentoCard from './BentoCard.svelte'
  import IconBadge from './IconBadge.svelte'
  import SettingActionButton from './settings/SettingActionButton.svelte'
  import {
    getCachedAnnouncements,
    getDeveloperAnnouncements,
    announcementsUnreadStore,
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

  function handleOpenAnnouncements() {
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
      </div>

      {#if hasUnread}
        <span class="glance-unread-pill">
          {$tStore('announcements.badge_new')}
        </span>
      {/if}
    </div>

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
