<!--
  @component HabitEditorForm
  @description Add/edit form card for a routine item (type, cadence, subtasks/target/unit, color, reminder, active days).
-->
<script module lang="ts">
  import {
    ALL_WEEK_DAYS,
    type ChecklistSubtask,
    type HabitColor,
    type HabitItem,
    type HabitOptions,
    type RoutineCadence,
    type RoutineType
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
    type: RoutineType
    cadence: RoutineCadence
    subtasks: ChecklistSubtask[]
    unit: string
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
      type: 'counter',
      cadence: 'daily',
      subtasks: [],
      unit: '',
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
      type: habit.type || 'counter',
      cadence: habit.cadence || 'daily',
      subtasks: (habit.subtasks ?? []).map((s) => ({ ...s })),
      unit: habit.unit || '',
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
    const cleanSubtasks =
      draft.type === 'checklist'
        ? draft.subtasks
            .map((s) => ({ id: s.id, label: s.label.trim() }))
            .filter((s) => s.label.length > 0)
        : undefined
    return {
      type: draft.type,
      cadence: draft.type === 'value' ? 'daily' : draft.cadence,
      subtasks: cleanSubtasks,
      unit: draft.type === 'value' ? draft.unit.trim() : undefined,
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
  import { Plus, Minus, X } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import CustomSelect from '../../components/CustomSelect.svelte'
  import CustomTimePicker from '../../components/CustomTimePicker.svelte'
  import SegmentedControl from '../../components/SegmentedControl.svelte'
  import { tStore } from '../../store'

  interface Props {
    draft: HabitDraft
    onSave: (e?: Event) => void
    onCancel: (e?: Event) => void
  }

  let { draft = $bindable(), onSave, onCancel }: Props = $props()

  let subtaskInput = $state('')

  const typeOptions = $derived([
    { value: 'checklist', label: $tStore('habits.type_checklist') },
    { value: 'counter', label: $tStore('habits.type_counter') },
    { value: 'value', label: $tStore('habits.type_value') }
  ])

  const cadenceOptions = $derived([
    { value: 'daily', label: $tStore('habits.cadence_daily') },
    { value: 'weekly', label: $tStore('habits.cadence_weekly') }
  ])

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

  function addSubtask() {
    const label = subtaskInput.trim()
    if (!label) return
    draft.subtasks = [
      ...draft.subtasks,
      {
        id: `sub-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
        label
      }
    ]
    subtaskInput = ''
  }

  function removeSubtask(id: string) {
    draft.subtasks = draft.subtasks.filter((s) => s.id !== id)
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
    <SegmentedControl
      options={typeOptions}
      bind:value={draft.type}
      size="sm"
      fullWidth={true}
    />
  </div>

  {#if draft.type === 'checklist'}
    <div class="hb-subtasks-editor">
      <div class="hb-subtask-add-row">
        <input
          type="text"
          class="hb-input"
          placeholder={$tStore('habits.subtask_placeholder')}
          bind:value={subtaskInput}
          onkeydown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              e.stopPropagation()
              addSubtask()
            }
          }}
        />
        <button
          type="button"
          class="hb-btn secondary"
          disabled={!subtaskInput.trim()}
          onclick={(e) => {
            e.stopPropagation()
            addSubtask()
          }}
        >
          <Plus size={12} />
          <span>{$tStore('habits.add_subtask')}</span>
        </button>
      </div>
      {#if draft.subtasks.length > 0}
        <div class="hb-subtask-list">
          {#each draft.subtasks as sub (sub.id)}
            <div class="hb-subtask-chip">
              <span class="hb-subtask-chip-label">{sub.label}</span>
              <button
                type="button"
                class="hb-subtask-remove"
                aria-label={$tStore('common.delete')}
                onclick={(e) => {
                  e.stopPropagation()
                  removeSubtask(sub.id)
                }}
              >
                <X size={12} />
              </button>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  {:else if draft.type === 'value'}
    <div class="hb-form-row">
      <span class="hb-field-label">{$tStore('habits.value_unit_label')}</span>
      <input
        type="text"
        class="hb-input hb-unit-input"
        maxlength="16"
        placeholder={$tStore('habits.value_unit_placeholder')}
        bind:value={draft.unit}
      />
    </div>
  {/if}

  <div class="hb-form-row">
    {#if draft.type !== 'value'}
      <div class="hb-cadence-wrap">
        <SegmentedControl
          options={cadenceOptions}
          bind:value={draft.cadence}
          size="sm"
        />
      </div>
    {/if}

    {#if draft.type === 'counter'}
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
    {/if}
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
  </div>

  <div class="hb-form-row">
    {#if draft.cadence === 'daily' || draft.type === 'value'}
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
    {:else}
      <span></span>
    {/if}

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
