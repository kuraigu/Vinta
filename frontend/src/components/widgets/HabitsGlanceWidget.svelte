<!--
  @component HabitsGlanceWidget
  @description Compact Home Bento widget displaying Routines progress and quick interaction for checklist, counter, and value log routines.
-->
<script lang="ts">
  import { getContext, onMount } from 'svelte'
  import { ChevronRight, CheckCircle2, Circle } from 'lucide-svelte'
  import ListChecks from '~icons/fluent/task-list-square-ltr-20-filled'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import EmptyState from '../EmptyState.svelte'
  import IconBadge from '../IconBadge.svelte'
  import HabitsPage, {
    config as habitsConfig
  } from '../../pages/HabitsPage.svelte'
  import {
    habitsStore,
    habitsProgress,
    getHabitTodayCount,
    getRoutineEntry,
    isRoutineCompleteOnDate,
    initHabitsStore,
    toggleHabitToday,
    toggleChecklistSubtask,
    stepCounterRoutine,
    type HabitItem
  } from '../../stores/habitsStore'
  import { currentDateKeyStore } from '../../stores/clockStore'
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
  const today = $derived($currentDateKeyStore)
  const orderedHabits = $derived([
    ...$habitsStore.habits.filter((h) => !isRoutineCompleteOnDate(h, today)),
    ...$habitsStore.habits.filter((h) => isRoutineCompleteOnDate(h, today))
  ])
  const maxVisibleHabits = $derived(
    size === '1x2' || size === '2x1' || size === '2x2' || size === '3x1' ? 3 : 1
  )
  const visibleHabits = $derived(orderedHabits.slice(0, maxVisibleHabits))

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

    {#if visibleHabits.length > 0}
      <div class="hb-glance-list">
        {#each visibleHabits as habit (habit.id)}
          {@const isDone = isRoutineCompleteOnDate(habit, today)}
          <button
            type="button"
            class="hb-glance-quick"
            onclick={(e) => handleQuickClick(e, habit)}
          >
            {#if isDone}
              <CheckCircle2 size={14} class="hb-glance-check done" />
            {:else}
              <Circle size={14} class="hb-glance-check" />
            {/if}
            <span class="hb-glance-habit">
              {habit.title}
            </span>
            <span class="hb-glance-count">
              {getBadgeLabel(habit)}
            </span>
          </button>
        {/each}
      </div>
    {:else}
      <EmptyState
        icon={ListChecks}
        title={$tStore('widgets.habits_empty_title')}
        description={$tStore('widgets.habits_empty_desc')}
        seamless={true}
      />
    {/if}
  </BentoCard>
</WidgetFrame>

<style src="./styles/HabitsGlanceWidget.css"></style>
