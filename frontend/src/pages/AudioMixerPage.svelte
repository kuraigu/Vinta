<!--
  @fileoverview Standalone Audio Mixer page for master volume, output device switching,
  per-application volume control, and ambient soundscapes.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 148, h: 34, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 420, r: 28 }
  }
</script>

<script lang="ts">
  import { onMount } from 'svelte'
  import { SvelteMap } from 'svelte/reactivity'
  import {
    Check,
    CloudRain,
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
  import SegmentedControl, {
    type SegmentOption
  } from '../components/SegmentedControl.svelte'
  import CustomSelect from '../components/CustomSelect.svelte'
  import { globalMediaStore, tStore } from '../store'
  import { islandTooltip } from '../services/islandTooltip'
  import { resolveAppBrand } from '../services/iconService'
  import {
    audioEndpointsStore,
    audioSessionsStore,
    masterMuteStore,
    masterVolumeStore,
    refreshAudioEndpoints,
    refreshAudioSessions,
    setAppVolume,
    setMasterVolume,
    startMixerPolling,
    switchDefaultEndpoint,
    toggleAppMute,
    toggleMasterMute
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

  type MixerPageTab = 'devices' | 'apps' | 'ambience'
  let activeTab = $state<MixerPageTab>('devices')

  let media = $derived($globalMediaStore)
  let sessions = $derived($audioSessionsStore)
  let endpoints = $derived($audioEndpointsStore)
  let masterVol = $derived($masterVolumeStore)
  let masterMuted = $derived($masterMuteStore)
  let soundscape = $derived($soundscapeStore)

  let tabOptions = $derived<SegmentOption[]>([
    { value: 'devices', label: $tStore('mixer.tab_devices') },
    { value: 'apps', label: $tStore('mixer.tab_apps') },
    { value: 'ambience', label: $tStore('mixer.tab_ambience') }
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

  let isDraggingMaster = $state(false)
  let isMasterVolLocked = $state(false)
  let masterVolLockTimer: ReturnType<typeof setTimeout> | null = null

  function lockMasterVolumeBriefly() {
    isMasterVolLocked = true
    if (masterVolLockTimer) clearTimeout(masterVolLockTimer)
    masterVolLockTimer = setTimeout(() => {
      isMasterVolLocked = false
      masterVolLockTimer = null
    }, 850)
  }

  function syncMasterAudioEffect() {
    if (isDraggingMaster || isMasterVolLocked) return
    if (media.volume !== undefined) {
      $masterVolumeStore = media.volume
    }
    if (media.isMuted !== undefined) {
      $masterMuteStore = media.isMuted
    }
  }
  $effect(syncMasterAudioEffect)

  onMount(() => {
    const stopPolling = startMixerPolling()
    return () => {
      if (masterVolLockTimer) clearTimeout(masterVolLockTimer)
      stopPolling()
    }
  })

  function handleTabChange(val: string) {
    activeTab = val as MixerPageTab
  }

  function handleRefresh() {
    void refreshAudioEndpoints()
    void refreshAudioSessions()
  }

  function handleMasterPointerDown(e: PointerEvent) {
    e.stopPropagation()
    isDraggingMaster = true
    lockMasterVolumeBriefly()
  }

  function handleMasterPointerUp(e: PointerEvent) {
    e.stopPropagation()
    isDraggingMaster = false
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
          <PageHeader title={$tStore('mixer.title')}>
            {#snippet actions()}
              <HeaderActionButton
                variant="ghost"
                tooltip={$tStore('mixer.refresh')}
                ariaLabel={$tStore('mixer.refresh')}
                onclick={handleRefresh}
              >
                <RefreshCw size={14} />
              </HeaderActionButton>
            {/snippet}
          </PageHeader>

          <div class="mixer-page-tabs">
            <SegmentedControl
              options={tabOptions}
              value={activeTab}
              size="sm"
              fullWidth={true}
              onchange={handleTabChange}
            />
          </div>

          <div class="mixer-page-body">
            {#if activeTab === 'devices'}
              <BentoCard variant="group">
                <div class="mixer-master-card">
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
                        {$tStore('mixer.master_output')}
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
              </BentoCard>

              <BentoCard variant="group">
                <div class="mixer-device-section">
                  <div class="mixer-device-label-row">
                    <Speaker size={14} class="mixer-device-icon" />
                    <span class="mixer-section-title">
                      {$tStore('mixer.speakers_label')}
                    </span>
                  </div>

                  {#if endpoints.length === 0}
                    <div class="mixer-empty-state">
                      <span>{$tStore('mixer.no_output_devices')}</span>
                    </div>
                  {:else}
                    <CustomSelect
                      options={endpointSelectOptions}
                      value={defaultEndpointId}
                      placeholder={$tStore('mixer.select_output_placeholder')}
                      onchange={handleEndpointSelect}
                    />

                    <div class="mixer-endpoint-list">
                      {#each endpoints as ep (ep.id)}
                        <button
                          type="button"
                          class="mixer-endpoint-item"
                          class:is-default={ep.isDefault}
                          onclick={() => void switchDefaultEndpoint(ep.id)}
                        >
                          <div class="mixer-endpoint-left">
                            <span class="mixer-endpoint-icon-box">
                              <Speaker size={14} />
                            </span>
                            <span class="mixer-endpoint-name">{ep.name}</span>
                          </div>
                          {#if ep.isDefault}
                            <span class="mixer-default-badge">
                              <Check size={12} />
                              <span>{$tStore('mixer.default_badge')}</span>
                            </span>
                          {/if}
                        </button>
                      {/each}
                    </div>
                  {/if}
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
                                ? $tStore('media.unmute')
                                : $tStore('media.mute')
                            }}
                            aria-label={s.isMuted
                              ? $tStore('media.unmute')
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
            {:else if activeTab === 'ambience'}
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
            {/if}
          </div>
        </ScrollView>
      </div>
    {/snippet}
  </IslandPage>
</div>

<style src="./styles/AudioMixerPage.css"></style>
