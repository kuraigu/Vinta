<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 10, h: 10, r: 5 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 352, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  /**
   * @fileoverview Dedicated Screen Capture & Recording page for taking screenshots,
   * managing session captures, and toggling recording controls.
   */

  import { onDestroy } from 'svelte'
  import {
    Camera,
    Check,
    Copy,
    Crop,
    ExternalLink,
    FolderOpen,
    Mic,
    MicOff,
    Pause,
    Pin,
    PinOff,
    Play,
    Save,
    Settings,
    Square,
    Trash2,
    Video,
    X
  } from 'lucide-svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import DrawerPanel from '../components/DrawerPanel.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import SettingItem from '../components/settings/SettingItem.svelte'
  import SettingSectionHeader from '../components/settings/SettingSectionHeader.svelte'
  import SettingActionButton from '../components/settings/SettingActionButton.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import SegmentedControl from '../components/SegmentedControl.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    CopyCapturedScreenshot,
    OpenCapturedScreenshot,
    SaveCapturedScreenshot
  } from '../../bindings/Vinta/backend/app'
  import {
    captureHistoryStore,
    pinnedCaptureIdsStore,
    recordingStateStore,
    chooseCaptureSaveFolder,
    clearCaptureHistory,
    openScreenshotsFolder,
    removeCaptureHistoryItem,
    stopScreenRecording,
    togglePinCapture,
    toggleRecordingMicMute,
    toggleRecordingPause,
    toggleScreenRecording,
    triggerFullScreenshot,
    triggerRegionScreenshot,
    type CapturePreviewItem
  } from '../stores/captureStore'
  import {
    captureAutoCopyStore,
    captureAutoSaveStore,
    captureFullHotkeyStore,
    captureRegionHotkeyStore,
    captureRecordHotkeyStore,
    capturePreviewSecondsStore,
    captureRecordingMuteDefaultStore,
    captureRecordingShowPillStore,
    captureSaveDirStore,
    tStore
  } from '../store'

  let { expanded: _expanded = false }: { expanded?: boolean } = $props()

  let copiedId = $state<string | null>(null)
  let feedbackTimer: ReturnType<typeof setTimeout> | null = null
  let settingsOpen = $state(false)

  let recording = $derived($recordingStateStore)

  onDestroy(() => {
    if (feedbackTimer) {
      clearTimeout(feedbackTimer)
      feedbackTimer = null
    }
  })

  function formatElapsed(seconds: number): string {
    const mins = Math.floor(seconds / 60)
    const secs = seconds % 60
    return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`
  }

  async function handleCopy(item: CapturePreviewItem) {
    try {
      await CopyCapturedScreenshot(item.dataUrl)
      copiedId = item.id
      if (feedbackTimer) clearTimeout(feedbackTimer)
      feedbackTimer = setTimeout(() => {
        copiedId = null
      }, 1500)
    } catch {
      // Ignore clipboard write error
    }
  }

  async function handleSave(item: CapturePreviewItem) {
    try {
      const savedPath =
        item.savedPath ||
        (await SaveCapturedScreenshot(item.dataUrl, $captureSaveDirStore))
      if (!savedPath) return
      captureHistoryStore.update((prev) =>
        prev.map((x) => (x.id === item.id ? { ...x, savedPath } : x))
      )
    } catch {
      // Ignore save error
    }
  }

  async function handlePin(item: CapturePreviewItem) {
    try {
      await togglePinCapture(item)
    } catch {
      // Ignore pin error
    }
  }

  async function handleOpen(item: CapturePreviewItem) {
    try {
      await OpenCapturedScreenshot(
        item.dataUrl,
        item.savedPath || '',
        $captureSaveDirStore
      )
    } catch {
      // Ignore open error
    }
  }
</script>

<div
  class="capture-page"
  data-vinta="capture-page"
  role="region"
  aria-label={$tStore('capture.title')}
>
  <BentoCard variant="group">
      <div class="capture-toolbar no-swipe no-drag">
        <button
          type="button"
          class="capture-tool-btn"
          onclick={() => void triggerFullScreenshot()}
          use:islandTooltip={$tStore('capture.full_snip_desc')}
        >
          <span class="capture-tool-main">
            <Camera size={16} />
            <span>{$tStore('capture.full_snip')}</span>
          </span>
          {#if $captureFullHotkeyStore}
            <kbd class="capture-tool-shortcut">{$captureFullHotkeyStore}</kbd>
          {/if}
        </button>

        <button
          type="button"
          class="capture-tool-btn"
          onclick={() => void triggerRegionScreenshot()}
          use:islandTooltip={$tStore('capture.region_snip_desc')}
        >
          <span class="capture-tool-main">
            <Crop size={16} />
            <span>{$tStore('capture.region_snip')}</span>
          </span>
          {#if $captureRegionHotkeyStore}
            <kbd class="capture-tool-shortcut">{$captureRegionHotkeyStore}</kbd>
          {/if}
        </button>

        <button
          type="button"
          class="capture-tool-btn"
          class:is-recording={recording.active}
          aria-pressed={recording.active}
          onclick={() => void toggleScreenRecording()}
        >
          <span class="capture-tool-main">
            <Video size={16} />
            <span>
              {recording.active
                ? formatElapsed(recording.elapsedSeconds)
                : $tStore('capture.record')}
            </span>
          </span>
          {#if $captureRecordHotkeyStore}
            <kbd class="capture-tool-shortcut">{$captureRecordHotkeyStore}</kbd>
          {/if}
        </button>
      </div>
    </BentoCard>

  {#if recording.active}
    <div class="capture-page-rec-banner no-swipe no-drag">
      <div class="capture-page-rec-left">
        <span
          class="capture-page-rec-dot"
          class:is-paused={recording.paused}
          aria-hidden="true"
        ></span>
        <span class="capture-page-rec-label">{$tStore('capture.recording')}</span>
        <span class="capture-page-rec-timer">
          {formatElapsed(recording.elapsedSeconds)}
        </span>
      </div>
      <div class="capture-page-rec-actions">
        <button
          type="button"
          class="capture-mini-btn"
          onclick={() => void toggleRecordingPause()}
          aria-label={recording.paused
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
          class="capture-mini-btn"
          onclick={() => void toggleRecordingMicMute()}
          aria-label={recording.muted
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
          class="capture-mini-btn is-stop"
          onclick={() => void stopScreenRecording()}
          aria-label={$tStore('capture.stop')}
        >
          <Square size={12} fill="currentColor" />
        </button>
      </div>
    </div>
  {/if}

  <ScrollView class="capture-scroll-area" enableSwipe={false}>
    {#if $captureHistoryStore.length === 0}
      <EmptyState
        seamless={true}
        icon={Camera}
        title={$tStore('capture.empty_title')}
        description={$tStore('capture.empty_desc')}
      />
    {:else}
      <div class="capture-history-list no-swipe no-drag" role="list">
        {#each $captureHistoryStore as item (item.id)}
          {@const isCopied = copiedId === item.id}
          <div class="capture-history-card" role="listitem">
            <img
              src={item.dataUrl}
              alt={$tStore('capture.preview_alt')}
              class="capture-history-thumb"
              loading="lazy"
              decoding="async"
            />
            <div class="capture-history-meta">
              <span class="capture-history-dims">
                {item.width}x{item.height}
              </span>
              <div class="capture-history-actions">
                <button
                  type="button"
                  class="capture-mini-btn"
                  class:is-confirmed={isCopied}
                  onclick={() => void handleCopy(item)}
                  aria-label={$tStore('common.copy')}
                  use:islandTooltip={$tStore('common.copy')}
                >
                  {#if isCopied}
                    <Check size={14} />
                  {:else}
                    <Copy size={14} />
                  {/if}
                </button>
                <button
                  type="button"
                  class="capture-mini-btn"
                  class:is-confirmed={Boolean(item.savedPath)}
                  onclick={() => void handleSave(item)}
                  aria-label={$tStore('common.save')}
                  use:islandTooltip={$tStore('common.save')}
                >
                  {#if item.savedPath}
                    <Check size={14} />
                  {:else}
                    <Save size={14} />
                  {/if}
                </button>
                <button
                  type="button"
                  class="capture-mini-btn"
                  class:is-pinned={$pinnedCaptureIdsStore.has(item.id)}
                  aria-pressed={$pinnedCaptureIdsStore.has(item.id)}
                  onclick={() => void handlePin(item)}
                  aria-label={$pinnedCaptureIdsStore.has(item.id)
                    ? $tStore('capture.unpin')
                    : $tStore('capture.pin')}
                  use:islandTooltip={$pinnedCaptureIdsStore.has(item.id)
                    ? $tStore('capture.unpin')
                    : $tStore('capture.pin')}
                >
                  {#if $pinnedCaptureIdsStore.has(item.id)}
                    <PinOff size={14} />
                  {:else}
                    <Pin size={14} />
                  {/if}
                </button>
                <button
                  type="button"
                  class="capture-mini-btn"
                  onclick={() => void handleOpen(item)}
                  aria-label={$tStore('common.open')}
                  use:islandTooltip={$tStore('common.open')}
                >
                  <ExternalLink size={14} />
                </button>
                <button
                  type="button"
                  class="capture-mini-btn danger-btn"
                  onclick={() => removeCaptureHistoryItem(item.id)}
                  aria-label={$tStore('common.delete')}
                  use:islandTooltip={$tStore('common.delete')}
                >
                  <X size={14} />
                </button>
              </div>
            </div>
          </div>
        {/each}
      </div>
    {/if}
  </ScrollView>

  <PageHeader position="bottom" title={$tStore('capture.title')}>
    {#snippet actions()}
      <HeaderActionButton
        variant="ghost"
        tooltip={$tStore('capture.open_folder')}
        onclick={() => void openScreenshotsFolder()}
        ariaLabel={$tStore('capture.open_folder')}
      >
        <FolderOpen size={14} />
      </HeaderActionButton>

      {#if $captureHistoryStore.length > 0}
        <HeaderActionButton
          variant="ghost"
          state="danger"
          tooltip={$tStore('capture.clear_history')}
          onclick={clearCaptureHistory}
          ariaLabel={$tStore('capture.clear_history')}
        >
          <Trash2 size={14} />
        </HeaderActionButton>
      {/if}

      <HeaderActionButton
        variant="ghost"
        tooltip={$tStore('capture.tab_settings')}
        onclick={() => (settingsOpen = true)}
        ariaLabel={$tStore('capture.tab_settings')}
      >
        <Settings size={14} />
      </HeaderActionButton>
    {/snippet}
  </PageHeader>

  {#if settingsOpen}
    <DrawerPanel
      variant="overlay"
      title={$tStore('capture.tab_settings')}
      onClose={() => (settingsOpen = false)}
    >
      <ScrollView class="capture-scroll-area" enableSwipe={false}>
        <div class="capture-inline-settings no-swipe no-drag">
          <SettingSectionHeader
            title={$tStore('settings.capture_section_screenshots')}
          />
          <SettingItem
            label={$tStore('settings.capture_save_dir_label')}
            description={$captureSaveDirStore ||
              $tStore('settings.capture_save_dir_default')}
            icon={FolderOpen}
            isDefault={$captureSaveDirStore === captureSaveDirStore.defaultValue}
            onReset={() => captureSaveDirStore.reset()}
          >
            <SettingActionButton onclick={() => void chooseCaptureSaveFolder()}>
              <FolderOpen size={12} strokeWidth={2.2} />
              <span>{$tStore('settings.capture_choose_folder')}</span>
            </SettingActionButton>
          </SettingItem>

          <SettingItem
            label={$tStore('settings.modules_capture_autocopy_label')}
            description={$tStore('settings.modules_capture_autocopy_desc')}
            icon={Copy}
          >
            <ToggleSwitch
              bind:checked={$captureAutoCopyStore}
              ariaLabel={$tStore('settings.modules_capture_autocopy_label')}
            />
          </SettingItem>

          <SettingItem
            label={$tStore('settings.modules_capture_autosave_label')}
            description={$tStore('settings.modules_capture_autosave_desc')}
            icon={Save}
          >
            <ToggleSwitch
              bind:checked={$captureAutoSaveStore}
              ariaLabel={$tStore('settings.modules_capture_autosave_label')}
            />
          </SettingItem>

          <SettingItem
            label={$tStore('settings.modules_capture_duration_label')}
            description={$tStore('settings.modules_capture_duration_desc')}
            flexCol={true}
          >
            <SegmentedControl
              fullWidth={true}
              options={[
                { label: '5s', value: '5' },
                { label: '8s', value: '8' },
                { label: '12s', value: '12' }
              ]}
              value={String($capturePreviewSecondsStore)}
              onchange={(val) => ($capturePreviewSecondsStore = Number(val))}
            />
          </SettingItem>

          <SettingSectionHeader
            title={$tStore('settings.capture_section_recording')}
          />
          <SettingItem
            label={$tStore('settings.capture_rec_mute_default_label')}
            description={$tStore('settings.capture_rec_mute_default_desc')}
            icon={MicOff}
          >
            <ToggleSwitch
              bind:checked={$captureRecordingMuteDefaultStore}
              ariaLabel={$tStore('settings.capture_rec_mute_default_label')}
            />
          </SettingItem>

          <SettingItem
            label={$tStore('settings.capture_rec_show_pill_label')}
            description={$tStore('settings.capture_rec_show_pill_desc')}
            icon={Video}
          >
            <ToggleSwitch
              bind:checked={$captureRecordingShowPillStore}
              ariaLabel={$tStore('settings.capture_rec_show_pill_label')}
            />
          </SettingItem>
        </div>
      </ScrollView>
    </DrawerPanel>
  {/if}
</div>

<style src="./styles/CapturePage.css"></style>
