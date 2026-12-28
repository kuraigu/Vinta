<!--
  @component IslandBanner
  @description Non-blocking phone-style stacked banner deck rendered inside the expanded island.
  Only the front banner counts down; queued banners peek behind it and smoothly fan out on hover/focus.
-->
<script lang="ts">
  import { fly } from 'svelte/transition'
  import { cubicOut } from 'svelte/easing'
  import { ArrowLeft, X } from 'lucide-svelte'
  import { undoToastStore } from '../stores/undoToastStore'
  import { PAGE_META_BY_ID } from '../controllers/pageRegistry'
  import {
    bannerStore,
    compareBanners,
    dismissBanner,
    MAX_VISIBLE_BANNERS,
    DEFAULT_BANNER_DURATION_MS,
    type BannerItem
  } from '../stores/bannerStore'
  import {
    animScaleStore,
    effectiveLowSpecStore,
    expandOnLastPageStore,
    resumeBannerEnabledStore,
    tStore
  } from '../store'

  interface Props {
    targetId?: string | null
    onResume?: () => void
    onDismiss?: () => void
  }

  let { targetId = null, onResume, onDismiss }: Props = $props()

  let isStackHovered = $state(false)
  let hoverLeaveTimer: ReturnType<typeof setTimeout> | null = null
  let measuredHeights = $state<Record<string, number>>({})

  const STACK_PEEK_PX = 7
  const STACK_GAP_PX = 8
  const DEFAULT_CARD_HEIGHT = 40

  function handleStackEnter() {
    if (hoverLeaveTimer) {
      clearTimeout(hoverLeaveTimer)
      hoverLeaveTimer = null
    }
    isStackHovered = true
  }

  function handleStackLeave() {
    if (hoverLeaveTimer) {
      clearTimeout(hoverLeaveTimer)
    }
    hoverLeaveTimer = setTimeout(() => {
      hoverLeaveTimer = null
      isStackHovered = false
    }, 120)
  }

  const targetMeta = $derived(
    targetId ? PAGE_META_BY_ID.get(targetId) : undefined
  )

  const resumeItem = $derived.by<BannerItem | null>(() => {
    if (
      !targetMeta ||
      $expandOnLastPageStore ||
      !$resumeBannerEnabledStore ||
      !onResume ||
      !onDismiss
    ) {
      return null
    }
    return {
      id: `resume:${targetMeta.id}`,
      variant: 'resume',
      message: $tStore(targetMeta.labelKey),
      icon: targetMeta.icon,
      actionLabel: $tStore('dock.resume_return'),
      actionIcon: ArrowLeft,
      onAction: onResume,
      durationMs: DEFAULT_BANNER_DURATION_MS,
      createdAt: 0
    }
  })

  const visibleBanners = $derived.by<BannerItem[]>(() => {
    const storeItems = $bannerStore.filter((b) => b.variant !== 'resume')
    const combined = resumeItem ? [...storeItems, resumeItem] : storeItems
    const sorted = [...combined].sort(compareBanners)
    if (sorted.length <= MAX_VISIBLE_BANNERS) {
      return sorted
    }
    return sorted.slice(0, MAX_VISIBLE_BANNERS)
  })

  const isFanned = $derived(isStackHovered && visibleBanners.length > 1)

  const frontHeight = $derived.by(() => {
    const front = visibleBanners[0]
    if (!front) return DEFAULT_CARD_HEIGHT
    return measuredHeights[`${front.id}:${front.createdAt}`] ?? DEFAULT_CARD_HEIGHT
  })

  const expandedOffsets = $derived.by<number[]>(() => {
    const offsets: number[] = []
    let y = 0
    for (const item of visibleBanners) {
      offsets.push(y)
      const h =
        measuredHeights[`${item.id}:${item.createdAt}`] ?? DEFAULT_CARD_HEIGHT
      y += h + STACK_GAP_PX
    }
    return offsets
  })

  function measureHeight(node: HTMLElement, key: string) {
    const update = () => {
      const h = node.offsetHeight
      if (h > 0 && measuredHeights[key] !== h) {
        measuredHeights = { ...measuredHeights, [key]: h }
      }
    }
    update()
    const ro =
      typeof ResizeObserver !== 'undefined' ? new ResizeObserver(update) : null
    ro?.observe(node)
    return {
      update(nextKey: string) {
        key = nextKey
        update()
      },
      destroy() {
        ro?.disconnect()
      }
    }
  }

  function handleDismissItem(item: BannerItem) {
    if (item.variant === 'resume') {
      onDismiss?.()
      return
    }
    dismissBanner(item.id)
  }

  function handleStackFocusOut(e: FocusEvent) {
    const current = e.currentTarget as HTMLElement | null
    const next = e.relatedTarget as Node | null
    if (current && next && current.contains(next)) {
      return
    }
    handleStackLeave()
  }

  $effect(function cleanupHoverLeaveTimer() {
    return () => {
      if (hoverLeaveTimer) {
        clearTimeout(hoverLeaveTimer)
        hoverLeaveTimer = null
      }
    }
  })

  $effect(function pruneMeasuredHeights() {
    const activeKeys = new Set(
      visibleBanners.map((b) => `${b.id}:${b.createdAt}`)
    )
    const keys = Object.keys(measuredHeights)
    if (keys.some((k) => !activeKeys.has(k))) {
      const next: Record<string, number> = {}
      for (const k of keys) {
        if (activeKeys.has(k)) next[k] = measuredHeights[k]
      }
      measuredHeights = next
    }
  })

  $effect(function resetHoverWhenEmpty() {
    if (visibleBanners.length === 0) {
      isStackHovered = false
    }
  })

  $effect(function autoDismissFallbackWithoutAnimation() {
    const frontItem = visibleBanners[0]
    if (!frontItem || $undoToastStore || isStackHovered) {
      return
    }
    const reducedMotion =
      typeof window !== 'undefined' &&
      window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    const animationDisabled =
      reducedMotion || $effectiveLowSpecStore || $animScaleStore <= 0
    if (!animationDisabled) {
      return
    }

    const delay = frontItem.durationMs ?? DEFAULT_BANNER_DURATION_MS
    const timer = setTimeout(() => {
      handleDismissItem(frontItem)
    }, delay)

    return () => clearTimeout(timer)
  })

  function handleBannerKeydown(e: KeyboardEvent, item: BannerItem) {
    if (e.key === 'Escape') {
      e.stopPropagation()
      handleDismissItem(item)
    }
  }
</script>

{#if visibleBanners.length > 0 && !$undoToastStore}
  <div
    class="resume-banner-slot"
    class:is-fanned={isFanned}
    role="region"
    aria-label={$tStore('notifications.title')}
    out:fly={{
      y: -8,
      duration: Math.round(160 * $animScaleStore),
      easing: cubicOut
    }}
    onmouseenter={handleStackEnter}
    onmouseleave={handleStackLeave}
    onfocusin={handleStackEnter}
    onfocusout={handleStackFocusOut}
  >
    <div class="resume-banner-deck">
      {#each visibleBanners as item, index (`${item.id}:${item.createdAt}`)}
        {@const itemKey = `${item.id}:${item.createdAt}`}
        {@const BannerIcon = item.icon}
        {@const ActionIcon = item.actionIcon}
        {@const isFront = index === 0}
        {@const isStacked = !isFront && !isFanned}
        {@const isPaused = !isFront || isStackHovered}
        {@const cardY = isFanned
          ? (expandedOffsets[index] ?? 0)
          : -index * STACK_PEEK_PX}
        {@const cardScale = isFanned ? 1 : Math.max(0.86, 1 - index * 0.045)}
        {@const cardOpacity = isFanned ? 1 : Math.max(0.8, 1 - index * 0.07)}
        <div
          use:measureHeight={itemKey}
          class="resume-banner variant-{item.variant}"
          class:is-front={isFront}
          class:is-stacked={isStacked}
          class:is-paused={isPaused}
          style="
            z-index: {MAX_VISIBLE_BANNERS - index};
            transform: translateY({cardY}px) scale({cardScale});
            opacity: {cardOpacity};
            {isStacked ? `height: ${frontHeight}px;` : ''}
          "
          role="status"
          aria-live={isFront ? 'polite' : 'off'}
          onkeydown={(e) => handleBannerKeydown(e, item)}
        >
          {#if BannerIcon}
            <span class="resume-banner-icon-wrap" aria-hidden="true">
              <BannerIcon size={14} />
            </span>
          {/if}
          <span class="resume-banner-msg">{item.message}</span>
          {#if item.actionLabel && item.onAction}
            <button
              type="button"
              class="resume-banner-action"
              onclick={(e) => {
                e.stopPropagation()
                item.onAction?.()
              }}
            >
              {#if ActionIcon}
                <span class="resume-banner-action-arrow" aria-hidden="true">
                  <ActionIcon size={12} />
                </span>
              {/if}
              <span>{item.actionLabel}</span>
            </button>
          {/if}
          <button
            type="button"
            class="resume-banner-close"
            aria-label={$tStore('common.close')}
            onclick={(e) => {
              e.stopPropagation()
              handleDismissItem(item)
            }}
          >
            <X size={12} />
          </button>
          {#if isFront}
            {#key itemKey}
              <div
                class="resume-banner-progress"
                aria-hidden="true"
                onanimationend={(e) => {
                  if (e.animationName.includes('vintaResumeCountdown')) {
                    handleDismissItem(item)
                  }
                }}
              ></div>
            {/key}
          {/if}
        </div>
      {/each}
    </div>
  </div>
{/if}

<style src="./styles/IslandBanner.css"></style>
