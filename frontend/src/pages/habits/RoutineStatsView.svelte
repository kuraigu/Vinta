<!--
  @component RoutineStatsView
  @description Per-routine stats cards displaying completion rate, streaks, 7d/30d totals, and value log line charts.
-->
<script lang="ts">
  import BentoCard from '../../components/BentoCard.svelte'
  import {
    computeRoutineStats,
    type HabitItem,
    type RoutineValuePoint
  } from '../../stores/habitsStore'
  import { tStore } from '../../store'

  interface Props {
    habits: HabitItem[]
  }

  let { habits }: Props = $props()

  const CHART_W = 240
  const CHART_H = 56
  const CHART_PAD = 6

  function buildChartPoints(
    series: RoutineValuePoint[]
  ): { x: number; y: number }[] {
    if (series.length === 0) return []
    const vals = series.map((p) => p.value)
    const minV = Math.min(...vals)
    const maxV = Math.max(...vals)
    const span = maxV - minV || 1
    return series.map((pt, i) => ({
      x:
        series.length === 1
          ? CHART_W / 2
          : CHART_PAD + (i / (series.length - 1)) * (CHART_W - CHART_PAD * 2),
      y:
        CHART_H -
        CHART_PAD -
        ((pt.value - minV) / span) * (CHART_H - CHART_PAD * 2)
    }))
  }

  function buildLineString(pts: { x: number; y: number }[]): string {
    return pts.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ')
  }

  function buildAreaString(pts: { x: number; y: number }[]): string {
    if (pts.length < 2) return ''
    const baseY = CHART_H - CHART_PAD
    const line = buildLineString(pts)
    const firstX = pts[0].x.toFixed(1)
    const lastX = pts[pts.length - 1].x.toFixed(1)
    return `${firstX},${baseY} ${line} ${lastX},${baseY}`
  }

  function formatVal(val: number | null, unit?: string): string {
    if (val === null) return '-'
    return unit ? `${val} ${unit}` : String(val)
  }
</script>

<div class="rs-container">
  {#each habits as habit (habit.id)}
    {@const stats = computeRoutineStats(habit)}
    <BentoCard variant="bento" class="rs-card">
      <div class="rs-card-head">
        <span class="rs-card-title">{habit.title}</span>
        <span class="rs-rate-pill">{stats.completionRate}%</span>
      </div>

      <div class="rs-metrics">
        <div class="rs-metric">
          <span class="rs-metric-val">{stats.currentStreak}</span>
          <span class="rs-metric-label">{$tStore('habits.stat_streak')}</span>
        </div>
        <div class="rs-metric">
          <span class="rs-metric-val">{stats.bestStreak}</span>
          <span class="rs-metric-label">{$tStore('habits.stat_best')}</span>
        </div>
        <div class="rs-metric">
          <span class="rs-metric-val">{stats.total7d}</span>
          <span class="rs-metric-label">{$tStore('habits.stat_7d')}</span>
        </div>
        <div class="rs-metric">
          <span class="rs-metric-val">{stats.total30d}</span>
          <span class="rs-metric-label">{$tStore('habits.stat_30d')}</span>
        </div>
      </div>

      {#if habit.type === 'value'}
        {@const pts = buildChartPoints(stats.valueSeries)}
        <div class="rs-value-summary">
          <span>
            {$tStore('habits.stat_latest')}:
            <strong>{formatVal(stats.latestValue, habit.unit)}</strong>
          </span>
          <span>
            {$tStore('habits.stat_avg')}:
            <strong>{formatVal(stats.avgValue, habit.unit)}</strong>
          </span>
          <span>
            {$tStore('habits.stat_min')}:
            <strong>{formatVal(stats.minValue, habit.unit)}</strong>
          </span>
          <span>
            {$tStore('habits.stat_max')}:
            <strong>{formatVal(stats.maxValue, habit.unit)}</strong>
          </span>
        </div>

        {#if pts.length > 0}
          <svg
            class="rs-line-chart"
            viewBox="0 0 {CHART_W} {CHART_H}"
            preserveAspectRatio="none"
            role="img"
            aria-label={habit.title}
          >
            {#if pts.length > 1}
              <polygon
                fill="var(--vinta-accent-muted)"
                points={buildAreaString(pts)}
              />
              <polyline
                fill="none"
                stroke="var(--vinta-accent-primary)"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                points={buildLineString(pts)}
              />
            {/if}
            {#each pts as pt, idx (`pt-${habit.id}-${idx}`)}
              <circle
                cx={pt.x.toFixed(1)}
                cy={pt.y.toFixed(1)}
                r={idx === pts.length - 1 ? 3.5 : 2}
                fill="var(--vinta-accent-primary)"
              />
            {/each}
          </svg>
        {/if}
      {/if}
    </BentoCard>
  {/each}
</div>

<style src="../styles/habits/RoutineStatsView.css"></style>
