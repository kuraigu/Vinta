<!--
  @component CalendarTimeGrid
  @description Compact Teams/Google-style hourly timeline supporting Day, Work-Week (Mon-Fri),
  and Week (7-day) views inside the 600x495 island viewport.
-->
<script lang="ts">
  import { currentMinuteStore } from '../../stores/clockStore'
  import { onMount } from 'svelte'
  import { Repeat } from 'lucide-svelte'
  import { timeFormatStore, tStore } from '../../store'
  import {
    parseDateKey,
    formatDateKeyLocal,
    type CalendarOccurrence
  } from './recurrenceEngine'
  import { layoutDayTimedEvents } from './calendarLayout'
  import ScrollView from '../ScrollView.svelte'

  interface Props {
    dateKeys: string[]
    occurrences: CalendarOccurrence[]
    realToday: Date
    selectedDate: string
    showWorkWeekToggle?: boolean
    workWeekOnly?: boolean
    onToggleWorkWeek?: () => void
    onSelectDateKey: (dateKey: string) => void
    onSelectEvent: (occ: CalendarOccurrence) => void
    onSlotClick: (dateKey: string, startTime: string, endTime: string) => void
  }

  let {
    dateKeys,
    occurrences,
    realToday,
    selectedDate,
    showWorkWeekToggle = false,
    workWeekOnly = false,
    onToggleWorkWeek,
    onSelectDateKey,
    onSelectEvent,
    onSlotClick
  }: Props = $props()

  const hours = Array.from({ length: 24 }, (_, i) => i)
  const HOUR_HEIGHT = 40 // 960px total height, crisp inside 495px viewport

  let todayKey = $derived(formatDateKeyLocal(realToday))
  let nowMinutes = $derived.by(() => {
    const now = new Date($currentMinuteStore)
    return now.getHours() * 60 + now.getMinutes()
  })
  let nowTopPct = $derived((nowMinutes / 1440) * 100)

  let scrollHost = $state<HTMLDivElement | null>(null)

  onMount(() => {
    // Auto-scroll toward work hours or 1h before current time
    const scrollContainer = scrollHost?.querySelector(
      '.vinta-scroll-viewport, .scroll-content'
    ) as HTMLElement | null
    const targetHour = Math.max(0, Math.min(20, realToday.getHours() - 1))
    const targetY = (targetHour > 6 ? targetHour : 8) * HOUR_HEIGHT
    if (scrollContainer) {
      scrollContainer.scrollTop = targetY
    }
  })

  function formatHourLabel(hour: number): string {
    if ($timeFormatStore === '24h') {
      return `${String(hour).padStart(2, '0')}:00`
    }
    if (hour === 0) return '12 AM'
    if (hour === 12) return '12 PM'
    return hour > 12 ? `${hour - 12} PM` : `${hour} AM`
  }

  function formatDayShort(key: string): string {
    return parseDateKey(key).toLocaleDateString(undefined, {
      weekday: 'short'
    })
  }

  function formatDayNum(key: string): string {
    return String(parseDateKey(key).getDate())
  }

  function allDayFor(key: string): CalendarOccurrence[] {
    return occurrences.filter(
      (o) => o.date === key && (o.event.isAllDay || !o.event.startTime)
    )
  }

  function timedFor(key: string) {
    return layoutDayTimedEvents(occurrences.filter((o) => o.date === key))
  }

  let hasAnyAllDay = $derived(
    dateKeys.some((k) => allDayFor(k).length > 0)
  )

  function handleSlotPress(dateKey: string, hour: number) {
    const startH = String(hour).padStart(2, '0')
    const endH = String(Math.min(23, hour + 1)).padStart(2, '0')
    const endM = hour >= 23 ? '59' : '00'
    onSlotClick(dateKey, `${startH}:00`, `${endH}:${endM}`)
  }
</script>

<div class="timegrid-root" bind:this={scrollHost}>
  <!-- Sticky Day Header Row -->
  <div
    class="timegrid-header-row"
    style="grid-template-columns: 44px repeat({dateKeys.length}, minmax(0, 1fr));"
  >
    <div class="timegrid-gutter-header">
      {#if showWorkWeekToggle && onToggleWorkWeek}
        <button
          type="button"
          class="workweek-toggle-btn"
          class:active={workWeekOnly}
          onclick={onToggleWorkWeek}
        >
          {workWeekOnly ? '5d' : '7d'}
        </button>
      {/if}
    </div>
    {#each dateKeys as key (key)}
      {@const isToday = key === todayKey}
      {@const isSelected = key === selectedDate}
      <button
        type="button"
        class="timegrid-day-head"
        class:today={isToday}
        class:selected={isSelected && !isToday}
        onclick={() => onSelectDateKey(key)}
      >
        <span class="timegrid-day-label">{formatDayShort(key)}</span>
        <span class="timegrid-day-num">{formatDayNum(key)}</span>
      </button>
    {/each}
  </div>

  <!-- All-day / Holiday Strip -->
  {#if hasAnyAllDay}
    <div
      class="timegrid-allday-row"
      style="grid-template-columns: 44px repeat({dateKeys.length}, minmax(0, 1fr));"
    >
      <div class="timegrid-allday-label">{$tStore('calendar.all_day')}</div>
      {#each dateKeys as key (key)}
        {@const items = allDayFor(key)}
        <div class="timegrid-allday-cell">
          {#each items.slice(0, 2) as occ (occ.occurrenceId)}
            <button
              type="button"
              class="timegrid-allday-chip color-{occ.event.color}"
              onclick={() => onSelectEvent(occ)}
            >
              {#if occ.isRecurring}
                <Repeat size={12} />
              {/if}
              <span>{occ.event.title}</span>
            </button>
          {/each}
          {#if items.length > 2}
            <button
              type="button"
              class="timegrid-allday-more"
              onclick={() => onSelectDateKey(key)}
            >
              +{items.length - 2}
            </button>
          {/if}
        </div>
      {/each}
    </div>
  {/if}

  <!-- Scrollable 24h Body -->
  <ScrollView class="timegrid-scroll">
    <div
      class="timegrid-body"
      style="height: {24 * HOUR_HEIGHT}px; grid-template-columns: 44px repeat({dateKeys.length}, minmax(0, 1fr));"
    >
      <!-- Hour axis -->
      <div class="timegrid-hours-axis">
        {#each hours as h (h)}
          <div class="timegrid-hour-label" style="top: {h * HOUR_HEIGHT}px;">
            {h === 0 ? '' : formatHourLabel(h)}
          </div>
        {/each}
      </div>

      <!-- Day columns -->
      {#each dateKeys as key (key)}
        {@const isToday = key === todayKey}
        {@const laidOut = timedFor(key)}
        <div class="timegrid-day-col" class:is-today={isToday}>
          {#each hours as h (h)}
            <button
              type="button"
              class="timegrid-hour-slot"
              style="top: {h * HOUR_HEIGHT}px; height: {HOUR_HEIGHT}px;"
              onclick={() => handleSlotPress(key, h)}
              aria-label="{key} {formatHourLabel(h)}"
            ></button>
          {/each}

          {#if isToday}
            <div class="timegrid-now-line" style="top: {nowTopPct}%;">
              <span class="timegrid-now-dot"></span>
            </div>
          {/if}

          {#each laidOut as block (block.occ.occurrenceId)}
            {@const widthPct = 100 / block.totalCols}
            {@const leftPct = block.col * widthPct}
            <button
              type="button"
              class="timegrid-event-block color-{block.occ.event.color}"
              style="top: {block.topPct}%; height: {block.heightPct}%; left: calc({leftPct}% + 1px); width: calc({widthPct}% - 2px);"
              onclick={() => onSelectEvent(block.occ)}
            >
              <span class="timegrid-ev-title">
                {#if block.occ.isRecurring}
                  <Repeat size={12} />
                {/if}
                <span>{block.occ.event.title}</span>
              </span>
              {#if block.heightPct >= 3.6}
                <span class="timegrid-ev-time">
                  {block.occ.event.startTime}
                </span>
              {/if}
            </button>
          {/each}
        </div>
      {/each}
    </div>
  </ScrollView>
</div>

<style src="../styles/calendar/CalendarTimeGrid.css"></style>
