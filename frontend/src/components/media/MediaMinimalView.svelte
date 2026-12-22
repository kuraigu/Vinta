<script lang="ts">
  import { Shuffle, Repeat, Repeat1, Pin } from 'lucide-svelte'
  import {
    audioPeakStore,
    pinnedMediaSourceStore,
    tStore,
    type MediaData,
    type WidgetSizePreset
  } from '../../store'
  import {
    getActiveWordIndex,
    getActiveWordIndexFromTimestamps,
    getLyricTokens,
    pickLyricChunkWithWindow,
    splitLyricByWidth,
    type LyricWord
  } from '../../services/lyricsService'
  import { islandTooltip } from '../../services/islandTooltip'
  import Clock from '../Clock.svelte'
  import DynamicEqualizer from '../DynamicEqualizer.svelte'

  interface Props {
    media: MediaData
    active: boolean
    glanceMode: boolean
    widgetSize: WidgetSizePreset
    displayAlbumArt: string | undefined
    imgLoadFailed: boolean
    trackTexture: { background: string; border?: string }
    appBrand: { name: string }
    isMiniTitleOverflowing: boolean
    miniTitleDuration: number
    miniTitleNode: HTMLElement | null
    isDraggingSeek: boolean
    progressPercent: number
    currentLyricLine?: string
    currentLyricWords?: LyricWord[]
    lyricStartMs?: number
    lyricEndMs?: number
    lyricPosMs?: number
    onImgError: () => void
    onControl: (action: string, e: MouseEvent) => void
    onTogglePinSource: (e: MouseEvent) => void
  }

  let {
    media,
    active,
    glanceMode,
    widgetSize,
    displayAlbumArt,
    imgLoadFailed,
    trackTexture,
    appBrand,
    isMiniTitleOverflowing,
    miniTitleDuration,
    miniTitleNode = $bindable(null),
    isDraggingSeek,
    progressPercent,
    currentLyricLine = '',
    currentLyricWords,
    lyricStartMs = 0,
    lyricEndMs = 0,
    lyricPosMs = 0,
    onImgError,
    onControl,
    onTogglePinSource
  }: Props = $props()

  let lyricSlotNode = $state<HTMLElement | null>(null)
  let lyricChunks = $state<string[]>([])
  let measureCtx: CanvasRenderingContext2D | null = null

  function recomputeLyricChunksEffect() {
    const text = currentLyricLine
    const el = lyricSlotNode
    if (!text) {
      lyricChunks = []
      return
    }
    if (!el || typeof document === 'undefined') {
      lyricChunks = [text]
      return
    }
    const width = Math.max(0, el.clientWidth - 2)
    if (!measureCtx) {
      const canvas = document.createElement('canvas')
      measureCtx = canvas.getContext('2d')
    }
    if (!measureCtx || width <= 0) {
      lyricChunks = [text]
      return
    }
    const style = window.getComputedStyle(el)
    measureCtx.font = `${style.fontWeight} ${style.fontSize} ${style.fontFamily}`
    const ctx = measureCtx
    lyricChunks = splitLyricByWidth(text, width, (s) => ctx.measureText(s).width)
  }
  $effect(recomputeLyricChunksEffect)

  let activeChunkWindow = $derived(
    lyricChunks.length > 0
      ? pickLyricChunkWithWindow(
          lyricChunks,
          lyricStartMs,
          lyricEndMs,
          lyricPosMs
        )
      : { text: currentLyricLine, startMs: lyricStartMs, endMs: lyricEndMs }
  )
  let activeChunkIsSpaced = $derived(activeChunkWindow.text.includes(' '))
  let activeChunkTokens = $derived(getLyricTokens(activeChunkWindow.text))
  let activeWordIdx = $derived(
    currentLyricWords && currentLyricWords.length > 0
      ? getActiveWordIndexFromTimestamps(currentLyricWords, lyricPosMs)
      : getActiveWordIndex(
          activeChunkTokens,
          activeChunkWindow.startMs,
          activeChunkWindow.endMs,
          lyricPosMs
        )
  )
</script>

<!-- Compact Minimal View with Spinning Vinyl Disc, Track Info, Clock/Controls, and Audio Wave Bars -->
<div class="minimal-layout">
  <!-- Spinning Vinyl Disc Album Art -->
  <div class="vinyl-disc {active && media.isPlaying ? 'spinning' : 'paused'}">
    <div class="vinyl-groove">
      {#if displayAlbumArt && !imgLoadFailed}
        <img
          src={displayAlbumArt}
          alt={media.title}
          class="vinyl-art"
          draggable="false"
          decoding="async"
          onerror={onImgError}
        />
      {:else}
        <div
          class="vinyl-placeholder"
          style="background: {trackTexture.background};"
        >
          <div class="vinyl-noise-ring"></div>
          <svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor">
            <path
              d="M12 3v10.55c-.59-.34-1.27-.55-2-.55-2.21 0-4 1.79-4 4s1.79 4 4 4 4-1.79 4-4V7h4V3h-6z"
            />
          </svg>
        </div>
      {/if}
      <!-- Vinyl Spindle Hole -->
      <div class="vinyl-hole"></div>
    </div>
  </div>

  <!-- Track Info -->
  <div class="track-info-minimal">
    <div
      class="track-title-mini-wrapper"
      class:is-overflowing={isMiniTitleOverflowing}
      style={isMiniTitleOverflowing
        ? `--marquee-duration: ${miniTitleDuration}s;`
        : undefined}
    >
      <span
        bind:this={miniTitleNode}
        class="track-title-mini"
        class:is-marquee={isMiniTitleOverflowing}
      >
        <span class="marquee-text">
          {media.title || $tStore('media.no_media_playing')}
        </span>
        {#if isMiniTitleOverflowing}
          <span class="marquee-spacer" aria-hidden="true">
            {media.title || $tStore('media.no_media_playing')}
          </span>
        {/if}
      </span>
    </div>
    {#if currentLyricLine}
      <span bind:this={lyricSlotNode} class="artist-name-mini is-lyric-line">
        {#key activeChunkWindow.text}
          {#each activeChunkTokens as token, i (`${activeChunkWindow.startMs}-${i}`)}
            <span
              class="lyric-word"
              class:is-lit={i <= activeWordIdx}
            >{token}</span>{#if activeChunkIsSpaced && i < activeChunkTokens.length - 1}&nbsp;{/if}
          {/each}
        {/key}
      </span>
    {:else if media.artist}
      <span class="artist-name-mini">{media.artist}</span>
    {:else if !media.title}
      <span class="artist-name-mini">{$tStore('media.connect_player')}</span>
    {/if}
  </div>

  <!-- Minimal Re-used <Clock> (or inline glance controls) and Bouncing Equalizer -->
  <div class="minimal-right-meta">
    {#if glanceMode}
      <div class="minimal-glance-controls">
        {#if widgetSize === '2x2' && media.isShuffleEnabled !== false && media.isShuffleActive !== undefined}
          <button
            type="button"
            class="action-btn"
            class:is-active={media.isShuffleActive}
            use:islandTooltip={{
              text: media.isShuffleActive
                ? $tStore('media.shuffle_on')
                : $tStore('media.shuffle_off')
            }}
            aria-label={$tStore('media.shuffle_off')}
            onclick={(e) => onControl('shuffle', e)}
          >
            <Shuffle size={14} />
          </button>
        {/if}

        <button
          type="button"
          class="action-btn"
          use:islandTooltip={{ text: $tStore('media.previous_track') }}
          aria-label={$tStore('media.previous_track')}
          onclick={(e) => onControl('prev', e)}
        >
          <svg viewBox="0 0 24 24" width="14" height="14" fill="currentColor">
            <path d="M6 6h2v12H6zm3.5 6l8.5 6V6z" />
          </svg>
        </button>
        <button
          type="button"
          class="minimal-glance-play"
          use:islandTooltip={{
            text: media.isPlaying
              ? $tStore('common.pause')
              : $tStore('media.play')
          }}
          aria-label={media.isPlaying
            ? $tStore('common.pause')
            : $tStore('media.play')}
          onclick={(e) => onControl('play_pause', e)}
        >
          {#if media.isPlaying}
            <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
              <path d="M6 19h4V5H6v14zm8-14v14h4V5h-4z" />
            </svg>
          {:else}
            <svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor">
              <path d="M8 5v14l11-7z" />
            </svg>
          {/if}
        </button>
        <button
          type="button"
          class="action-btn"
          use:islandTooltip={{ text: $tStore('media.next_track') }}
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

        {#if widgetSize === '2x2' && media.isRepeatEnabled !== false && media.autoRepeatMode !== undefined}
          <button
            type="button"
            class="action-btn"
            class:is-active={Boolean(
              media.autoRepeatMode && media.autoRepeatMode > 0
            )}
            use:islandTooltip={{
              text:
                media.autoRepeatMode === 1
                  ? $tStore('media.repeat_one')
                  : media.autoRepeatMode === 2
                    ? $tStore('media.repeat_all')
                    : $tStore('media.repeat_off')
            }}
            aria-label={$tStore('media.repeat_off')}
            onclick={(e) => onControl('repeat', e)}
          >
            {#if media.autoRepeatMode === 1}
              <Repeat1 size={14} />
            {:else}
              <Repeat size={14} />
            {/if}
          </button>
        {/if}

        {#if widgetSize !== '1x1' && media.sourceApp}
          {@const isCurrentPinned =
            Boolean($pinnedMediaSourceStore) &&
            media.sourceApp === $pinnedMediaSourceStore}
          <button
            type="button"
            class="action-btn"
            class:is-active={isCurrentPinned}
            use:islandTooltip={{
              text: isCurrentPinned
                ? $tStore('media.unpin_source', { name: appBrand.name })
                : $tStore('media.pin_source', { name: appBrand.name })
            }}
            aria-label={isCurrentPinned
              ? $tStore('media.unpin_source', { name: appBrand.name })
              : $tStore('media.pin_source', { name: appBrand.name })}
            onclick={onTogglePinSource}
          >
            <Pin size={14} />
          </button>
        {/if}
      </div>
    {:else}
      <div class="minimal-clock-box">
        <Clock expanded={false} />
      </div>
    {/if}
    {#if media.title || media.isPlaying}
      <DynamicEqualizer
        isPlaying={active && media.isPlaying}
        audioPeak={$audioPeakStore}
        variant="minimal"
        barCount={4}
      />
    {/if}
  </div>

  <!-- Compact Minimal Progress Track with Ghost Background & Capsule Laser Fill -->
  <div class="mini-progress-track {isDraggingSeek ? 'is-dragging' : ''}">
    <div class="mini-progress-ghost"></div>
    <div
      class="mini-progress-fill"
      style="transform: scaleX({progressPercent / 100});"
    ></div>
  </div>
</div>

<style src="../styles/media/MediaMinimalView.css"></style>
