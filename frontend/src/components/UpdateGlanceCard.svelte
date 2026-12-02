<!--
  @component UpdateGlanceCard
  @description Prompt card alerting the user when a new Vinta build is ready to install.
-->
<script lang="ts">
  import { RefreshCw, Info, ChevronRight } from 'lucide-svelte'
  import {
    updateInfoStore,
    updateLifecycleStatusStore,
    triggerApplyUpdate,
    triggerDownload,
    triggerResumeDownload,
    tStore
  } from '../store'
  import CirclePattern from './patterns/CirclePattern.svelte'
  import ActionCapsule from './ActionCapsule.svelte'

  let {
    onClick
  }: {
    onClick?: () => void
  } = $props()

  let isReady = $derived($updateLifecycleStatusStore === 'ready')
  let isPaused = $derived($updateLifecycleStatusStore === 'paused')
  let isBusy = $derived(
    $updateLifecycleStatusStore === 'downloading' ||
      $updateLifecycleStatusStore === 'verifying'
  )
  let downloadUrl = $derived(
    $updateInfoStore?.isPortable
      ? $updateInfoStore?.release?.portableUrl || ''
      : $updateInfoStore?.release?.installerUrl || ''
  )

  function handleCardClick() {
    if (onClick) onClick()
  }

  function handleDownload(e: MouseEvent) {
    e.stopPropagation()
    if (downloadUrl) {
      void triggerDownload(
        downloadUrl,
        $updateInfoStore?.release?.checksumsUrl || ''
      )
    } else if (onClick) {
      onClick()
    }
  }

  function handleResume(e: MouseEvent) {
    e.stopPropagation()
    void triggerResumeDownload()
  }

  function handleRestart(e: MouseEvent) {
    e.stopPropagation()
    triggerApplyUpdate()
  }
</script>

<!-- Shared Reusable Update Card with Atmospheric Bento Backdrop -->
<section
  class="update-glance-card {isReady ? 'ready' : 'available'}"
  role="button"
  tabindex="0"
  onclick={handleCardClick}
  onkeydown={(e) => e.key === 'Enter' && handleCardClick()}
>
  <div class="update-glance-pattern-wrap" aria-hidden="true">
    <CirclePattern align="right" rows={8} cols={18} />
  </div>

  <div class="update-glance-body">
    <div class="update-glance-icon">
      {#if isReady}
        <RefreshCw size={14} class="update-spin-icon" />
      {:else}
        <Info size={14} />
      {/if}
    </div>

    <div class="update-glance-text">
      <span class="update-glance-title">
        {isReady
          ? $tStore('update_alerts.card_ready_title')
          : `Vinta ${$updateInfoStore?.latestVersion || ''}`.trim()}
      </span>
      <span class="update-glance-sub">
        {#if isReady}
          {$tStore('update_alerts.card_ready_sub')}
        {:else if $updateLifecycleStatusStore === 'verifying'}
          {$tStore('update_alerts.card_verifying_sub')}
        {:else if $updateLifecycleStatusStore === 'downloading'}
          {$tStore('update_alerts.card_downloading_sub')}
        {:else if $updateLifecycleStatusStore === 'paused'}
          {$tStore('update_alerts.card_paused_sub')}
        {:else}
          {$tStore('update_alerts.card_available_sub')}
        {/if}
      </span>
    </div>

    <div class="update-glance-actions">
      {#if isReady}
        <ActionCapsule
          label={$tStore('update_alerts.restart_btn')}
          variant="frosted"
          onclick={handleRestart}
        />
      {:else if isPaused}
        <ActionCapsule
          label={$tStore('update_alerts.resume_btn')}
          variant="frosted"
          onclick={handleResume}
        />
      {:else if !isBusy && downloadUrl}
        <ActionCapsule
          label={$tStore('update_alerts.download_btn')}
          variant="frosted"
          onclick={handleDownload}
        />
      {:else}
        <ChevronRight size={16} class="update-glance-arrow" />
      {/if}
    </div>
  </div>
</section>

<style src="./styles/UpdateGlanceCard.css"></style>
