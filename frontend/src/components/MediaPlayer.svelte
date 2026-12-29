<!--
  @fileoverview Media player and ambient soundscapes controller.

  Connects to Windows Media Transport Controls to display track artwork, playback progress,
  and transport buttons, while hosting the procedural ambient audio mixer drawer.
-->
<script module lang="ts">
  import type { IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 368, h: 44, r: 16 },
    expanded: { w: 400, h: 225, r: 28 },
    borderColor: 'var(--vinta-island-border-media, #ff3366)',
    glowColor: 'var(--vinta-island-glow-media, #ff3366)'
  }
</script>

<script lang="ts">
  import {
    SendMediaControl,
    SelectMediaSession,
    FocusNotificationApp,
    RequeryMediaArt
  } from '../../bindings/Vinta/backend/app.js'
  import IslandPage from './IslandPage.svelte'
  import MediaMinimalView from './media/MediaMinimalView.svelte'
  import MediaExpandedView from './media/MediaExpandedView.svelte'
  import {
    globalMediaStore,
    lyricsEnabledStore,
    lyricsOffsetMsStore,
    lyricsTrackOffsetsStore,
    getEffectiveLyricsOffsetMs,
    pinnedMediaSourceStore,
    isIslandHiddenStore,
    isMediaDrawerOpenStore,
    type WidgetSizePreset
  } from '../store'
  import { untrack, onMount } from 'svelte'
  import { Events } from '$lib/events'

  import { resolveAppBrand, nativeIconsStore } from '../services/iconService'
  import { enhanceArtwork } from '../utils/imageUpscaler'
  import {
    fetchLyrics,
    type LyricLine,
    type LyricWord,
    type LyricsResult
  } from '../services/lyricsService'
  import { getTrackTextureStyle } from './media/mediaHelpers'

  interface Props {
    expanded?: boolean
    glanceMode?: boolean
    active?: boolean
    widgetSize?: WidgetSizePreset
  }

  let {
    expanded = false,
    glanceMode = false,
    active = true,
    widgetSize = '2x1'
  }: Props = $props()

  let media = $derived($globalMediaStore)

  let nativeIcons = $derived($nativeIconsStore)

  /**
   * Resolves source application branding icon and name for active media session.
   *
   * @returns Application brand metadata object.
   */
  function computeAppBrand() {
    void nativeIcons
    return resolveAppBrand(media.sourceApp)
  }
  let appBrand = $derived(computeAppBrand())

  /**
   * Computes reactive track gradient texture styles based on current media metadata.
   */
  function computeTrackTexture() {
    return getTrackTextureStyle(media.title, media.artist, media.sourceApp)
  }
  let trackTexture = $derived(computeTrackTexture())

  let isDraggingSeek = $state(false)
  let seekVal = $state(0)
  let localPosMs = $state(0)
  let isDraggingVol = $state(false)
  let volVal = $state(50)
  let isVolLocked = $state(false)
  let volLockTimer: ReturnType<typeof setTimeout> | null = null
  let isSessionMenuOpen = $state(false)
  let isAudioMixerOpen = $state(false)
  let isLyricsOpen = $state(false)
  let lyricsResult = $state<LyricsResult>({
    status: 'not_found',
    lines: [],
    plainText: ''
  })
  let isLyricsLoading = $state(false)
  let lyricsRefreshCounter = $state(0)
  let lastNonZeroVol = $state(50)

  const effectiveLyricsOffsetMs = $derived(
    getEffectiveLyricsOffsetMs(
      media.title || '',
      media.artist || '',
      $lyricsOffsetMsStore,
      $lyricsTrackOffsetsStore
    )
  )

  const syncedLyricLines = $derived<LyricLine[]>(lyricsResult.lines)

  let currentLyricInfo = $derived.by(() => {
    if (!$lyricsEnabledStore || syncedLyricLines.length === 0 || !media.isPlaying) {
      return { text: '', startMs: 0, endMs: 0, words: undefined as LyricWord[] | undefined }
    }
    const pos = currentPos + effectiveLyricsOffsetMs
    let idx = -1
    for (let i = 0; i < syncedLyricLines.length; i++) {
      if (pos >= syncedLyricLines[i].timeMs) {
        idx = i
      } else {
        break
      }
    }
    if (idx < 0) {
      return { text: '', startMs: 0, endMs: 0, words: undefined as LyricWord[] | undefined }
    }
    const line = syncedLyricLines[idx]
    if (!line.text || line.text === '···') {
      return { text: '', startMs: 0, endMs: 0, words: undefined as LyricWord[] | undefined }
    }
    const endMs =
      idx + 1 < syncedLyricLines.length
        ? syncedLyricLines[idx + 1].timeMs
        : Math.max(durationMsState, line.timeMs + 4000)
    return { text: line.text, startMs: line.timeMs, endMs, words: line.words }
  })

  function handleRefreshLyrics() {
    lyricsRefreshCounter++
  }

  let lastRefreshCounter = 0

  function loadLyricsEffect() {
    const enabled = $lyricsEnabledStore
    const title = media.title || ''
    const artist = media.artist || ''
    const duration = Number(media.durationMs || 0)
    const refreshTick = lyricsRefreshCounter
    const forceRefresh = refreshTick !== lastRefreshCounter
    lastRefreshCounter = refreshTick
    if (!enabled || !title.trim()) {
      lyricsResult = { status: 'not_found', lines: [], plainText: '' }
      isLyricsLoading = false
      if (!enabled) {
        isLyricsOpen = false
      }
      return
    }
    const controller = new AbortController()
    isLyricsLoading = true
    void fetchLyrics(title, artist, duration, controller.signal, {
      forceRefresh
    })
      .then((res) => {
        if (!controller.signal.aborted) {
          lyricsResult = res
        }
      })
      .catch(() => {
        // Ignore aborted requests on rapid track skip
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          isLyricsLoading = false
        }
      })
    return () => {
      controller.abort()
    }
  }
  $effect(loadLyricsEffect)

  /**
   * Dispatches a native Win32 window focus request to bring the active media player to foreground.
   *
   * @param e - Click event.
   */
  function handleFocusApp(e: MouseEvent) {
    e.stopPropagation()
    const process = appBrand.processName || media.sourceApp || ''
    const aumid =
      appBrand.aumid ||
      (media.sourceApp?.includes('!') ? media.sourceApp : '') ||
      ''
    if (process || aumid) {
      FocusNotificationApp(process, aumid)
    }
  }

  /**
   * Toggles the session source selection drawer to switch between running media apps.
   *
   * @param e - Click event.
   */
  function toggleSessionMenu(e: MouseEvent) {
    e.stopPropagation()
    isSessionMenuOpen = !isSessionMenuOpen
    if (isSessionMenuOpen) {
      isAudioMixerOpen = false
      isLyricsOpen = false
    }
  }

  /**
   * Pins or unpins the active media source directly from the player footer.
   *
   * @param e - Click event.
   */
  function togglePinCurrentSource(e: MouseEvent) {
    e.stopPropagation()
    const sourceApp = media.sourceApp
    if (!sourceApp) return
    $pinnedMediaSourceStore =
      $pinnedMediaSourceStore === sourceApp ? null : sourceApp
  }

  /**
   * Toggles the ambient soundscape and audio mixer drawer.
   *
   * @param e - Click event.
   */
  function toggleAudioMixer(e: MouseEvent) {
    e.stopPropagation()
    isAudioMixerOpen = !isAudioMixerOpen
    if (isAudioMixerOpen) {
      isSessionMenuOpen = false
      isLyricsOpen = false
    }
  }

  /**
   * Toggles the embedded lyrics drawer for the active track.
   *
   * @param e - Click event.
   */
  function toggleLyrics(e: MouseEvent) {
    e.stopPropagation()
    isLyricsOpen = !isLyricsOpen
    if (isLyricsOpen) {
      isSessionMenuOpen = false
      isAudioMixerOpen = false
    }
  }

  function lockSeekTarget(clampedMs: number) {
    const sessionTarget = media.activeSessionId || media.sourceApp || ''
    localPosMs = clampedMs
    seekVal = clampedMs
    targetSeekPos = clampedMs
    driftError = 0
    isSeekingLocked = true
    SendMediaControl(`seek:${clampedMs}:${sessionTarget}`)
    if (seekLockTimer) clearTimeout(seekLockTimer)
    seekLockTimer = setTimeout(() => {
      isSeekingLocked = false
      seekLockTimer = null
    }, 2500)
  }

  function handleSeekToMs(timeMs: number) {
    const clamped = Math.max(0, Math.round(timeMs))
    isDraggingSeek = false
    lockSeekTarget(clamped)
  }

  function handleMediaDrawerStateEffect() {
    $isMediaDrawerOpenStore = Boolean(
      isSessionMenuOpen || isAudioMixerOpen || isLyricsOpen
    )
    return () => {
      $isMediaDrawerOpenStore = false
    }
  }
  $effect(handleMediaDrawerStateEffect)

  onMount(() => {
    const unsubMixer = Events.OnGlobal('vinta:open-audio-mixer', () => {
      if (!glanceMode) {
        isAudioMixerOpen = true
        isSessionMenuOpen = false
        isLyricsOpen = false
      }
    })
    return () => {
      unsubMixer()
    }
  })

  function handlePinnedSourcePrioritizationEffect() {
    const pinned = $pinnedMediaSourceStore
    const sessions = media.sessions
    if (!pinned || !sessions || sessions.length <= 1) return

    if (media.sourceApp !== pinned) {
      const match = sessions.find(
        (s) => s.sourceApp === pinned || s.id.startsWith(pinned)
      )
      if (match && match.id !== media.activeSessionId) {
        SelectMediaSession(match.id)
      }
    }
  }
  $effect(handlePinnedSourcePrioritizationEffect)

  function handleSessionDismissEffect() {
    function onPointerDown(e: PointerEvent) {
      const target = e.target as HTMLElement
      if (!target) return
      if (isSessionMenuOpen) {
        if (
          !target.closest('.vinta-drawer-panel') &&
          !target.closest('.session-btn')
        ) {
          isSessionMenuOpen = false
        }
      }
      if (isAudioMixerOpen) {
        if (
          !target.closest('.vinta-drawer-panel') &&
          !target.closest('.mixer-btn')
        ) {
          isAudioMixerOpen = false
        }
      }
      if (isLyricsOpen) {
        if (
          !target.closest('.vinta-drawer-panel') &&
          !target.closest('.lyrics-btn')
        ) {
          isLyricsOpen = false
        }
      }
    }
    window.addEventListener('pointerdown', onPointerDown)
    return () => {
      window.removeEventListener('pointerdown', onPointerDown)
    }
  }
  $effect(handleSessionDismissEffect)

  /**
   * Temporarily locks the volume slider during user interaction to avoid race conditions.
   */
  function lockVolumeWithGracePeriod() {
    isVolLocked = true
    if (volLockTimer) clearTimeout(volLockTimer)
    volLockTimer = setTimeout(() => {
      isVolLocked = false
      volLockTimer = null
    }, 850)
  }

  let isSeekingLocked = $state(false)
  let targetSeekPos = $state(0)
  let driftError = 0
  let seekLockTimer: ReturnType<typeof setTimeout> | null = null

  let playLockTimer: ReturnType<typeof setTimeout> | null = null

  // Track synchronization with incoming media store updates
  let prevTitle = ''
  let prevArtist = ''
  let prevSessionId = ''
  let prevSourceApp = ''

  let isPlayingState = $derived(Boolean(media.isPlaying))
  let durationMsState = $derived(Number(media.durationMs || 0))
  let playbackRateState = $derived(
    typeof media.playbackRate === 'number' &&
      media.playbackRate > 0.05 &&
      media.playbackRate <= 8
      ? media.playbackRate
      : 1
  )

  function getCompensatedBackendPos(): number {
    const raw = Number(media.positionMs || 0)
    const captured = Number(media.capturedAtMs || 0)
    if (!media.isPlaying || captured <= 0) return raw
    const latencyMs = Math.max(0, Math.min(2000, Date.now() - captured))
    const projected = raw + latencyMs * playbackRateState
    return durationMsState > 0 ? Math.min(durationMsState, projected) : projected
  }

  function handleMediaSyncEffect() {
    const curTitle = media.title || ''
    const curArtist = media.artist || ''
    const curSessionId = media.activeSessionId || ''
    const curSourceApp = media.sourceApp || ''
    const backendPos = getCompensatedBackendPos()
    const playing = Boolean(media.isPlaying)

    const isTrackChanged =
      curTitle !== prevTitle ||
      curArtist !== prevArtist ||
      (curSessionId !== '' && curSessionId !== prevSessionId) ||
      (curSourceApp !== '' && curSourceApp !== prevSourceApp)

    if (!isDraggingSeek) {
      if (isTrackChanged || (!playing && !isSeekingLocked)) {
        localPosMs = backendPos
        seekVal = backendPos
        driftError = 0
        isSeekingLocked = false
        if (seekLockTimer) {
          clearTimeout(seekLockTimer)
          seekLockTimer = null
        }
      } else if (isSeekingLocked) {
        if (Math.abs(backendPos - targetSeekPos) < 350) {
          isSeekingLocked = false
          if (seekLockTimer) {
            clearTimeout(seekLockTimer)
            seekLockTimer = null
          }
          localPosMs = backendPos
          seekVal = backendPos
          driftError = 0
        }
      } else {
        const currentLocal = untrack(() => localPosMs)
        const diff = backendPos - currentLocal

        if (Math.abs(diff) > 1200 || (currentLocal === 0 && backendPos > 0)) {
          localPosMs = backendPos
          seekVal = backendPos
          driftError = 0
        } else if (Math.abs(diff) > 35) {
          localPosMs = currentLocal + diff * 0.5
          seekVal = localPosMs
          driftError = diff * 0.5
        } else {
          driftError = 0
        }
      }
    }

    prevTitle = curTitle
    prevArtist = curArtist
    prevSessionId = curSessionId
    prevSourceApp = curSourceApp

    if (!isDraggingVol && !isVolLocked && media.volume !== undefined) {
      volVal = media.volume
    }
  }
  $effect(handleMediaSyncEffect)

  // Artwork fallback: if an active media session is reported without album artwork,
  // request a thumbnail re-query after a brief settling delay.
  let requeryTimer: ReturnType<typeof setTimeout> | null = null
  function handleArtRequeryEffect() {
    const isAvailable = Boolean(media.isAvailable)
    const hasArt = Boolean(media.albumArt)
    const track = media.title || ''

    if (requeryTimer) {
      clearTimeout(requeryTimer)
      requeryTimer = null
    }

    if (isAvailable && !hasArt && track) {
      requeryTimer = setTimeout(() => {
        if (typeof RequeryMediaArt === 'function') {
          RequeryMediaArt()
        }
        requeryTimer = null
      }, 1500)
    }

    return () => {
      if (requeryTimer) {
        clearTimeout(requeryTimer)
        requeryTimer = null
      }
    }
  }
  $effect(handleArtRequeryEffect)

  let imgLoadFailed = $state(false)
  let lastArtSrc = $state('')
  let displayAlbumArt = $state('')
  let isArtUpscaled = $state(false)

  /**
   * Synchronizes album artwork and initiates non-AI detail enhancement for low-resolution thumbnails.
   */
  function handleArtSyncEffect() {
    const rawArt = media.albumArt
    if (rawArt !== lastArtSrc) {
      lastArtSrc = rawArt
      imgLoadFailed = false

      if (!rawArt) {
        displayAlbumArt = ''
        isArtUpscaled = false
        return
      }

      displayAlbumArt = rawArt
      isArtUpscaled = false

      enhanceArtwork(rawArt).then((res) => {
        if (media.albumArt === rawArt && res.isUpscaled) {
          displayAlbumArt = res.url
          isArtUpscaled = true
        }
      })
    }
  }
  $effect(handleArtSyncEffect)

  let cardTintColor = $state('')
  const tintCache: Record<string, string> = {}
  const tintOrder: string[] = []

  /**
   * Samples dominant artwork hue across downsampled pixels to supply ambient backdrop tinting.
   *
   * @param src - Base64 data URI or image URL of the album artwork.
   */
  function extractArtworkColor(src: string) {
    if (!src) {
      cardTintColor = trackTexture.accentColor
      return
    }
    const cached = tintCache[src]
    if (cached) {
      cardTintColor = cached
      return
    }
    const img = new Image()
    img.crossOrigin = 'anonymous'
    img.onload = () => {
      try {
        const canvas = document.createElement('canvas')
        canvas.width = 16
        canvas.height = 16
        const ctx = canvas.getContext('2d', { willReadFrequently: true })
        if (!ctx) {
          cardTintColor = trackTexture.accentColor
          return
        }
        ctx.drawImage(img, 0, 0, 16, 16)
        const data = ctx.getImageData(0, 0, 16, 16).data
        let bestR = 0
        let bestG = 0
        let bestB = 0
        let maxScore = -1
        let avgR = 0
        let avgG = 0
        let avgB = 0
        let total = 0

        for (let i = 0; i < data.length; i += 4) {
          const pr = data[i]
          const pg = data[i + 1]
          const pb = data[i + 2]
          avgR += pr
          avgG += pg
          avgB += pb
          total++

          const maxVal = Math.max(pr, pg, pb)
          const minVal = Math.min(pr, pg, pb)
          const delta = maxVal - minVal
          const brightness = (pr + pg + pb) / 3

          // Prioritize saturated pixels over pure black/white
          if (brightness > 25 && brightness < 235 && delta > 15) {
            const score = delta * (1 - Math.abs(brightness - 128) / 128)
            if (score > maxScore) {
              maxScore = score
              bestR = pr
              bestG = pg
              bestB = pb
            }
          }
        }

        if (maxScore > 0) {
          cardTintColor = `rgb(${bestR}, ${bestG}, ${bestB})`
        } else if (total > 0) {
          cardTintColor = `rgb(${Math.round(avgR / total)}, ${Math.round(avgG / total)}, ${Math.round(avgB / total)})`
        }
        if (cardTintColor) {
          if (!Object.prototype.hasOwnProperty.call(tintCache, src)) {
            if (tintOrder.length >= 30) {
              const oldest = tintOrder.shift()
              if (oldest) delete tintCache[oldest]
            }
            tintOrder.push(src)
          }
          tintCache[src] = cardTintColor
        }
      } catch {
        cardTintColor = trackTexture.accentColor
      }
    }
    img.onerror = () => {
      cardTintColor = trackTexture.accentColor
    }
    img.src = src
  }

  /**
   * Harmonizes dynamic background scrim tint with active album artwork or procedural texture palette.
   */
  function handleCardTintEffect() {
    if (glanceMode || !expanded) return
    if (displayAlbumArt && !imgLoadFailed) {
      extractArtworkColor(displayAlbumArt)
    } else {
      cardTintColor = trackTexture.accentColor
    }
  }
  $effect(handleCardTintEffect)

  /**
   * Fallback handler for broken or unloadable album art images.
   */
  function handleImgError() {
    imgLoadFailed = true
  }

  // Smooth local timeline progression between backend SMTC updates.
  // Use a throttled rAF (~18fps) only when synced lyrics are active and visible;
  // fall back to a lightweight 500ms timer otherwise to avoid 60Hz Svelte churn.
  function handleTimelineProgressEffect() {
    if (!active || !isPlayingState || isDraggingSeek || $isIslandHiddenStore)
      return

    const hasActiveSyncedLyrics =
      Boolean(expanded) && $lyricsEnabledStore && syncedLyricLines.length > 0

    const advance = (elapsedMs: number) => {
      const totalDur = untrack(() => durationMsState)
      const rate = untrack(() => playbackRateState)
      const current = untrack(() => localPosMs)
      const pendingDrift = untrack(() => driftError)
      const rawNext = Math.max(0, current + elapsedMs * rate + pendingDrift)
      const nextPos = totalDur > 0 ? Math.min(totalDur, rawNext) : rawNext
      driftError = 0
      localPosMs = nextPos
      seekVal = nextPos
    }

    if (!hasActiveSyncedLyrics) {
      let lastTick = performance.now()
      const timer = window.setInterval(() => {
        const now = performance.now()
        const elapsed = Math.max(0, now - lastTick)
        lastTick = now
        advance(elapsed)
      }, 500)
      return () => {
        window.clearInterval(timer)
      }
    }

    const minFrameMs = 55
    let rafId = 0
    let lastTick = performance.now()
    const step = (now: number) => {
      const elapsed = Math.max(0, now - lastTick)
      if (elapsed >= minFrameMs) {
        lastTick = now
        advance(elapsed)
      }
      rafId = requestAnimationFrame(step)
    }
    rafId = requestAnimationFrame(step)

    return () => {
      cancelAnimationFrame(rafId)
    }
  }
  $effect(handleTimelineProgressEffect)

  /**
   * Dispatches transport control command (play, pause, next, previous) to backend SMTC.
   *
   * @param action - Action command identifier string.
   * @param e - Optional click event to stop propagation.
   */
  function handleControl(action: string, e?: MouseEvent) {
    if (e) e.stopPropagation()
    if (action === 'play_pause' || action === 'play' || action === 'pause') {
      const nextPlaying =
        action === 'play_pause'
          ? !media.isPlaying
          : action === 'play'
            ? true
            : false

      if (playLockTimer) clearTimeout(playLockTimer)
      playLockTimer = setTimeout(() => {
        globalMediaStore.update((m) => ({
          ...m,
          _isPlayStateLocked: false
        }))
        playLockTimer = null
      }, 1200)

      globalMediaStore.update((m) => ({
        ...m,
        isPlaying: nextPlaying,
        _isPlayStateLocked: true
      }))
    } else if (action === 'prev' || action === 'previous') {
      localPosMs = 0
      seekVal = 0
      targetSeekPos = 0
      driftError = 0
      isSeekingLocked = true
      if (seekLockTimer) clearTimeout(seekLockTimer)
      seekLockTimer = setTimeout(() => {
        isSeekingLocked = false
        seekLockTimer = null
      }, 1000)
    } else if (action === 'shuffle') {
      globalMediaStore.update((m) => ({
        ...m,
        isShuffleActive: !m.isShuffleActive
      }))
    } else if (action === 'repeat') {
      globalMediaStore.update((m) => ({
        ...m,
        autoRepeatMode: ((m.autoRepeatMode || 0) + 1) % 3
      }))
    } else if (action === 'toggle_mute' || action === 'mute') {
      const willMute = !media.isMuted
      if (willMute) {
        if (volVal > 0) lastNonZeroVol = volVal
        volVal = 0
        globalMediaStore.update((m) => ({
          ...m,
          isMuted: true,
          volume: 0
        }))
        SendMediaControl(`set_volume:0:${media.sourceApp || ''}`)
        SendMediaControl(`toggle_mute:${media.sourceApp || ''}`)
      } else {
        const restoreVol = lastNonZeroVol > 0 ? lastNonZeroVol : 50
        volVal = restoreVol
        globalMediaStore.update((m) => ({
          ...m,
          isMuted: false,
          volume: restoreVol
        }))
        SendMediaControl(
          `set_volume:${Math.round(restoreVol)}:${media.sourceApp || ''}`
        )
        SendMediaControl(`toggle_mute:${media.sourceApp || ''}`)
      }
      return
    }
    SendMediaControl(action)
  }

  /**
   * Initiates timeline scrubbing, suspending live progress updates during drag.
   */
  function handleSeekStart() {
    if (seekLockTimer) {
      clearTimeout(seekLockTimer)
      seekLockTimer = null
    }
    isDraggingSeek = true
    isSeekingLocked = true
    driftError = 0
  }

  /**
   * Updates scrub preview position while dragging timeline slider.
   *
   * @param e - Slider input event.
   */
  function handleSeekInput(e: Event) {
    isDraggingSeek = true
    isSeekingLocked = true
    driftError = 0
    if (seekLockTimer) {
      clearTimeout(seekLockTimer)
      seekLockTimer = null
    }
    const val = Number((e.target as HTMLInputElement).value)
    seekVal = val
    localPosMs = val
    targetSeekPos = val
  }

  let lastCommittedSeek = -1
  let lastCommittedTime = 0

  /**
   * Commits final seek position to backend media transport session.
   *
   * @param e - Slider change event.
   */
  function handleSeekCommit(e: Event) {
    const now = Date.now()
    const val = Number((e.target as HTMLInputElement).value)
    if (
      now - lastCommittedTime < 100 &&
      Math.abs(val - lastCommittedSeek) < 50
    ) {
      return
    }
    lastCommittedTime = now
    lastCommittedSeek = val
    isDraggingSeek = false
    lockSeekTarget(Math.round(val))
  }

  let volThrottleTimer: ReturnType<typeof setTimeout> | null = null

  /**
   * Adjusts master volume level in real time during slider interaction.
   *
   * @param e - Slider input event.
   */
  function handleVolInput(e: Event) {
    const val = Number((e.target as HTMLInputElement).value)
    volVal = val
    isDraggingVol = true
    lockVolumeWithGracePeriod()
    if (!volThrottleTimer) {
      SendMediaControl(`set_volume:${val}:${media.sourceApp || ''}`)
      volThrottleTimer = setTimeout(() => {
        volThrottleTimer = null
      }, 75)
    }
  }

  /**
   * Commits the volume change to backend and media store when interaction ends.
   *
   * @param e - Slider change event.
   */
  function handleVolChange(e: Event) {
    const val = Number((e.target as HTMLInputElement).value)
    if (volThrottleTimer) clearTimeout(volThrottleTimer)
    volThrottleTimer = null
    volVal = val
    lockVolumeWithGracePeriod()
    SendMediaControl(`set_volume:${val}:${media.sourceApp || ''}`)
    globalMediaStore.update((m) => ({ ...m, volume: val }))
    isDraggingVol = false
  }

  /**
   * Handles pointer down event on volume slider, setting dragging and lock state.
   */
  function handleVolPointerDown() {
    isDraggingVol = true
    lockVolumeWithGracePeriod()
  }

  /**
   * Handles pointer up event on volume slider, releasing dragging state.
   */
  function handleVolPointerUp() {
    isDraggingVol = false
    lockVolumeWithGracePeriod()
  }

  let isScrubHovering = $state(false)
  let scrubHoverPercent = $state(0)
  let scrubHoverTimeMs = $state(0)

  /**
   * Tracks cursor/pointer position along the timeline scrubber to render a live timestamp preview bubble.
   *
   * @param e - Pointer movement event over the scrubber container.
   */
  function handleScrubPointerMove(e: PointerEvent) {
    if (media.durationMs <= 0) return
    const target = e.currentTarget as HTMLElement
    const rect = target.getBoundingClientRect()
    if (rect.width <= 0) return
    const ratio = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width))
    scrubHoverPercent = ratio * 100
    scrubHoverTimeMs = Math.round(ratio * media.durationMs)
    isScrubHovering = true
  }

  /**
   * Hides the timestamp preview bubble when pointer departs the waveform scrubber track.
   */
  function handleScrubPointerLeave() {
    isScrubHovering = false
  }

  /**
   * Converts millisecond playback duration into standard "M:SS" or "H:MM:SS" format.
   *
   * @param ms - Duration in milliseconds.
   * @returns Formatted time string.
   */
  let currentPos = $derived(isDraggingSeek ? seekVal : localPosMs)

  let progressPercent = $derived(
    media.durationMs > 0
      ? Math.min(100, Math.max(0, (currentPos / media.durationMs) * 100))
      : 0
  )

  let currentVol = $derived(
    isDraggingVol || isVolLocked ? volVal : (media.volume ?? 50)
  )

  let miniTitleNode = $state<HTMLElement | null>(null)
  let expandedTitleNode = $state<HTMLElement | null>(null)
  let expandedArtistNode = $state<HTMLElement | null>(null)

  let isMiniTitleOverflowing = $state(false)
  let miniTitleDuration = $state(8)

  let isExpandedTitleOverflowing = $state(false)
  let expandedTitleDuration = $state(8)

  let isExpandedArtistOverflowing = $state(false)
  let expandedArtistDuration = $state(8)

  /**
   * Calculates text overflow metrics and configures the marquee animation speed.
   *
   * @param node Target element to evaluate
   * @returns Object containing overflow status and duration
   */
  function measureMarquee(node: HTMLElement | null): {
    overflowing: boolean
    duration: number
  } {
    if (!node || !node.parentElement) {
      return { overflowing: false, duration: 8 }
    }
    const containerWidth = node.parentElement.clientWidth
    const textNode =
      (node.querySelector('.marquee-text') as HTMLElement) || node
    const contentWidth = textNode.scrollWidth || node.scrollWidth
    const diff = contentWidth - containerWidth

    if (diff > 8 && containerWidth > 0) {
      const dist = Math.ceil(contentWidth + 40)
      const scrollTime = dist / 28
      const duration = Math.max(8, Math.min(30, Math.round(scrollTime + 4)))
      return { overflowing: true, duration }
    }
    return { overflowing: false, duration: 8 }
  }

  /**
   * Observes and updates marquee metrics when track information or element bounds change.
   */
  function handleTitleMarqueeEffect() {
    if (!active) return
    const _title = media.title
    const _artist = media.artist
    const _expanded = expanded
    const _mini = miniTitleNode
    const _exp = expandedTitleNode
    const _expArtist = expandedArtistNode

    let rafId: number | null = null

    function evaluate() {
      if (!_expanded && _mini) {
        const res = measureMarquee(_mini)
        isMiniTitleOverflowing = res.overflowing
        miniTitleDuration = res.duration
      } else if (_expanded) {
        if (_exp) {
          const res = measureMarquee(_exp)
          isExpandedTitleOverflowing = res.overflowing
          expandedTitleDuration = res.duration
        }
        if (_expArtist) {
          const res = measureMarquee(_expArtist)
          isExpandedArtistOverflowing = res.overflowing
          expandedArtistDuration = res.duration
        }
      }
    }

    rafId = requestAnimationFrame(evaluate)

    const ro = new ResizeObserver(() => {
      evaluate()
    })

    if (_mini?.parentElement) {
      ro.observe(_mini.parentElement)
    }
    if (_exp?.parentElement) {
      ro.observe(_exp.parentElement)
    }
    if (_expArtist?.parentElement) {
      ro.observe(_expArtist.parentElement)
    }

    return () => {
      if (rafId !== null) cancelAnimationFrame(rafId)
      ro.disconnect()
    }
  }
  $effect(handleTitleMarqueeEffect)
</script>

<div
  data-vinta="media-widget"
  class="media-container {expanded ? 'expanded' : 'minimal'}"
  class:is-glance={glanceMode}
  class:is-glance-1x1={glanceMode && widgetSize === '1x1'}
>
  {#snippet minimal()}
    <MediaMinimalView
      {media}
      {active}
      {glanceMode}
      {widgetSize}
      {displayAlbumArt}
      {imgLoadFailed}
      {trackTexture}
      {appBrand}
      {isMiniTitleOverflowing}
      {miniTitleDuration}
      bind:miniTitleNode
      {isDraggingSeek}
      {progressPercent}
      currentLyricLine={currentLyricInfo.text}
      currentLyricWords={currentLyricInfo.words}
      lyricStartMs={currentLyricInfo.startMs}
      lyricEndMs={currentLyricInfo.endMs}
      lyricPosMs={currentPos + effectiveLyricsOffsetMs}
      onImgError={handleImgError}
      onControl={handleControl}
      onTogglePinSource={togglePinCurrentSource}
    />
  {/snippet}

  {#snippet expandedContent()}
    <MediaExpandedView
      {media}
      {displayAlbumArt}
      {imgLoadFailed}
      {isArtUpscaled}
      {cardTintColor}
      {trackTexture}
      {appBrand}
      bind:isSessionMenuOpen
      bind:isAudioMixerOpen
      bind:isLyricsOpen
      {lyricsResult}
      {isLyricsLoading}
      lyricsOffsetMs={effectiveLyricsOffsetMs}
      currentLyricLine={currentLyricInfo.text}
      currentLyricWords={currentLyricInfo.words}
      lyricStartMs={currentLyricInfo.startMs}
      lyricEndMs={currentLyricInfo.endMs}
      onRefreshLyrics={handleRefreshLyrics}
      {isExpandedArtistOverflowing}
      {expandedArtistDuration}
      bind:expandedArtistNode
      {isExpandedTitleOverflowing}
      {expandedTitleDuration}
      bind:expandedTitleNode
      {currentVol}
      {currentPos}
      {progressPercent}
      {isDraggingSeek}
      {isScrubHovering}
      {seekVal}
      {scrubHoverPercent}
      {scrubHoverTimeMs}
      onImgError={handleImgError}
      onControl={handleControl}
      onTogglePinSource={togglePinCurrentSource}
      onToggleSessionMenu={toggleSessionMenu}
      onToggleAudioMixer={toggleAudioMixer}
      onToggleLyrics={toggleLyrics}
      onSeekToMs={handleSeekToMs}
      onVolPointerDown={handleVolPointerDown}
      onVolPointerUp={handleVolPointerUp}
      onVolInput={handleVolInput}
      onVolChange={handleVolChange}
      onScrubPointerMove={handleScrubPointerMove}
      onScrubPointerLeave={handleScrubPointerLeave}
      onSeekStart={handleSeekStart}
      onSeekInput={handleSeekInput}
      onSeekCommit={handleSeekCommit}
      onFocusApp={handleFocusApp}
    />
  {/snippet}

  {#if glanceMode}
    {@render minimal()}
  {:else}
    <IslandPage {expanded} {minimal} {expandedContent} />
  {/if}
</div>

<style src="./styles/MediaPlayer.css"></style>
