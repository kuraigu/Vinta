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
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import HabitEditorForm, {
    createEmptyDraft,
    draftFromHabit,
    optionsFromDraft,
    type HabitDraft
  } from './habits/HabitEditorForm.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    habitsStore,
    habitsProgress,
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
    type HabitItem
  } from '../stores/habitsStore'
  import { tStore } from '../store'

  interface Props {
    expanded?: boolean
  }

  let { expanded = false }: Props = $props()

  let showAddForm = $state(false)
  let addDraft = $state<HabitDraft>(createEmptyDraft())

  let editingId = $state<string | null>(null)
  let editDraft = $state<HabitDraft>(createEmptyDraft())

  let deletedUndo = $state<{ habit: HabitItem; index: number } | null>(null)
  let undoTimer: ReturnType<typeof setTimeout> | null = null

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
                <HabitEditorForm
                  bind:draft={editDraft}
                  onSave={saveEditHabit}
                  onCancel={cancelEditHabit}
                />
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
