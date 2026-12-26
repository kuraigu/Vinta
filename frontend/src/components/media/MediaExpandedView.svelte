<script lang="ts">
  import {
    AlignLeft,
    ListMusic,
    Pin,
    Repeat,
    Repeat1,
    Shuffle,
    SlidersHorizontal,
    Speaker,
    Volume1,
    Volume2,
    VolumeX
  } from 'lucide-svelte'
  import { SelectMediaSession } from '../../../bindings/Vinta/backend/app.js'
  import {
    audioPeakStore,
    lyricsEnabledStore,
    pinnedMediaSourceStore,
    tStore,
    type MediaData
  } from '../../store'
  import {
    audioEndpointsStore,
    refreshAudioEndpoints,
    switchDefaultEndpoint
  } from '../../stores/audioMixer'
  import { islandTooltip } from '../../services/islandTooltip'
  import AudioMixerDrawer from '../AudioMixerDrawer.svelte'
  import LyricsDrawer from './LyricsDrawer.svelte'
  import {
    getActiveWordIndex,
    getActiveWordIndexFromTimestamps,
    getLyricTokens,
    type LyricWord,
    type LyricsResult
  } from '../../services/lyricsService'
  import Clock from '../Clock.svelte'
  import DynamicEqualizer from '../DynamicEqualizer.svelte'
  import MediaSourcesDrawer from '../MediaSourcesDrawer.svelte'
  import { formatTime } from './mediaHelpers'

  interface Props {
    media: MediaData
    displayAlbumArt: string | undefined
    imgLoadFailed: boolean
    isArtUpscaled: boolean
    cardTintColor: string
    trackTexture: { background: string; border?: string }
    appBrand: { name: string; icon?: string }
    isSessionMenuOpen: boolean
    isAudioMixerOpen: boolean
    isLyricsOpen: boolean
    lyricsResult: LyricsResult
    isLyricsLoading: boolean
    lyricsOffsetMs: number
    currentLyricLine?: string
    currentLyricWords?: LyricWord[]
    lyricStartMs?: number
    lyricEndMs?: number
    onRefreshLyrics: () => void
    isExpandedArtistOverflowing: boolean
    expandedArtistDuration: number
    expandedArtistNode: HTMLElement | null
    isExpandedTitleOverflowing: boolean
    expandedTitleDuration: number
    expandedTitleNode: HTMLElement | null
    currentVol: number
    currentPos: number
    progressPercent: number
    isDraggingSeek: boolean
    isScrubHovering: boolean
    seekVal: number
    scrubHoverPercent: number
    scrubHoverTimeMs: number
    onImgError: () => void
    onControl: (action: string, e: MouseEvent) => void
    onTogglePinSource: (e: MouseEvent) => void
    onToggleSessionMenu: (e: MouseEvent) => void
    onToggleAudioMixer: (e: MouseEvent) => void
    onToggleLyrics: (e: MouseEvent) => void
    onSeekToMs: (timeMs: number) => void
    onVolPointerDown: () => void
    onVolPointerUp: () => void
    onVolInput: (e: Event) => void
    onVolChange: (e: Event) => void
    onScrubPointerMove: (e: PointerEvent) => void
    onScrubPointerLeave: () => void
    onSeekStart: () => void
    onSeekInput: (e: Event) => void
    onSeekCommit: (e: Event) => void
    onFocusApp: (e: MouseEvent) => void
  }

  let {
    media,
    displayAlbumArt,
    imgLoadFailed,
    isArtUpscaled,
    cardTintColor,
    trackTexture,
    appBrand,
    isSessionMenuOpen = $bindable(false),
    isAudioMixerOpen = $bindable(false),
    isLyricsOpen = $bindable(false),
    lyricsResult,
    isLyricsLoading,
    lyricsOffsetMs,
    currentLyricLine = '',
    currentLyricWords,
    lyricStartMs = 0,
    lyricEndMs = 0,
    onRefreshLyrics,
    isExpandedArtistOverflowing,
    expandedArtistDuration,
    expandedArtistNode = $bindable(null),
    isExpandedTitleOverflowing,
    expandedTitleDuration,
    expandedTitleNode = $bindable(null),
    currentVol,
    currentPos,
    progressPercent,
    isDraggingSeek,
    isScrubHovering,
    seekVal,
    scrubHoverPercent,
    scrubHoverTimeMs,
    onImgError,
    onControl,
    onTogglePinSource,
    onToggleSessionMenu,
    onToggleAudioMixer,
    onToggleLyrics,
    onSeekToMs,
    onVolPointerDown,
    onVolPointerUp,
    onVolInput,
    onVolChange,
    onScrubPointerMove,
    onScrubPointerLeave,
    onSeekStart,
    onSeekInput,
    onSeekCommit,
    onFocusApp
  }: Props = $props()

  let audioDeviceTriggerEl = $state<HTMLButtonElement | null>(null)
  let audioDevicePopoverEl = $state<HTMLDivElement | null>(null)
  let audioDeviceMenuEl = $state<HTMLDivElement | null>(null)
  let isAudioDeviceMenuOpen = $state(false)
  let enterAudioDeviceMenuOnOpen = false

  const expandedLyricState = $derived.by(() => {
    const clean = currentLyricLine.trim()
    if (!clean || !$lyricsEnabledStore) {
      return { tokens: [] as string[], isSpaced: true, wordIdx: -1 }
    }
    const pos = currentPos + lyricsOffsetMs
    const isSpaced = clean.includes(' ')
    if (currentLyricWords && currentLyricWords.length > 0) {
      return {
        tokens: currentLyricWords.map((w) => w.text),
        isSpaced,
        wordIdx: getActiveWordIndexFromTimestamps(currentLyricWords, pos)
      }
    }
    const tokens = getLyricTokens(clean)
    return {
      tokens,
      isSpaced,
      wordIdx: getActiveWordIndex(tokens, lyricStartMs, lyricEndMs, pos)
    }
  })

  const triggerInvokerAttrs: Record<string, unknown> = {
    commandfor: 'media-audio-device-menu',
    command: 'toggle-popover'
  }
  const focusgroupAttrs: Record<string, unknown> = {
    focusgroup: 'menu nomemory'
  }

  const supportsInvokerCommands =
    typeof HTMLButtonElement !== 'undefined' &&
    'commandForElement' in HTMLButtonElement.prototype
  const supportsFocusgroup =
    typeof HTMLElement !== 'undefined' && 'focusGroup' in HTMLElement.prototype
  const supportsAnchorPositionArea =
    typeof CSS !== 'undefined' && CSS.supports('position-area: block-end')

  function getAudioDeviceMenuItems(): HTMLButtonElement[] {
    if (!audioDeviceMenuEl) return []
    return Array.from(
      audioDeviceMenuEl.querySelectorAll<HTMLButtonElement>(
        'button:not(:disabled)'
      )
    )
  }

  function focusAudioDeviceItem(index: number) {
    const items = getAudioDeviceMenuItems()
    if (items.length === 0) return
    const wrapped = ((index % items.length) + items.length) % items.length
    items[wrapped]?.focus({ preventScroll: true })
  }

  function positionAudioDevicePopoverFallback() {
    if (
      supportsAnchorPositionArea ||
      !audioDevicePopoverEl ||
      !audioDeviceTriggerEl
    ) {
      return
    }
    const triggerRect = audioDeviceTriggerEl.getBoundingClientRect()
    const popRect = audioDevicePopoverEl.getBoundingClientRect()
    const margin = 6
    let top = triggerRect.bottom + 4
    if (top + popRect.height > window.innerHeight - margin) {
      top = Math.max(margin, triggerRect.top - popRect.height - 4)
    }
    let left = triggerRect.left
    if (left + popRect.width > window.innerWidth - margin) {
      left = Math.max(margin, window.innerWidth - popRect.width - margin)
    }
    audioDevicePopoverEl.style.left = `${left}px`
    audioDevicePopoverEl.style.top = `${top}px`
  }

  function handleAudioDeviceTriggerPointerDown() {
    enterAudioDeviceMenuOnOpen = false
  }

  function handleAudioDeviceTriggerClick(e: MouseEvent) {
    e.stopPropagation()
    if (!supportsInvokerCommands && audioDevicePopoverEl) {
      const pop = audioDevicePopoverEl as unknown as {
        togglePopover?: (opts?: { source?: HTMLElement }) => void
      }
      pop.togglePopover?.({ source: audioDeviceTriggerEl ?? undefined })
    }
  }

  function handleAudioDeviceTriggerKeydown(e: KeyboardEvent) {
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      e.stopPropagation()
      enterAudioDeviceMenuOnOpen = true
      if (!isAudioDeviceMenuOpen) {
        audioDeviceTriggerEl?.click()
      } else {
        focusAudioDeviceItem(0)
      }
    } else if (e.key === 'Enter' || e.key === ' ') {
      enterAudioDeviceMenuOnOpen = true
    }
  }

  function handleAudioDeviceToggle(e: Event) {
    const ev = e as ToggleEvent
    const opened = ev.newState === 'open'
    isAudioDeviceMenuOpen = opened
    if (opened) {
      void refreshAudioEndpoints()
      queueMicrotask(() => {
        positionAudioDevicePopoverFallback()
        if (enterAudioDeviceMenuOnOpen) {
          enterAudioDeviceMenuOnOpen = false
          focusAudioDeviceItem(0)
        }
      })
    } else {
      enterAudioDeviceMenuOnOpen = false
    }
  }

  function handleAudioDeviceMenuKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault()
      e.stopPropagation()
      audioDevicePopoverEl?.hidePopover()
      audioDeviceTriggerEl?.focus()
      return
    }
    if (e.key === 'Tab') {
      audioDevicePopoverEl?.hidePopover()
      return
    }
    if (!supportsFocusgroup) {
      const items = getAudioDeviceMenuItems()
      if (items.length === 0) return
      const current = items.indexOf(document.activeElement as HTMLButtonElement)
      if (e.key === 'ArrowDown') {
        e.preventDefault()
        focusAudioDeviceItem(current < 0 ? 0 : current + 1)
      } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        focusAudioDeviceItem(current < 0 ? items.length - 1 : current - 1)
      } else if (e.key === 'Home') {
        e.preventDefault()
        focusAudioDeviceItem(0)
      } else if (e.key === 'End') {
        e.preventDefault()
        focusAudioDeviceItem(items.length - 1)
      }
    }
  }

  function handleSelectAudioDevice(endpointId: string, e: MouseEvent) {
    e.stopPropagation()
    const isPointer = e.detail > 0
    void switchDefaultEndpoint(endpointId)
    setTimeout(() => {
      audioDevicePopoverEl?.hidePopover()
      if (!isPointer) {
        audioDeviceTriggerEl?.focus()
      }
    }, 120)
  }
</script>

<!-- Full-Card Background Image / Procedural Texture -->
<div class="card-bg-wrapper" style="--card-tint: {cardTintColor};">
  {#if displayAlbumArt && !imgLoadFailed}
    <img
      src={displayAlbumArt}
      alt={media.title}
      class="card-bg-image"
      class:is-upscaled={isArtUpscaled}
      draggable="false"
      decoding="async"
      onerror={onImgError}
    />
    <div class="card-bg-tint"></div>
  {:else}
    <div class="card-bg-texture" style="background: {trackTexture.background};">
      <div class="texture-grain-overlay"></div>
      <div class="texture-wave-overlay"></div>
    </div>
  {/if}
  <div class="card-bg-overlay"></div>
  <!-- Bottom legibility scrim: fades from --vinta-scrim to transparent -->
  <div class="card-bg-scrim"></div>
</div>

<!-- Expanded Player Content -->
<div
  class="expanded-card"
  class:has-active-drawer={isSessionMenuOpen ||
    isAudioMixerOpen ||
    isLyricsOpen}
>
  {#if isSessionMenuOpen && media.sessions && media.sessions.length > 0}
    <MediaSourcesDrawer
      sessions={media.sessions}
      activeSessionId={media.activeSessionId}
      activeTitle={media.title}
      activeSourceApp={media.sourceApp}
      onSelectSession={(id) => {
        SelectMediaSession(id)
        isSessionMenuOpen = false
      }}
      onClose={() => (isSessionMenuOpen = false)}
    />
  {:else if isAudioMixerOpen}
    <AudioMixerDrawer onClose={() => (isAudioMixerOpen = false)} />
  {:else if isLyricsOpen}
    <LyricsDrawer
      title={media.title || ''}
      durationMs={media.durationMs || 0}
      currentPosMs={currentPos}
      offsetMs={lyricsOffsetMs}
      result={lyricsResult}
      isLoading={isLyricsLoading}
      onRefresh={onRefreshLyrics}
      onSeek={onSeekToMs}
      onClose={() => (isLyricsOpen = false)}
    />
  {:else}
    <!-- Middle Row: Left-aligned Artist (Line 1) + Track Title (Line 2) + Active Lyric Line + Hero Play/Pause Button -->
    <div class="middle-section">
      <div class="track-details">
        <!-- Line 1: Artist / Album Name (Subtle Subtitle Style) -->
        <div
          class="artist-name-wrapper"
          class:is-overflowing={isExpandedArtistOverflowing}
          style={isExpandedArtistOverflowing
            ? `--marquee-duration: ${expandedArtistDuration}s;`
            : undefined}
        >
          <div
            bind:this={expandedArtistNode}
            class="artist-name"
            class:is-marquee={isExpandedArtistOverflowing}
          >
            <span class="marquee-text">
              {media.artist ||
                media.album ||
                (media.title ? 'Unknown Artist' : 'Media Player')}
            </span>
            {#if isExpandedArtistOverflowing}
              <span class="marquee-spacer" aria-hidden="true">
                {media.artist ||
                  media.album ||
                  (media.title ? 'Unknown Artist' : 'Media Player')}
              </span>
            {/if}
          </div>
        </div>

        <!-- Line 2: Track Title (Prominent Headline Style with marquee support) -->
        <div
          class="track-title-wrapper"
          class:is-overflowing={isExpandedTitleOverflowing}
          style={isExpandedTitleOverflowing
            ? `--marquee-duration: ${expandedTitleDuration}s;`
            : undefined}
        >
          <div
            bind:this={expandedTitleNode}
            class="track-title"
            class:is-marquee={isExpandedTitleOverflowing}
          >
            <span class="marquee-text">
              {media.title || $tStore('media.connect_player')}
            </span>
            {#if isExpandedTitleOverflowing}
              <span class="marquee-spacer" aria-hidden="true">
                {media.title || $tStore('media.connect_player')}
              </span>
            {/if}
          </div>
        </div>

        {#if expandedLyricState.tokens.length > 0}
          <div class="expanded-live-lyric" aria-live="off">
            <span
              class="expanded-live-lyric-row"
              class:is-spaced={expandedLyricState.isSpaced}
            >
              {#each expandedLyricState.tokens as wordText, wi (`exp-l-${wi}`)}
                <span
                  class="expanded-live-lyric-word"
                  class:is-lit={wi <= expandedLyricState.wordIdx}
                >{wordText}</span>
              {/each}
            </span>
          </div>
        {/if}
      </div>

      <button
        class="hero-play-btn"
        use:islandTooltip={media.isPlaying
          ? $tStore('common.pause')
          : $tStore('media.play')}
        aria-label={media.isPlaying
          ? $tStore('common.pause')
          : $tStore('media.play')}
        onclick={(e) => onControl('play_pause', e)}
      >
        {#if media.isPlaying}
          <svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor">
            <path d="M6 19h4V5H6v14zm8-14v14h4V5h-4z" />
          </svg>
        {:else}
          <svg viewBox="0 0 24 24" width="22" height="22" fill="currentColor">
            <path d="M8 5v14l11-7z" />
          </svg>
        {/if}
      </button>
    </div>

    <!-- Controls Row: Shuffle, Prev, Next, Repeat, Source on Left, Volume Slider on Right -->
    <div class="bottom-controls-row" class:is-playing={media.isPlaying}>
      <div class="nav-controls">
        {#if media.isShuffleEnabled !== false && media.isShuffleActive !== undefined}
          <button
            class="action-btn"
            class:is-active={media.isShuffleActive}
            disabled={media.isShuffleActive === undefined}
            use:islandTooltip={{
              text:
                media.isShuffleActive === undefined
                  ? $tStore('media.shuffle_not_supported')
                  : media.isShuffleActive
                    ? $tStore('media.shuffle_on')
                    : $tStore('media.shuffle_off'),
              align: 'left'
            }}
            aria-label={media.isShuffleActive
              ? $tStore('media.shuffle_on')
              : $tStore('media.shuffle_off')}
            onclick={(e) => onControl('shuffle', e)}
          >
            <Shuffle size={14} />
          </button>
        {/if}

        <button
          class="action-btn"
          use:islandTooltip={{
            text: $tStore('media.previous_track'),
            align: 'left'
          }}
          aria-label={$tStore('media.previous_track')}
          onclick={(e) => onControl('prev', e)}
        >
          <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor">
            <path d="M6 6h2v12H6zm3.5 6l8.5 6V6z" />
          </svg>
        </button>

        <button
          class="action-btn"
          use:islandTooltip={$tStore('media.next_track')}
          aria-label={$tStore('media.next_track')}
          onclick={(e) => onControl('next', e)}
        >
          <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor">
            <path
              d="M6 6h2v12H6zm3.5 6l8.5 6V6z"
              transform="rotate(180 12 12)"
            />
          </svg>
        </button>

        {#if media.isRepeatEnabled !== false && media.autoRepeatMode !== undefined}
          <button
            class="action-btn"
            class:is-active={media.autoRepeatMode && media.autoRepeatMode > 0}
            disabled={media.autoRepeatMode === undefined}
            use:islandTooltip={{
              text:
                media.autoRepeatMode === undefined
                  ? $tStore('media.repeat_not_supported')
                  : media.autoRepeatMode === 1
                    ? $tStore('media.repeat_one')
                    : media.autoRepeatMode === 2
                      ? $tStore('media.repeat_all')
                      : $tStore('media.repeat_off')
            }}
            aria-label={media.autoRepeatMode === 1
              ? $tStore('media.repeat_one')
              : media.autoRepeatMode === 2
                ? $tStore('media.repeat_all')
                : $tStore('media.repeat_off')}
            onclick={(e) => onControl('repeat', e)}
          >
            {#if media.autoRepeatMode === 1}
              <Repeat1 size={14} />
            {:else}
              <Repeat size={14} />
            {/if}
          </button>
        {/if}

        {#if media.sessions && media.sessions.length > 0}
          <button
            class="action-btn session-btn"
            class:is-active={isSessionMenuOpen}
            use:islandTooltip={{
              text: $tStore('media.sources_count', {
                count: media.sessions.length
              })
            }}
            aria-label={$tStore('media.sources_title')}
            onclick={onToggleSessionMenu}
          >
            <ListMusic size={14} />
            {#if media.sessions.length > 1 || ($pinnedMediaSourceStore && media.sourceApp === $pinnedMediaSourceStore)}
              <span class="session-indicator-dot"></span>
            {/if}
          </button>
        {/if}

        <button
          class="action-btn mixer-btn"
          class:is-active={isAudioMixerOpen}
          use:islandTooltip={{
            text: $tStore('media.audio_mixer')
          }}
          aria-label={$tStore('media.audio_mixer')}
          onclick={onToggleAudioMixer}
        >
          <SlidersHorizontal size={14} />
        </button>

        {#if $lyricsEnabledStore}
          <button
            class="action-btn lyrics-btn"
            class:is-active={isLyricsOpen}
            use:islandTooltip={{
              text: $tStore('media.lyrics_title')
            }}
            aria-label={$tStore('media.lyrics_title')}
            onclick={onToggleLyrics}
          >
            <AlignLeft size={14} />
          </button>
        {/if}
      </div>

      <!-- Volume Slider Control -->
      <div class="volume-control">
        <button
          id="media-audio-device-trigger"
          type="button"
          class="vol-device-btn"
          class:is-open={isAudioDeviceMenuOpen}
          aria-haspopup="menu"
          aria-expanded={isAudioDeviceMenuOpen}
          aria-label={$tStore('media.output_device')}
          use:islandTooltip={{
            text: $tStore('media.output_device'),
            align: 'right'
          }}
          bind:this={audioDeviceTriggerEl}
          onpointerdown={handleAudioDeviceTriggerPointerDown}
          onclick={handleAudioDeviceTriggerClick}
          onkeydown={handleAudioDeviceTriggerKeydown}
          {...triggerInvokerAttrs}
        >
          <Speaker size={12} />
        </button>
        <div
          id="media-audio-device-menu"
          popover="auto"
          class="audio-device-popover"
          bind:this={audioDevicePopoverEl}
          ontoggle={handleAudioDeviceToggle}
        >
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            class="audio-device-menu"
            aria-labelledby="media-audio-device-trigger"
            role={supportsFocusgroup ? undefined : 'menu'}
            bind:this={audioDeviceMenuEl}
            onkeydown={handleAudioDeviceMenuKeydown}
            {...focusgroupAttrs}
          >
            {#if $audioEndpointsStore.length === 0}
              <div class="audio-device-empty">
                {$tStore('media.no_output_devices')}
              </div>
            {:else}
              {#each $audioEndpointsStore as ep (ep.id)}
                <button
                  type="button"
                  role="menuitemradio"
                  aria-checked={ep.isDefault}
                  class="audio-device-item"
                  class:is-active={ep.isDefault}
                  onclick={(e) => handleSelectAudioDevice(ep.id, e)}
                  onpointermove={(e) =>
                    e.currentTarget.focus({ preventScroll: true })}
                  use:islandTooltip={{ text: ep.name }}
                >
                  <span class="audio-device-name">{ep.name}</span>
                </button>
              {/each}
            {/if}
          </div>
        </div>
        <button
          class="vol-icon-btn"
          use:islandTooltip={{
            text: media.isMuted
              ? $tStore('common.unmute')
              : $tStore('media.mute'),
            align: 'right'
          }}
          aria-label={media.isMuted
            ? $tStore('common.unmute')
            : $tStore('media.mute')}
          onclick={(e) => onControl('toggle_mute', e)}
        >
          {#if media.isMuted || currentVol === 0}
            <VolumeX size={12} />
          {:else if currentVol > 50}
            <Volume2 size={12} />
          {:else}
            <Volume1 size={12} />
          {/if}
        </button>
        <span class="vol-percentage-text">{Math.round(currentVol)}%</span>
        <div class="vol-slider-wrapper">
          <div class="vol-fill" style="width: {currentVol}%;"></div>
          <input
            type="range"
            min="0"
            max="100"
            value={currentVol}
            class="vol-input"
            onpointerdown={onVolPointerDown}
            onpointerup={onVolPointerUp}
            oninput={onVolInput}
            onchange={onVolChange}
          />
        </div>
      </div>
    </div>

    <!-- Bottom Audio Spectrum Waveform Scrub Bar with aligned Time Labels -->
    <div class="scrub-container">
      <span class="time-label">{formatTime(currentPos)}</span>
      <div
        class="waveform-scrub-wrapper"
        role="presentation"
        onpointermove={onScrubPointerMove}
        onpointerleave={onScrubPointerLeave}
      >
        {#if (isScrubHovering || isDraggingSeek) && media.durationMs > 0}
          <div
            class="scrub-preview-bubble"
            style="left: {isDraggingSeek
              ? (seekVal / media.durationMs) * 100
              : scrubHoverPercent}%;"
          >
            {formatTime(isDraggingSeek ? seekVal : scrubHoverTimeMs)}
          </div>
        {/if}
        <!-- Dynamic Equalizer Waveform Timeline Scrubber -->
        <div
          class="spectrum-bars-container {isDraggingSeek ? 'is-dragging' : ''}"
        >
          <DynamicEqualizer
            isPlaying={media.isPlaying}
            audioPeak={$audioPeakStore}
            variant="full"
            barCount={32}
            {progressPercent}
          />
        </div>
        <input
          type="range"
          min="0"
          max={media.durationMs > 0 ? media.durationMs : 100}
          value={currentPos}
          class="scrub-input"
          onpointerdown={onSeekStart}
          oninput={onSeekInput}
          onchange={onSeekCommit}
        />
      </div>
      <span class="time-label">{formatTime(media.durationMs)}</span>
    </div>

    <!-- Bottom Bar (Swapped with Top Dock): Media Player title, Center Clock, App Badge -->
    <div class="top-meta-bar">
      <div class="app-brand">
        <span class="app-name-text">{$tStore('media.title')}</span>
      </div>

      <div class="top-clock-wrapper">
        <Clock expanded={false} />
      </div>

      <div class="source-badge-group">
        {#if media.sourceApp}
          {@const isCurrentPinned =
            Boolean($pinnedMediaSourceStore) &&
            media.sourceApp === $pinnedMediaSourceStore}
          <button
            type="button"
            class="source-pin-btn"
            class:is-active={isCurrentPinned}
            use:islandTooltip={{
              text: isCurrentPinned
                ? $tStore('media.unpin_source', { name: appBrand.name })
                : $tStore('media.pin_source', { name: appBrand.name }),
              position: 'top',
              align: 'right'
            }}
            aria-label={isCurrentPinned
              ? $tStore('media.unpin_source', { name: appBrand.name })
              : $tStore('media.pin_source', { name: appBrand.name })}
            onclick={onTogglePinSource}
          >
            <Pin size={12} />
          </button>
        {/if}

        <button
          class="device-badge clickable"
          use:islandTooltip={{
            text: $tStore('media.switch_to', { name: appBrand.name }),
            position: 'top'
          }}
          aria-label={$tStore('media.switch_to', { name: appBrand.name })}
          onclick={onFocusApp}
        >
          {#if appBrand.icon}
            <img src={appBrand.icon} alt="" class="device-badge-icon" />
          {/if}
          <span>{appBrand.name}</span>
        </button>
      </div>
    </div>
  {/if}
</div>

<style src="../styles/media/MediaExpandedView.css"></style>
