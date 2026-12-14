<script lang="ts">
  import { Trash2, Video, AlertTriangle } from 'lucide-svelte'
  import { tStore } from '../../store'
  import {
    extractMeetingUrl,
    type CalendarEvent,
    type GoogleCalendarInfo
  } from '../../stores/calendarStore'
  import {
    WEEKDAY_CODES,
    weekdayCodeForDate,
    type RecurrenceFreq,
    type RecurrenceRule,
    type RecurrenceWeekday
  } from './recurrenceEngine'
  import EditorModal from '../EditorModal.svelte'
  import ScrollView from '../ScrollView.svelte'
  import CustomDatePicker from '../CustomDatePicker.svelte'
  import CustomTimePicker from '../CustomTimePicker.svelte'
  import CustomSelect from '../CustomSelect.svelte'
  import ToggleSwitch from '../ToggleSwitch.svelte'

  export type RepeatPreset =
    | 'none'
    | 'daily'
    | 'weekdays'
    | 'weekly'
    | 'monthly'
    | 'yearly'
    | 'custom'

  export type EditScope = 'single' | 'following' | 'all'

  interface Props {
    isOpen: boolean
    modalMode: 'create' | 'edit'
    editingSource: 'local' | 'google'
    editingCalendarName?: string
    editingIsRecurring: boolean
    writableGoogleCalendars: GoogleCalendarInfo[]
    formTargetCalendarId: string
    formTitle: string
    formDate: string
    formEndDate: string
    formIsAllDay: boolean
    formStartTime: string
    formEndTime: string
    formColor: CalendarEvent['color']
    formLocation: string
    formDescription: string
    formRepeatPreset: RepeatPreset
    formCustomFreq: RecurrenceFreq
    formCustomInterval: number
    formCustomByDay: RecurrenceWeekday[]
    formCustomEndMode: 'never' | 'until' | 'count'
    formCustomUntil: string
    formCustomCount: number
    formReminderMinutes: number | null
    onSave: (scope?: EditScope) => void
    onDelete: (scope?: EditScope) => void
  }

  let {
    isOpen = $bindable(false),
    modalMode,
    editingSource = 'local',
    editingCalendarName = '',
    editingIsRecurring = false,
    writableGoogleCalendars = [],
    formTargetCalendarId = $bindable('local'),
    formTitle = $bindable(''),
    formDate = $bindable(''),
    formEndDate = $bindable(''),
    formIsAllDay = $bindable(false),
    formStartTime = $bindable(''),
    formEndTime = $bindable(''),
    formColor = $bindable('indigo'),
    formLocation = $bindable(''),
    formDescription = $bindable(''),
    formRepeatPreset = $bindable<RepeatPreset>('none'),
    formCustomFreq = $bindable<RecurrenceFreq>('weekly'),
    formCustomInterval = $bindable(1),
    formCustomByDay = $bindable<RecurrenceWeekday[]>([]),
    formCustomEndMode = $bindable<'never' | 'until' | 'count'>('never'),
    formCustomUntil = $bindable(''),
    formCustomCount = $bindable(10),
    formReminderMinutes = $bindable<number | null>(10),
    onSave,
    onDelete
  }: Props = $props()

  let pendingPrompt = $state<'save' | 'delete' | null>(null)
  let selectedScope = $state<EditScope>('single')

  function resetPromptOnToggle() {
    if (!isOpen) {
      pendingPrompt = null
      selectedScope = 'single'
    }
  }
  $effect(resetPromptOnToggle)

  let isGoogleEdit = $derived(modalMode === 'edit' && editingSource === 'google')
  let isGoogleTarget = $derived(
    modalMode === 'create' && formTargetCalendarId !== 'local'
  )

  let targetOptions = $derived([
    { value: 'local', label: $tStore('calendar.target_local') },
    ...writableGoogleCalendars.map((c) => ({
      value: c.id,
      label: c.primary
        ? `${c.summary} (${$tStore('calendar.primary_label')})`
        : c.summary
    }))
  ])

  let repeatOptions = $derived([
    { value: 'none', label: $tStore('calendar.repeat_none') },
    { value: 'daily', label: $tStore('calendar.repeat_daily') },
    { value: 'weekdays', label: $tStore('calendar.repeat_weekdays') },
    { value: 'weekly', label: $tStore('calendar.repeat_weekly') },
    { value: 'monthly', label: $tStore('calendar.repeat_monthly') },
    { value: 'yearly', label: $tStore('calendar.repeat_yearly') },
    { value: 'custom', label: $tStore('calendar.repeat_custom') }
  ])

  let freqOptions = $derived([
    { value: 'daily', label: $tStore('calendar.freq_days') },
    { value: 'weekly', label: $tStore('calendar.freq_weeks') },
    { value: 'monthly', label: $tStore('calendar.freq_months') },
    { value: 'yearly', label: $tStore('calendar.freq_years') }
  ])

  let endModeOptions = $derived([
    { value: 'never', label: $tStore('calendar.end_never') },
    { value: 'until', label: $tStore('calendar.end_on_date') },
    { value: 'count', label: $tStore('calendar.end_after_count') }
  ])

  let reminderOptions = $derived([
    { value: 'none', label: $tStore('calendar.reminder_none') },
    { value: '0', label: $tStore('calendar.reminder_at_start') },
    { value: '5', label: $tStore('calendar.reminder_5m') },
    { value: '10', label: $tStore('calendar.reminder_10m') },
    { value: '15', label: $tStore('calendar.reminder_15m') },
    { value: '30', label: $tStore('calendar.reminder_30m') },
    { value: '60', label: $tStore('calendar.reminder_60m') }
  ])

  let reminderSelectValue = $derived(
    formReminderMinutes === null ? 'none' : String(formReminderMinutes)
  )

  const weekdayInitials: Record<RecurrenceWeekday, string> = {
    SU: 'S',
    MO: 'M',
    TU: 'T',
    WE: 'W',
    TH: 'T',
    FR: 'F',
    SA: 'S'
  }

  let detectedMeetingUrl = $derived(
    extractMeetingUrl({
      id: 'preview',
      title: formTitle,
      date: formDate,
      startTime: formStartTime,
      color: formColor,
      source: 'local',
      location: formLocation,
      description: formDescription
    })
  )

  function toggleWeekday(day: RecurrenceWeekday) {
    if (formCustomByDay.includes(day)) {
      if (formCustomByDay.length > 1) {
        formCustomByDay = formCustomByDay.filter((d) => d !== day)
      }
    } else {
      formCustomByDay = [...formCustomByDay, day]
    }
  }

  function handleRepeatChange(val: string) {
    formRepeatPreset = val as RepeatPreset
    if (val === 'custom' && formCustomByDay.length === 0) {
      formCustomByDay = [weekdayCodeForDate(formDate)]
    }
  }

  function handleReminderChange(val: string) {
    formReminderMinutes = val === 'none' ? null : parseInt(val, 10)
  }

  function requestSave() {
    if (!formTitle.trim()) return
    if (modalMode === 'edit' && editingIsRecurring) {
      selectedScope = 'single'
      pendingPrompt = 'save'
      return
    }
    onSave('all')
  }

  function requestDelete() {
    if (modalMode === 'edit' && (editingIsRecurring || isGoogleEdit)) {
      selectedScope = 'single'
      pendingPrompt = 'delete'
      return
    }
    onDelete('all')
  }

  function confirmPromptAction() {
    const action = pendingPrompt
    pendingPrompt = null
    if (action === 'save') onSave(selectedScope)
    if (action === 'delete') onDelete(selectedScope)
  }

  export function buildRuleFromForm(): RecurrenceRule | undefined {
    if (formRepeatPreset === 'none') return undefined
    if (formRepeatPreset === 'daily') return { freq: 'daily', interval: 1 }
    if (formRepeatPreset === 'weekdays') {
      return {
        freq: 'weekly',
        interval: 1,
        byDay: ['MO', 'TU', 'WE', 'TH', 'FR']
      }
    }
    if (formRepeatPreset === 'weekly') {
      return {
        freq: 'weekly',
        interval: 1,
        byDay: [weekdayCodeForDate(formDate)]
      }
    }
    if (formRepeatPreset === 'monthly') return { freq: 'monthly', interval: 1 }
    if (formRepeatPreset === 'yearly') return { freq: 'yearly', interval: 1 }

    const rule: RecurrenceRule = {
      freq: formCustomFreq,
      interval: Math.max(1, Math.floor(formCustomInterval || 1))
    }
    if (formCustomFreq === 'weekly' && formCustomByDay.length > 0) {
      rule.byDay = [...formCustomByDay]
    }
    if (formCustomEndMode === 'until' && formCustomUntil) {
      rule.until = formCustomUntil
    } else if (formCustomEndMode === 'count' && formCustomCount > 0) {
      rule.count = Math.floor(formCustomCount)
    }
    return rule
  }
</script>

<EditorModal
  {isOpen}
  title={pendingPrompt === 'delete'
    ? $tStore('calendar.confirm_delete_title')
    : pendingPrompt === 'save'
      ? $tStore('calendar.confirm_scope_title')
      : modalMode === 'edit'
        ? $tStore('calendar.edit_event')
        : $tStore('calendar.new_event')}
  onClose={() => {
    if (pendingPrompt) pendingPrompt = null
    else isOpen = false
  }}
>
  {#if pendingPrompt}
    <div class="modal-form scope-prompt-body">
      <div class="google-warn-banner">
        <AlertTriangle size={14} />
        <span>
          {#if pendingPrompt === 'delete' && isGoogleEdit}
            {$tStore('calendar.delete_google_warning', {
              calendar: editingCalendarName || $tStore('calendar.src_google')
            })}
          {:else if pendingPrompt === 'save' && isGoogleEdit}
            {$tStore('calendar.edit_google_warning', {
              calendar: editingCalendarName || $tStore('calendar.src_google')
            })}
          {:else if pendingPrompt === 'delete'}
            {$tStore('calendar.delete_recurring_prompt')}
          {:else}
            {$tStore('calendar.edit_recurring_prompt')}
          {/if}
        </span>
      </div>

      {#if editingIsRecurring}
        <div class="scope-options-list">
          <button
            type="button"
            class="scope-option-btn"
            class:active={selectedScope === 'single'}
            onclick={() => (selectedScope = 'single')}
          >
            <span class="scope-option-title">
              {$tStore('calendar.scope_single')}
            </span>
          </button>

          {#if !isGoogleEdit}
            <button
              type="button"
              class="scope-option-btn"
              class:active={selectedScope === 'following'}
              onclick={() => (selectedScope = 'following')}
            >
              <span class="scope-option-title">
                {$tStore('calendar.scope_following')}
              </span>
            </button>
          {/if}

          <button
            type="button"
            class="scope-option-btn"
            class:active={selectedScope === 'all'}
            onclick={() => (selectedScope = 'all')}
          >
            <span class="scope-option-title">
              {$tStore('calendar.scope_all')}
            </span>
          </button>
        </div>
      {/if}
    </div>
  {:else}
    <ScrollView class="modal-form-scroll">
      <div class="modal-form">
        {#if isGoogleEdit}
          <div class="google-warn-banner">
            <AlertTriangle size={14} />
            <span>
              {$tStore('calendar.edit_google_warning', {
                calendar: editingCalendarName || $tStore('calendar.src_google')
              })}
            </span>
          </div>
        {/if}

        {#if modalMode === 'create' && writableGoogleCalendars.length > 0}
          <div class="form-group">
            <span class="form-label">{$tStore('calendar.save_to_label')}</span>
            <CustomSelect
              options={targetOptions}
              bind:value={formTargetCalendarId}
              fullWidth={true}
            />
            {#if isGoogleTarget}
              <span class="form-inline-hint warn">
                {$tStore('calendar.google_create_notice')}
              </span>
            {/if}
          </div>
        {/if}

        <div class="form-group">
          <div class="form-label-row">
            <label class="form-label" for="cal-event-title">
              {$tStore('calendar.field_title')}
            </label>
            <span class="char-count">{formTitle.length}/60</span>
          </div>
          <input
            id="cal-event-title"
            class="form-input"
            type="text"
            maxlength="60"
            placeholder={$tStore('calendar.event_title_placeholder')}
            bind:value={formTitle}
          />
        </div>

        <div class="form-toggle-row">
          <span class="form-label">{$tStore('calendar.all_day')}</span>
          <ToggleSwitch
            bind:checked={formIsAllDay}
            ariaLabel={$tStore('calendar.all_day')}
          />
        </div>

        <div class="form-row time-pickers-row">
          <div class="form-group time-field">
            <span class="form-label">{$tStore('calendar.field_date')}</span>
            <CustomDatePicker
              bind:value={formDate}
              ariaLabel={$tStore('calendar.field_date')}
            />
          </div>
          <div class="form-group time-field">
            <span class="form-label">{$tStore('calendar.field_end_date')}</span>
            <CustomDatePicker
              bind:value={formEndDate}
              ariaLabel={$tStore('calendar.field_end_date')}
            />
          </div>
        </div>

        {#if !formIsAllDay}
          <div class="form-row time-pickers-row">
            <div class="form-group time-field">
              <span class="form-label">
                {$tStore('calendar.field_start_time')}
              </span>
              <CustomTimePicker
                bind:value={formStartTime}
                ariaLabel={$tStore('calendar.field_start_time')}
                align="left"
              />
            </div>
            <div class="form-group time-field">
              <span class="form-label">
                {$tStore('calendar.field_end_time')}
              </span>
              <CustomTimePicker
                bind:value={formEndTime}
                ariaLabel={$tStore('calendar.field_end_time')}
                align="right"
              />
            </div>
          </div>
        {/if}

        <div class="form-row time-pickers-row">
          <div class="form-group time-field">
            <span class="form-label">{$tStore('calendar.field_repeat')}</span>
            <CustomSelect
              options={repeatOptions}
              value={formRepeatPreset}
              fullWidth={true}
              onChange={handleRepeatChange}
            />
          </div>
          <div class="form-group time-field">
            <span class="form-label">{$tStore('calendar.field_reminder')}</span>
            <CustomSelect
              options={reminderOptions}
              value={reminderSelectValue}
              fullWidth={true}
              onChange={handleReminderChange}
            />
          </div>
        </div>

        {#if formRepeatPreset === 'custom'}
          <div class="custom-repeat-panel">
            <div class="custom-repeat-row">
              <span class="form-label">{$tStore('calendar.repeat_every')}</span>
              <input
                type="number"
                min="1"
                max="99"
                class="form-input repeat-interval-input"
                bind:value={formCustomInterval}
              />
              <div class="repeat-freq-select">
                <CustomSelect
                  options={freqOptions}
                  bind:value={formCustomFreq}
                  fullWidth={true}
                />
              </div>
            </div>

            {#if formCustomFreq === 'weekly'}
              <div class="weekday-pills-row">
                {#each WEEKDAY_CODES as code (code)}
                  <button
                    type="button"
                    class="weekday-pill-btn"
                    class:active={formCustomByDay.includes(code)}
                    onclick={() => toggleWeekday(code)}
                    aria-label={code}
                  >
                    {weekdayInitials[code]}
                  </button>
                {/each}
              </div>
            {/if}

            <div class="custom-repeat-row">
              <span class="form-label">{$tStore('calendar.repeat_ends')}</span>
              <div class="repeat-freq-select">
                <CustomSelect
                  options={endModeOptions}
                  bind:value={formCustomEndMode}
                  fullWidth={true}
                />
              </div>
            </div>

            {#if formCustomEndMode === 'until'}
              <CustomDatePicker
                bind:value={formCustomUntil}
                ariaLabel={$tStore('calendar.end_on_date')}
              />
            {:else if formCustomEndMode === 'count'}
              <div class="custom-repeat-row">
                <input
                  type="number"
                  min="1"
                  max="365"
                  class="form-input repeat-interval-input"
                  bind:value={formCustomCount}
                />
                <span class="form-inline-hint">
                  {$tStore('calendar.occurrences_unit')}
                </span>
              </div>
            {/if}
          </div>
        {/if}

        <div class="form-group">
          <span class="form-label">{$tStore('calendar.field_color')}</span>
          <div class="color-pills-row">
            {#each ['indigo', 'emerald', 'amber', 'purple', 'rose', 'sky'] as color (color)}
              <button
                class="color-pill-btn {color}"
                class:active={formColor === color}
                onclick={() => (formColor = color as CalendarEvent['color'])}
                type="button"
                aria-label="{color} category"
              ></button>
            {/each}
          </div>
        </div>

        <div class="form-group">
          <div class="form-label-row">
            <label class="form-label" for="cal-event-loc">
              {$tStore('calendar.field_location')}
            </label>
            <span class="char-count">{formLocation.length}/120</span>
          </div>
          <input
            id="cal-event-loc"
            class="form-input"
            type="text"
            placeholder={$tStore('calendar.location_placeholder')}
            maxlength="120"
            bind:value={formLocation}
          />
          {#if detectedMeetingUrl}
            <span class="form-inline-hint meeting">
              <Video size={12} />
              {$tStore('calendar.meeting_detected')}
            </span>
          {/if}
        </div>

        <div class="form-group">
          <div class="form-label-row">
            <label class="form-label" for="cal-event-desc">
              {$tStore('calendar.field_description')}
            </label>
            <span class="char-count">{formDescription.length}/300</span>
          </div>
          <textarea
            id="cal-event-desc"
            class="form-input form-textarea"
            placeholder={$tStore('calendar.description_placeholder')}
            maxlength="300"
            rows="2"
            bind:value={formDescription}></textarea>
        </div>
      </div>
    </ScrollView>
  {/if}

  {#snippet footer()}
    {#if pendingPrompt}
      <div></div>
      <div class="modal-footer-right">
        <button
          type="button"
          class="modal-btn-cancel"
          onclick={() => (pendingPrompt = null)}
        >
          {$tStore('calendar.cancel')}
        </button>
        <button
          type="button"
          class={pendingPrompt === 'delete'
            ? 'modal-btn-delete'
            : 'modal-btn-submit'}
          onclick={confirmPromptAction}
        >
          {pendingPrompt === 'delete'
            ? isGoogleEdit
              ? $tStore('calendar.delete_google_short')
              : $tStore('calendar.delete')
            : $tStore('calendar.save_changes')}
        </button>
      </div>
    {:else}
      {#if modalMode === 'edit'}
        <button
          type="button"
          class="modal-btn-delete"
          onclick={requestDelete}
          aria-label={$tStore('calendar.delete_event')}
        >
          <Trash2 size={14} />
          <span>
            {isGoogleEdit
              ? $tStore('calendar.delete_google_short')
              : $tStore('calendar.delete')}
          </span>
        </button>
      {:else}
        <div></div>
      {/if}

      <div class="modal-footer-right">
        <button
          type="button"
          class="modal-btn-cancel"
          onclick={() => (isOpen = false)}
        >
          {$tStore('calendar.cancel')}
        </button>
        <button
          type="button"
          class="modal-btn-submit"
          onclick={requestSave}
          disabled={!formTitle.trim()}
        >
          {modalMode === 'edit'
            ? $tStore('calendar.save_changes')
            : isGoogleTarget
              ? $tStore('calendar.create_google_event')
              : $tStore('calendar.create_event')}
        </button>
      </div>
    {/if}
  {/snippet}
</EditorModal>

<style src="../styles/calendar/CalendarEventModal.css"></style>
