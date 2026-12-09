<script lang="ts">
  import { fly } from 'svelte/transition'
  import {
    Calendar,
    ChevronUp,
    Gamepad2,
    Globe,
    MessageCircle,
    MessageSquareDot,
    Play,
    Settings,
    Terminal
  } from 'lucide-svelte'
  import {
    autoPrivacyModeStore,
    notifMinimalStyleStore,
    privacyModeStore,
    screenShareDetectedStore,
    tStore
  } from '../../store'
  import type { NotificationItem } from '../Notification.svelte'
  import VintaNotifIconBadge, {
    isVintaSemanticIcon
  } from './VintaNotifIconBadge.svelte'
  import { islandTooltip } from '../../services/islandTooltip'

  interface DisplayBrand {
    name: string
    icon: string | null
    appIcon: string | null
    category?: string
    brandCategory?: string
  }

  interface Props {
    latest: NotificationItem
    brand: DisplayBrand
    activeCount: number
    canRenderImage: (url: string | null | undefined) => boolean
    isImageUrl: (val: string | null | undefined) => boolean
    markImageFailed: (url: string | null | undefined) => void
    foldMinimizedNotification?: (() => void) | undefined
  }

  let {
    latest,
    brand,
    activeCount,
    canRenderImage,
    isImageUrl,
    markImageFailed,
    foldMinimizedNotification
  }: Props = $props()

  let hidePreview = $derived(
    $notifMinimalStyleStore === 'icon_only' ||
      $privacyModeStore ||
      ($autoPrivacyModeStore && $screenShareDetectedStore)
  )
</script>

<div class="banner-view-container">
  {#key latest.id}
    <div class="banner-view" in:fly={{ y: -6, duration: 140 }}>
      <div class="icon-wrapper">
        <div class="banner-icon">
          {#if canRenderImage(brand.icon)}
            <img
              src={brand.icon}
              alt={brand.name}
              class="notif-img-icon"
              onerror={() => markImageFailed(brand.icon)}
            />
          {:else if brand.icon && !isImageUrl(brand.icon)}
            {#if isVintaSemanticIcon(brand.icon)}
              <VintaNotifIconBadge icon={brand.icon} size={14} />
            {:else}
              <span class="icon-text">{brand.icon}</span>
            {/if}
          {:else if canRenderImage(brand.appIcon)}
            <img
              src={brand.appIcon}
              alt={brand.name}
              class="notif-img-icon"
              onerror={() => markImageFailed(brand.appIcon)}
            />
          {:else if (brand.category || brand.brandCategory) === 'communication'}
            <MessageCircle size={18} color="var(--vinta-text-secondary)" />
          {:else if (brand.category || brand.brandCategory) === 'productivity'}
            <Calendar size={18} color="var(--vinta-text-secondary)" />
          {:else if (brand.category || brand.brandCategory) === 'gaming'}
            <Gamepad2 size={18} color="var(--vinta-text-secondary)" />
          {:else if (brand.category || brand.brandCategory) === 'media'}
            <Play size={18} color="var(--vinta-text-secondary)" />
          {:else if (brand.category || brand.brandCategory) === 'browser'}
            <Globe size={18} color="var(--vinta-text-secondary)" />
          {:else if (brand.category || brand.brandCategory) === 'system'}
            <Settings size={18} color="var(--vinta-text-secondary)" />
          {:else if (brand.category || brand.brandCategory) === 'dev'}
            <Terminal size={18} color="var(--vinta-text-secondary)" />
          {:else}
            <MessageSquareDot size={18} color="var(--vinta-text-secondary)" />
          {/if}
        </div>
        {#if canRenderImage(brand.appIcon) && brand.appIcon !== brand.icon}
          <img
            src={brand.appIcon}
            alt={brand.name}
            class="app-badge"
            onerror={() => markImageFailed(brand.appIcon)}
          />
        {/if}
      </div>
      <div class="banner-content">
        <span class="banner-app">{brand.name}</span>
        {#if hidePreview}
          <span class="banner-message">
            {activeCount > 1
              ? `${activeCount} ${$tStore('notification.page_title').toLowerCase()}`
              : $tStore('notification.privacy_hidden_preview')}
          </span>
        {:else}
          <span class="banner-title">{latest.title}</span>
          {#if latest.message}
            <span class="banner-message">{latest.message}</span>
          {/if}
        {/if}
      </div>
      {#if !hidePreview && canRenderImage(latest.heroImage) && latest.heroImage !== brand.icon && latest.heroImage !== brand.appIcon}
        <div class="banner-hero-thumb-wrapper">
          <img
            src={latest.heroImage}
            alt={latest.title}
            class="banner-hero-thumb"
            onerror={() => markImageFailed(latest.heroImage)}
          />
        </div>
      {/if}
      {#if foldMinimizedNotification}
        <button
          type="button"
          class="banner-fold-btn"
          onclick={(e) => {
            e.stopPropagation()
            foldMinimizedNotification()
          }}
          use:islandTooltip={{
            text: $tStore('notification.fold'),
            position: 'bottom'
          }}
          aria-label={$tStore('notification.fold')}
        >
          <ChevronUp size={16} />
        </button>
      {/if}
    </div>
  {/key}
</div>

<style src="../styles/notification/NotificationMinimalView.css"></style>
