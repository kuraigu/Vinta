<!--
  @component MediaTab
  @description Media player auto-hide and synchronized lyrics preferences.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import { AlignLeft, ExternalLink, Music, Timer } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSlider from '../SettingSlider.svelte'
  import SettingActionButton from '../SettingActionButton.svelte'
  import MediaPage, {
    config as mediaConfig
  } from '../../../pages/MediaPage.svelte'
  import {
    globalMediaStore,
    mediaAutoHideStore,
    lyricsEnabledStore,
    lyricsOffsetMsStore,
    lyricsTrackOffsetsStore,
    tStore,
    type IslandConfig
  } from '../../../store'

  const navigate = getContext<
    (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
  >('navigate')
  import { getLyricsCacheKey } from '../../../services/lyricsService'

  const activeTitle = $derived($globalMediaStore.title?.trim() || '')
  const activeArtist = $derived($globalMediaStore.artist?.trim() || '')
  const activeTrackKey = $derived(
    activeTitle ? getLyricsCacheKey(activeTitle, activeArtist) : ''
  )
  const hasTrackOverride = $derived(
    Boolean(
      activeTrackKey &&
        Object.prototype.hasOwnProperty.call(
          $lyricsTrackOffsetsStore,
          activeTrackKey
        )
    )
  )
  const activeTrackOffsetMs = $derived(
    hasTrackOverride
      ? $lyricsTrackOffsetsStore[activeTrackKey]
      : $lyricsOffsetMsStore
  )

  function formatOffsetSec(ms: number): string {
    const sec = ms / 1000
    const sign = sec > 0 ? '+' : ''
    return `${sign}${sec.toFixed(1)}s`
  }

  function setTrackOffset(nextMs: number) {
    if (!activeTrackKey) return
    lyricsTrackOffsetsStore.update((prev) => ({
      ...prev,
      [activeTrackKey]: Math.round(nextMs)
    }))
  }

  function resetTrackOffset() {
    if (!activeTrackKey) return
    lyricsTrackOffsetsStore.update((prev) => {
      const next = { ...prev }
      delete next[activeTrackKey]
      return next
    })
  }
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.media_open_page')}
      description={$tStore('settings.media_open_page_desc')}
      icon={Music}
    >
      <SettingActionButton
        onclick={() => navigate(MediaPage, mediaConfig, true)}
      >
        <ExternalLink size={12} strokeWidth={2.2} />
        <span>{$tStore('common.open')}</span>
      </SettingActionButton>
    </SettingItem>
  </BentoCard>

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.autohide_media_label')}
      icon={Music}
      isDefault={$mediaAutoHideStore === mediaAutoHideStore.defaultValue}
      onReset={() => mediaAutoHideStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$mediaAutoHideStore}
        ariaLabel={$tStore('settings.autohide_media_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.lyrics_enabled_label')}
      description={$tStore('settings.lyrics_enabled_desc')}
      icon={AlignLeft}
      isDefault={$lyricsEnabledStore === lyricsEnabledStore.defaultValue}
      onReset={() => lyricsEnabledStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$lyricsEnabledStore}
        ariaLabel={$tStore('settings.lyrics_enabled_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.lyrics_offset_label')}
      description={`${$tStore('settings.lyrics_offset_desc')} (${formatOffsetSec($lyricsOffsetMsStore)})`}
      icon={Timer}
      flexCol={true}
      isDefault={$lyricsOffsetMsStore === lyricsOffsetMsStore.defaultValue}
      onReset={() => lyricsOffsetMsStore.reset()}
    >
      <SettingSlider
        min={-5}
        max={5}
        step={0.1}
        unit="s"
        defaultValue={0}
        value={Number(($lyricsOffsetMsStore / 1000).toFixed(1))}
        onchange={(val) => lyricsOffsetMsStore.set(Math.round(val * 1000))}
      />
    </SettingItem>

    {#if activeTitle}
      <SettingItem
        label={$tStore('settings.lyrics_track_offset_label')}
        description={`${activeTitle} (${formatOffsetSec(activeTrackOffsetMs)})`}
        icon={Timer}
        flexCol={true}
        isDefault={!hasTrackOverride}
        onReset={resetTrackOffset}
      >
        <SettingSlider
          min={-5}
          max={5}
          step={0.1}
          unit="s"
          defaultValue={Number(($lyricsOffsetMsStore / 1000).toFixed(1))}
          value={Number((activeTrackOffsetMs / 1000).toFixed(1))}
          onchange={(val) => setTrackOffset(val * 1000)}
        />
      </SettingItem>
    {/if}
  </BentoCard>
</div>
