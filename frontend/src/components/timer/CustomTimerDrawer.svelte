<!--
  @component CustomTimerDrawer
  @description Slide-over drawer for setting a custom countdown duration with hours,
  minutes, and seconds pickers.
-->
<script lang="ts">
  import { untrack } from 'svelte'
  import Check from '~icons/fluent/checkmark-16-filled'
  import ChevronDown from '~icons/fluent/chevron-down-16-filled'
  import ChevronUp from '~icons/fluent/chevron-up-16-filled'
  import DrawerPanel from '../DrawerPanel.svelte'
  import ScrollView from '../ScrollView.svelte'
  import { tStore } from '../../store'

  interface Props {
    isOpen: boolean
    initialTotalSeconds?: number
    onClose: () => void
    onApply: (seconds: number) => void
  }

  let { isOpen, initialTotalSeconds = 600, onClose, onApply }: Props = $props()

  let customHours = $state(0)
  let customMinutes = $state(10)
  let customSeconds = $state(0)
  let hoursInputText = $state('00')
  let minutesInputText = $state('10')
  let secondsInputText = $state('00')
  let isEditingHours = $state(false)
  let isEditingMinutes = $state(false)
  let isEditingSeconds = $state(false)

  const QUICK_SECOND_PRESETS = [
    { label: '30s', secs: 30 },
    { label: '1m', secs: 60 },
    { label: '5m', secs: 300 },
    { label: '10m', secs: 600 },
    { label: '15m', secs: 900 },
    { label: '30m', secs: 1800 }
  ]

  let currentTotalSeconds = $derived(
    customHours * 3600 + customMinutes * 60 + customSeconds
  )

  function syncTextFromValues(): void {
    if (!isEditingHours) {
      hoursInputText = String(customHours).padStart(2, '0')
    }
    if (!isEditingMinutes) {
      minutesInputText = String(customMinutes).padStart(2, '0')
    }
    if (!isEditingSeconds) {
      secondsInputText = String(customSeconds).padStart(2, '0')
    }
  }

  function syncFromProps() {
    if (isOpen) {
      const secs = initialTotalSeconds
      untrack(() => {
        customHours = Math.floor(secs / 3600)
        customMinutes = Math.floor((secs % 3600) / 60)
        customSeconds = secs % 60
        isEditingHours = false
        isEditingMinutes = false
        isEditingSeconds = false
        syncTextFromValues()
      })
    }
  }
  $effect(syncFromProps)

  function setQuickSecondPreset(secs: number): void {
    customHours = Math.floor(secs / 3600)
    customMinutes = Math.floor((secs % 3600) / 60)
    customSeconds = secs % 60
    syncTextFromValues()
  }

  function stepHours(delta: number): void {
    customHours = (customHours + delta + 24) % 24
    hoursInputText = String(customHours).padStart(2, '0')
  }

  function stepMinutes(delta: number): void {
    customMinutes = (customMinutes + delta + 60) % 60
    minutesInputText = String(customMinutes).padStart(2, '0')
  }

  function stepSeconds(delta: number): void {
    customSeconds = (customSeconds + delta + 60) % 60
    secondsInputText = String(customSeconds).padStart(2, '0')
  }

  function handleHoursInput(e: Event): void {
    const raw = (e.currentTarget as HTMLInputElement).value.replace(/\D/g, '')
    hoursInputText = raw.slice(0, 2)
    const parsed = parseInt(hoursInputText, 10)
    if (!isNaN(parsed)) {
      customHours = Math.max(0, Math.min(23, parsed))
    }
  }

  function handleMinutesInput(e: Event): void {
    const raw = (e.currentTarget as HTMLInputElement).value.replace(/\D/g, '')
    minutesInputText = raw.slice(0, 2)
    const parsed = parseInt(minutesInputText, 10)
    if (!isNaN(parsed)) {
      customMinutes = Math.max(0, Math.min(59, parsed))
    }
  }

  function handleSecondsInput(e: Event): void {
    const raw = (e.currentTarget as HTMLInputElement).value.replace(/\D/g, '')
    secondsInputText = raw.slice(0, 2)
    const parsed = parseInt(secondsInputText, 10)
    if (!isNaN(parsed)) {
      customSeconds = Math.max(0, Math.min(59, parsed))
    }
  }

  function handleApply(): void {
    const totalSecs = customHours * 3600 + customMinutes * 60 + customSeconds
    if (totalSecs > 0) {
      onApply(totalSecs)
    }
    onClose()
  }
  function handleSubmit(e: SubmitEvent): void {
    e.preventDefault()
    handleApply()
  }
</script>

{#if isOpen}
  <DrawerPanel
    title={$tStore('timer.custom_duration')}
    variant="overlay"
    closeTooltip={$tStore('common.close')}
    {onClose}
  >
    <ScrollView class="drawer-content" enableSwipe={false}>
      <form class="drawer-form" onsubmit={handleSubmit}>
        <div
          class="inline-time-hero"
          role="group"
          aria-label={$tStore('timer.custom_duration')}
        >
          <div
            class="inline-time-unit"
            onwheel={(e) => {
              e.preventDefault()
              stepHours(e.deltaY < 0 ? 1 : -1)
            }}
          >
            <button
              type="button"
              class="inline-step-btn"
              aria-label={`${$tStore('common.increase')} ${$tStore('picker.hours')}`}
              onclick={() => stepHours(1)}
            >
              <ChevronUp width={16} height={16} aria-hidden="true" />
            </button>
            <input
              id="custom-timer-hours"
              type="text"
              inputmode="numeric"
              maxlength="2"
              class="inline-time-input"
              aria-label={$tStore('picker.hours')}
              value={hoursInputText}
              onfocus={(e) => {
                isEditingHours = true
                e.currentTarget.select()
              }}
              oninput={handleHoursInput}
              onkeydown={(e) => {
                if (e.key === 'ArrowUp') {
                  e.preventDefault()
                  stepHours(1)
                } else if (e.key === 'ArrowDown') {
                  e.preventDefault()
                  stepHours(-1)
                }
              }}
              onblur={() => {
                isEditingHours = false
                hoursInputText = String(customHours).padStart(2, '0')
              }}
            />
            <button
              type="button"
              class="inline-step-btn"
              aria-label={`${$tStore('common.decrease')} ${$tStore('picker.hours')}`}
              onclick={() => stepHours(-1)}
            >
              <ChevronDown width={16} height={16} aria-hidden="true" />
            </button>
            <span class="inline-unit-caption">{$tStore('timer.unit_hr')}</span>
          </div>

          <span class="inline-time-colon" aria-hidden="true">:</span>

          <div
            class="inline-time-unit"
            onwheel={(e) => {
              e.preventDefault()
              stepMinutes(e.deltaY < 0 ? 1 : -1)
            }}
          >
            <button
              type="button"
              class="inline-step-btn"
              aria-label={`${$tStore('common.increase')} ${$tStore('picker.minutes')}`}
              onclick={() => stepMinutes(1)}
            >
              <ChevronUp width={16} height={16} aria-hidden="true" />
            </button>
            <input
              id="custom-timer-minutes"
              type="text"
              inputmode="numeric"
              maxlength="2"
              class="inline-time-input"
              aria-label={$tStore('picker.minutes')}
              value={minutesInputText}
              onfocus={(e) => {
                isEditingMinutes = true
                e.currentTarget.select()
              }}
              oninput={handleMinutesInput}
              onkeydown={(e) => {
                if (e.key === 'ArrowUp') {
                  e.preventDefault()
                  stepMinutes(1)
                } else if (e.key === 'ArrowDown') {
                  e.preventDefault()
                  stepMinutes(-1)
                }
              }}
              onblur={() => {
                isEditingMinutes = false
                minutesInputText = String(customMinutes).padStart(2, '0')
              }}
            />
            <button
              type="button"
              class="inline-step-btn"
              aria-label={`${$tStore('common.decrease')} ${$tStore('picker.minutes')}`}
              onclick={() => stepMinutes(-1)}
            >
              <ChevronDown width={16} height={16} aria-hidden="true" />
            </button>
            <span class="inline-unit-caption">{$tStore('timer.unit_min')}</span>
          </div>

          <span class="inline-time-colon" aria-hidden="true">:</span>

          <div
            class="inline-time-unit"
            onwheel={(e) => {
              e.preventDefault()
              stepSeconds(e.deltaY < 0 ? 1 : -1)
            }}
          >
            <button
              type="button"
              class="inline-step-btn"
              aria-label={`${$tStore('common.increase')} ${$tStore('picker.seconds')}`}
              onclick={() => stepSeconds(1)}
            >
              <ChevronUp width={16} height={16} aria-hidden="true" />
            </button>
            <input
              id="custom-timer-seconds"
              type="text"
              inputmode="numeric"
              maxlength="2"
              class="inline-time-input"
              aria-label={$tStore('picker.seconds')}
              value={secondsInputText}
              onfocus={(e) => {
                isEditingSeconds = true
                e.currentTarget.select()
              }}
              oninput={handleSecondsInput}
              onkeydown={(e) => {
                if (e.key === 'ArrowUp') {
                  e.preventDefault()
                  stepSeconds(1)
                } else if (e.key === 'ArrowDown') {
                  e.preventDefault()
                  stepSeconds(-1)
                }
              }}
              onblur={() => {
                isEditingSeconds = false
                secondsInputText = String(customSeconds).padStart(2, '0')
              }}
            />
            <button
              type="button"
              class="inline-step-btn"
              aria-label={`${$tStore('common.decrease')} ${$tStore('picker.seconds')}`}
              onclick={() => stepSeconds(-1)}
            >
              <ChevronDown width={16} height={16} aria-hidden="true" />
            </button>
            <span class="inline-unit-caption">{$tStore('timer.unit_sec')}</span>
          </div>
        </div>

        <div class="quick-seconds-row">
          {#each QUICK_SECOND_PRESETS as qp (qp.secs)}
            <button
              type="button"
              class="quick-sec-chip"
              class:active={currentTotalSeconds === qp.secs}
              onclick={() => setQuickSecondPreset(qp.secs)}
            >
              {qp.label}
            </button>
          {/each}
        </div>

        <button type="submit" class="drawer-confirm-btn">
          <Check width={16} height={16} aria-hidden="true" />
          <span>{$tStore('timer.set_duration')}</span>
        </button>
      </form>
    </ScrollView>
  </DrawerPanel>
{/if}
