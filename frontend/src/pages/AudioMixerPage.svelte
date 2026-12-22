<!--
  @fileoverview Standalone Audio Mixer page for output/input device switching,
  speaker and microphone testing, per-application volume control, ambient
  soundscapes, and webcam preview.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 148, h: 34, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 460, r: 28 }
  }
</script>

<script lang="ts">
  import { onMount } from 'svelte'
  import { SvelteMap } from 'svelte/reactivity'
  import {
    Camera,
    CloudRain,
    FlipHorizontal2,
    Headphones,
    Mic,
    MicOff,
    Pause,
    Play,
    Radio,
    RefreshCw,
    SlidersHorizontal,
    Speaker,
    Volume1,
    Volume2,
    VolumeX,
    Waves
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import CustomSelect from '../components/CustomSelect.svelte'
  import { isIslandHiddenStore, tStore } from '../store'
  import { islandTooltip } from '../services/islandTooltip'
  import { resolveAppBrand } from '../services/iconService'
  import {
    audioEndpointsStore,
    audioMixerActiveTabStore,
    audioSessionsStore,
    captureEndpointsStore,
    masterMuteStore,
    masterVolumeStore,
    micMutedStore,
    micPeakStore,
    playSpeakerTestChime,
    refreshAudioEndpoints,
    refreshAudioSessions,
    refreshCaptureEndpoints,
    refreshMasterAudioState,
    refreshMicState,
    setAppVolume,
    setMasterVolume,
    startMixerEvents,
    switchDefaultCaptureEndpoint,
    switchDefaultEndpoint,
    toggleAppMute,
    toggleMasterMute,
    toggleMicMute,
    type AudioMixerTab
  } from '../stores/audioMixer'
  import {
    playPreset,
    setSoundscapeVolume,
    soundscapeStore,
    toggleSoundscape,
    type SoundscapePreset
  } from '../services/soundscapeService'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let activeTab = $derived($audioMixerActiveTabStore)
  let sessions = $derived($audioSessionsStore)
  let endpoints = $derived($audioEndpointsStore)
  let captureEndpoints = $derived($captureEndpointsStore)
  let masterVol = $derived($masterVolumeStore)
  let masterMuted = $derived($masterMuteStore)
  let micMuted = $derived($micMutedStore)
  let nativeMicPeak = $derived($micPeakStore)
  let soundscape = $derived($soundscapeStore)

  let tabItems = $derived([
    {
      id: 'devices' as AudioMixerTab,
      label: $tStore('mixer.tab_devices'),
      icon: Speaker
    },
    {
      id: 'apps' as AudioMixerTab,
      label: $tStore('mixer.tab_apps'),
      icon: SlidersHorizontal
    },
    {
      id: 'camera' as AudioMixerTab,
      label: $tStore('mixer.tab_camera'),
      icon: Camera
    }
  ])

  let defaultEndpointId = $derived(
    endpoints.find((ep) => ep.isDefault)?.id ?? endpoints[0]?.id ?? ''
  )
  let endpointSelectOptions = $derived(
    endpoints.map((ep) => ({
      value: ep.id,
      label: ep.name
    }))
  )

  let defaultCaptureId = $derived(
    captureEndpoints.find((ep) => ep.isDefault)?.id ??
      captureEndpoints[0]?.id ??
      ''
  )
  let captureSelectOptions = $derived(
    captureEndpoints.map((ep) => ({
      value: ep.id,
      label: ep.name
    }))
  )

  let displaySessions = $derived.by(() => {
    const list = sessions || []
    const map = new SvelteMap<number, (typeof list)[0]>()
    for (const s of list) {
      if (!map.has(s.pid)) {
        map.set(s.pid, s)
      } else {
        const existing = map.get(s.pid)!
        if (s.peak > existing.peak) {
          map.set(s.pid, s)
        }
      }
    }
    return Array.from(map.values())
  })

  // Master volume drag & grace lock
  let masterVolLockTimer: ReturnType<typeof setTimeout> | null = null

  // Speaker & mic test state
  let isSpeakerTesting = $state(false)
  let speakerTestTimer: ReturnType<typeof setTimeout> | null = null
  let isMicTesting = $state(false)
  let isMicMonitorOn = $state(false)
  let micErrorKey = $state<string | null>(null)
  let liveMicLevel = $state(0)
  let micTestStream: MediaStream | null = null
  let micTestCtx: AudioContext | null = null
  let micTestGain: GainNode | null = null
  let micTestRaf: number | null = null

  let displayedMicLevel = $derived(
    micMuted ? 0 : Math.min(1, Math.max(0, isMicTesting ? liveMicLevel : nativeMicPeak))
  )

  // Camera state
  let cameras = $state<{ value: string; label: string }[]>([])
  let selectedCameraId = $state('')
  let cameraVideoEl = $state<HTMLVideoElement | null>(null)
  let cameraStream: MediaStream | null = null
  let cameraLoading = $state(false)
  let cameraErrorKey = $state<string | null>(null)
  let cameraResolution = $state('')
  let cameraMirrored = $state(false)
  let activeStreamDeviceId = ''
  let cameraRequestSeq = 0

  function lockMasterVolumeBriefly() {
    if (masterVolLockTimer) clearTimeout(masterVolLockTimer)
    masterVolLockTimer = setTimeout(() => {
      masterVolLockTimer = null
    }, 850)
  }

  function stopMicTest() {
    isMicTesting = false
    isMicMonitorOn = false
    liveMicLevel = 0
    if (micTestRaf !== null) {
      cancelAnimationFrame(micTestRaf)
      micTestRaf = null
    }
    if (micTestGain) {
      try {
        micTestGain.disconnect()
      } catch {
        // Ignore already disconnected node
      }
      micTestGain = null
    }
    if (micTestStream) {
      for (const track of micTestStream.getTracks()) {
        track.stop()
      }
      micTestStream = null
    }
    if (micTestCtx) {
      void micTestCtx.close()
      micTestCtx = null
    }
  }

  function toggleMicMonitor() {
    if (!micTestGain || !micTestCtx) return
    isMicMonitorOn = !isMicMonitorOn
    if (isMicMonitorOn && micTestCtx.state === 'suspended') {
      void micTestCtx.resume()
    }
    micTestGain.gain.setValueAtTime(
      isMicMonitorOn ? 0.9 : 0,
      micTestCtx.currentTime
    )
  }

  async function toggleMicTest() {
    if (isMicTesting) {
      stopMicTest()
      micErrorKey = null
      return
    }
    micErrorKey = null
    if (
      typeof navigator === 'undefined' ||
      !navigator.mediaDevices?.getUserMedia
    ) {
      micErrorKey = 'mixer.mic_unavailable'
      return
    }
    try {
      const audioConstraints = {
        echoCancellation: false,
        noiseSuppression: false,
        autoGainControl: false
      }
      let stream: MediaStream
      try {
        stream = await navigator.mediaDevices.getUserMedia({
          audio: audioConstraints
        })
      } catch {
        stream = await navigator.mediaDevices.getUserMedia({ audio: true })
      }
      const AudioCtx =
        window.AudioContext ||
        (window as unknown as { webkitAudioContext?: typeof AudioContext })
          .webkitAudioContext
      if (!AudioCtx) {
        for (const track of stream.getTracks()) track.stop()
        micErrorKey = 'mixer.mic_unavailable'
        return
      }
      const ctx = new AudioCtx()
      if (ctx.state === 'suspended') {
        await ctx.resume()
      }
      const source = ctx.createMediaStreamSource(stream)
      const analyser = ctx.createAnalyser()
      const monitorGain = ctx.createGain()
      analyser.fftSize = 256
      monitorGain.gain.setValueAtTime(0, ctx.currentTime)
      source.connect(analyser)
      source.connect(monitorGain)
      monitorGain.connect(ctx.destination)
      const data = new Uint8Array(analyser.frequencyBinCount)

      micTestStream = stream
      micTestCtx = ctx
      micTestGain = monitorGain
      isMicMonitorOn = false
      isMicTesting = true

      const tick = () => {
        if (!isMicTesting) return
        analyser.getByteTimeDomainData(data)
        let peak = 0
        for (let i = 0; i < data.length; i++) {
          const amp = Math.abs(data[i] - 128) / 128
          if (amp > peak) peak = amp
        }
        liveMicLevel = Math.min(1, peak * 2.2)
        micTestRaf = requestAnimationFrame(tick)
      }
      micTestRaf = requestAnimationFrame(tick)
      void refreshCaptureEndpoints()
    } catch (err) {
      stopMicTest()
      const name = err instanceof DOMException ? err.name : ''
      if (name === 'NotAllowedError' || name === 'PermissionDeniedError') {
        micErrorKey = 'mixer.mic_permission_denied'
      } else if (name === 'NotFoundError' || name === 'DevicesNotFoundError') {
        micErrorKey = 'mixer.no_input_devices'
      } else {
        micErrorKey = 'mixer.mic_unavailable'
      }
    }
  }

  function stopCameraStream() {
    cameraRequestSeq++
    activeStreamDeviceId = ''
    cameraLoading = false
    cameraResolution = ''
    if (cameraStream) {
      for (const track of cameraStream.getTracks()) {
        track.stop()
      }
      cameraStream = null
    }
    if (cameraVideoEl) {
      cameraVideoEl.srcObject = null
    }
  }

  async function enumerateCameras() {
    if (
      typeof navigator === 'undefined' ||
      !navigator.mediaDevices?.enumerateDevices
    ) {
      cameras = []
      return
    }
    try {
      const list = await navigator.mediaDevices.enumerateDevices()
      const videoInputs = list
        .filter((d) => d.kind === 'videoinput')
        .map((d, idx) => ({
          value: d.deviceId,
          label: d.label || `Camera ${idx + 1}`
        }))
      cameras = videoInputs
      if (
        videoInputs.length > 0 &&
        !videoInputs.some((c) => c.value === selectedCameraId)
      ) {
        selectedCameraId = videoInputs[0].value
      }
    } catch {
      cameras = []
    }
  }

  async function startCameraPreview(deviceId?: string) {
    if (cameraStream && deviceId && activeStreamDeviceId === deviceId) {
      return
    }
    stopCameraStream()
    cameraErrorKey = null
    if (
      typeof navigator === 'undefined' ||
      !navigator.mediaDevices?.getUserMedia
    ) {
      cameraErrorKey = 'mixer.camera_unavailable'
      return
    }

    const reqId = ++cameraRequestSeq
    cameraLoading = true
    try {
      const videoConstraints = deviceId
        ? { deviceId: { exact: deviceId } }
        : {}
      const stream = await navigator.mediaDevices.getUserMedia({
        video: videoConstraints,
        audio: false
      })
      if (reqId !== cameraRequestSeq || !expanded || activeTab !== 'camera') {
        for (const track of stream.getTracks()) track.stop()
        return
      }
      cameraStream = stream
      if (cameraVideoEl) {
        cameraVideoEl.srcObject = stream
        await cameraVideoEl.play().catch(() => {})
      }
      const track = stream.getVideoTracks()[0]
      const settings = track?.getSettings()
      activeStreamDeviceId = settings?.deviceId || deviceId || ''
      if (settings?.width && settings?.height) {
        cameraResolution = `${settings.width} x ${settings.height}`
      }
      if (settings?.deviceId && settings.deviceId !== selectedCameraId) {
        selectedCameraId = settings.deviceId
      }
      await enumerateCameras()
    } catch (err) {
      if (reqId !== cameraRequestSeq) return
      const name = err instanceof DOMException ? err.name : ''
      if (name === 'NotAllowedError' || name === 'PermissionDeniedError') {
        cameraErrorKey = 'mixer.camera_permission_denied'
      } else if (name === 'NotFoundError' || name === 'DevicesNotFoundError') {
        cameraErrorKey = 'mixer.no_cameras'
      } else {
        cameraErrorKey = 'mixer.camera_unavailable'
      }
    } finally {
      if (reqId === cameraRequestSeq) {
        cameraLoading = false
      }
    }
  }

  function manageCameraLifecycleEffect() {
    if (expanded && activeTab === 'camera') {
      void startCameraPreview(selectedCameraId || undefined)
    } else {
      stopCameraStream()
    }
    if (!expanded || activeTab !== 'devices') {
      stopMicTest()
    }
  }
  $effect(manageCameraLifecycleEffect)

  function manageMixerPollingEffect() {
    if (!expanded || $isIslandHiddenStore) return
    return startMixerEvents()
  }
  $effect(manageMixerPollingEffect)

  onMount(() => {
    return () => {
      if (masterVolLockTimer) clearTimeout(masterVolLockTimer)
      if (speakerTestTimer) clearTimeout(speakerTestTimer)
      stopMicTest()
      stopCameraStream()
    }
  })

  function handleTabChange(val: string) {
    $audioMixerActiveTabStore = val as AudioMixerTab
  }

  function handleRefresh() {
    void refreshAudioEndpoints()
    void refreshCaptureEndpoints()
    void refreshAudioSessions()
    void refreshMasterAudioState()
    void refreshMicState()
    if (activeTab === 'camera') {
      void startCameraPreview(selectedCameraId || undefined)
    }
  }

  function handleSpeakerTest() {
    playSpeakerTestChime()
    isSpeakerTesting = true
    if (speakerTestTimer) clearTimeout(speakerTestTimer)
    speakerTestTimer = setTimeout(() => {
      isSpeakerTesting = false
      speakerTestTimer = null
    }, 900)
  }

  function handleMasterPointerDown(e: PointerEvent) {
    e.stopPropagation()
    lockMasterVolumeBriefly()
  }

  function handleMasterPointerUp(e: PointerEvent) {
    e.stopPropagation()
    lockMasterVolumeBriefly()
  }

  function handleMasterVolInput(e: Event) {
    const val = Number((e.target as HTMLInputElement).value)
    if (val > 0 && masterMuted) {
      $masterMuteStore = false
    }
    lockMasterVolumeBriefly()
    void setMasterVolume(val)
  }

  function handleMasterToggleMute() {
    lockMasterVolumeBriefly()
    void toggleMasterMute()
  }

  function handleAppVolInput(pid: number, e: Event) {
    const val = Number((e.target as HTMLInputElement).value)
    void setAppVolume(pid, val)
  }

  function handleEndpointSelect(endpointId: string) {
    if (!endpointId) return
    void switchDefaultEndpoint(endpointId)
  }

  function handleCaptureSelect(endpointId: string) {
    if (!endpointId) return
    const wasTesting = isMicTesting
    if (wasTesting) {
      stopMicTest()
    }
    void switchDefaultCaptureEndpoint(endpointId)
    if (wasTesting) {
      setTimeout(() => {
        if (expanded && activeTab === 'devices') {
          void toggleMicTest()
        }
      }, 280)
    }
  }

  function handleCameraSelect(deviceId: string) {
    if (!deviceId || deviceId === selectedCameraId) return
    selectedCameraId = deviceId
  }

  function handleSoundscapeVolInput(e: Event) {
    const val = Number((e.target as HTMLInputElement).value)
    setSoundscapeVolume(val)
  }

  function handleSelectPreset(preset: SoundscapePreset) {
    if (soundscape.preset === preset && soundscape.isPlaying) {
      playPreset('none')
    } else {
      playPreset(preset)
    }
  }
</script>

<div class="audio-mixer-page" data-vinta="audio-mixer-page">
  <IslandPage {expanded}>
    {#snippet minimal()}
      <div class="mixer-minimal-pill">
        {#if masterMuted || masterVol === 0}
          <VolumeX size={16} class="mixer-minimal-icon is-muted" />
        {:else if masterVol > 50}
          <Volume2 size={16} class="mixer-minimal-icon" />
        {:else}
          <Volume1 size={16} class="mixer-minimal-icon" />
        {/if}
        <span class="mixer-minimal-label">
          {masterMuted ? 0 : Math.round(masterVol)}%
        </span>
      </div>
    {/snippet}

    {#snippet expandedContent()}
      <div class="mixer-page-content">
        <ScrollView class="mixer-page-scroll">
          <PageHeader title={$tStore('mixer.title')} />

          <div class="mixer-tabs-row">
            <div class="mixer-page-tabs" role="tablist">
              {#each tabItems as tab (tab.id)}
                {@const TabIcon = tab.icon}
                <button
                  type="button"
                  role="tab"
                  aria-selected={activeTab === tab.id}
                  class="mixer-tab-pill"
                  class:is-active={activeTab === tab.id}
                  onclick={() => handleTabChange(tab.id)}
                >
                  <TabIcon size={12} />
                  <span class="mixer-tab-label">{tab.label}</span>
                </button>
              {/each}
            </div>

            <HeaderActionButton
              variant="ghost"
              tooltip={$tStore('mixer.refresh')}
              ariaLabel={$tStore('mixer.refresh')}
              onclick={handleRefresh}
            >
              <RefreshCw size={14} />
            </HeaderActionButton>
          </div>

          <div class="mixer-page-body">
            {#if activeTab === 'devices'}
              <!-- Output Card -->
              <BentoCard variant="group">
                <div class="mixer-io-card">
                  <div class="mixer-io-top-row">
                    <button
                      type="button"
                      class="mixer-mute-circle"
                      class:is-muted={masterMuted}
                      onclick={handleMasterToggleMute}
                      use:islandTooltip={{
                        text: masterMuted
                          ? $tStore('mixer.unmute_master')
                          : $tStore('mixer.mute_master')
                      }}
                      aria-label={masterMuted
                        ? $tStore('mixer.unmute_master')
                        : $tStore('mixer.mute_master')}
                    >
                      {#if masterMuted || masterVol === 0}
                        <VolumeX size={18} />
                      {:else if masterVol > 50}
                        <Volume2 size={18} />
                      {:else}
                        <Volume1 size={18} />
                      {/if}
                    </button>

                    <div class="mixer-master-info">
                      <div class="mixer-master-header">
                        <span class="mixer-section-title">
                          {$tStore('mixer.speakers_label')}
                        </span>
                        <span class="mixer-readout">
                          {masterMuted ? 0 : Math.round(masterVol)}%
                        </span>
                      </div>
                      <div class="mixer-slider-track no-swipe">
                        <div class="mixer-slider-rail">
                          <div
                            class="mixer-slider-fill"
                            style="width: {masterMuted ? 0 : masterVol}%;"
                          ></div>
                        </div>
                        <span
                          class="mixer-slider-thumb"
                          style="left: {masterMuted ? 0 : masterVol}%;"
                          aria-hidden="true"
                        ></span>
                        <input
                          type="range"
                          min="0"
                          max="100"
                          step="1"
                          value={masterMuted ? 0 : masterVol}
                          class="mixer-slider-input no-swipe"
                          aria-label={$tStore('mixer.master_output')}
                          onpointerdown={handleMasterPointerDown}
                          onpointerup={handleMasterPointerUp}
                          onpointercancel={handleMasterPointerUp}
                          oninput={handleMasterVolInput}
                        />
                      </div>
                    </div>
                  </div>

                  <div class="mixer-device-control-row">
                    <div class="mixer-select-wrap">
                      {#if endpoints.length === 0}
                        <div class="mixer-inline-empty">
                          <Speaker size={14} />
                          <span>{$tStore('mixer.no_output_devices')}</span>
                        </div>
                      {:else}
                        <CustomSelect
                          options={endpointSelectOptions}
                          value={defaultEndpointId}
                          placeholder={$tStore(
                            'mixer.select_output_placeholder'
                          )}
                          onChange={handleEndpointSelect}
                        />
                      {/if}
                    </div>

                    <button
                      type="button"
                      class="mixer-test-btn"
                      class:is-active={isSpeakerTesting}
                      disabled={endpoints.length === 0}
                      onclick={handleSpeakerTest}
                      use:islandTooltip={{
                        text: $tStore('mixer.test_speaker_tooltip')
                      }}
                    >
                      <span>
                        {isSpeakerTesting
                          ? $tStore('mixer.testing')
                          : $tStore('mixer.test')}
                      </span>
                    </button>
                  </div>
                </div>
              </BentoCard>

              <!-- Input Card -->
              <BentoCard variant="group">
                <div class="mixer-io-card">
                  <div class="mixer-io-top-row">
                    <button
                      type="button"
                      class="mixer-mute-circle"
                      class:is-muted={micMuted}
                      class:is-live={!micMuted && isMicTesting}
                      onclick={() => void toggleMicMute()}
                      use:islandTooltip={{
                        text: micMuted
                          ? $tStore('mixer.unmute_mic')
                          : $tStore('mixer.mute_mic')
                      }}
                      aria-label={micMuted
                        ? $tStore('mixer.unmute_mic')
                        : $tStore('mixer.mute_mic')}
                    >
                      {#if micMuted}
                        <MicOff size={18} />
                      {:else}
                        <Mic size={18} />
                      {/if}
                    </button>

                    <div class="mixer-master-info">
                      <div class="mixer-master-header">
                        <span class="mixer-section-title">
                          {$tStore('mixer.microphone_label')}
                        </span>
                        <span
                          class="mixer-status-label"
                          class:is-muted={micMuted}
                        >
                          {micMuted
                            ? $tStore('mixer.mic_muted')
                            : $tStore('mixer.mic_on')}
                        </span>
                      </div>
                      <div class="mixer-level-rail" aria-hidden="true">
                        <div
                          class="mixer-level-fill"
                          style="transform: scaleX({displayedMicLevel});"
                        ></div>
                      </div>
                    </div>
                  </div>

                  <div class="mixer-device-control-row">
                    <div class="mixer-select-wrap">
                      {#if captureEndpoints.length === 0}
                        <div class="mixer-inline-empty">
                          <Mic size={14} />
                          <span>{$tStore('mixer.no_input_devices')}</span>
                        </div>
                      {:else}
                        <CustomSelect
                          options={captureSelectOptions}
                          value={defaultCaptureId}
                          placeholder={$tStore(
                            'mixer.select_input_placeholder'
                          )}
                          onChange={handleCaptureSelect}
                        />
                      {/if}
                    </div>

                    {#if isMicTesting}
                      <button
                        type="button"
                        class="mixer-test-btn"
                        class:is-active={isMicMonitorOn}
                        onclick={toggleMicMonitor}
                        use:islandTooltip={{
                          text: isMicMonitorOn
                            ? $tStore('mixer.mic_monitor_off')
                            : $tStore('mixer.mic_monitor_on')
                        }}
                        aria-label={isMicMonitorOn
                          ? $tStore('mixer.mic_monitor_off')
                          : $tStore('mixer.mic_monitor_on')}
                      >
                        <Headphones size={14} />
                      </button>
                    {/if}

                    <button
                      type="button"
                      class="mixer-test-btn"
                      class:is-active={isMicTesting}
                      disabled={captureEndpoints.length === 0}
                      onclick={() => void toggleMicTest()}
                      use:islandTooltip={{
                        text: $tStore('mixer.test_mic_tooltip')
                      }}
                    >
                      <span>
                        {isMicTesting
                          ? $tStore('mixer.stop_test')
                          : $tStore('mixer.test')}
                      </span>
                    </button>
                  </div>

                  {#if micErrorKey}
                    <p class="mixer-inline-error">{$tStore(micErrorKey)}</p>
                  {/if}
                </div>
              </BentoCard>

              <!-- Ambience Card -->
              <BentoCard variant="group">
                <div class="mixer-soundscape-panel">
                  <div class="mixer-preset-grid">
                    <button
                      type="button"
                      class="mixer-preset-btn"
                      class:is-active={soundscape.preset === 'brown'}
                      onclick={() => handleSelectPreset('brown')}
                      use:islandTooltip={{
                        text: $tStore('mixer.preset_brown_desc')
                      }}
                    >
                      <Waves size={14} />
                      <span>{$tStore('mixer.preset_brown')}</span>
                    </button>

                    <button
                      type="button"
                      class="mixer-preset-btn"
                      class:is-active={soundscape.preset === 'rain'}
                      onclick={() => handleSelectPreset('rain')}
                      use:islandTooltip={{
                        text: $tStore('mixer.preset_rain_desc')
                      }}
                    >
                      <CloudRain size={14} />
                      <span>{$tStore('mixer.preset_rain')}</span>
                    </button>

                    <button
                      type="button"
                      class="mixer-preset-btn"
                      class:is-active={soundscape.preset === 'static'}
                      onclick={() => handleSelectPreset('static')}
                      use:islandTooltip={{
                        text: $tStore('mixer.preset_static_desc')
                      }}
                    >
                      <Radio size={14} />
                      <span>{$tStore('mixer.preset_static')}</span>
                    </button>
                  </div>

                  <div class="mixer-soundscape-row">
                    <button
                      type="button"
                      class="mixer-play-btn"
                      onclick={toggleSoundscape}
                      use:islandTooltip={{
                        text: soundscape.isPlaying
                          ? $tStore('mixer.pause_ambience')
                          : $tStore('mixer.play_ambience')
                      }}
                      aria-label={soundscape.isPlaying
                        ? $tStore('mixer.pause_ambience')
                        : $tStore('mixer.play_ambience')}
                    >
                      {#if soundscape.isPlaying}
                        <Pause size={14} />
                      {:else}
                        <Play size={14} />
                      {/if}
                    </button>

                    <div class="mixer-slider-track no-swipe">
                      <div class="mixer-slider-rail">
                        <div
                          class="mixer-slider-fill"
                          style="width: {soundscape.volume}%;"
                        ></div>
                      </div>
                      <span
                        class="mixer-slider-thumb"
                        style="left: {soundscape.volume}%;"
                        aria-hidden="true"
                      ></span>
                      <input
                        type="range"
                        min="0"
                        max="100"
                        step="1"
                        value={soundscape.volume}
                        class="mixer-slider-input no-swipe"
                        aria-label={$tStore('mixer.tab_ambience')}
                        onpointerdown={(e) => e.stopPropagation()}
                        oninput={handleSoundscapeVolInput}
                      />
                    </div>

                    <span class="mixer-readout">{soundscape.volume}%</span>

                    {#if soundscape.isDucked}
                      <span class="mixer-ducked-badge">
                        {$tStore('mixer.ducked')}
                      </span>
                    {/if}
                  </div>
                </div>
              </BentoCard>
            {:else if activeTab === 'apps'}
              <BentoCard variant="group">
                {#if displaySessions.length === 0}
                  <div class="mixer-empty-state">
                    <SlidersHorizontal size={16} />
                    <span>{$tStore('mixer.no_app_streams')}</span>
                  </div>
                {:else}
                  <div class="mixer-session-list">
                    {#each displaySessions as s, idx (s.pid + '-' + (s.processName || s.name) + '-' + idx)}
                      {@const brand = resolveAppBrand(s.processName || s.name)}
                      <div class="mixer-session-row">
                        <div class="mixer-app-icon-wrap">
                          {#if brand.icon}
                            <img
                              src={brand.icon}
                              alt={brand.name}
                              class="mixer-app-icon-img"
                              draggable="false"
                              decoding="async"
                            />
                          {:else}
                            <Volume2 size={14} />
                          {/if}
                        </div>

                        <div class="mixer-app-meta">
                          <span class="mixer-app-name">
                            {brand.name || s.name}
                          </span>
                          <span class="mixer-app-proc">
                            {s.processName || s.name}
                          </span>
                        </div>

                        <div class="mixer-peak-bar" aria-hidden="true">
                          <div
                            class="mixer-peak-fill"
                            style="transform: scaleY({s.isMuted
                              ? 0
                              : Math.min(1, Math.max(0, s.peak))});"
                          ></div>
                        </div>

                        <div class="mixer-slider-cluster">
                          <button
                            type="button"
                            class="mixer-mini-mute-btn"
                            class:is-muted={s.isMuted}
                            onclick={() => void toggleAppMute(s.pid, s.isMuted)}
                            use:islandTooltip={{
                              text: s.isMuted
                                ? $tStore('common.unmute')
                                : $tStore('media.mute')
                            }}
                            aria-label={s.isMuted
                              ? $tStore('common.unmute')
                              : $tStore('media.mute')}
                          >
                            {#if s.isMuted}
                              <VolumeX size={14} />
                            {:else if s.volume > 50}
                              <Volume2 size={14} />
                            {:else}
                              <Volume1 size={14} />
                            {/if}
                          </button>

                          <div class="mixer-slider-track no-swipe">
                            <div class="mixer-slider-rail">
                              <div
                                class="mixer-slider-fill"
                                style="width: {s.isMuted ? 0 : s.volume}%;"
                              ></div>
                            </div>
                            <span
                              class="mixer-slider-thumb"
                              style="left: {s.isMuted ? 0 : s.volume}%;"
                              aria-hidden="true"
                            ></span>
                            <input
                              type="range"
                              min="0"
                              max="100"
                              step="1"
                              value={s.isMuted ? 0 : s.volume}
                              class="mixer-slider-input no-swipe"
                              aria-label={brand.name || s.name}
                              onpointerdown={(e) => e.stopPropagation()}
                              oninput={(e) => handleAppVolInput(s.pid, e)}
                            />
                          </div>

                          <span class="mixer-readout">
                            {s.isMuted ? 0 : Math.round(s.volume)}%
                          </span>
                        </div>
                      </div>
                    {/each}
                  </div>
                {/if}
              </BentoCard>
            {:else if activeTab === 'camera'}
              <BentoCard variant="group">
                <div class="mixer-camera-panel">
                  <div class="mixer-camera-preview">
                    <video
                      bind:this={cameraVideoEl}
                      class="mixer-camera-video"
                      class:is-mirrored={cameraMirrored}
                      autoplay
                      playsinline
                      muted
                    ></video>
                    {#if cameraResolution}
                      <span class="mixer-camera-res">{cameraResolution}</span>
                    {/if}
                    {#if cameraLoading}
                      <div class="mixer-camera-overlay">
                        <Camera size={20} />
                        <span>{$tStore('mixer.camera_loading')}</span>
                      </div>
                    {:else if cameraErrorKey}
                      <div class="mixer-camera-overlay">
                        <Camera size={20} />
                        <span>{$tStore(cameraErrorKey)}</span>
                      </div>
                    {/if}
                  </div>

                  <div class="mixer-device-control-row">
                    <div class="mixer-select-wrap">
                      {#if cameras.length > 0}
                        <CustomSelect
                          options={cameras}
                          value={selectedCameraId}
                          placeholder={$tStore(
                            'mixer.select_camera_placeholder'
                          )}
                          onChange={handleCameraSelect}
                        />
                      {:else}
                        <div class="mixer-inline-empty">
                          <Camera size={14} />
                          <span>{$tStore('mixer.no_cameras')}</span>
                        </div>
                      {/if}
                    </div>

                    <button
                      type="button"
                      class="mixer-test-btn"
                      class:is-active={cameraMirrored}
                      onclick={() => (cameraMirrored = !cameraMirrored)}
                      use:islandTooltip={{
                        text: cameraMirrored
                          ? $tStore('mixer.unmirror_camera')
                          : $tStore('mixer.mirror_camera')
                      }}
                      aria-label={cameraMirrored
                        ? $tStore('mixer.unmirror_camera')
                        : $tStore('mixer.mirror_camera')}
                    >
                      <FlipHorizontal2 size={14} />
                    </button>
                  </div>

                  <p class="mixer-camera-hint">
                    {$tStore('mixer.camera_paused')}
                  </p>
                </div>
              </BentoCard>
            {/if}
          </div>
        </ScrollView>
      </div>
    {/snippet}
  </IslandPage>
</div>

<style src="./styles/AudioMixerPage.css"></style>
