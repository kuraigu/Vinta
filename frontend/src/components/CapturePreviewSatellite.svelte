<!--
  @component CapturePreviewSatellite
  @description Floating preview shelf for captured screenshots and compact recording controls
  anchored below the Dynamic Island.
-->
<script lang="ts">
  import { onDestroy } from 'svelte'
  import {
    Check,
    Copy,
    ExternalLink,
    Mic,
    MicOff,
    Pause,
    Pin,
    PinOff,
    Play,
    Save,
    Square,
    X
  } from 'lucide-svelte'
  import SatelliteHost from './SatelliteHost.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    captureActiveTabStore,
    capturePreviewStore,
    pinnedCaptureIdsStore,
    recordingStateStore,
    copyActiveCapture,
    dismissCapturePreview,
    openActiveCapture,
    pauseCapturePreviewTimer,
    resumeCapturePreviewTimer,
    saveActiveCapture,
    stopScreenRecording,
    togglePinActiveCapture,
    toggleRecordingMicMute,
    toggleRecordingPause
  } from '../stores/captureStore'
  import {
    activePageIdStore,
    captureRecordingShowPillStore,
    tStore
  } from '../store'

  interface Props {
    active?: boolean
    expanded?: boolean
    onmouseenter?: () => void
    onmouseleave?: () => void
  }

  let {
    active = true,
    expanded = false,
    onmouseenter,
    onmouseleave
  }: Props = $props()

  let copiedState = $state(false)
  let savedState = $state(false)
  let feedbackTimer: ReturnType<typeof setTimeout> | null = null

  onDestroy(() => {
    if (feedbackTimer) {
      clearTimeout(feedbackTimer)
      feedbackTimer = null
    }
  })

  let preview = $derived($capturePreviewStore)
  let isPreviewPinned = $derived(
    Boolean(preview && $pinnedCaptureIdsStore.has(preview.id))
  )
  let recording = $derived($recordingStateStore)
  let isOnExpandedCaptureMain = $derived(
    expanded &&
      $activePageIdStore === 'capture' &&
      $captureActiveTabStore === 'captures'
  )
  let showRecPill = $derived(
    recording.active && $captureRecordingShowPillStore && !isOnExpandedCaptureMain
  )
  let isVisible = $derived(active && (Boolean(preview) || showRecPill))

  let satHeight = $derived.by(() => {
    if (preview && showRecPill) return 196
    if (preview) return 148
    if (showRecPill) return 44
    return 44
  })

  function formatElapsed(seconds: number): string {
    const mins = Math.floor(seconds / 60)
    const secs = seconds % 60
    return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
  }

  function handleMouseEnter() {
    pauseCapturePreviewTimer()
    onmouseenter?.()
  }

  function handleMouseLeave() {
    resumeCapturePreviewTimer()
    onmouseleave?.()
  }

  async function handleCopy() {
    try {
      const ok = await copyActiveCapture()
      if (!ok) return
      copiedState = true
      if (feedbackTimer) clearTimeout(feedbackTimer)
      feedbackTimer = setTimeout(() => {
        copiedState = false
      }, 1500)
    } catch {
      // Ignore clipboard write error
    }
  }

  async function handleSave() {
    try {
      const savedPath = await saveActiveCapture()
      if (!savedPath) return
      savedState = true
      if (feedbackTimer) clearTimeout(feedbackTimer)
      feedbackTimer = setTimeout(() => {
        savedState = false
      }, 1800)
    } catch {
      // Ignore save error
    }
  }
</script>

<SatelliteHost
  id="capture-preview"
  anchor="bottom"
  width={316}
  height={satHeight}
  radius={16}
  gap={10}
  active={isVisible}
  onmouseenter={handleMouseEnter}
  onmouseleave={handleMouseLeave}
>
  <div class="capture-satellite-shell" role="region" aria-label={$tStore('capture.title')}>
    {#if showRecPill}
      <div class="capture-recording-bar">
        <div class="capture-rec-status">
          <span
            class="capture-rec-dot"
            class:is-paused={recording.paused}
            aria-hidden="true"
          ></span>
          <span class="capture-rec-label">{$tStore('capture.recording')}</span>
          <span class="capture-rec-timer">
            {formatElapsed(recording.elapsedSeconds)}
          </span>
        </div>

        <div class="capture-rec-actions">
          <button
            type="button"
            class="capture-icon-btn"
            onclick={() => void toggleRecordingPause()}
            aria-label={recording.paused
              ? $tStore('common.resume')
              : $tStore('common.pause')}
            use:islandTooltip={recording.paused
              ? $tStore('common.resume')
              : $tStore('common.pause')}
          >
            {#if recording.paused}
              <Play size={14} />
            {:else}
              <Pause size={14} />
            {/if}
          </button>

          <button
            type="button"
            class="capture-icon-btn"
            class:is-muted={recording.muted}
            onclick={() => void toggleRecordingMicMute()}
            aria-label={recording.muted
              ? $tStore('capture.unmute_mic')
              : $tStore('capture.mute_mic')}
            use:islandTooltip={recording.muted
              ? $tStore('capture.unmute_mic')
              : $tStore('capture.mute_mic')}
          >
            {#if recording.muted}
              <MicOff size={14} />
            {:else}
              <Mic size={14} />
            {/if}
          </button>

          <button
            type="button"
            class="capture-icon-btn is-stop"
            onclick={() => void stopScreenRecording()}
            aria-label={$tStore('capture.stop')}
            use:islandTooltip={$tStore('capture.stop')}
          >
            <Square size={12} fill="currentColor" />
          </button>
        </div>
      </div>
    {/if}

    {#if preview}
      <div class="capture-preview-card">
        <div class="capture-thumb-wrap">
          <img
            src={preview.dataUrl}
            alt={$tStore('capture.preview_alt')}
            class="capture-thumb-img"
          />
        </div>

        <div class="capture-actions-col">
          <div class="capture-actions-grid">
            <button
              type="button"
              class="capture-action-pill"
              class:is-confirmed={copiedState}
              onclick={() => void handleCopy()}
            >
              {#if copiedState}
                <Check size={12} />
              {:else}
                <Copy size={12} />
              {/if}
              <span>{$tStore('common.copy')}</span>
            </button>

            <button
              type="button"
              class="capture-action-pill"
              class:is-confirmed={savedState || Boolean(preview.savedPath)}
              onclick={() => void handleSave()}
            >
              {#if savedState || preview.savedPath}
                <Check size={12} />
              {:else}
                <Save size={12} />
              {/if}
              <span>{$tStore('common.save')}</span>
            </button>

            <button
              type="button"
              class="capture-action-pill"
              class:is-pinned={isPreviewPinned}
              aria-pressed={isPreviewPinned}
              onclick={() => void togglePinActiveCapture()}
            >
              {#if isPreviewPinned}
                <PinOff size={12} />
                <span>{$tStore('capture.unpin')}</span>
              {:else}
                <Pin size={12} />
                <span>{$tStore('capture.pin')}</span>
              {/if}
            </button>

            <button
              type="button"
              class="capture-action-pill"
              onclick={() => void openActiveCapture()}
            >
              <ExternalLink size={12} />
              <span>{$tStore('common.open')}</span>
            </button>
          </div>

          <div class="capture-footer-row">
            <span class="capture-dims-meta">
              {preview.width} × {preview.height}
            </span>
            <button
              type="button"
              class="capture-dismiss-btn"
              onclick={dismissCapturePreview}
              aria-label={$tStore('common.close')}
              use:islandTooltip={$tStore('common.close')}
            >
              <X size={12} />
            </button>
          </div>
        </div>
      </div>
    {/if}
  </div>
</SatelliteHost>

<style src="./styles/CapturePreviewSatellite.css"></style>
