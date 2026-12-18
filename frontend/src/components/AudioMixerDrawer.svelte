<!--
  @component AudioMixerDrawer
  @description Slide-out drawer displaying per-application volume sliders and audio output
  device selectors.
-->
<script lang="ts">
  import { onMount } from 'svelte'
  import { SvelteMap } from 'svelte/reactivity'
  import {
    Volume2,
    VolumeX,
    Volume1,
    Speaker,
    SlidersHorizontal,
    Waves,
    CloudRain,
    Radio,
    Play,
    Pause,
    Check
  } from 'lucide-svelte'
  import DrawerPanel from './DrawerPanel.svelte'
  import ScrollView from './ScrollView.svelte'
  import { globalMediaStore, tStore } from '../store'
  import { islandTooltip } from '../services/islandTooltip'
  import { resolveAppBrand } from '../services/iconService'
  import {
    audioSessionsStore,
    audioEndpointsStore,
    masterVolumeStore,
    masterMuteStore,
    setAppVolume,
    toggleAppMute,
    switchDefaultEndpoint,
    setMasterVolume,
    toggleMasterMute,
    startMixerEvents
  } from '../stores/audioMixer'
  import {
    soundscapeStore,
    playPreset,
    setSoundscapeVolume,
    toggleSoundscape,
    type SoundscapePreset
  } from '../services/soundscapeService'

  interface Props {
    onClose: () => void
  }

  let { onClose }: Props = $props()

  type MixerTab = 'apps' | 'ambience' | 'devices'
  let activeTab = $state<MixerTab>('apps')

  let media = $derived($globalMediaStore)
  let sessions = $derived($audioSessionsStore)
  let endpoints = $derived($audioEndpointsStore)
  let masterVol = $derived($masterVolumeStore)
  let masterMuted = $derived($masterMuteStore)
  let soundscape = $derived($soundscapeStore)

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

  function syncMasterAudioEffect() {
    if (media.volume !== undefined && $masterVolumeStore === 100) {
      $masterVolumeStore = media.volume
    }
    if (media.isMuted !== undefined) {
      $masterMuteStore = media.isMuted
    }
  }
  $effect(syncMasterAudioEffect)

  onMount(() => {
    const stopPolling = startMixerEvents()
    return () => {
      stopPolling()
    }
  })

  function handleMasterVolInput(e: Event) {
    const val = Number((e.target as HTMLInputElement).value)
    void setMasterVolume(val)
  }

  function handleAppVolInput(pid: number, e: Event) {
    const val = Number((e.target as HTMLInputElement).value)
    void setAppVolume(pid, val)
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

<DrawerPanel
  title={$tStore('mixer.title')}
  tag={activeTab === 'apps' ? displaySessions.length : undefined}
  closeTooltip={$tStore('common.close')}
  variant="embedded"
  {onClose}
>
  <div class="mixer-tab-row">
    <button
      class="mixer-tab-btn"
      class:is-active={activeTab === 'apps'}
      onclick={() => (activeTab = 'apps')}
    >
      <SlidersHorizontal size={12} />
      <span>{$tStore('mixer.tab_apps')}</span>
    </button>

    <button
      class="mixer-tab-btn"
      class:is-active={activeTab === 'ambience'}
      onclick={() => (activeTab = 'ambience')}
    >
      <Waves size={12} />
      <span>{$tStore('mixer.tab_ambience')}</span>
    </button>

    <button
      class="mixer-tab-btn"
      class:is-active={activeTab === 'devices'}
      onclick={() => (activeTab = 'devices')}
    >
      <Speaker size={12} />
      <span>{$tStore('mixer.tab_devices')}</span>
    </button>
  </div>

  <ScrollView class="mixer-drawer-scroll">
    <div class="mixer-content-area">
      {#key activeTab}
        <div class="mixer-tab-transition">
          {#if activeTab === 'apps'}
            <!-- Master Audio Card -->
            <div class="master-volume-card">
              <div class="master-label-group">
                <button
                  class="mini-mute-btn"
                  class:is-muted={masterMuted}
                  onclick={() => void toggleMasterMute()}
                  use:islandTooltip={{
                    text: masterMuted
                      ? $tStore('mixer.unmute_master')
                      : $tStore('mixer.mute_master')
                  }}
                  aria-label={masterMuted
                    ? $tStore('mixer.unmute_master')
                    : $tStore('mixer.mute_master')}
                >
                  {#if masterMuted}
                    <VolumeX size={14} />
                  {:else if masterVol > 50}
                    <Volume2 size={14} />
                  {:else}
                    <Volume1 size={14} />
                  {/if}
                </button>
                <span class="master-title">{$tStore('mixer.master')}</span>
              </div>

              <div class="session-slider-cluster">
                <div class="slider-track-wrap">
                  <div
                    class="slider-track-fill"
                    style="width: {masterMuted ? 0 : masterVol}%;"
                  ></div>
                  <input
                    type="range"
                    min="0"
                    max="100"
                    value={masterMuted ? 0 : masterVol}
                    class="slider-native-input"
                    oninput={handleMasterVolInput}
                  />
                </div>
                <span class="vol-readout-text">
                  {masterMuted ? 0 : Math.round(masterVol)}%
                </span>
              </div>
            </div>

            <!-- App Sessions List -->
            {#if displaySessions.length === 0}
              <div class="empty-mixer-state">
                <span>{$tStore('mixer.no_app_streams')}</span>
              </div>
            {:else}
              {#each displaySessions as s, idx (s.pid + '-' + (s.processName || s.name) + '-' + idx)}
                {@const brand = resolveAppBrand(s.processName || s.name)}
                <div class="app-session-item">
                  <div class="app-icon-wrap">
                    {#if brand.icon}
                      <img
                        src={brand.icon}
                        alt={brand.name}
                        class="app-icon-img"
                        draggable="false"
                        decoding="async"
                      />
                    {:else}
                      <Volume2 size={12} class="app-fallback-icon" />
                    {/if}
                  </div>

                  <div class="app-name-wrap">
                    <span
                      class="app-name-text"
                      use:islandTooltip={{ text: brand.name || s.name }}
                    >
                      {brand.name || s.name}
                    </span>
                    <span
                      class="app-proc-text"
                      use:islandTooltip={{ text: s.processName || s.name }}
                    >
                      {s.processName || s.name}
                    </span>
                  </div>

                  <!-- Peak Meter Visualizer -->
                  <div class="session-peak-bar">
                    <div
                      class="session-peak-fill"
                      style="transform: scaleY({s.isMuted
                        ? 0
                        : Math.min(1, Math.max(0, s.peak))});"
                    ></div>
                  </div>

                  <div class="session-slider-cluster">
                    <button
                      class="mini-mute-btn"
                      class:is-muted={s.isMuted}
                      onclick={() => void toggleAppMute(s.pid, s.isMuted)}
                      use:islandTooltip={{
                        text: s.isMuted
                          ? $tStore('mixer.unmute')
                          : $tStore('mixer.mute')
                      }}
                      aria-label={s.isMuted
                        ? $tStore('mixer.unmute')
                        : $tStore('mixer.mute')}
                    >
                      {#if s.isMuted}
                        <VolumeX size={12} />
                      {:else if s.volume > 50}
                        <Volume2 size={12} />
                      {:else}
                        <Volume1 size={12} />
                      {/if}
                    </button>

                    <div class="slider-track-wrap">
                      <div
                        class="slider-track-fill"
                        style="width: {s.isMuted ? 0 : s.volume}%;"
                      ></div>
                      <input
                        type="range"
                        min="0"
                        max="100"
                        value={s.isMuted ? 0 : s.volume}
                        class="slider-native-input"
                        oninput={(e) => handleAppVolInput(s.pid, e)}
                      />
                    </div>

                    <span class="vol-readout-text">
                      {s.isMuted ? 0 : Math.round(s.volume)}%
                    </span>
                  </div>
                </div>
              {/each}
            {/if}
          {:else if activeTab === 'ambience'}
            <!-- Ambient Focus Soundscapes -->
            <div class="soundscape-panel">
              <div class="preset-pill-group">
                <button
                  class="preset-pill-btn"
                  class:is-active={soundscape.preset === 'brown'}
                  onclick={() => handleSelectPreset('brown')}
                  use:islandTooltip={{
                    text: $tStore('mixer.preset_brown_desc')
                  }}
                >
                  <Waves size={12} />
                  <span>{$tStore('mixer.preset_brown')}</span>
                </button>

                <button
                  class="preset-pill-btn"
                  class:is-active={soundscape.preset === 'rain'}
                  onclick={() => handleSelectPreset('rain')}
                  use:islandTooltip={{
                    text: $tStore('mixer.preset_rain_desc')
                  }}
                >
                  <CloudRain size={12} />
                  <span>{$tStore('mixer.preset_rain')}</span>
                </button>

                <button
                  class="preset-pill-btn"
                  class:is-active={soundscape.preset === 'static'}
                  onclick={() => handleSelectPreset('static')}
                  use:islandTooltip={{ text: $tStore('mixer.preset_static_desc') }}
                >
                  <Radio size={12} />
                  <span>{$tStore('mixer.preset_static')}</span>
                </button>
              </div>

              <div class="soundscape-controls-row">
                <button
                  class="soundscape-play-btn"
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
                    <Play size={14} style="margin-left: 2px;" />
                  {/if}
                </button>

                <div class="session-slider-cluster">
                  <div class="slider-track-wrap">
                    <div
                      class="slider-track-fill"
                      style="width: {soundscape.volume}%;"
                    ></div>
                    <input
                      type="range"
                      min="0"
                      max="100"
                      value={soundscape.volume}
                      class="slider-native-input"
                      oninput={handleSoundscapeVolInput}
                    />
                  </div>
                  <span class="vol-readout-text">{soundscape.volume}%</span>
                </div>

                {#if soundscape.isDucked}
                  <span class="ducking-indicator-badge">{$tStore('mixer.ducked')}</span>
                {/if}
              </div>
            </div>
          {:else if activeTab === 'devices'}
            <!-- Audio Output Devices -->
            <div class="endpoint-list">
              {#if endpoints.length === 0}
                <div class="empty-mixer-state">
                  <span>{$tStore('mixer.no_output_devices')}</span>
                </div>
              {:else}
                {#each endpoints as ep (ep.id)}
                  <button
                    class="endpoint-item"
                    class:is-default={ep.isDefault}
                    onclick={() => void switchDefaultEndpoint(ep.id)}
                  >
                    <div class="endpoint-left-meta">
                      <div class="endpoint-icon-wrap">
                        <Speaker size={14} class="endpoint-icon" />
                      </div>
                      <span class="endpoint-name">{ep.name}</span>
                    </div>
                    {#if ep.isDefault}
                      <span class="endpoint-badge">
                        <Check size={12} class="endpoint-badge-icon" />
                        <span>{$tStore('mixer.default_badge')}</span>
                      </span>
                    {/if}
                  </button>
                {/each}
              {/if}
            </div>
          {/if}
        </div>
      {/key}
    </div>
  </ScrollView>
</DrawerPanel>

<style src="./styles/AudioMixerDrawer.css"></style>
