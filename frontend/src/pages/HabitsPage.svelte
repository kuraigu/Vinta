<!--
  @component HabitsPage
  @description Routines page supporting checklist, counter, and value log routines with date picker editing, month-grid history, and stats.
-->
<script module lang="ts">
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 160, h: 36, r: 18 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 460, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  import { onMount, onDestroy } from 'svelte'
  import {
    Check,
    CheckCircle2,
    Circle,
    Flame,
    Plus,
    Minus,
    Trash2,
    Bell,
    BellOff,
    Pencil,
    RotateCcw,
    Trophy,
    ListChecks,
    CalendarDays,
    BarChart3
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import IconBadge from '../components/IconBadge.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import CustomDatePicker from '../components/CustomDatePicker.svelte'
  import HorizontalTabSelection, {
    type TabItem
  } from '../components/HorizontalTabSelection.svelte'
  import HabitEditorForm, {
    createEmptyDraft,
    draftFromHabit,
    optionsFromDraft,
    type HabitDraft
  } from './habits/HabitEditorForm.svelte'
  import RoutineHistoryView from './habits/RoutineHistoryView.svelte'
  import RoutineStatsView from './habits/RoutineStatsView.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    habitsStore,
    habitsProgress,
    getTodayDateKey,
    getLast7DayKeys,
    getHabitTodayCount,
    getRoutineEntry,
    isHabitScheduledOnDate,
    isRoutineCompleteOnDate,
    parseDateKey,
    initHabitsStore,
    setHabitsEnabled,
    addHabit,
    updateHabit,
    deleteHabit,
    restoreHabit,
    snoozeHabitReminder,
    toggleHabitToday,
    toggleChecklistSubtask,
    stepCounterRoutine,
    setValueLogEntry,
    type HabitItem
  } from '../stores/habitsStore'
  import { tStore } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let activeTab = $state<'today' | 'history' | 'stats'>('today')
  let selectedDate = $state(getTodayDateKey())
  let showAddForm = $state(false)
  let addDraft = $state<HabitDraft>(createEmptyDraft())

  let editingId = $state<string | null>(null)
  let editDraft = $state<HabitDraft>(createEmptyDraft())

  let deletedUndo = $state<{ habit: HabitItem; index: number } | null>(null)
  let undoTimer: ReturnType<typeof setTimeout> | null = null

  let valueDrafts = $state<Record<string, string>>({})

  onMount(() => {
    void initHabitsStore()
  })

  onDestroy(() => {
    if (undoTimer) clearTimeout(undoTimer)
  })

  const today = $derived(getTodayDateKey())
  const isViewingToday = $derived(selectedDate === today)
  const selectedDateObj = $derived(parseDateKey(selectedDate))
  const last7Days = $derived(getLast7DayKeys(selectedDateObj))

  const tabs = $derived<TabItem<'today' | 'history' | 'stats'>[]>([
    {
      id: 'today',
      label: isViewingToday ? $tStore('habits.tab_today') : selectedDate,
      icon: ListChecks
    },
    {
      id: 'history',
      label: $tStore('habits.tab_history'),
      icon: CalendarDays
    },
    {
      id: 'stats',
      label: $tStore('habits.tab_stats'),
      icon: BarChart3
    }
  ])

  function formatReminderLabel(habit: HabitItem): string {
    if (habit.reminderTime) {
      return $tStore('habits.reminder_at_time', { time: habit.reminderTime })
    }
    if (habit.reminderMinutes >= 60 && habit.reminderMinutes % 60 === 0) {
      return $tStore('habits.reminder_every_hours', {
        hours: habit.reminderMinutes / 60
      })
    }
    return $tStore('habits.reminder_every', { mins: habit.reminderMinutes })
  }

  function handleAddHabit() {
    if (!addDraft.title.trim()) return
    addHabit(addDraft.title, optionsFromDraft(addDraft))
    addDraft = createEmptyDraft()
    showAddForm = false
  }

  function startEditHabit(habit: HabitItem, e: MouseEvent) {
    e.stopPropagation()
    showAddForm = false
    editingId = habit.id
    editDraft = draftFromHabit(habit)
  }

  function saveEditHabit(e?: Event) {
    e?.stopPropagation()
    if (!editingId || !editDraft.title.trim()) return
    updateHabit(editingId, {
      title: editDraft.title,
      ...optionsFromDraft(editDraft)
    })
    editingId = null
  }

  function cancelEditHabit(e?: Event) {
    e?.stopPropagation()
    editingId = null
  }

  function handleDeleteHabit(habit: HabitItem, index: number, e: MouseEvent) {
    e.stopPropagation()
    if (editingId === habit.id) editingId = null
    deleteHabit(habit.id)
    deletedUndo = { habit, index }
    if (undoTimer) clearTimeout(undoTimer)
    undoTimer = setTimeout(() => {
      deletedUndo = null
      undoTimer = null
    }, 6000)
  }

  function handleUndoDelete() {
    if (!deletedUndo) return
    restoreHabit(deletedUndo.habit, deletedUndo.index)
    deletedUndo = null
    if (undoTimer) {
      clearTimeout(undoTimer)
      undoTimer = null
    }
  }

  function getValueInputKey(habitId: string): string {
    return `${habitId}:${selectedDate}`
  }

  function getValueInputDisplay(habit: HabitItem): string {
    const key = getValueInputKey(habit.id)
    if (valueDrafts[key] !== undefined) return valueDrafts[key]
    const entry = getRoutineEntry(habit, selectedDate)
    return typeof entry.value === 'number' ? String(entry.value) : ''
  }

  function handleValueCommit(habit: HabitItem, raw: string) {
    const key = getValueInputKey(habit.id)
    const trimmed = raw.trim()
    if (!trimmed) {
      setValueLogEntry(habit.id, null, selectedDate)
    } else {
      const num = Number(trimmed)
      if (Number.isFinite(num)) {
        setValueLogEntry(habit.id, num, selectedDate)
      }
    }
    const next = { ...valueDrafts }
    delete next[key]
    valueDrafts = next
  }

  function handleJumpToDate(dateKey: string) {
    selectedDate = dateKey
    activeTab = 'today'
  }
</script>

<IslandPage {expanded}>
  {#snippet minimal()}
    <div class="habits-minimal">
      <ListChecks size={14} />
      <span>
        {#if $habitsStore.enabled}
          {$tStore('habits.minimal_progress', {
            done: $habitsProgress.done,
            total: $habitsProgress.total
          })}
        {:else}
          {$tStore('habits.paused')}
        {/if}
      </span>
    </div>
  {/snippet}

  {#snippet expandedContent()}
    <div class="habits-page" data-vinta="habits-page">
      <ScrollView class="hb-scroll-area">
        <PageHeader title={$tStore('habits.title')}>
          {#snippet actions()}
            <div
              class="hb-toggle-wrap"
              use:islandTooltip={{
                text: $tStore('habits.enabled_toggle'),
                position: 'bottom'
              }}
            >
              <ToggleSwitch
                checked={$habitsStore.enabled}
                ariaLabel={$tStore('habits.enabled_toggle')}
                onchange={(checked) => setHabitsEnabled(checked)}
              />
            </div>
            {#if $habitsStore.enabled}
              <span class="hb-progress-pill">
                {$habitsProgress.done}/{$habitsProgress.total}
              </span>
            {/if}
            <HeaderActionButton
              variant="ghost"
              tooltip={$tStore('habits.add_habit')}
              ariaLabel={$tStore('habits.add_habit')}
              onclick={() => {
                editingId = null
                activeTab = 'today'
                showAddForm = !showAddForm
              }}
            >
              <Plus size={16} />
            </HeaderActionButton>
          {/snippet}
        </PageHeader>

        <div class="hb-controls-row no-swipe no-drag">
          <HorizontalTabSelection
            {tabs}
            bind:value={activeTab}
            ariaLabel={$tStore('habits.title')}
          />
          {#if activeTab === 'today'}
            <div class="hb-date-group">
              {#if !isViewingToday}
                <button
                  type="button"
                  class="hb-btn secondary hb-today-reset"
                  onclick={() => {
                    selectedDate = today
                  }}
                >
                  {$tStore('habits.back_to_today')}
                </button>
              {/if}
              <CustomDatePicker
                bind:value={selectedDate}
                align="right"
                ariaLabel={$tStore('habits.pick_date')}
              />
            </div>
          {/if}
        </div>

        {#if showAddForm}
          <HabitEditorForm
            bind:draft={addDraft}
            onSave={handleAddHabit}
            onCancel={() => {
              showAddForm = false
            }}
          />
        {/if}

        {#if deletedUndo}
          <div class="hb-undo-banner" role="status">
            <span class="hb-undo-text">
              {$tStore('habits.deleted_undo', {
                title: deletedUndo.habit.title
              })}
            </span>
            <button
              type="button"
              class="hb-btn secondary hb-undo-btn"
              onclick={handleUndoDelete}
            >
              <RotateCcw size={12} />
              <span>{$tStore('common.undo')}</span>
            </button>
          </div>
        {/if}

        {#if $habitsStore.habits.length === 0}
          <BentoCard variant="bento" class="hb-empty-card">
            <ListChecks size={20} />
            <span>{$tStore('habits.empty')}</span>
          </BentoCard>
        {:else if activeTab === 'history'}
          <RoutineHistoryView
            habits={$habitsStore.habits}
            onSelectDate={handleJumpToDate}
          />
        {:else if activeTab === 'stats'}
          <RoutineStatsView habits={$habitsStore.habits} />
        {:else}
          <div class="hb-list" class:is-paused={!$habitsStore.enabled}>
            {#each $habitsStore.habits as habit, idx (habit.id)}
              {@const isDone = isRoutineCompleteOnDate(habit, selectedDate)}
              {@const isEditing = editingId === habit.id}
              {@const isScheduled = isHabitScheduledOnDate(
                habit,
                selectedDateObj
              )}
              {@const countVal = getHabitTodayCount(habit, selectedDate)}
              {@const entry = getRoutineEntry(habit, selectedDate)}
              {@const checkedSet = new Set(entry.checkedIds ?? [])}
              {@const hasReminder =
                Boolean(habit.reminderTime) || habit.reminderMinutes > 0}
              {@const isSnoozed =
                typeof habit.snoozedUntil === 'number' &&
                habit.snoozedUntil > Date.now()}
              {#if isEditing}
                <HabitEditorForm
                  bind:draft={editDraft}
                  onSave={saveEditHabit}
                  onCancel={cancelEditHabit}
                />
              {:else}
                <BentoCard
                  variant="bento"
                  class="hb-bento-row {isDone ? 'is-done' : ''} {!isScheduled
                    ? 'is-off-day'
                    : ''}"
                  onclick={() => {
                    if (
                      habit.type === 'counter' ||
                      (habit.type === 'checklist' && !habit.subtasks?.length)
                    ) {
                      toggleHabitToday(habit.id, selectedDate)
                    }
                  }}
                >
                  <div class="hb-row-main">
                    <div class="hb-row-left">
                      <IconBadge
                        icon={isDone ? CheckCircle2 : Circle}
                        color={isDone ? 'emerald' : habit.color || 'indigo'}
                        size="lg"
                      />
                      <div class="hb-row-info">
                        <div class="hb-title-line">
                          <span class="hb-row-title">{habit.title}</span>
                          {#if habit.cadence === 'weekly'}
                            <span class="hb-type-pill">
                              {$tStore('habits.cadence_weekly')}
                            </span>
                          {/if}
                          {#if habit.type === 'counter' && habit.targetCount > 1}
                            <span
                              class="hb-count-pill"
                              class:is-complete={isDone}
                            >
                              {countVal}/{habit.targetCount}
                            </span>
                          {:else if habit.type === 'checklist' && (habit.subtasks?.length ?? 0) > 0}
                            <span
                              class="hb-count-pill"
                              class:is-complete={isDone}
                            >
                              {countVal}/{habit.subtasks?.length ?? 0}
                            </span>
                          {/if}
                        </div>
                        <span class="hb-row-sub">
                          {#if habit.streak > 0}
                            <span class="hb-inline-meta streak">
                              <Flame size={12} />
                              {habit.streak}{habit.cadence === 'weekly'
                                ? 'w'
                                : 'd'}
                            </span>
                          {/if}
                          {#if habit.bestStreak > habit.streak && habit.bestStreak > 1}
                            <span class="hb-inline-meta best">
                              <Trophy size={12} />
                              {habit.bestStreak}{habit.cadence === 'weekly'
                                ? 'w'
                                : 'd'}
                            </span>
                          {/if}
                          {#if hasReminder && $habitsStore.enabled}
                            <span class="hb-inline-meta">
                              <Bell size={12} />
                              {isSnoozed
                                ? $tStore('habits.snoozed_15m')
                                : formatReminderLabel(habit)}
                            </span>
                          {:else if !isScheduled}
                            <span>{$tStore('habits.off_today')}</span>
                          {/if}
                        </span>
                        <div
                          class="hb-dots-strip"
                          aria-label={$tStore('habits.last_7_days')}
                        >
                          {#each last7Days as dayKey (dayKey)}
                            <span
                              class="hb-day-dot"
                              class:is-complete={isRoutineCompleteOnDate(
                                habit,
                                dayKey
                              )}
                              class:is-today={dayKey === selectedDate}
                            ></span>
                          {/each}
                        </div>
                      </div>
                    </div>

                    <div class="hb-row-actions">
                      {#if habit.type === 'counter'}
                        <button
                          type="button"
                          class="hb-step-mini"
                          disabled={countVal <= 0}
                          aria-label={$tStore('common.reset')}
                          onclick={(e) => {
                            e.stopPropagation()
                            stepCounterRoutine(habit.id, -1, selectedDate)
                          }}
                        >
                          <Minus size={12} />
                        </button>
                        <button
                          type="button"
                          class="hb-step-mini"
                          aria-label={$tStore('common.add')}
                          onclick={(e) => {
                            e.stopPropagation()
                            stepCounterRoutine(habit.id, 1, selectedDate)
                          }}
                        >
                          <Plus size={12} />
                        </button>
                      {:else if habit.type === 'value'}
                        <div class="hb-value-input-wrap">
                          <input
                            type="number"
                            step="any"
                            class="hb-value-input"
                            placeholder="0"
                            value={getValueInputDisplay(habit)}
                            onclick={(e) => e.stopPropagation()}
                            oninput={(e) => {
                              const k = getValueInputKey(habit.id)
                              valueDrafts = {
                                ...valueDrafts,
                                [k]: (e.currentTarget as HTMLInputElement).value
                              }
                            }}
                            onblur={(e) => {
                              handleValueCommit(
                                habit,
                                (e.currentTarget as HTMLInputElement).value
                              )
                            }}
                            onkeydown={(e) => {
                              if (e.key === 'Enter') {
                                handleValueCommit(
                                  habit,
                                  (e.currentTarget as HTMLInputElement).value
                                )
                                ;(e.currentTarget as HTMLInputElement).blur()
                              }
                            }}
                          />
                          {#if habit.unit}
                            <span class="hb-value-unit">{habit.unit}</span>
                          {/if}
                        </div>
                      {/if}

                      {#if $habitsStore.enabled && hasReminder && !isDone && isScheduled && isViewingToday}
                        <button
                          type="button"
                          class="hb-action-btn"
                          class:is-snoozed={isSnoozed}
                          use:islandTooltip={{
                            text: $tStore('habits.snooze_15m'),
                            position: 'left'
                          }}
                          aria-label={$tStore('habits.snooze_15m')}
                          onclick={(e) => {
                            e.stopPropagation()
                            snoozeHabitReminder(habit.id, 15)
                          }}
                        >
                          <BellOff size={14} />
                        </button>
                      {/if}
                      <button
                        type="button"
                        class="hb-action-btn"
                        use:islandTooltip={{
                          text: $tStore('common.edit'),
                          position: 'left'
                        }}
                        aria-label={$tStore('common.edit')}
                        onclick={(e) => startEditHabit(habit, e)}
                      >
                        <Pencil size={14} />
                      </button>
                      <button
                        type="button"
                        class="hb-delete-btn"
                        use:islandTooltip={{
                          text: $tStore('common.delete'),
                          position: 'left'
                        }}
                        aria-label={$tStore('common.delete')}
                        onclick={(e) => handleDeleteHabit(habit, idx, e)}
                      >
                        <Trash2 size={14} />
                      </button>
                    </div>
                  </div>

                  {#if habit.type === 'checklist' && (habit.subtasks?.length ?? 0) > 0}
                    <div class="hb-subtasks-row">
                      {#each habit.subtasks ?? [] as sub (sub.id)}
                        {@const checked = checkedSet.has(sub.id)}
                        <button
                          type="button"
                          class="hb-subtask-toggle"
                          class:is-checked={checked}
                          onclick={(e) => {
                            e.stopPropagation()
                            toggleChecklistSubtask(
                              habit.id,
                              sub.id,
                              selectedDate
                            )
                          }}
                        >
                          <span class="hb-subtask-box" aria-hidden="true">
                            {#if checked}
                              <Check size={12} strokeWidth={3} />
                            {/if}
                          </span>
                          <span class="hb-subtask-text">{sub.label}</span>
                        </button>
                      {/each}
                    </div>
                  {/if}
                </BentoCard>
              {/if}
            {/each}
          </div>
        {/if}
      </ScrollView>
    </div>
  {/snippet}
</IslandPage>

<style src="./styles/HabitsPage.css"></style>
