<script lang="ts">
  import {
    CalendarDays,
    ChevronDown,
    ChevronLeft,
    ChevronRight,
    Plus,
    Repeat
  } from 'lucide-svelte'
  import { tStore } from '../../store'
  import type { CalendarEvent } from '../../stores/calendarStore'
  import type { CalendarOccurrence } from './recurrenceEngine'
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
    blanks: null[]
    daysArray: number[]
    isCurrentMonth: boolean
    monthNames: string[]
    decadeYears: number[]
    selectedDate: string
    selectedDateLabel: string
    selectedDateEvents: CalendarEvent[]
    monthOccurrences: CalendarOccurrence[]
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
    onInspectEvent?: (occ: CalendarOccurrence) => void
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
    monthOccurrences,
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
    onInspectEvent,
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
            <span class="header-month-name">
              {viewDate.toLocaleDateString(undefined, {
                month: 'long'
              })}
            </span>
            <span class="header-year-num">{viewYear}</span>
          {:else}
            <span class="header-month-name">{headerTitle}</span>
          {/if}
          <ChevronDown size={14} class="header-chevron" />
        </button>
      </div>

      <div class="month-nav-right">
        <button type="button" class="today-btn" onclick={onJumpToToday}>
          {$tStore('common.today')}
        </button>

        <div class="month-stepper-pills">
          <button
            type="button"
            class="icon-nav-btn"
            onclick={onPrev}
            aria-label={$tStore('calendar.prev_interval')}
            use:islandTooltip={$tStore('common.previous')}
          >
            <ChevronLeft size={14} />
          </button>
          <button
            type="button"
            class="icon-nav-btn"
            onclick={onNext}
            aria-label={$tStore('calendar.next_interval')}
            use:islandTooltip={$tStore('common.next')}
          >
            <ChevronRight size={14} />
          </button>
        </div>

        {#if showGoToCalendar && isCalendarPageVisible}
          <ActionCapsule
            label={$tStore('calendar.title')}
            onclick={onOpenCalendarPage}
            tooltip={$tStore('calendar.open_full')}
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

    <div class="days-grid" class:is-page-chips={variant === 'page'}>
      {#each blanks as blank, i (i)}
        <div class="day-cell empty">{blank}</div>
      {/each}
      {#each daysArray as day (day)}
        {@const isToday = isCurrentMonth && day === realToday.getDate()}
        {@const dayKey = `${viewYear}-${String(viewMonth + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`}
        {@const isSelected = dayKey === selectedDate}
        {@const dayOccs = monthOccurrences.filter((o) => o.date === dayKey)}
        {#if variant === 'page'}
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <div
            class="day-cell page-chip-cell"
            class:today={isToday}
            class:selected={isSelected}
            onclick={() => onSelectDate(day)}
            onkeydown={(e) => e.key === 'Enter' && onSelectDate(day)}
            role="button"
            tabindex="0"
          >
            <div class="day-cell-top-row">
              <div class="day-cell-hover-actions">
                <button
                  type="button"
                  class="day-cell-action-btn"
                  aria-label={$tStore('calendar.add_event')}
                  use:islandTooltip={$tStore('calendar.add_event')}
                  onclick={(e) => {
                    e.stopPropagation()
                    onSelectDate(day)
                    onAddEvent(dayKey)
                  }}
                >
                  <Plus size={12} />
                </button>
                <button
                  type="button"
                  class="day-cell-action-btn"
                  aria-label={$tStore('calendar.view_in_agenda')}
                  use:islandTooltip={$tStore('calendar.view_in_agenda')}
                  onclick={(e) => {
                    e.stopPropagation()
                    onSelectDate(day)
                    onViewAgenda()
                  }}
                >
                  <CalendarDays size={12} />
                </button>
              </div>
              <span class="day-num">{day}</span>
            </div>
            {#if dayOccs.length > 0}
              <div class="day-chip-stack">
                {#each dayOccs.slice(0, 2) as occ (occ.occurrenceId)}
                  <button
                    type="button"
                    class="month-ev-chip color-{occ.event.color}"
                    onclick={(e) => {
                      e.stopPropagation()
                      onSelectDate(day)
                      onInspectEvent?.(occ)
                    }}
                  >
                    {#if occ.isRecurring}
                      <Repeat size={12} />
                    {/if}
                    <span>{occ.event.title}</span>
                  </button>
                {/each}
                {#if dayOccs.length > 2}
                  <span class="month-ev-more">+{dayOccs.length - 2}</span>
                {/if}
              </div>
            {/if}
          </div>
        {:else}
          <button
            type="button"
            class="day-cell"
            class:today={isToday}
            class:selected={isSelected}
            onclick={() => onSelectDate(day)}
          >
            <span class="day-num">{day}</span>
            {#if dayOccs.length > 0}
              <div class="day-dot-indicator-tray">
                {#each dayOccs.slice(0, 3) as occ (occ.occurrenceId)}
                  <span class="mini-day-dot {occ.event.color}"></span>
                {/each}
              </div>
            {/if}
          </button>
        {/if}
      {/each}
    </div>

    {#if variant !== 'page'}
      <CalendarAgendaTray
        {selectedDate}
        {selectedDateLabel}
        events={selectedDateEvents}
        {variant}
        {onViewAgenda}
        {onAddEvent}
        onInspectEvent={(event) =>
          onInspectEvent?.({
            event,
            date: event.date,
            occurrenceId: `${event.id}::${event.date}`,
            isRecurring: Boolean(event.recurrence || event.recurringEventId)
          })}
        {onEditEvent}
        {onDeleteEvent}
      />
    {/if}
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
