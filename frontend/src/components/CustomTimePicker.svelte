<!--
  @component CustomTimePicker
  @description Themed 12-hour or 24-hour time picker with portal positioning,
  direct HH:MM typing, and compact 2-column hour/5-minute selection lists.
-->
<svelte:options />

<script lang="ts">
  import { onMount, tick } from 'svelte'
  import { Clock, ChevronDown } from 'lucide-svelte'
  import { timeFormatStore, tStore } from '../store'
  import { Events } from '$lib/events'
  import { portal, computeAnchoredPopoverPosition } from '../utils/portal'

  let {
    value = $bindable('09:00'),
    ariaLabel,
    align = 'left'
  }: {
    value?: string
    ariaLabel?: string
    align?: 'left' | 'right'
  } = $props()

  const MINUTE_STEPS = [0, 5, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55] as const

  let isOpen = $state(false)
  let containerRef = $state<HTMLDivElement | null>(null)
  let popoverRef = $state<HTMLDivElement | null>(null)
  let hourColRef = $state<HTMLDivElement | null>(null)
  let minColRef = $state<HTMLDivElement | null>(null)
  let popoverPos = $state({ x: 0, y: 0, scale: 1 })

  let is24H = $derived($timeFormatStore === '24h')
  let effectiveAriaLabel = $derived(ariaLabel || $tStore('picker.pick_time'))

  let hoursList = $derived(
    is24H
      ? Array.from({ length: 24 }, (_, i) => i)
      : [12, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11]
  )

  let selectedHour = $state(9)
  let selectedMinute = $state(0)
  let selectedAmPm = $state<'AM' | 'PM'>('AM')
  let hourInputText = $state('09')
  let minuteInputText = $state('00')
  let isEditingHour = $state(false)
  let isEditingMinute = $state(false)

  function syncFromValue(): void {
    if (!value || !/^\d{1,2}:\d{2}$/.test(value)) {
      value = '09:00'
    }
    const [hStr, mStr] = value.split(':')
    const h24 = parseInt(hStr, 10) || 0
    const m = parseInt(mStr, 10) || 0

    selectedMinute = Math.max(0, Math.min(59, m))

    if (is24H) {
      selectedHour = Math.max(0, Math.min(23, h24))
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

  $effect(syncFromValue)

  function emitValue(): void {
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
    value = `${hh}:${mm}`
  }

  function computeDisplayLabel(): string {
    if (!value) return $tStore('picker.pick_time')
    const [hStr, mStr] = value.split(':')
    const h24 = parseInt(hStr, 10) || 0
    const mm = (parseInt(mStr, 10) || 0).toString().padStart(2, '0')

    if (is24H) {
      return `${String(h24).padStart(2, '0')}:${mm}`
    }
    const h12 = h24 % 12 || 12
    const ampm = h24 >= 12 ? 'PM' : 'AM'
    return `${h12}:${mm} ${ampm}`
  }
  let displayLabel = $derived.by(computeDisplayLabel)

  function handleSelectHour(h: number): void {
    selectedHour = h
    hourInputText = String(h).padStart(2, '0')
    emitValue()
  }

  function handleSelectMinute(m: number): void {
    selectedMinute = m
    minuteInputText = String(m).padStart(2, '0')
    emitValue()
  }

  function handleHourTextInput(e: Event): void {
    const raw = (e.currentTarget as HTMLInputElement).value.replace(/\D/g, '')
    hourInputText = raw.slice(0, 2)
    const parsed = parseInt(hourInputText, 10)
    if (!isNaN(parsed)) {
      const minH = is24H ? 0 : 1
      const maxH = is24H ? 23 : 12
      selectedHour = Math.max(minH, Math.min(maxH, parsed))
      emitValue()
    }
  }

  function handleHourKeydown(e: KeyboardEvent): void {
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      handleSelectHour(
        is24H ? (selectedHour + 1) % 24 : (selectedHour % 12) + 1
      )
    } else if (e.key === 'ArrowDown') {
      e.preventDefault()
      handleSelectHour(
        is24H ? (selectedHour + 23) % 24 : ((selectedHour + 10) % 12) + 1
      )
    } else if (e.key === 'Enter' || e.key === 'Escape') {
      isOpen = false
    }
  }

  function handleHourBlur(): void {
    isEditingHour = false
    hourInputText = String(selectedHour).padStart(2, '0')
  }

  function handleMinuteTextInput(e: Event): void {
    const raw = (e.currentTarget as HTMLInputElement).value.replace(/\D/g, '')
    minuteInputText = raw.slice(0, 2)
    const parsed = parseInt(minuteInputText, 10)
    if (!isNaN(parsed)) {
      selectedMinute = Math.max(0, Math.min(59, parsed))
      emitValue()
    }
  }

  function handleMinuteKeydown(e: KeyboardEvent): void {
    if (e.key === 'ArrowUp') {
      e.preventDefault()
      handleSelectMinute((selectedMinute + 1) % 60)
    } else if (e.key === 'ArrowDown') {
      e.preventDefault()
      handleSelectMinute((selectedMinute + 59) % 60)
    } else if (e.key === 'Enter' || e.key === 'Escape') {
      isOpen = false
    }
  }

  function handleMinuteBlur(): void {
    isEditingMinute = false
    minuteInputText = String(selectedMinute).padStart(2, '0')
  }

  function handleSelectAmPm(ampm: 'AM' | 'PM'): void {
    selectedAmPm = ampm
    emitValue()
  }

  function handleSetNow(): void {
    const now = new Date()
    const hh = String(now.getHours()).padStart(2, '0')
    const mm = String(now.getMinutes()).padStart(2, '0')
    value = `${hh}:${mm}`
    syncFromValue()
    isOpen = false
  }

  function updatePopoverPosition(): void {
    if (!containerRef) return
    popoverPos = computeAnchoredPopoverPosition(containerRef, 224, 280, align)
  }

  function mountTimePortal(node: HTMLElement) {
    return portal(node, {
      onMount: () => {
        const r = node.getBoundingClientRect()
        Events.Emit('vinta:overlay', {
          open: true,
          x: r.left,
          y: r.top,
          w: r.width,
          h: r.height
        })
      },
      onDestroy: () => Events.Emit('vinta:overlay', { open: false })
    })
  }

  async function scrollActiveIntoView(): Promise<void> {
    await tick()
    hourColRef
      ?.querySelector<HTMLElement>('.time-cell.active')
      ?.scrollIntoView({ block: 'center' })
    minColRef
      ?.querySelector<HTMLElement>('.time-cell.active')
      ?.scrollIntoView({ block: 'center' })
  }

  function toggleOpen(e: MouseEvent): void {
    e.stopPropagation()
    isOpen = !isOpen
    if (isOpen) {
      syncFromValue()
      updatePopoverPosition()
      void scrollActiveIntoView()
    }
  }

  function handleWindowKeydown(e: KeyboardEvent): void {
    if (isOpen && e.key === 'Escape') {
      e.stopPropagation()
      isOpen = false
    }
  }

  onMount(() => {
    function handleClickOutside(event: MouseEvent) {
      const target = event.target as Node
      if (
        isOpen &&
        containerRef &&
        !containerRef.contains(target) &&
        (!popoverRef || !popoverRef.contains(target))
      ) {
        isOpen = false
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => {
      document.removeEventListener('mousedown', handleClickOutside)
    }
  })
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<div class="custom-time-picker" bind:this={containerRef}>
  <button
    type="button"
    class="time-trigger-btn"
    class:open={isOpen}
    onclick={toggleOpen}
    aria-label={effectiveAriaLabel}
    aria-haspopup="dialog"
    aria-expanded={isOpen}
  >
    <div class="trigger-label-group">
      <Clock size={14} class="time-trigger-icon" />
      <span class="trigger-text">{displayLabel}</span>
    </div>
    <ChevronDown
      size={14}
      class={`time-chevron-icon ${isOpen ? 'rotate' : ''}`}
    />
  </button>

  {#if isOpen}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div
      use:mountTimePortal
      bind:this={popoverRef}
      class="vinta-time-popover no-swipe"
      style:left="{popoverPos.x / popoverPos.scale}px"
      style:top="{popoverPos.y / popoverPos.scale}px"
      style:transform-origin="top left"
      style:zoom={popoverPos.scale}
      role="dialog"
      aria-label={effectiveAriaLabel}
      onclick={(e) => e.stopPropagation()}
      onwheel={(e) => e.stopPropagation()}
    >
      <div class="time-input-row">
        <div class="time-digits">
          <input
            type="text"
            inputmode="numeric"
            maxlength="2"
            class="digit-box"
            value={hourInputText}
            onfocus={(e) => {
              isEditingHour = true
              e.currentTarget.select()
            }}
            oninput={handleHourTextInput}
            onkeydown={handleHourKeydown}
            onblur={handleHourBlur}
            aria-label={$tStore('picker.hours')}
          />
          <span class="digit-colon">:</span>
          <input
            type="text"
            inputmode="numeric"
            maxlength="2"
            class="digit-box"
            value={minuteInputText}
            onfocus={(e) => {
              isEditingMinute = true
              e.currentTarget.select()
            }}
            oninput={handleMinuteTextInput}
            onkeydown={handleMinuteKeydown}
            onblur={handleMinuteBlur}
            aria-label={$tStore('picker.minutes')}
          />
        </div>

        {#if !is24H}
          <div class="ampm-toggle">
            <button
              type="button"
              class="ampm-btn"
              class:active={selectedAmPm === 'AM'}
              onclick={() => handleSelectAmPm('AM')}
            >
              AM
            </button>
            <button
              type="button"
              class="ampm-btn"
              class:active={selectedAmPm === 'PM'}
              onclick={() => handleSelectAmPm('PM')}
            >
              PM
            </button>
          </div>
        {/if}
      </div>

      <div class="time-columns">
        <div class="time-col" bind:this={hourColRef}>
          {#each hoursList as h (h)}
            <button
              type="button"
              class="time-cell"
              class:active={selectedHour === h}
              onclick={() => handleSelectHour(h)}
            >
              {String(h).padStart(2, '0')}
            </button>
          {/each}
        </div>
        <div class="time-col" bind:this={minColRef}>
          {#each MINUTE_STEPS as m (m)}
            <button
              type="button"
              class="time-cell"
              class:active={selectedMinute === m}
              onclick={() => handleSelectMinute(m)}
            >
              {String(m).padStart(2, '0')}
            </button>
          {/each}
        </div>
      </div>

      <div class="popover-footer">
        <button
          type="button"
          class="popover-act-btn now"
          onclick={handleSetNow}
        >
          {$tStore('picker.now')}
        </button>
        <button
          type="button"
          class="popover-act-btn done"
          onclick={() => (isOpen = false)}
        >
          {$tStore('picker.done')}
        </button>
      </div>
    </div>
  {/if}
</div>

<style src="./styles/CustomTimePicker.css"></style>
