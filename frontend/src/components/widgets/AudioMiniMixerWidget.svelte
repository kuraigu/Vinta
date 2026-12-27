<!--
  @component AudioMiniMixerWidget
  @description Opt-in Home widget for master volume, microphone mute, and top app volume controls.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import {
    ChevronRight,
    Mic,
    MicOff,
    Volume1,
    Volume2,
    VolumeX
  } from 'lucide-svelte'
  import SlidersHorizontal from '~icons/fluent/options-20-filled'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import AudioMixerPage, {
    config as audioMixerConfig
  } from '../../pages/AudioMixerPage.svelte'
  import {
    audioSessionsStore,
    masterMuteStore,
    masterVolumeStore,
    micMutedStore,
    setAppVolume,
    setMasterVolume,
    startMixerEvents,
    toggleAppMute,
    toggleMasterMute,
    toggleMicMute
  } from '../../stores/audioMixer'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface Props {
    size?: WidgetSizePreset
    active?: boolean
    showMenuButton?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
  }

  let {
    size = '2x1',
    active = true,
    showMenuButton = false,
    onreorder = undefined,
    oncontextmenu = undefined
  }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  $effect(function manageAudioMixerSubscription() {
    if (!active) return
    const stop = startMixerEvents()
    return () => {
      stop()
    }
  })

  let masterVol = $derived(Math.round($masterVolumeStore))
  let masterMuted = $derived($masterMuteStore)
  let micMuted = $derived($micMutedStore)
  let showAppRows = $derived(size === '1x2' || size === '2x2')
  let maxApps = $derived(size === '2x2' ? 4 : 3)
  let visibleApps = $derived($audioSessionsStore.slice(0, maxApps))
  let canOpenPage = $derived($pageVisibilityStore.audiomixer !== false)

  function handleMasterInput(e: Event) {
    const val = Number((e.currentTarget as HTMLInputElement).value)
    void setMasterVolume(val)
  }

  function handleAppInput(pid: number, e: Event) {
    const val = Number((e.currentTarget as HTMLInputElement).value)
    void setAppVolume(pid, val)
  }

  function handleOpenMixer() {
    if (!canOpenPage || typeof navigate !== 'function') return
    navigate(AudioMixerPage, audioMixerConfig, true)
  }
</script>

<WidgetFrame
  id="audioMiniMixer"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  {#if active}
    <BentoCard variant="bento" class="optin-widget">
      <div class="optin-header">
        <button
          type="button"
          class="optin-title-btn"
          disabled={!canOpenPage}
          onclick={handleOpenMixer}
        >
          <IconBadge icon={SlidersHorizontal} color="surface" size="sm" />
          <span class="optin-title">
            {$tStore('widgets.audio_mixer_title')}
          </span>
          {#if canOpenPage}
            <ChevronRight size={14} class="optin-nav-chevron" />
          {/if}
        </button>

        <button
          type="button"
          class="optin-icon-btn no-swipe no-drag"
          class:is-danger={micMuted}
          aria-label={micMuted
            ? $tStore('widgets.audio_mixer_mic_unmute')
            : $tStore('widgets.audio_mixer_mic_mute')}
          use:islandTooltip={{
            text: micMuted
              ? $tStore('widgets.audio_mixer_mic_unmute')
              : $tStore('widgets.audio_mixer_mic_mute')
          }}
          onclick={() => toggleMicMute()}
        >
          {#if micMuted}
            <MicOff size={14} />
          {:else}
            <Mic size={14} />
          {/if}
        </button>
      </div>

      <div class="optin-body">
        <div class="mixer-master-row no-swipe no-drag">
          <button
            type="button"
            class="optin-icon-btn"
            class:is-danger={masterMuted}
            aria-label={masterMuted
              ? $tStore('mixer.unmute_master')
              : $tStore('mixer.mute_master')}
            use:islandTooltip={{
              text: masterMuted
                ? $tStore('mixer.unmute_master')
                : $tStore('mixer.mute_master')
            }}
            onclick={() => toggleMasterMute()}
          >
            {#if masterMuted || masterVol === 0}
              <VolumeX size={14} />
            {:else if masterVol < 50}
              <Volume1 size={14} />
            {:else}
              <Volume2 size={14} />
            {/if}
          </button>

          <div class="mixer-slider-wrap">
            <input
              type="range"
              class="mixer-range"
              min="0"
              max="100"
              value={masterVol}
              aria-label={$tStore('widgets.audio_mixer_master')}
              oninput={handleMasterInput}
            />
            <span class="mixer-vol-value">{masterVol}%</span>
          </div>
        </div>

        {#if showAppRows}
          <div class="mixer-apps-list no-swipe no-drag">
            {#if visibleApps.length === 0}
              <span class="mixer-apps-empty">
                {$tStore('widgets.audio_mixer_no_apps')}
              </span>
            {:else}
              {#each visibleApps as app (app.pid)}
                <div class="mixer-app-row">
                  <button
                    type="button"
                    class="optin-icon-btn"
                    class:is-danger={app.isMuted}
                    aria-label={app.isMuted
                      ? $tStore('common.unmute')
                      : $tStore('mixer.mute')}
                    use:islandTooltip={{
                      text: app.isMuted
                        ? $tStore('common.unmute')
                        : $tStore('mixer.mute')
                    }}
                    onclick={() => toggleAppMute(app.pid, app.isMuted)}
                  >
                    {#if app.isMuted || app.volume === 0}
                      <VolumeX size={12} />
                    {:else}
                      <Volume2 size={12} />
                    {/if}
                  </button>
                  <span class="mixer-app-name">{app.name}</span>
                  <input
                    type="range"
                    class="mixer-range"
                    min="0"
                    max="100"
                    value={Math.round(app.volume)}
                    aria-label={app.name}
                    oninput={(e) => handleAppInput(app.pid, e)}
                  />
                  <span class="mixer-vol-value">{Math.round(app.volume)}%</span>
                </div>
              {/each}
            {/if}
          </div>
        {/if}
      </div>
    </BentoCard>
  {/if}
</WidgetFrame>

<style src="./styles/OptInWidgets.css"></style>
