<!--
  @component CustomDatePicker
  @description Themed month-grid calendar picker with portal positioning,
  localized month/weekday labels, Escape dismissal, and previous/next navigation.
-->
<svelte:options />

<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import {
    Calendar as CalendarIcon,
    ChevronLeft,
    ChevronRight,
    ChevronDown
  } from 'lucide-svelte'
  import { dateFormatStore, formatUserDate, tStore } from '../store'
  import { Events } from '$lib/events'
  import { portal, computeAnchoredPopoverPosition } from '../utils/portal'
  import DatePickerCalendarGrid from './pickers/DatePickerCalendarGrid.svelte'

  let {
    value = $bindable(''),
    ariaLabel,
    align = 'left'
  }: {
    value?: string
    ariaLabel?: string
    align?: 'left' | 'right'
  } = $props()

  let isOpen = $state(false)
  let containerRef = $state<HTMLDivElement | null>(null)
  let popoverRef = $state<HTMLDivElement | null>(null)
  let popoverPos = $state({ x: 0, y: 0, scale: 1 })

  let viewMode = $state<'calendar' | 'months' | 'decade'>('calendar')
  let viewYear = $state(new Date().getFullYear())
  let viewMonth = $state(new Date().getMonth())
  let jumpYearInput = $state('')

  let effectiveAriaLabel = $derived(ariaLabel || $tStore('picker.pick_date'))

  const MONTH_NAMES = Array.from({ length: 12 }, (_, i) =>
    new Intl.DateTimeFormat(undefined, { month: 'long' }).format(
      new Date(2024, i, 1)
    )
  )
  const MONTH_SHORT = Array.from({ length: 12 }, (_, i) =>
    new Intl.DateTimeFormat(undefined, { month: 'short' }).format(
      new Date(2024, i, 1)
    )
  )
  const WEEK_DAYS = Array.from({ length: 7 }, (_, i) =>
    new Intl.DateTimeFormat(undefined, { weekday: 'short' })
      .format(new Date(2024, 0, 7 + i))
      .slice(0, 2)
  )

  let lastSyncedValue = ''

  function syncViewFromValue() {
    if (value && /^\d{4}-\d{2}-\d{2}$/.test(value)) {
      const [y, m] = value.split('-').map(Number)
      viewYear = y
      viewMonth = m - 1
    } else {
      const now = new Date()
      viewYear = now.getFullYear()
      viewMonth = now.getMonth()
    }
    jumpYearInput = String(viewYear)
  }

  $effect(() => {
    const v = value
    if (v !== lastSyncedValue) {
      lastSyncedValue = v
      untrack(() => syncViewFromValue())
    }
  })

  function computeDisplayLabel(): string {
    if (!value || !/^\d{4}-\d{2}-\d{2}$/.test(value)) {
      return $tStore('picker.pick_date')
    }
    const [y, m, d] = value.split('-').map(Number)
    const target = new Date(y, m - 1, d)
    return formatUserDate(target, $dateFormatStore, {
      includeWeekday: true,
      includeYear: true
    })
  }
  let displayLabel = $derived.by(computeDisplayLabel)

  function computeCalendarDays() {
    const firstDayIndex = new Date(viewYear, viewMonth, 1).getDay()
    const daysInMonth = new Date(viewYear, viewMonth + 1, 0).getDate()
    const blanks = Array.from({ length: firstDayIndex })
    const days = Array.from({ length: daysInMonth }, (_, i) => i + 1)
    return { blanks, days }
  }
  let calendarGrid = $derived.by(computeCalendarDays)

  function computeDecadeYears(): number[] {
    const startYear = Math.floor(viewYear / 10) * 10 - 1
    return Array.from({ length: 12 }, (_, i) => startYear + i)
  }
  let decadeYears = $derived.by(computeDecadeYears)

  function computeDecadeTitle(): string {
    const startYear = Math.floor(viewYear / 10) * 10
    return `${startYear} - ${startYear + 9}`
  }
  let decadeTitle = $derived.by(computeDecadeTitle)

  function handlePrev(e: MouseEvent): void {
    e.stopPropagation()
    if (viewMode === 'decade') {
      viewYear -= 10
      jumpYearInput = String(viewYear)
    } else if (viewMode === 'months') {
      viewYear -= 1
      jumpYearInput = String(viewYear)
    } else if (viewMonth === 0) {
      viewMonth = 11
      viewYear -= 1
      jumpYearInput = String(viewYear)
    } else {
      viewMonth -= 1
    }
  }

  function handleNext(e: MouseEvent): void {
    e.stopPropagation()
    if (viewMode === 'decade') {
      viewYear += 10
      jumpYearInput = String(viewYear)
    } else if (viewMode === 'months') {
      viewYear += 1
      jumpYearInput = String(viewYear)
    } else if (viewMonth === 11) {
      viewMonth = 0
      viewYear += 1
      jumpYearInput = String(viewYear)
    } else {
      viewMonth += 1
    }
  }

  function handleSelectDay(day: number): void {
    const mStr = String(viewMonth + 1).padStart(2, '0')
    const dStr = String(day).padStart(2, '0')
    value = `${viewYear}-${mStr}-${dStr}`
    isOpen = false
    viewMode = 'calendar'
  }

  function handleSelectYear(year: number): void {
    viewYear = year
    jumpYearInput = String(year)
    viewMode = 'months'
  }

  function handleSelectMonth(monthIndex: number): void {
    viewMonth = monthIndex
    viewMode = 'calendar'
  }

  function handleJumpYearSubmit(e?: Event): void {
    if (e) e.preventDefault()
    const parsed = parseInt(jumpYearInput, 10)
    if (!isNaN(parsed) && parsed >= 1900 && parsed <= 2100) {
      viewYear = parsed
      viewMode = 'months'
    }
  }

  function handleJumpToday(e: MouseEvent): void {
    e.stopPropagation()
    const today = new Date()
    viewYear = today.getFullYear()
    viewMonth = today.getMonth()
    jumpYearInput = String(viewYear)
    const mStr = String(today.getMonth() + 1).padStart(2, '0')
    const dStr = String(today.getDate()).padStart(2, '0')
    value = `${today.getFullYear()}-${mStr}-${dStr}`
    isOpen = false
    viewMode = 'calendar'
  }

  function updatePopoverPosition(): void {
    if (!containerRef) return
    popoverPos = computeAnchoredPopoverPosition(containerRef, 280, 300, align)
  }

  function emitOverlayBounds(node: HTMLElement): void {
    const r = node.getBoundingClientRect()
    Events.Emit('vinta:overlay', {
      open: true,
      x: r.left,
      y: r.top,
      w: r.width,
      h: r.height
    })
  }

  function syncOverlayBoundsEffect(): (() => void) | void {
    const open = isOpen
    const mode = viewMode
    void mode
    if (!open || !popoverRef) return
    const node = popoverRef
    const raf = requestAnimationFrame(() => emitOverlayBounds(node))
    return () => cancelAnimationFrame(raf)
  }
  $effect(syncOverlayBoundsEffect)

  function mountDatePortal(node: HTMLElement) {
    return portal(node, {
      onMount: () => emitOverlayBounds(node),
      onDestroy: () => Events.Emit('vinta:overlay', { open: false })
    })
  }

  function toggleOpen(e: MouseEvent): void {
    e.stopPropagation()
    isOpen = !isOpen
    if (isOpen) {
      viewMode = 'calendar'
      syncViewFromValue()
      updatePopoverPosition()
    }
  }

  function handleWindowKeydown(e: KeyboardEvent): void {
    if (isOpen && e.key === 'Escape') {
      e.stopPropagation()
      isOpen = false
      viewMode = 'calendar'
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
        viewMode = 'calendar'
      }
    }
    document.addEventListener('mousedown', handleClickOutside)
    return () => {
      document.removeEventListener('mousedown', handleClickOutside)
    }
  })
</script>

<svelte:window onkeydown={handleWindowKeydown} />

<div class="custom-date-picker" bind:this={containerRef}>
  <button
    type="button"
    class="date-trigger-btn"
    class:open={isOpen}
    onclick={toggleOpen}
    aria-label={effectiveAriaLabel}
    aria-haspopup="dialog"
    aria-expanded={isOpen}
  >
    <div class="trigger-label-group">
      <CalendarIcon size={14} class="date-trigger-icon" />
      <span class="trigger-text">{displayLabel}</span>
    </div>
    <ChevronDown
      size={14}
      class={`date-chevron-icon ${isOpen ? 'rotate' : ''}`}
    />
  </button>

  {#if isOpen}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div
      use:mountDatePortal
      bind:this={popoverRef}
      class="vinta-date-popover no-swipe"
      style:left="{popoverPos.x / popoverPos.scale}px"
      style:top="{popoverPos.y / popoverPos.scale}px"
      style:transform-origin="top left"
      style:zoom={popoverPos.scale}
      role="dialog"
      tabindex="-1"
      aria-label={effectiveAriaLabel}
      onclick={(e) => e.stopPropagation()}
      onmousedown={(e) => e.stopPropagation()}
      onpointerdown={(e) => e.stopPropagation()}
      onwheel={(e) => e.stopPropagation()}
    >
      <div class="popover-header">
        <button
          type="button"
          class="popover-nav-btn"
          onclick={handlePrev}
          aria-label={$tStore('common.previous')}
        >
          <ChevronLeft size={14} />
        </button>

        <div class="header-titles-group">
          {#if viewMode === 'calendar'}
            <button
              type="button"
              class="header-toggle-btn"
              onclick={() => (viewMode = 'months')}
            >
              <span>{MONTH_NAMES[viewMonth]}</span>
              <ChevronDown size={12} class="small-chevron" />
            </button>

            <button
              type="button"
              class="header-toggle-btn"
              onclick={() => (viewMode = 'decade')}
            >
              <span>{viewYear}</span>
              <ChevronDown size={12} class="small-chevron" />
            </button>
          {:else if viewMode === 'months'}
            <button
              type="button"
              class="header-toggle-btn active"
              onclick={() => (viewMode = 'decade')}
            >
              <span>{viewYear}</span>
              <ChevronDown size={12} class="small-chevron" />
            </button>
          {:else}
            <span class="decade-header-label">{decadeTitle}</span>
          {/if}
        </div>

        <button
          type="button"
          class="popover-nav-btn"
          onclick={handleNext}
          aria-label={$tStore('common.next')}
        >
          <ChevronRight size={14} />
        </button>
      </div>

      <DatePickerCalendarGrid
        {viewMode}
        {viewYear}
        {viewMonth}
        selectedValue={value}
        weekDays={WEEK_DAYS}
        monthShort={MONTH_SHORT}
        blanks={calendarGrid.blanks}
        days={calendarGrid.days}
        {decadeYears}
        bind:jumpYearInput
        onSelectDay={handleSelectDay}
        onSelectMonth={handleSelectMonth}
        onSelectYear={handleSelectYear}
        onJumpYearSubmit={handleJumpYearSubmit}
      />

      <div class="popover-footer">
        <button
          type="button"
          class="popover-today-btn"
          onclick={handleJumpToday}
        >
          {$tStore('picker.today')}
        </button>
        {#if viewMode !== 'calendar'}
          <button
            type="button"
            class="popover-back-btn"
            onclick={() => (viewMode = 'calendar')}
          >
            {$tStore('picker.back_to_calendar')}
          </button>
        {/if}
      </div>
    </div>
  {/if}
</div>

<style src="./styles/CustomDatePicker.css"></style>
