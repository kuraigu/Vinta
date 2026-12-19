<!--
  @component LyricsList
  @description Synced and plain lyrics list for LyricsDrawer. Uses real LRC word
  timestamps when available and falls back to token-window estimation otherwise.
-->
<script lang="ts">
  import { AlignLeft } from 'lucide-svelte'
  import { tStore } from '../../store'
  import {
    getActiveWordIndex,
    getActiveWordIndexFromTimestamps,
    getLyricTokens,
    type LyricLine,
    type LyricsResult
  } from '../../services/lyricsService'

  interface Props {
    title: string
    durationMs?: number
    currentPosMs: number
    offsetMs?: number
    result: LyricsResult
    isLoading: boolean
    onSeek?: (timeMs: number) => void
  }

  let {
    title,
    durationMs = 0,
    currentPosMs,
    offsetMs = 0,
    result,
    isLoading,
    onSeek
  }: Props = $props()

  let lineEls = $state<Record<number, HTMLButtonElement | null>>({})
  let lastScrolledIdx = -1

  const effectivePosMs = $derived(currentPosMs + offsetMs)

  const activeLineIdx = $derived.by(() => {
    const lines = result.lines
    if (lines.length === 0) return -1
    let idx = -1
    for (let i = 0; i < lines.length; i++) {
      if (effectivePosMs >= lines[i].timeMs) {
        idx = i
      } else {
        break
      }
    }
    return idx
  })

  const activeWordState = $derived.by(() => {
    if (activeLineIdx < 0) {
      return { tokens: [] as string[], isSpaced: true, wordIdx: -1 }
    }
    const line = result.lines[activeLineIdx]
    if (!line || line.text === '···') {
      return { tokens: [] as string[], isSpaced: true, wordIdx: -1 }
    }
    const isSpaced = line.text.includes(' ')
    if (line.words && line.words.length > 0) {
      return {
        tokens: line.words.map((w) => w.text),
        isSpaced,
        wordIdx: getActiveWordIndexFromTimestamps(line.words, effectivePosMs)
      }
    }
    const endMs =
      activeLineIdx + 1 < result.lines.length
        ? result.lines[activeLineIdx + 1].timeMs
        : Math.max(durationMs, line.timeMs + 4000)
    const tokens = getLyricTokens(line.text)
    return {
      tokens,
      isSpaced,
      wordIdx: getActiveWordIndex(tokens, line.timeMs, endMs, effectivePosMs)
    }
  })

  function resetScrollOnTrackChange() {
    void title
    void result
    lastScrolledIdx = -1
  }
  $effect(resetScrollOnTrackChange)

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
          {#if idx === activeLineIdx && activeWordState.tokens.length > 0 && line.text !== '···'}
            <span class="lyric-words-row" class:is-spaced={activeWordState.isSpaced}>
              {#each activeWordState.tokens as wordText, wi (`${idx}-${wi}`)}
                <span
                  class="lyric-word"
                  class:is-lit={wi <= activeWordState.wordIdx}
                >{wordText}</span>
              {/each}
            </span>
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

<style src="../styles/media/LyricsList.css"></style>
