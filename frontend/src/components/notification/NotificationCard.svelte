<script lang="ts">
  import { getContext } from 'svelte'
  import { Events } from '$lib/events'
  import {
    ArrowUpRight,
    BellOff,
    Calendar,
    ChevronDown,
    Gamepad2,
    Globe,
    MessageCircle,
    MessageSquareDot,
    Play,
    Settings,
    Terminal,
    X
  } from 'lucide-svelte'
  import {
    FocusNotificationApp,
    FocusWindow
  } from '../../../bindings/Vinta/backend/app.js'
  import { tStore } from '../../store'
  import type { NotificationItem } from '../Notification.svelte'
  import VintaNotifIconBadge, {
    isVintaSemanticIcon
  } from './VintaNotifIconBadge.svelte'
  import { targetAnnouncementIdStore } from '../../services/announcementsService'
  import { islandTooltip } from '../../services/islandTooltip'
  import { swipe } from '../../utils/useSwipe'

  const openOverlay = getContext<
    | ((
        overlay: 'notifications' | 'apps' | null,
        opts?: { tab?: 'notifications' | 'announcements' | 'releases' }
      ) => void)
    | undefined
  >('openOverlay')

  interface DisplayBrand {
    name: string
    icon: string | null
    appIcon: string | null
    category?: string
    brandCategory?: string
  }

  interface Props {
    notif: NotificationItem
    brandName: string
    nested: boolean
    displayBrand: DisplayBrand
    isExpanded: boolean
    canOpen: boolean
    isGroupExpanded: boolean
    dragOffset: number | undefined
    onDragMove: (x: number) => void
    onDragEnd: () => void
    onDismiss: (id: number) => void
    onMuteApp?: (notif: NotificationItem) => void
    onToggleExpand: (id: number) => void
    onToggleGroupExpand: (brandName: string) => void
    canRenderImage: (url: string | null | undefined) => boolean
    isImageUrl: (val: string | null | undefined) => boolean
    isGenericAppLogo: (notif: NotificationItem) => boolean
    markImageFailed: (url: string | null | undefined) => void
    getRelativeTime: (ts: number, t: (k: string, p?: any) => string) => string
  }

  let {
    notif,
    brandName,
    nested,
    displayBrand,
    isExpanded,
    canOpen,
    isGroupExpanded,
    dragOffset,
    onDragMove,
    onDragEnd,
    onDismiss,
    onMuteApp,
    onToggleExpand,
    onToggleGroupExpand,
    canRenderImage,
    isImageUrl,
    isGenericAppLogo,
    markImageFailed,
    getRelativeTime
  }: Props = $props()

  let iconUrl = $derived(displayBrand.icon)
  let hasCustomIcon = $derived(Boolean(iconUrl && !isGenericAppLogo(notif)))
  let isAvatarIcon = $derived.by(() => {
    if (!hasCustomIcon || !iconUrl) return false
    const lowerUrl = iconUrl.toLowerCase()
    if (
      lowerUrl.includes('/avatars/') ||
      lowerUrl.includes('/avatar/') ||
      lowerUrl.includes('avatar') ||
      lowerUrl.includes('profile')
    ) {
      return true
    }
    const app = `${notif.appName || ''} ${notif.aumid || ''}`.toLowerCase()
    const cat = (
      displayBrand.category ||
      displayBrand.brandCategory ||
      ''
    ).toLowerCase()
    return (
      cat === 'communication' ||
      /discord|slack|teams|telegram|whatsapp|messenger|signal|skype|guilded|mail|outlook|thunderbird/.test(
        app
      )
    )
  })
  let iconDims = $state<{ url: string; isSmallIcon: boolean } | null>(null)
  let isSmallLeftIcon = $derived(
    hasCustomIcon &&
      !isAvatarIcon &&
      (!iconDims || iconDims.url !== iconUrl || iconDims.isSmallIcon)
  )
  let isLargeNonAvatarIcon = $derived(
    hasCustomIcon &&
      !isAvatarIcon &&
      iconDims?.url === iconUrl &&
      !iconDims.isSmallIcon
  )
  let displayHeroImage = $derived.by(() => {
    if (
      canRenderImage(notif.heroImage) &&
      notif.heroImage !== notif.icon &&
      notif.heroImage !== displayBrand.icon &&
      notif.heroImage !== displayBrand.appIcon
    ) {
      return notif.heroImage
    }
    if (isLargeNonAvatarIcon && canRenderImage(iconUrl)) {
      return iconUrl
    }
    return null
  })

  function handleIconLoad(e: Event) {
    if (!iconUrl || isAvatarIcon) return
    const img = e.currentTarget as HTMLImageElement
    const w = img.naturalWidth
    const h = img.naturalHeight
    const ratio = w > 0 && h > 0 ? w / h : 1
    iconDims = { url: iconUrl, isSmallIcon: ratio >= 0.75 && ratio <= 1.33 }
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  class="notif-item"
  class:nested
  class:is-expanded={isExpanded}
  class:can-open={isExpanded && canOpen}
  class:is-swiping={dragOffset !== undefined}
  style="transform: translateX({dragOffset || 0}px); opacity: {dragOffset !==
  undefined
    ? Math.max(0.2, 1 - Math.abs(dragOffset || 0) / 220)
    : 1}; transition: {dragOffset !== undefined
    ? 'none'
    : 'transform 0.25s cubic-bezier(0.16, 1, 0.3, 1), opacity 0.2s ease'};"
  use:swipe={{
    axis: 'x',
    enableSwipe: true,
    threshold: 45,
    ignoreSelector:
      '.notif-actions, .expand-indicator, .expand-indicator-btn, input, textarea, .no-swipe',
    onDragMove: (offset) => onDragMove(offset.x),
    onDragEnd,
    onSwipeRight: () => onDismiss(notif.id),
    onSwipeLeft: () => onDismiss(notif.id)
  }}
  onclick={(e) => {
    if (nested && !isGroupExpanded) {
      e.stopPropagation()
      onToggleGroupExpand(brandName)
    } else {
      e.stopPropagation()
      onToggleExpand(notif.id)
    }
  }}
>
  {#snippet timeAndDismiss()}
    <div class="time-and-dismiss">
      <span class="notif-item-time">
        {getRelativeTime(notif.timestamp, $tStore)}
      </span>
      <div class="notif-actions">
        {#if !nested && onMuteApp}
          <button
            type="button"
            class="expand-indicator-btn"
            onclick={(e) => {
              e.stopPropagation()
              onMuteApp(notif)
            }}
            use:islandTooltip={$tStore('notification.mute_app', {
              app: brandName || notif.appName
            })}
            aria-label={$tStore('notification.mute_app', {
              app: brandName || notif.appName
            })}
          >
            <BellOff size={14} />
          </button>
        {/if}
        <button
          type="button"
          class="expand-indicator-btn"
          class:is-expanded={isExpanded}
          onclick={(e) => {
            e.stopPropagation()
            onToggleExpand(notif.id)
          }}
          use:islandTooltip={isExpanded
            ? $tStore('notification.collapse_item')
            : $tStore('notification.expand_item')}
          aria-label={isExpanded
            ? $tStore('notification.collapse_item')
            : $tStore('notification.expand_item')}
        >
          <ChevronDown size={14} />
        </button>
        <button
          type="button"
          class="dismiss-item-btn"
          onclick={(e) => {
            e.stopPropagation()
            onDismiss(notif.id)
          }}
          aria-label={$tStore('notification.dismiss_tooltip')}
        >
          <X size={14} />
        </button>
      </div>
    </div>
  {/snippet}

  {#if !nested}
    <div class="notif-item-header">
      <div class="notif-item-app-group">
        {#if canRenderImage(displayBrand.appIcon)}
          <img
            src={displayBrand.appIcon}
            alt={brandName}
            class="notif-header-app-icon"
            onerror={() => markImageFailed(displayBrand.appIcon)}
          />
        {/if}
        <span class="notif-item-app">{brandName}</span>
      </div>
      {@render timeAndDismiss()}
    </div>
  {/if}

  <div class="notif-item-layout">
    {#if isAvatarIcon || isSmallLeftIcon}
      <div class="notif-item-avatar-col">
        <div class="icon-wrapper">
          <div class={isAvatarIcon ? 'notif-avatar-icon' : 'notif-media-thumb'}>
            {#if canRenderImage(iconUrl)}
              <img
                src={iconUrl}
                alt={displayBrand.name}
                class="notif-img-icon"
                onload={handleIconLoad}
                onerror={() => markImageFailed(iconUrl)}
              />
            {:else if iconUrl && !isImageUrl(iconUrl)}
              {#if isVintaSemanticIcon(iconUrl)}
                <VintaNotifIconBadge icon={iconUrl} size={18} />
              {:else}
                <span class="icon-text">{iconUrl}</span>
              {/if}
            {:else if canRenderImage(displayBrand.appIcon)}
              <img
                src={displayBrand.appIcon}
                alt={displayBrand.name}
                class="notif-img-icon"
                onerror={() => markImageFailed(displayBrand.appIcon)}
              />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'communication'}
              <MessageCircle size={16} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'productivity'}
              <Calendar size={16} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'gaming'}
              <Gamepad2 size={16} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'media'}
              <Play size={16} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'browser'}
              <Globe size={16} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'system'}
              <Settings size={16} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'dev'}
              <Terminal size={16} color="var(--vinta-text-secondary)" />
            {:else}
              <MessageSquareDot size={16} color="var(--vinta-text-secondary)" />
            {/if}
          </div>
        </div>
      </div>
    {/if}

    <div class="notif-item-content-col">
      <div class="notif-item-body">
        <div class="notif-item-title-row">
          <span class="notif-item-title" class:is-expanded={isExpanded}>
            {notif.title}
          </span>
          {#if nested}
            {@render timeAndDismiss()}
          {/if}
        </div>
        {#if notif.message}
          <p
            class="notif-item-message"
            class:is-expanded={isExpanded}
            class:is-visible={nested || isExpanded}
          >
            {notif.message}
          </p>
        {/if}
        {#if displayHeroImage && (!nested || isExpanded)}
          <div class="hero-image-wrapper" class:is-compact={!isExpanded}>
            <img
              src={displayHeroImage}
              alt={notif.title}
              class="hero-image"
              onerror={() => markImageFailed(displayHeroImage)}
            />
          </div>
        {/if}
        {#if isExpanded && canOpen}
          <div class="notif-item-actions-row">
            <button
              type="button"
              class="open-app-btn"
              onclick={(e) => {
                e.stopPropagation()
                if (notif.announcementId) {
                  targetAnnouncementIdStore.set(notif.announcementId)
                  openOverlay?.('notifications', { tab: 'announcements' })
                  return
                }
                if (notif.isUpdate) {
                  Events.Emit('vinta:navigate-settings', {
                    tab: 'updates'
                  })
                  return
                }
                FocusNotificationApp(notif.appName ?? '', notif.aumid ?? '')
                FocusWindow()
              }}
              use:islandTooltip={notif.announcementId
                ? $tStore('announcements.view_announcement')
                : notif.isUpdate
                  ? $tStore('notification.view_update_details')
                  : $tStore('notification.open_in_app', {
                      app: notif.appName || brandName
                    })}
            >
              <ArrowUpRight size={12} />
              <span>
                {notif.announcementId
                  ? $tStore('announcements.view_announcement')
                  : notif.isUpdate
                    ? $tStore('notification.view_update')
                    : $tStore('common.open')}
              </span>
            </button>
          </div>
        {/if}
      </div>
    </div>
  </div>
</div>

<style src="../styles/notification/NotificationCard.css"></style>
