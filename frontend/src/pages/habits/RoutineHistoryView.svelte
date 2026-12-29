<!--
  @component RoutineHistoryView
  @description Month-grid history view for all routines with prev/next navigation and clickable day cells.
-->
<script lang="ts">
  import { currentDateKeyStore } from '../../stores/clockStore'
  import { ChevronLeft, ChevronRight } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    getRoutineMonthGrid,
    type HabitItem
  } from '../../stores/habitsStore'
  import { tStore } from '../../store'

  interface Props {
    habits: HabitItem[]
    onSelectDate: (dateKey: string) => void
  }

  let { habits, onSelectDate }: Props = $props()

  let viewYear = $state(new Date().getFullYear())
  let viewMonth = $state(new Date().getMonth())
  let lastAutoMonth = `${new Date().getFullYear()}-${new Date().getMonth()}`

  $effect(() => {
    const key = $currentDateKeyStore
    const y = Number(key.slice(0, 4))
    const m = Number(key.slice(5, 7)) - 1
    const tag = `${y}-${m}`
    if (Number.isFinite(y) && Number.isFinite(m) && tag !== lastAutoMonth) {
      if (`${viewYear}-${viewMonth}` === lastAutoMonth) {
        viewYear = y
        viewMonth = m
      }
      lastAutoMonth = tag
    }
  })

  const monthLabel = $derived(
    new Intl.DateTimeFormat(undefined, {
      month: 'long',
      year: 'numeric'
    }).format(new Date(viewYear, viewMonth, 1))
  )

  const weekdayLabels = $derived([
    $tStore('habits.day_sun'),
    $tStore('habits.day_mon'),
    $tStore('habits.day_tue'),
    $tStore('habits.day_wed'),
    $tStore('habits.day_thu'),
    $tStore('habits.day_fri'),
    $tStore('habits.day_sat')
  ])

  const leadingOffset = $derived(new Date(viewYear, viewMonth, 1).getDay())

  function prevMonth() {
    if (viewMonth === 0) {
      viewMonth = 11
      viewYear -= 1
    } else {
      viewMonth -= 1
    }
  }

  function nextMonth() {
    if (viewMonth === 11) {
      viewMonth = 0
      viewYear += 1
    } else {
      viewMonth += 1
    }
  }
</script>

<div class="rh-container">
  <div class="rh-month-bar">
    <button
      type="button"
      class="rh-nav-btn"
      aria-label={$tStore('habits.prev_month')}
      onclick={prevMonth}
    >
      <ChevronLeft size={14} />
    </button>
    <span class="rh-month-title">{monthLabel}</span>
    <button
      type="button"
      class="rh-nav-btn"
      aria-label={$tStore('habits.next_month')}
      onclick={nextMonth}
    >
      <ChevronRight size={14} />
    </button>
  </div>

  {#each habits as habit (habit.id)}
    {@const cells = getRoutineMonthGrid(habit, viewYear, viewMonth)}
    {@const completedCount = cells.filter(
      (c) => c.state === 'done' || c.state === 'value'
    ).length}
    <BentoCard variant="bento" class="rh-card">
      <div class="rh-card-head">
        <span class="rh-card-title">{habit.title}</span>
        <div class="rh-head-meta">
          <span class="rh-card-type">
            {#if habit.type === 'checklist'}
              {$tStore('habits.type_checklist')}
            {:else if habit.type === 'value'}
              {$tStore('habits.type_value')}
            {:else}
              {$tStore('habits.type_counter')}
            {/if}
          </span>
          <span class="rh-month-count">{completedCount}/{cells.length}</span>
        </div>
      </div>
      <div class="rh-weekdays" aria-hidden="true">
        {#each weekdayLabels as w, idx (`wd-${habit.id}-${idx}`)}
          <span class="rh-weekday">{w}</span>
        {/each}
      </div>
      <div class="rh-grid">
        {#each Array(leadingOffset) as _, i (`pad-${habit.id}-${i}`)}
          <span class="rh-cell is-pad" aria-hidden="true"></span>
        {/each}
        {#each cells as cell (cell.dateKey)}
          <button
            type="button"
            class="rh-cell state-{cell.state}"
            class:is-today={cell.isToday}
            disabled={cell.state === 'future'}
            use:islandTooltip={{
              text:
                cell.value !== undefined
                  ? `${cell.dateKey}: ${cell.value}${habit.unit ? ' ' + habit.unit : ''}`
                  : cell.dateKey,
              position: 'top'
            }}
            onclick={() => onSelectDate(cell.dateKey)}
          >
            <span class="rh-day-num">{cell.day}</span>
          </button>
        {/each}
      </div>
    </BentoCard>
  {/each}
</div>

<style src="../styles/habits/RoutineHistoryView.css"></style>
