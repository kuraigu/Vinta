<!--
  @component ResumeBanner
  @description Compact, non-blocking floating pill rendered inside the expanded island
  when the user minimized from WebAppPage to an active minimal widget (e.g., Media or Timer).
-->
<script lang="ts">
  import { fly } from 'svelte/transition'
  import { cubicOut } from 'svelte/easing'
  import { ArrowLeft, Globe, X } from 'lucide-svelte'
  import { undoToastStore } from '../stores/undoToastStore'
  import { animScaleStore, tStore } from '../store'

  interface Props {
    targetId: string | null
    onResume: () => void
    onDismiss: () => void
  }

  let { targetId, onResume, onDismiss }: Props = $props()

  let isPaused = $state(false)

  $effect(function autoDismissResumeBanner() {
    if (targetId !== 'webapps' || $undoToastStore || isPaused) {
      return
    }
    const timer = setTimeout(() => {
      onDismiss()
    }, 6000)
    return () => clearTimeout(timer)
  })
</script>

{#if targetId === 'webapps' && !$undoToastStore}
  <div
    class="resume-banner"
    role="status"
    aria-live="polite"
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
    transition:fly={{
      y: 12,
      duration: Math.round(180 * $animScaleStore),
      easing: cubicOut
    }}
  >
    <Globe size={14} class="resume-banner-icon" />
    <span class="resume-banner-msg">{$tStore('dock.webapps')}</span>
    <button
      type="button"
      class="resume-banner-action"
      onclick={(e) => {
        e.stopPropagation()
        onResume()
      }}
    >
      <ArrowLeft size={12} />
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
  </div>
{/if}

<style src="./styles/ResumeBanner.css"></style>
