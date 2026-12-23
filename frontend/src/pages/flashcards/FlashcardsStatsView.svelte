<!--
  @component FlashcardsStatsView
  @description Flashcards analytics showing streak, rating counts, 12-week heatmap, 7-day due forecast, and per-deck breakdown.
-->
<script lang="ts">
  import BentoCard from '../../components/BentoCard.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    computeFlashcardStats,
    type FlashcardsState
  } from '../../stores/flashcardsStore'
  import { tStore } from '../../store'

  interface Props {
    state: FlashcardsState
  }

  let { state }: Props = $props()

  const stats = $derived(computeFlashcardStats(state))

  const maxForecast = $derived(
    Math.max(1, ...stats.dueForecast.map((d) => d.count))
  )

  function heatLevel(count: number): number {
    if (count <= 0) return 0
    if (count < 5) return 1
    if (count < 15) return 2
    if (count < 30) return 3
    return 4
  }
</script>

<div class="fc-stats-wrap">
  <BentoCard variant="bento" class="fc-stats-card">
    <div class="fc-stats-summary">
      <div class="fc-stat-box">
        <span class="fc-stat-val">{stats.streak}</span>
        <span class="fc-stat-label">{$tStore('flashcards.stat_streak')}</span>
      </div>
      <div class="fc-stat-box">
        <span class="fc-stat-val">{stats.ratingCounts.again}</span>
        <span class="fc-stat-label">{$tStore('flashcards.rate_again')}</span>
      </div>
      <div class="fc-stat-box">
        <span class="fc-stat-val">{stats.ratingCounts.good}</span>
        <span class="fc-stat-label">{$tStore('flashcards.rate_good')}</span>
      </div>
      <div class="fc-stat-box">
        <span class="fc-stat-val">{stats.ratingCounts.easy}</span>
        <span class="fc-stat-label">{$tStore('flashcards.rate_easy')}</span>
      </div>
    </div>
  </BentoCard>

  <BentoCard variant="bento" class="fc-stats-card">
    <span class="fc-stats-heading">{$tStore('flashcards.stat_heatmap')}</span>
    <div class="fc-heatmap-grid">
      {#each stats.heatmap as day (day.dateKey)}
        <span
          class="fc-heat-cell level-{heatLevel(day.count)}"
          use:islandTooltip={{
            text: `${day.dateKey}: ${day.count}`,
            position: 'top'
          }}
        ></span>
      {/each}
    </div>
  </BentoCard>

  <BentoCard variant="bento" class="fc-stats-card">
    <span class="fc-stats-heading">{$tStore('flashcards.stat_forecast')}</span>
    <svg
      class="fc-forecast-chart"
      viewBox="0 0 280 72"
      preserveAspectRatio="none"
      role="img"
      aria-label={$tStore('flashcards.stat_forecast')}
    >
      {#each stats.dueForecast as day, idx (day.dateKey)}
        {@const barH = Math.max(
          day.count > 0 ? 4 : 1,
          Math.round((day.count / maxForecast) * 48)
        )}
        {@const x = idx * 40 + 8}
        {@const y = 54 - barH}
        <rect
          {x}
          {y}
          width="24"
          height={barH}
          rx="4"
          fill={day.count > 0
            ? 'var(--vinta-accent-primary)'
            : 'var(--vinta-contrast-hover)'}
        />
        <text
          x={x + 12}
          y="68"
          text-anchor="middle"
          fill="var(--vinta-text-muted)"
          font-size="9"
          font-weight="600"
        >
          {day.label}
        </text>
      {/each}
    </svg>
  </BentoCard>

  {#if stats.perDeck.length > 0}
    <BentoCard variant="bento" class="fc-stats-card">
      <span class="fc-stats-heading">{$tStore('flashcards.stat_per_deck')}</span>
      <div class="fc-deck-stats-list">
        {#each stats.perDeck as row (row.deckId)}
          <div class="fc-deck-stat-row">
            <span class="fc-deck-stat-name">{row.name}</span>
            <span class="fc-deck-stat-meta">
              {row.due} due · {row.total} total · {row.reviewed} rev
            </span>
          </div>
        {/each}
      </div>
    </BentoCard>
  {/if}
</div>

<style src="../styles/flashcards/FlashcardsStatsView.css"></style>
