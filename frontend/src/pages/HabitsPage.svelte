<!--
  @component HabitsPage
  @description Daily habits and micro-routines page with customizable reminders, daily targets, schedules, and streak tracking.
-->
<script module lang="ts">
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 160, h: 36, r: 18 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 440, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  import { onMount, onDestroy } from 'svelte'
  import {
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
    ListChecks
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import IconBadge from '../components/IconBadge.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import CustomSelect from '../components/CustomSelect.svelte'
  import CustomTimePicker from '../components/CustomTimePicker.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    habitsStore,
    habitsProgress,
    ALL_WEEK_DAYS,
    getTodayDateKey,
    getLast7DayKeys,
    getHabitTodayCount,
    isHabitScheduledOnDate,
    initHabitsStore,
    setHabitsEnabled,
    addHabit,
    updateHabit,
    deleteHabit,
    restoreHabit,
    snoozeHabitReminder,
    toggleHabitToday,
    type HabitItem,
    type HabitColor,
    type HabitOptions
  } from '../stores/habitsStore'
  import { tStore } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  const COLOR_OPTIONS: HabitColor[] = [
    'indigo',
    'blue',
    'emerald',
    'amber',
    'purple',
    'rose'
  ]

  const PRESET_MINUTES = new Set(['0', '15', '30', '60', '120', '240', '480'])

  interface HabitDraft {
    title: string
    reminderMode: string
    customValue: number
    customUnit: 'min' | 'hr'
    reminderTime: string
    targetCount: number
    activeDays: number[]
    color: HabitColor
  }

  function createEmptyDraft(): HabitDraft {
    return {
      title: '',
      reminderMode: '0',
      customValue: 45,
      customUnit: 'min',
      reminderTime: '09:00',
      targetCount: 1,
      activeDays: [...ALL_WEEK_DAYS],
      color: 'indigo'
    }
  }

  function draftFromHabit(habit: HabitItem): HabitDraft {
    let reminderMode = '0'
    let customValue = 45
    let customUnit: 'min' | 'hr' = 'min'
    if (habit.reminderTime) {
      reminderMode = 'daily'
    } else if (habit.reminderMinutes > 0) {
      const asStr = String(habit.reminderMinutes)
      if (PRESET_MINUTES.has(asStr)) {
        reminderMode = asStr
      } else {
        reminderMode = 'custom'
        if (habit.reminderMinutes >= 60 && habit.reminderMinutes % 60 === 0) {
          customValue = habit.reminderMinutes / 60
          customUnit = 'hr'
        } else {
          customValue = habit.reminderMinutes
          customUnit = 'min'
        }
      }
    }
    return {
      title: habit.title,
      reminderMode,
      customValue,
      customUnit,
      reminderTime: habit.reminderTime || '09:00',
      targetCount: Math.max(1, habit.targetCount || 1),
      activeDays:
        habit.activeDays.length > 0
          ? [...habit.activeDays]
          : [...ALL_WEEK_DAYS],
      color: habit.color || 'indigo'
    }
  }

  function optionsFromDraft(draft: HabitDraft): HabitOptions {
    let reminderMinutes = 0
    let reminderTime: string | undefined = undefined
    if (draft.reminderMode === 'daily') {
      reminderTime = draft.reminderTime || '09:00'
    } else if (draft.reminderMode === 'custom') {
      const val = Math.max(1, Math.round(Number(draft.customValue) || 1))
      reminderMinutes = draft.customUnit === 'hr' ? val * 60 : val
    } else {
      reminderMinutes = Number(draft.reminderMode) || 0
    }
    return {
      reminderMinutes,
      reminderTime,
      targetCount: Math.max(1, Math.round(draft.targetCount || 1)),
      activeDays:
        draft.activeDays.length > 0 ? draft.activeDays : [...ALL_WEEK_DAYS],
      color: draft.color
    }
  }

  let showAddForm = $state(false)
  let addDraft = $state<HabitDraft>(createEmptyDraft())

  let editingId = $state<string | null>(null)
  let editDraft = $state<HabitDraft>(createEmptyDraft())

  let deletedUndo = $state<{ habit: HabitItem; index: number } | null>(null)
  let undoTimer: ReturnType<typeof setTimeout> | null = null

  const reminderOptions = $derived([
    { value: '0', label: $tStore('habits.reminder_off') },
    { value: '15', label: $tStore('habits.reminder_15m') },
    { value: '30', label: $tStore('habits.reminder_30m') },
    { value: '60', label: $tStore('habits.reminder_60m') },
    { value: '120', label: $tStore('habits.reminder_120m') },
    { value: '240', label: $tStore('habits.reminder_240m') },
    { value: '480', label: $tStore('habits.reminder_480m') },
    { value: 'custom', label: $tStore('habits.reminder_custom') },
    { value: 'daily', label: $tStore('habits.reminder_daily') }
  ])

  const unitOptions = $derived([
    { value: 'min', label: $tStore('habits.unit_min') },
    { value: 'hr', label: $tStore('habits.unit_hr') }
  ])

  const weekdayShortLabels = $derived([
    $tStore('habits.day_sun'),
    $tStore('habits.day_mon'),
    $tStore('habits.day_tue'),
    $tStore('habits.day_wed'),
    $tStore('habits.day_thu'),
    $tStore('habits.day_fri'),
    $tStore('habits.day_sat')
  ])

  onMount(() => {
    void initHabitsStore()
  })

  onDestroy(() => {
    if (undoTimer) clearTimeout(undoTimer)
  })

  const today = $derived(getTodayDateKey())
  const last7Days = $derived(getLast7DayKeys())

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

  function toggleDraftDay(draft: HabitDraft, day: number) {
    if (draft.activeDays.includes(day)) {
      if (draft.activeDays.length <= 1) return
      draft.activeDays = draft.activeDays.filter((d) => d !== day)
    } else {
      draft.activeDays = [...draft.activeDays, day].sort((a, b) => a - b)
    }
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
</script>

{#snippet habitEditorForm(
  draft: HabitDraft,
  onSave: (e?: Event) => void,
  onCancel: (e?: Event) => void
)}
  <BentoCard variant="bento" class="hb-form-card">
    <div class="hb-form-top">
      <input
        type="text"
        class="hb-input"
        placeholder={$tStore('habits.title_placeholder')}
        bind:value={draft.title}
        onkeydown={(e) => {
          if (e.key === 'Enter') onSave(e)
          if (e.key === 'Escape') onCancel(e)
        }}
      />
      <div
        class="hb-color-dots"
        role="group"
        aria-label={$tStore('habits.color_label')}
      >
        {#each COLOR_OPTIONS as colorOpt (colorOpt)}
          <button
            type="button"
            class="hb-color-dot color-{colorOpt}"
            class:is-selected={draft.color === colorOpt}
            aria-label={colorOpt}
            onclick={(e) => {
              e.stopPropagation()
              draft.color = colorOpt
            }}
          ></button>
        {/each}
      </div>
    </div>

    <div class="hb-form-row">
      <div class="hb-reminder-picker">
        <CustomSelect
          options={reminderOptions}
          bind:value={draft.reminderMode}
        />
        {#if draft.reminderMode === 'custom'}
          <input
            type="number"
            min="1"
            max="1440"
            class="hb-num-input"
            bind:value={draft.customValue}
          />
          <CustomSelect options={unitOptions} bind:value={draft.customUnit} />
        {:else if draft.reminderMode === 'daily'}
          <CustomTimePicker
            bind:value={draft.reminderTime}
            ariaLabel={$tStore('habits.reminder_daily')}
          />
        {/if}
      </div>

      <div class="hb-target-stepper">
        <span class="hb-field-label">{$tStore('habits.daily_target')}</span>
        <button
          type="button"
          class="hb-step-btn"
          disabled={draft.targetCount <= 1}
          aria-label={$tStore('common.reset')}
          onclick={(e) => {
            e.stopPropagation()
            draft.targetCount = Math.max(1, draft.targetCount - 1)
          }}
        >
          <Minus size={12} />
        </button>
        <span class="hb-target-val">{draft.targetCount}x</span>
        <button
          type="button"
          class="hb-step-btn"
          disabled={draft.targetCount >= 99}
          aria-label={$tStore('common.add')}
          onclick={(e) => {
            e.stopPropagation()
            draft.targetCount = Math.min(99, draft.targetCount + 1)
          }}
        >
          <Plus size={12} />
        </button>
      </div>
    </div>

    <div class="hb-form-row">
      <div
        class="hb-days-row"
        role="group"
        aria-label={$tStore('habits.schedule_days')}
      >
        {#each ALL_WEEK_DAYS as dayIdx (dayIdx)}
          <button
            type="button"
            class="hb-day-chip"
            class:is-active={draft.activeDays.includes(dayIdx)}
            onclick={(e) => {
              e.stopPropagation()
              toggleDraftDay(draft, dayIdx)
            }}
          >
            {weekdayShortLabels[dayIdx]}
          </button>
        {/each}
      </div>

      <div class="hb-form-actions">
        <button type="button" class="hb-btn secondary" onclick={onCancel}>
          {$tStore('common.cancel')}
        </button>
        <button
          type="button"
          class="hb-btn primary"
          disabled={!draft.title.trim()}
          onclick={onSave}
        >
          {$tStore('common.save')}
        </button>
      </div>
    </div>
  </BentoCard>
{/snippet}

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
              variant="pill"
              onclick={() => {
                editingId = null
                showAddForm = !showAddForm
              }}
            >
              <Plus size={14} />
              <span>{$tStore('habits.add_habit')}</span>
            </HeaderActionButton>
          {/snippet}
        </PageHeader>
        {#if showAddForm}
          {@render habitEditorForm(addDraft, handleAddHabit, () => {
            showAddForm = false
          })}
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
        {:else}
          <div class="hb-list" class:is-paused={!$habitsStore.enabled}>
            {#each $habitsStore.habits as habit, idx (habit.id)}
              {@const isDone = habit.lastCompletedDate === today}
              {@const isEditing = editingId === habit.id}
              {@const isScheduledToday = isHabitScheduledOnDate(habit)}
              {@const todayCount = getHabitTodayCount(habit, today)}
              {@const hasReminder =
                Boolean(habit.reminderTime) || habit.reminderMinutes > 0}
              {@const isSnoozed =
                typeof habit.snoozedUntil === 'number' &&
                habit.snoozedUntil > Date.now()}
              {#if isEditing}
                {@render habitEditorForm(
                  editDraft,
                  saveEditHabit,
                  cancelEditHabit
                )}
              {:else}
                <BentoCard
                  variant="bento"
                  class="hb-bento-row {isDone
                    ? 'is-done'
                    : ''} {!isScheduledToday ? 'is-off-day' : ''}"
                  onclick={() => toggleHabitToday(habit.id)}
                >
                  <div class="hb-row-left">
                    <IconBadge
                      icon={isDone ? CheckCircle2 : Circle}
                      color={isDone ? 'emerald' : habit.color || 'indigo'}
                      size="lg"
                    />
                    <div class="hb-row-info">
                      <div class="hb-title-line">
                        <span class="hb-row-title">
                          {habit.title}
                        </span>
                        {#if habit.targetCount > 1}
                          <span
                            class="hb-count-pill"
                            class:is-complete={isDone}
                          >
                            {todayCount}/{habit.targetCount}
                          </span>
                        {/if}
                      </div>
                      <span class="hb-row-sub">
                        {#if habit.streak > 0}
                          <span class="hb-inline-meta streak">
                            <Flame size={12} />
                            {habit.streak}d
                          </span>
                        {/if}
                        {#if habit.bestStreak > habit.streak && habit.bestStreak > 1}
                          <span class="hb-inline-meta best">
                            <Trophy size={12} />
                            {habit.bestStreak}d
                          </span>
                        {/if}
                        {#if hasReminder && $habitsStore.enabled}
                          <span class="hb-inline-meta">
                            <Bell size={12} />
                            {isSnoozed
                              ? $tStore('habits.snoozed_15m')
                              : formatReminderLabel(habit)}
                          </span>
                        {:else if !isScheduledToday}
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
                            class:is-complete={habit.completedDates.includes(
                              dayKey
                            )}
                            class:is-today={dayKey === today}
                          ></span>
                        {/each}
                      </div>
                    </div>
                  </div>

                  <div class="hb-row-actions">
                    {#if $habitsStore.enabled && hasReminder && !isDone && isScheduledToday}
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
