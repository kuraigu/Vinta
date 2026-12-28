<!--
  @component AlarmEditorDrawer
  @description Slide-over drawer for creating or editing an alarm. Provides time picker,
  label input, repeat weekday check-boxes, and chime sound preview selector.
-->
<script lang="ts">
  import { untrack } from 'svelte'
  import Check from '~icons/fluent/checkmark-16-filled'
  import Minus from '~icons/fluent/subtract-16-filled'
  import Plus from '~icons/fluent/add-16-filled'
  import TriangleAlert from '~icons/fluent/warning-16-filled'
  import DrawerPanel from '../DrawerPanel.svelte'
  import ScrollView from '../ScrollView.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    timeFormatStore,
    timerAppStore,
    tStore,
    type AlarmRepeat
  } from '../../store'

  interface Props {
    isOpen: boolean
    isEditing: boolean
    editingAlarmId?: string | null
    initialTime?: string
    initialLabel?: string
    initialRepeat?: AlarmRepeat
    initialDays?: number[]
    onSave: (payload: {
      time: string
      label: string
      repeat: AlarmRepeat
      days: number[]
    }) => void
    onCancel: () => void
  }

  let {
    isOpen,
    isEditing,
    editingAlarmId = null,
    initialTime = '09:00',
    initialLabel = '',
    initialRepeat = 'once',
    initialDays = [1, 2, 3, 4, 5],
    onSave,
    onCancel
  }: Props = $props()

  let time = $state('09:00')
  let label = $state('')
  let repeat = $state<AlarmRepeat>('once')
  let days = $state<number[]>([1, 2, 3, 4, 5])
  let selectedHour = $state(9)
  let selectedMinute = $state(0)
  let selectedAmPm = $state<'AM' | 'PM'>('AM')
  let hourInputText = $state('09')
  let minuteInputText = $state('00')
  let isEditingHour = $state(false)
  let isEditingMinute = $state(false)

  let is24H = $derived($timeFormatStore === '24h')

  function minutesSinceMidnight(value: string): number {
    const [hours, minutes] = value.split(':').map(Number)
    return (Number.isFinite(hours) ? hours : 0) * 60 +
      (Number.isFinite(minutes) ? minutes : 0)
  }

  let hasCloseAlarm = $derived.by(() => {
    if (!time) return false
    const currentMinutes = minutesSinceMidnight(time)
    return $timerAppStore.alarms.some((alarm) => {
      if (!alarm.enabled || alarm.id === editingAlarmId) return false
      const otherMinutes = minutesSinceMidnight(alarm.time)
      const diff = Math.abs(currentMinutes - otherMinutes)
      const gap = Math.min(diff, 1440 - diff)
      return gap < 5
    })
  })

  const DAY_NAME_KEYS = [
    'timer.day_sun',
    'timer.day_mon',
    'timer.day_tue',
    'timer.day_wed',
    'timer.day_thu',
    'timer.day_fri',
    'timer.day_sat'
  ]

  function parseTimeFields(value: string): void {
    const [hStr, mStr] = (value || '09:00').split(':')
    const h24 = Math.max(0, Math.min(23, parseInt(hStr, 10) || 0))
    const m = Math.max(0, Math.min(59, parseInt(mStr, 10) || 0))

    selectedMinute = m
    if (is24H) {
      selectedHour = h24
    } else {
      selectedHour = h24 % 12 || 12
      selectedAmPm = h24 >= 12 ? 'PM' : 'AM'
    }

    if (!isEditingHour) {
      hourInputText = String(selectedHour).padStart(2, '0')
    }
    if (!isEditingMinute) {
      minuteInputText = String(selectedMinute).padStart(2, '0')
    }
  }

  function emitTimeFields(): void {
    let h24 = selectedHour
    if (!is24H) {
      if (selectedAmPm === 'AM') {
        h24 = selectedHour === 12 ? 0 : selectedHour
      } else {
        h24 = selectedHour === 12 ? 12 : selectedHour + 12
      }
    }
    const hh = String(Math.max(0, Math.min(23, h24))).padStart(2, '0')
    const mm = String(Math.max(0, Math.min(59, selectedMinute))).padStart(
      2,
      '0'
    )
    time = `${hh}:${mm}`
  }

  function syncAlarmForm() {
    if (isOpen) {
      const nextTime = initialTime
      const nextLabel = initialLabel
      const nextRepeat = initialRepeat
      const nextDays = [...initialDays]
      untrack(() => {
        time = nextTime
        label = nextLabel
        repeat = nextRepeat
        days = nextDays
        isEditingHour = false
        isEditingMinute = false
        parseTimeFields(nextTime)
      })
    }
  }
  $effect(syncAlarmForm)

  function stepHour(delta: number): void {
    if (is24H) {
      selectedHour = (selectedHour + delta + 24) % 24
    } else {
      const current24 =
        (selectedHour % 12) + (selectedAmPm === 'PM' ? 12 : 0)
      const next24 = (current24 + delta + 24) % 24
      selectedHour = next24 % 12 || 12
      selectedAmPm = next24 >= 12 ? 'PM' : 'AM'
    }
    hourInputText = String(selectedHour).padStart(2, '0')
    emitTimeFields()
  }

  function stepMinute(delta: number): void {
    selectedMinute = (selectedMinute + delta + 60) % 60
    minuteInputText = String(selectedMinute).padStart(2, '0')
    emitTimeFields()
  }

  function setAmPm(ampm: 'AM' | 'PM'): void {
    selectedAmPm = ampm
    emitTimeFields()
  }

  function handleHourInput(e: Event): void {
    const raw = (e.currentTarget as HTMLInputElement).value.replace(/\D/g, '')
    hourInputText = raw.slice(0, 2)
    const parsed = parseInt(hourInputText, 10)
    if (!isNaN(parsed)) {
      const minH = is24H ? 0 : 1
      const maxH = is24H ? 23 : 12
      selectedHour = Math.max(minH, Math.min(maxH, parsed))
      emitTimeFields()
    }
  }

  function handleMinuteInput(e: Event): void {
    const raw = (e.currentTarget as HTMLInputElement).value.replace(/\D/g, '')
    minuteInputText = raw.slice(0, 2)
    const parsed = parseInt(minuteInputText, 10)
    if (!isNaN(parsed)) {
      selectedMinute = Math.max(0, Math.min(59, parsed))
      emitTimeFields()
    }
  }

  function handleHourWheel(e: WheelEvent): void {
    e.preventDefault()
    stepHour(e.deltaY < 0 ? 1 : -1)
  }

  function handleMinuteWheel(e: WheelEvent): void {
    e.preventDefault()
    stepMinute(e.deltaY < 0 ? 1 : -1)
  }

  function toggleDay(dayIdx: number) {
    if (days.includes(dayIdx)) {
      if (days.length > 1) {
        days = days.filter((d) => d !== dayIdx)
      }
    } else {
      days = [...days, dayIdx].sort((a, b) => a - b)
    }
  }

  function handleSave() {
    if (!time) return
    onSave({
      time,
      label,
      repeat,
      days:
        repeat === 'daily'
          ? [0, 1, 2, 3, 4, 5, 6]
          : repeat === 'weekdays'
            ? [1, 2, 3, 4, 5]
            : days
    })
  }
  function handleSubmit(e: SubmitEvent) {
    e.preventDefault()
    handleSave()
  }
</script>

{#if isOpen}
  <DrawerPanel
    title={isEditing ? $tStore('timer.edit_alarm') : $tStore('timer.new_alarm')}
    variant="overlay"
    closeTooltip={$tStore('common.close')}
    onClose={onCancel}
  >
    <ScrollView class="drawer-content" enableSwipe={false}>
      <form class="drawer-form" onsubmit={handleSubmit}>
        <div
          class="inline-time-bar"
          role="group"
          aria-label={$tStore('timer.alarm_time')}
        >
          <div class="inline-time-pair" onwheel={handleHourWheel}>
            <button
              type="button"
              class="stepper-btn"
              aria-label={`${$tStore('common.decrease')} ${$tStore('picker.hours')}`}
              onclick={() => stepHour(-1)}
            >
              <Minus width={16} height={16} aria-hidden="true" />
            </button>
            <input
              type="text"
              inputmode="numeric"
              maxlength="2"
              class="inline-time-input compact"
              aria-label={$tStore('picker.hours')}
              value={hourInputText}
              onfocus={(e) => {
                isEditingHour = true
                e.currentTarget.select()
              }}
              oninput={handleHourInput}
              onkeydown={(e) => {
                if (e.key === 'ArrowUp') {
                  e.preventDefault()
                  stepHour(1)
                } else if (e.key === 'ArrowDown') {
                  e.preventDefault()
                  stepHour(-1)
                }
              }}
              onblur={() => {
                isEditingHour = false
                hourInputText = String(selectedHour).padStart(2, '0')
              }}
            />
            <button
              type="button"
              class="stepper-btn"
              aria-label={`${$tStore('common.increase')} ${$tStore('picker.hours')}`}
              onclick={() => stepHour(1)}
            >
              <Plus width={16} height={16} aria-hidden="true" />
            </button>
          </div>

          <span class="inline-time-colon compact" aria-hidden="true">:</span>

          <div class="inline-time-pair" onwheel={handleMinuteWheel}>
            <button
              type="button"
              class="stepper-btn"
              aria-label={`${$tStore('common.decrease')} ${$tStore('picker.minutes')}`}
              onclick={() => stepMinute(-1)}
            >
              <Minus width={16} height={16} aria-hidden="true" />
            </button>
            <input
              type="text"
              inputmode="numeric"
              maxlength="2"
              class="inline-time-input compact"
              aria-label={$tStore('picker.minutes')}
              value={minuteInputText}
              onfocus={(e) => {
                isEditingMinute = true
                e.currentTarget.select()
              }}
              oninput={handleMinuteInput}
              onkeydown={(e) => {
                if (e.key === 'ArrowUp') {
                  e.preventDefault()
                  stepMinute(1)
                } else if (e.key === 'ArrowDown') {
                  e.preventDefault()
                  stepMinute(-1)
                }
              }}
              onblur={() => {
                isEditingMinute = false
                minuteInputText = String(selectedMinute).padStart(2, '0')
              }}
            />
            <button
              type="button"
              class="stepper-btn"
              aria-label={`${$tStore('common.increase')} ${$tStore('picker.minutes')}`}
              onclick={() => stepMinute(1)}
            >
              <Plus width={16} height={16} aria-hidden="true" />
            </button>
          </div>

          {#if !is24H}
            <div class="inline-ampm-row">
              <button
                type="button"
                class="inline-ampm-btn"
                class:active={selectedAmPm === 'AM'}
                onclick={() => setAmPm('AM')}
              >
                AM
              </button>
              <button
                type="button"
                class="inline-ampm-btn"
                class:active={selectedAmPm === 'PM'}
                onclick={() => setAmPm('PM')}
              >
                PM
              </button>
            </div>
          {/if}
        </div>

        {#if hasCloseAlarm}
          <p class="alarm-overlap-warning" role="status">
            <TriangleAlert width={16} height={16} aria-hidden="true" />
            <span>{$tStore('timer.alarm_too_close_warning')}</span>
          </p>
        {/if}

        <div class="drawer-row">
          <label class="drawer-row-label" for="alarm-label-input">
            {$tStore('timer.alarm_label')}
          </label>
          <input
            id="alarm-label-input"
            type="text"
            class="alarm-label-input"
            bind:value={label}
          />
        </div>

        <div class="drawer-row">
          <span class="drawer-row-label">{$tStore('timer.alarm_repeat')}</span>
          <div class="repeat-pills-row">
            <button
              type="button"
              class="repeat-pill"
              class:active={repeat === 'once'}
              onclick={() => {
                repeat = 'once'
              }}
            >
              {$tStore('timer.once')}
            </button>
            <button
              type="button"
              class="repeat-pill"
              class:active={repeat === 'daily'}
              onclick={() => {
                repeat = 'daily'
              }}
            >
              {$tStore('timer.every_day')}
            </button>
            <button
              type="button"
              class="repeat-pill"
              class:active={repeat === 'weekdays'}
              onclick={() => {
                repeat = 'weekdays'
              }}
            >
              {$tStore('timer.weekdays')}
            </button>
            <button
              type="button"
              class="repeat-pill"
              class:active={repeat === 'custom'}
              onclick={() => {
                repeat = 'custom'
              }}
            >
              {$tStore('timer.custom')}
            </button>
          </div>
        </div>

        {#if repeat === 'custom'}
          <div class="drawer-row">
            <span class="drawer-row-label">{$tStore('timer.days')}</span>
            <div class="custom-days-row">
              {#each DAY_NAME_KEYS as dayKey, idx (idx)}
                {@const dayName = $tStore(dayKey)}
                <button
                  type="button"
                  class="day-toggle-btn"
                  class:active={days.includes(idx)}
                  aria-label={dayName}
                  onclick={() => toggleDay(idx)}
                  use:islandTooltip={dayName}
                >
                  {dayName.slice(0, 2)}
                </button>
              {/each}
            </div>
          </div>
        {/if}

        <button type="submit" class="drawer-confirm-btn">
          <Check width={16} height={16} aria-hidden="true" />
          <span>
            {$tStore(isEditing ? 'timer.save_changes' : 'timer.create_alarm')}
          </span>
        </button>
      </form>
    </ScrollView>
  </DrawerPanel>
{/if}
