<!--
  @component HabitsGlanceWidget
  @description Compact Home Bento widget displaying Routines progress and quick interaction for checklist, counter, and value log routines.
-->
<script lang="ts">
  import { getContext, onMount } from 'svelte'
  import { ListChecks, ChevronRight, CheckCircle2, Circle } from 'lucide-svelte'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import HabitsPage, {
    config as habitsConfig
  } from '../../pages/HabitsPage.svelte'
  import {
    habitsStore,
    habitsProgress,
    getTodayDateKey,
    getHabitTodayCount,
    getRoutineEntry,
    isRoutineCompleteOnDate,
    initHabitsStore,
    toggleHabitToday,
    toggleChecklistSubtask,
    stepCounterRoutine,
    type HabitItem
  } from '../../stores/habitsStore'
  import {
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface Props {
    size?: WidgetSizePreset
    showMenuButton?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
  }

  let {
    size = '1x1',
    showMenuButton = false,
    onreorder = undefined,
    oncontextmenu = undefined
  }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  onMount(() => {
    void initHabitsStore()
  })

  const canOpen = $derived($pageVisibilityStore.habits !== false)
  const today = $derived(getTodayDateKey())
  const nextHabit = $derived(
    $habitsStore.habits.find((h) => !isRoutineCompleteOnDate(h, today)) ??
      $habitsStore.habits[0] ??
      null
  )

  function getBadgeLabel(habit: HabitItem): string {
    if (habit.type === 'value') {
      const val = getRoutineEntry(habit, today).value
      if (typeof val === 'number') {
        return habit.unit ? `${val} ${habit.unit}` : String(val)
      }
      return habit.unit || '-'
    }
    if (habit.type === 'checklist') {
      const total = habit.subtasks?.length ?? 0
      if (total > 0) {
        return `${getHabitTodayCount(habit, today)}/${total}`
      }
      return `${$habitsProgress.done}/${$habitsProgress.total}`
    }
    if (habit.targetCount > 1) {
      return `${getHabitTodayCount(habit, today)}/${habit.targetCount}`
    }
    return `${$habitsProgress.done}/${$habitsProgress.total}`
  }

  function handleQuickClick(e: MouseEvent, habit: HabitItem) {
    e.stopPropagation()
    if (habit.type === 'value') {
      if (canOpen) navigate(HabitsPage, habitsConfig, true)
      return
    }
    if (habit.type === 'checklist' && (habit.subtasks?.length ?? 0) > 0) {
      const checked = new Set(getRoutineEntry(habit, today).checkedIds ?? [])
      const nextSub = (habit.subtasks ?? []).find((s) => !checked.has(s.id))
      if (nextSub) {
        toggleChecklistSubtask(habit.id, nextSub.id, today)
        return
      }
      toggleHabitToday(habit.id, today)
      return
    }
    if (habit.type === 'counter' && !isRoutineCompleteOnDate(habit, today)) {
      stepCounterRoutine(habit.id, 1, today)
      return
    }
    toggleHabitToday(habit.id, today)
  }
</script>

<WidgetFrame id="habits" {size} {showMenuButton} {onreorder} {oncontextmenu}>
  <BentoCard
    variant="bento"
    class="hb-glance-card"
    disabled={!canOpen}
    onclick={() => {
      if (canOpen) navigate(HabitsPage, habitsConfig, true)
    }}
  >
    <div class="glance-header">
      <div class="glance-title-group">
        <IconBadge icon={ListChecks} color="surface" size="sm" />
        <span class="glance-title-text">{$tStore('habits.title')}</span>
      </div>
      {#if canOpen}
        <ChevronRight size={14} class="glance-nav-chevron" />
      {/if}
    </div>

    {#if nextHabit}
      {@const isDone = isRoutineCompleteOnDate(nextHabit, today)}
      <button
        type="button"
        class="hb-glance-quick"
        onclick={(e) => handleQuickClick(e, nextHabit)}
      >
        {#if isDone}
          <CheckCircle2 size={14} class="hb-glance-check done" />
        {:else}
          <Circle size={14} class="hb-glance-check" />
        {/if}
        <span class="hb-glance-habit">
          {nextHabit.title}
        </span>
        <span class="hb-glance-count">
          {getBadgeLabel(nextHabit)}
        </span>
      </button>
    {/if}
  </BentoCard>
</WidgetFrame>

<style src="./styles/HabitsGlanceWidget.css"></style>
