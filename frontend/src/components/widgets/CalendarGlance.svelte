<!--
  @component CalendarGlance
  @description Minimized calendar card displaying the upcoming agenda event and its countdown.
-->
<script lang="ts">
  import { currentDateKeyStore } from '../../stores/clockStore'
  import { getContext } from 'svelte'
  import { Plus, ChevronRight } from 'lucide-svelte'
  import CalendarDays from '~icons/fluent/calendar-20-filled'
  import {
    calendarStore,
    calendarPendingActionStore,
    formatDateKey,
    type CalendarEvent
  } from '../../stores/calendarStore'
  import { expandEventOccurrences } from '../calendar/recurrenceEngine'
  import CalendarPage, {
    config as calendarConfig
  } from '../../pages/CalendarPage.svelte'
  import ScrollView from '../ScrollView.svelte'
  import BentoCard from '../BentoCard.svelte'
  import AgendaEventCard from '../AgendaEventCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import {
    dateFormatStore,
    formatUserDate,
    pageVisibilityStore,
    tStore,
    type IslandConfig
  } from '../../store'

  interface Props {
    onOpenCalendar?: () => void
  }

  let { onOpenCalendar }: Props = $props()

  const navigate = getContext<
    | ((page: unknown, pageConfig: IslandConfig, expand?: boolean) => void)
    | undefined
  >('navigate')

  let realToday = $derived.by(() => {
    const [y, m, d] = $currentDateKeyStore.split('-').map(Number)
    return new Date(y, (m || 1) - 1, d || 1)
  })

  function computeTodayEvents(): CalendarEvent[] {
    const todayStr = formatDateKey(realToday)
    return expandEventOccurrences($calendarStore.events, todayStr, todayStr).map(
      (occ) => occ.event
    )
  }

  let todayEvents = $derived.by(computeTodayEvents)

  function computeTodayDateLabel(): string {
    return formatUserDate(realToday, $dateFormatStore)
  }

  let todayDateLabel = $derived.by(computeTodayDateLabel)

  let isCalendarEnabled = $derived($pageVisibilityStore.calendar !== false)

  function handleOpenCalendarPage() {
    if (!isCalendarEnabled) return
    if (onOpenCalendar) {
      onOpenCalendar()
    } else if (navigate) {
      navigate(CalendarPage, calendarConfig, true)
    }
  }

  function handleAddEvent() {
    if (!isCalendarEnabled) return
    calendarPendingActionStore.set({
      action: 'add',
      date: formatDateKey(realToday)
    })
    handleOpenCalendarPage()
  }
</script>

<BentoCard variant="bento" class="calendar-glance-card">
  <div class="glance-header">
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div
      class="glance-title-group"
      class:is-disabled={!isCalendarEnabled}
      role={isCalendarEnabled ? 'button' : undefined}
      tabindex={isCalendarEnabled ? 0 : undefined}
      onclick={isCalendarEnabled ? handleOpenCalendarPage : undefined}
      onkeydown={(e) =>
        isCalendarEnabled && e.key === 'Enter' && handleOpenCalendarPage()}
    >
      <IconBadge icon={CalendarDays} color="surface" size="sm" />
      <span class="glance-title-text">{todayDateLabel}</span>
      {#if todayEvents.length > 0}
        <span class="glance-event-count">
          • {todayEvents.length === 1
            ? $tStore('calendar.event_single', { count: todayEvents.length })
            : $tStore('calendar.event_plural', { count: todayEvents.length })}
        </span>
      {/if}
    </div>
    {#if isCalendarEnabled}
      <div class="glance-actions">
        <button
          type="button"
          class="glance-add-btn"
          onclick={handleAddEvent}
          aria-label={$tStore('calendar.add_event')}
        >
          <Plus size={12} />
          <span>{$tStore('calendar.add_event')}</span>
        </button>
        <button
          type="button"
          class="glance-nav-btn"
          onclick={handleOpenCalendarPage}
          aria-label={$tStore('calendar.open_calendar')}
        >
          <ChevronRight size={14} class="glance-nav-chevron" />
        </button>
      </div>
    {/if}
  </div>

  <div class="glance-agenda-container">
    {#if todayEvents.length === 0}
      <AgendaEventCard
        isEmpty={true}
        emptyTitle={$tStore('calendar.no_events_today')}
        emptyChip={$tStore('calendar.all_day')}
      />
    {:else}
      <ScrollView class="glance-scroll-view">
        <div class="glance-events-list">
          {#each todayEvents as event, idx (`${event.id}-${event.date}-${idx}`)}
            <AgendaEventCard {event} variant="compact" />
          {/each}
        </div>
      </ScrollView>
    {/if}
  </div>
</BentoCard>

<style src="./styles/CalendarGlance.css"></style>
