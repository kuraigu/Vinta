<script lang="ts">
  import { ChevronDown, ChevronLeft, ChevronRight } from 'lucide-svelte'
  import { tStore } from '../../store'
  import type { CalendarEvent } from '../../stores/calendarStore'
  import { islandTooltip } from '../../services/islandTooltip'
  import ActionCapsule from '../ActionCapsule.svelte'
  import CalendarAgendaTray from './CalendarAgendaTray.svelte'

  interface Props {
    variant: 'widget' | 'page'
    viewMode: 'month' | 'year' | 'decade'
    viewDate: Date
    viewYear: number
    viewMonth: number
    realToday: Date
    headerTitle: string
    weekDays: string[]
    blanks: string[]
    daysArray: number[]
    isCurrentMonth: boolean
    monthNames: string[]
    decadeYears: number[]
    selectedDate: string
    selectedDateLabel: string
    selectedDateEvents: CalendarEvent[]
    allEvents: CalendarEvent[]
    showGoToCalendar: boolean
    isCalendarPageVisible: boolean
    onCycleViewMode: () => void
    onJumpToToday: () => void
    onPrev: () => void
    onNext: () => void
    onOpenCalendarPage: () => void
    onSelectDate: (day: number) => void
    onSelectMonth: (monthIndex: number) => void
    onSelectYear: (year: number) => void
    onViewAgenda: () => void
    onAddEvent: (dateKey: string) => void
    onEditEvent: (event: CalendarEvent) => void
    onDeleteEvent: (id: string) => void
  }

  let {
    variant,
    viewMode,
    viewDate,
    viewYear,
    viewMonth,
    realToday,
    headerTitle,
    weekDays,
    blanks,
    daysArray,
    isCurrentMonth,
    monthNames,
    decadeYears,
    selectedDate,
    selectedDateLabel,
    selectedDateEvents,
    allEvents,
    showGoToCalendar,
    isCalendarPageVisible,
    onCycleViewMode,
    onJumpToToday,
    onPrev,
    onNext,
    onOpenCalendarPage,
    onSelectDate,
    onSelectMonth,
    onSelectYear,
    onViewAgenda,
    onAddEvent,
    onEditEvent,
    onDeleteEvent
  }: Props = $props()
</script>

<div class="grid-section">
  {#if variant !== 'page'}
    <div class="month-nav">
      <div class="month-nav-left">
        <button
          type="button"
          class="header-title-btn"
          onclick={onCycleViewMode}
        >
          {#if viewMode === 'month'}
            <span class="header-month-name"
              >{viewDate.toLocaleDateString(undefined, {
                month: 'long'
              })}</span
            >
            <span class="header-year-num">{viewYear}</span>
          {:else}
            <span class="header-month-name">{headerTitle}</span>
          {/if}
          <ChevronDown size={14} class="header-chevron" />
        </button>
      </div>

      <div class="month-nav-right">
        <button type="button" class="today-btn" onclick={onJumpToToday}>
          {$tStore('calendar.today')}
        </button>

        <div class="month-stepper-pills">
          <button
            type="button"
            class="icon-nav-btn"
            onclick={onPrev}
            aria-label="Previous interval"
            use:islandTooltip={'Previous'}
          >
            <ChevronLeft size={14} />
          </button>
          <button
            type="button"
            class="icon-nav-btn"
            onclick={onNext}
            aria-label="Next interval"
            use:islandTooltip={'Next'}
          >
            <ChevronRight size={14} />
          </button>
        </div>

        {#if showGoToCalendar && isCalendarPageVisible}
          <ActionCapsule
            label="Calendar"
            onclick={onOpenCalendarPage}
            tooltip="Open full Calendar page"
          />
        {/if}
      </div>
    </div>
  {/if}

  {#if viewMode === 'month'}
    <div class="weekdays-row">
      {#each weekDays as wd (wd)}
        <div class="weekday-cell">{wd}</div>
      {/each}
    </div>

    <div class="days-grid">
      {#each blanks as blank, i (i)}
        <div class="day-cell empty">{blank}</div>
      {/each}
      {#each daysArray as day (day)}
        {@const isToday = isCurrentMonth && day === realToday.getDate()}
        {@const dayKey = `${viewYear}-${String(viewMonth + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`}
        {@const isSelected = dayKey === selectedDate}
        {@const dayEvts = allEvents.filter((e) => e.date === dayKey)}
        <button
          type="button"
          class="day-cell"
          class:today={isToday}
          class:selected={isSelected}
          onclick={() => onSelectDate(day)}
        >
          <span class="day-num">{day}</span>
          {#if dayEvts.length > 0}
            <div class="day-dot-indicator-tray">
              {#each dayEvts.slice(0, 3) as evt (evt.id)}
                <span class="mini-day-dot {evt.color}"></span>
              {/each}
            </div>
          {/if}
        </button>
      {/each}
    </div>

    <CalendarAgendaTray
      {selectedDate}
      {selectedDateLabel}
      events={selectedDateEvents}
      {variant}
      {onViewAgenda}
      {onAddEvent}
      {onEditEvent}
      {onDeleteEvent}
    />
  {:else if viewMode === 'year'}
    <div class="months-grid">
      {#each monthNames as mName, idx (mName)}
        {@const isCurrentM =
          viewYear === realToday.getFullYear() && idx === realToday.getMonth()}
        {@const isSelectedM = idx === viewMonth}
        <button
          type="button"
          class="grid-picker-cell"
          class:today={isCurrentM}
          class:selected={isSelectedM}
          onclick={() => onSelectMonth(idx)}
        >
          {mName}
        </button>
      {/each}
    </div>
  {:else}
    <div class="years-grid">
      {#each decadeYears as yr (yr)}
        {@const isCurrentY = yr === realToday.getFullYear()}
        {@const isSelectedY = yr === viewYear}
        <button
          type="button"
          class="grid-picker-cell"
          class:today={isCurrentY}
          class:selected={isSelectedY}
          onclick={() => onSelectYear(yr)}
        >
          {yr}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style src="../styles/calendar/CalendarGrid.css"></style>
