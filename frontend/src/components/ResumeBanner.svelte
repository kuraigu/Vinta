<!--
  @component ResumeBanner
  @description Compact, non-blocking floating pill rendered inside the expanded island
  when the user minimized from a page to an active minimal widget (e.g., Media or Timer).
-->
<script lang="ts">
  import { fly } from 'svelte/transition'
  import { cubicOut } from 'svelte/easing'
  import { ArrowLeft, X } from 'lucide-svelte'
  import { undoToastStore } from '../stores/undoToastStore'
  import { PAGE_META_BY_ID } from '../controllers/pageRegistry'
  import {
    animScaleStore,
    expandOnLastPageStore,
    resumeBannerEnabledStore,
    tStore
  } from '../store'

  interface Props {
    targetId: string | null
    onResume: () => void
    onDismiss: () => void
  }

  let { targetId, onResume, onDismiss }: Props = $props()

  let isPaused = $state(false)

  const targetMeta = $derived(
    targetId ? PAGE_META_BY_ID.get(targetId) : undefined
  )

  $effect(function resetPauseOnTargetChange() {
    void targetId
    isPaused = false
  })

  $effect(function autoDismissFallbackForReducedMotion() {
    if (
      !targetMeta ||
      $expandOnLastPageStore ||
      !$resumeBannerEnabledStore ||
      $undoToastStore ||
      isPaused
    ) {
      return
    }
    const reducedMotion =
      typeof window !== 'undefined' &&
      window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    if (!reducedMotion) {
      return
    }
    const timer = setTimeout(() => {
      onDismiss()
    }, 6000)
    return () => clearTimeout(timer)
  })
  function handleBannerKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.stopPropagation()
      onDismiss()
    }
  }
</script>

{#if targetMeta && !$expandOnLastPageStore && $resumeBannerEnabledStore && !$undoToastStore}
  {@const BannerIcon = targetMeta.icon}
  <div
    class="resume-banner-slot"
    out:fly={{
      y: -8,
      duration: Math.round(160 * $animScaleStore),
      easing: cubicOut
    }}
  >
    <div
      class="resume-banner"
      class:is-paused={isPaused}
      role="status"
      aria-live="polite"
      onkeydown={handleBannerKeydown}
      onmouseenter={() => {
        isPaused = true
      }}
      onmouseleave={() => {
        isPaused = false
      }}
      onfocusin={() => {
        isPaused = true
      }}
      onfocusout={() => {
        isPaused = false
      }}
    >
      <span class="resume-banner-icon-wrap" aria-hidden="true">
        <BannerIcon size={14} />
      </span>
      <span class="resume-banner-msg">{$tStore(targetMeta.labelKey)}</span>
      <button
        type="button"
        class="resume-banner-action"
        onclick={(e) => {
          e.stopPropagation()
          onResume()
        }}
      >
        <span class="resume-banner-action-arrow" aria-hidden="true">
          <ArrowLeft size={12} />
        </span>
        <span>{$tStore('dock.resume_return')}</span>
      </button>
      <button
        type="button"
        class="resume-banner-close"
        aria-label={$tStore('common.close')}
        onclick={(e) => {
          e.stopPropagation()
          onDismiss()
        }}
      >
        <X size={12} />
      </button>
      {#key targetId}
        <div
          class="resume-banner-progress"
          aria-hidden="true"
          onanimationend={(e) => {
            if (e.animationName.includes('vintaResumeCountdown')) {
              onDismiss()
            }
          }}
        ></div>
      {/key}
    </div>
  </div>
{/if}

<style src="./styles/ResumeBanner.css"></style>
