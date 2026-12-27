<!--
  @component MediaGlanceWidget
  @description Compact Home widget reusing MediaPlayer in minimal glance mode.
  Clicking the card opens MediaPage.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import Music from '~icons/fluent/music-note-1-20-filled'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import EmptyState from '../EmptyState.svelte'
  import MediaPlayer from '../MediaPlayer.svelte'
  import MediaPage, {
    config as mediaConfig
  } from '../../pages/MediaPage.svelte'
  import {
    globalMediaStore,
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface HomeCustomizeContext {
    isCustomizing: () => boolean
  }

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

  const homeCustomize = getContext<HomeCustomizeContext | undefined>(
    'homeCustomize'
  )
  let isCustomizing = $derived(Boolean(homeCustomize?.isCustomizing()))

  let media = $derived($globalMediaStore)
  let hasMedia = $derived(
    Boolean(
      media &&
      media.isAvailable &&
      (media.title ||
        media.artist ||
        media.isPlaying ||
        (media.sessions && media.sessions.length > 0))
    )
  )

  let isMediaEnabled = $derived($pageVisibilityStore.media !== false)

  function openMediaPage(e: MouseEvent) {
    e.stopPropagation()
    if (!isMediaEnabled) return
    if (typeof navigate === 'function') {
      navigate(MediaPage, mediaConfig, true)
    }
  }
</script>

{#if hasMedia || isCustomizing}
  <WidgetFrame id="media" {size} {showMenuButton} {onreorder} {oncontextmenu}>
    {#if hasMedia}
      <BentoCard
        variant="bento"
        class="media-glance-card"
        onclick={isMediaEnabled ? openMediaPage : undefined}
      >
        <MediaPlayer
          expanded={false}
          glanceMode={true}
          {active}
          widgetSize={size}
        />
      </BentoCard>
    {:else}
      <BentoCard
        variant="bento"
        class="media-glance-card media-glance-idle"
        onclick={isMediaEnabled ? openMediaPage : undefined}
      >
        <EmptyState
          icon={Music}
          title={$tStore('widgets.media_empty_title')}
          description={$tStore('widgets.media_empty_desc')}
          seamless={true}
        />
      </BentoCard>
    {/if}
  </WidgetFrame>
{/if}

<style src="../styles/MediaGlanceWidget.css"></style>
