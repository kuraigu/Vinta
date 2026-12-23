<!--
  @component HabitEditorForm
  @description Add/edit form card for a habit item (title, color, reminder, target count, active days).
-->
<script module lang="ts">
  import {
    ALL_WEEK_DAYS,
    type HabitColor,
    type HabitItem,
    type HabitOptions
  } from '../../stores/habitsStore'

  export const COLOR_OPTIONS: HabitColor[] = [
    'indigo',
    'blue',
    'emerald',
    'amber',
    'purple',
    'rose'
  ]

  const PRESET_MINUTES = new Set(['0', '15', '30', '60', '120', '240', '480'])

  export interface HabitDraft {
    title: string
    reminderMode: string
    customValue: number
    customUnit: 'min' | 'hr'
    reminderTime: string
    targetCount: number
    activeDays: number[]
    color: HabitColor
  }

  export function createEmptyDraft(): HabitDraft {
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

  export function draftFromHabit(habit: HabitItem): HabitDraft {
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

  export function optionsFromDraft(draft: HabitDraft): HabitOptions {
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
</script>

<script lang="ts">
  import { Plus, Minus } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import CustomSelect from '../../components/CustomSelect.svelte'
  import CustomTimePicker from '../../components/CustomTimePicker.svelte'
  import { tStore } from '../../store'

  interface Props {
    draft: HabitDraft
    onSave: (e?: Event) => void
    onCancel: (e?: Event) => void
  }

  let { draft = $bindable(), onSave, onCancel }: Props = $props()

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

  function toggleDraftDay(day: number) {
    if (draft.activeDays.includes(day)) {
      if (draft.activeDays.length <= 1) return
      draft.activeDays = draft.activeDays.filter((d) => d !== day)
    } else {
      draft.activeDays = [...draft.activeDays, day].sort((a, b) => a - b)
    }
  }
</script>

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
      <CustomSelect options={reminderOptions} bind:value={draft.reminderMode} />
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
            toggleDraftDay(dayIdx)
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

<style src="../styles/habits/HabitEditorForm.css"></style>
