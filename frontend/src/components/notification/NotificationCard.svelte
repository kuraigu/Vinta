<script lang="ts">
  import { Events } from '$lib/events'
  import {
    ArrowUpRight,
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
  import { islandTooltip } from '../../services/islandTooltip'
  import { swipe } from '../../utils/useSwipe'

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
    onToggleExpand,
    onToggleGroupExpand,
    canRenderImage,
    isImageUrl,
    isGenericAppLogo,
    markImageFailed,
    getRelativeTime
  }: Props = $props()

  let iconUrl = $derived(displayBrand.icon)
  let isAvatarIcon = $derived(Boolean(iconUrl && !isGenericAppLogo(notif)))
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
      <span class="notif-item-time"
        >{getRelativeTime(notif.timestamp, $tStore)}</span
      >
      <div class="notif-actions">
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
        {#if canRenderImage(displayBrand.appIcon) && displayBrand.appIcon !== iconUrl}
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

  {#if nested}
    <div class="nested-time-and-dismiss">
      {@render timeAndDismiss()}
    </div>
  {/if}

  <div class="notif-item-layout">
    {#if !nested || isAvatarIcon}
      <div class="notif-item-avatar-col">
        <div class="icon-wrapper">
          <div class="notif-avatar-icon">
            {#if canRenderImage(iconUrl)}
              <img
                src={iconUrl}
                alt={displayBrand.name}
                class="notif-img-icon"
                onerror={() => markImageFailed(iconUrl)}
              />
            {:else if canRenderImage(displayBrand.appIcon)}
              <img
                src={displayBrand.appIcon}
                alt={displayBrand.name}
                class="notif-img-icon"
                onerror={() => markImageFailed(displayBrand.appIcon)}
              />
            {:else if iconUrl && !isImageUrl(iconUrl)}
              <span class="icon-text">{iconUrl}</span>
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'communication'}
              <MessageCircle size={24} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'productivity'}
              <Calendar size={24} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'gaming'}
              <Gamepad2 size={24} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'media'}
              <Play size={24} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'browser'}
              <Globe size={24} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'system'}
              <Settings size={24} color="var(--vinta-text-secondary)" />
            {:else if (displayBrand.category || displayBrand.brandCategory) === 'dev'}
              <Terminal size={24} color="var(--vinta-text-secondary)" />
            {:else}
              <MessageSquareDot size={24} color="var(--vinta-text-secondary)" />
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
        {#if canRenderImage(notif.heroImage) && notif.heroImage !== notif.icon && notif.heroImage !== displayBrand.icon && notif.heroImage !== displayBrand.appIcon && (!nested || isExpanded)}
          <div class="hero-image-wrapper">
            <img
              src={notif.heroImage}
              alt={notif.title}
              class="hero-image"
              onerror={() => markImageFailed(notif.heroImage)}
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
                if (notif.isUpdate) {
                  Events.Emit('vinta:navigate-settings', {
                    tab: 'updates'
                  })
                  return
                }
                FocusNotificationApp(notif.appName ?? '', notif.aumid ?? '')
                FocusWindow()
              }}
              use:islandTooltip={notif.isUpdate
                ? $tStore('notification.view_update_details')
                : $tStore('notification.open_in_app', {
                    app: notif.appName || brandName
                  })}
            >
              <ArrowUpRight size={12} />
              <span
                >{notif.isUpdate
                  ? $tStore('notification.view_update')
                  : $tStore('notification.open')}</span
              >
            </button>
          </div>
        {/if}
      </div>
    </div>
  </div>
</div>

<style src="../styles/notification/NotificationCard.css"></style>
