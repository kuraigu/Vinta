<!--
  @component LyricsDrawer
  @description Embedded Media Player drawer displaying synced or plain lyrics for
  the active track using the shared LyricsList component, with a manual Refresh action.
-->
<script lang="ts">
  import { RefreshCw } from 'lucide-svelte'
  import DrawerPanel from '../DrawerPanel.svelte'
  import ScrollView from '../ScrollView.svelte'
  import LyricsList from './LyricsList.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import { tStore } from '../../store'
  import type { LyricsResult } from '../../services/lyricsService'

  interface Props {
    title: string
    durationMs?: number
    currentPosMs: number
    offsetMs?: number
    result: LyricsResult
    isLoading: boolean
    onRefresh: () => void
    onSeek?: (timeMs: number) => void
    onClose: () => void
  }

  let {
    title,
    durationMs = 0,
    currentPosMs,
    offsetMs = 0,
    result,
    isLoading,
    onRefresh,
    onSeek,
    onClose
  }: Props = $props()
</script>

<DrawerPanel
  title={$tStore('media.lyrics_title')}
  closeTooltip={$tStore('common.close')}
  variant="embedded"
  {onClose}
>
  {#snippet headerActions()}
    <button
      type="button"
      class="lyrics-refresh-btn"
      class:is-spinning={isLoading}
      disabled={isLoading || !title.trim()}
      use:islandTooltip={{ text: $tStore('media.lyrics_refresh'), align: 'right' }}
      aria-label={$tStore('media.lyrics_refresh')}
      onclick={(e) => {
        e.stopPropagation()
        onRefresh()
      }}
    >
      <RefreshCw size={14} />
    </button>
  {/snippet}

  <ScrollView class="lyrics-drawer-scroll">
    <LyricsList
      {title}
      {durationMs}
      {currentPosMs}
      {offsetMs}
      {result}
      {isLoading}
      {onSeek}
    />
  </ScrollView>
</DrawerPanel>

<style src="../styles/media/LyricsDrawer.css"></style>
