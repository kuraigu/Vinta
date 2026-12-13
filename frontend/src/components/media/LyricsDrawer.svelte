<!--
  @component LyricsDrawer
  @description Embedded Media Player drawer displaying synced or plain lyrics for
  the active track using LRCLIB.
-->
<script lang="ts">
  import { AlignLeft } from 'lucide-svelte'
  import DrawerPanel from '../DrawerPanel.svelte'
  import ScrollView from '../ScrollView.svelte'
  import { tStore } from '../../store'
  import {
    fetchLyrics,
    getActiveWordIndex,
    getLyricTokens,
    type LyricLine,
    type LyricsResult
  } from '../../services/lyricsService'

  interface Props {
    title: string
    artist: string
    durationMs: number
    currentPosMs: number
    onSeek?: (timeMs: number) => void
    onClose: () => void
  }

  let {
    title,
    artist,
    durationMs,
    currentPosMs,
    onSeek,
    onClose
  }: Props = $props()

  let isLoading = $state(false)
  let result = $state<LyricsResult>({
    status: 'not_found',
    lines: [],
    plainText: ''
  })
  let lineEls = $state<Record<number, HTMLButtonElement | null>>({})
  let lastScrolledIdx = -1

  let activeLineIdx = $derived.by(() => {
    const lines = result.lines
    if (lines.length === 0) return -1
    let idx = -1
    for (let i = 0; i < lines.length; i++) {
      if (currentPosMs >= lines[i].timeMs) {
        idx = i
      } else {
        break
      }
    }
    return idx
  })

  let activeLineWordState = $derived.by(() => {
    if (activeLineIdx < 0 || !result.lines[activeLineIdx]) {
      return { tokens: [] as string[], isSpaced: true, wordIdx: -1 }
    }
    const line = result.lines[activeLineIdx]
    const endMs =
      activeLineIdx + 1 < result.lines.length
        ? result.lines[activeLineIdx + 1].timeMs
        : Math.max(durationMs, line.timeMs + 4000)
    const tokens = getLyricTokens(line.text)
    return {
      tokens,
      isSpaced: line.text.includes(' '),
      wordIdx: getActiveWordIndex(tokens, line.timeMs, endMs, currentPosMs)
    }
  })

  function loadLyricsForTrackEffect() {
    const trackTitle = title
    const trackArtist = artist
    const trackDuration = durationMs
    lastScrolledIdx = -1

    if (!trackTitle.trim()) {
      result = { status: 'not_found', lines: [], plainText: '' }
      isLoading = false
      return
    }

    const controller = new AbortController()
    isLoading = true

    void fetchLyrics(trackTitle, trackArtist, trackDuration, controller.signal)
      .then((res) => {
        if (!controller.signal.aborted) {
          result = res
        }
      })
      .catch(() => {
        // Ignore aborted requests on rapid track skip
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          isLoading = false
        }
      })

    return () => {
      controller.abort()
    }
  }
  $effect(loadLyricsForTrackEffect)

  function autoScrollActiveLineEffect() {
    const idx = activeLineIdx
    if (idx < 0 || idx === lastScrolledIdx) return
    const el = lineEls[idx]
    if (!el) return
    lastScrolledIdx = idx
    el.scrollIntoView({ behavior: 'smooth', block: 'center' })
  }
  $effect(autoScrollActiveLineEffect)

  function handleLineClick(line: LyricLine, e: MouseEvent) {
    e.stopPropagation()
    onSeek?.(line.timeMs)
  }
</script>

<DrawerPanel
  title={$tStore('media.lyrics_title')}
  closeTooltip={$tStore('common.close')}
  variant="embedded"
  {onClose}
>
  <ScrollView class="lyrics-drawer-scroll">
    <div class="lyrics-content-area">
      {#if !title.trim()}
        <div class="lyrics-empty-state">
          <AlignLeft size={16} />
          <span>{$tStore('media.lyrics_no_track')}</span>
        </div>
      {:else if isLoading}
        <div class="lyrics-empty-state">
          <span>{$tStore('media.lyrics_loading')}</span>
        </div>
      {:else if result.status === 'not_found'}
        <div class="lyrics-empty-state">
          <AlignLeft size={16} />
          <span>{$tStore('media.lyrics_not_found')}</span>
        </div>
      {:else if result.lines.length > 0}
        <div class="lyrics-lines">
          {#each result.lines as line, idx (line.timeMs + '-' + idx)}
            <button
              type="button"
              bind:this={lineEls[idx]}
              class="lyric-line-btn"
              class:is-active={idx === activeLineIdx}
              class:is-past={idx < activeLineIdx}
              onclick={(e) => handleLineClick(line, e)}
            >
              {#if idx === activeLineIdx && activeLineWordState.tokens.length > 0 && line.text !== '···'}
                {#each activeLineWordState.tokens as token, wi (`${idx}-${wi}`)}
                  <span
                    class="drawer-lyric-word"
                    class:is-lit={wi <= activeLineWordState.wordIdx}
                  >{token}</span>{#if activeLineWordState.isSpaced && wi < activeLineWordState.tokens.length - 1}&#32;{/if}
                {/each}
              {:else}
                {line.text}
              {/if}
            </button>
          {/each}
        </div>
      {:else}
        <div class="lyrics-plain-text">{result.plainText}</div>
      {/if}
    </div>
  </ScrollView>
</DrawerPanel>

<style src="../styles/media/LyricsDrawer.css"></style>
