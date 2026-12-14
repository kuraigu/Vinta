<script lang="ts">
  import { Clock, Plus } from 'lucide-svelte'
  import { tStore } from '../../store'
  import type { CalendarEvent } from '../../stores/calendarStore'
  import ScrollView from '../ScrollView.svelte'
  import AgendaEventCard from '../AgendaEventCard.svelte'

  interface Props {
    selectedDate: string
    selectedDateLabel: string
    events: CalendarEvent[]
    variant: 'widget' | 'page'
    onViewAgenda: () => void
    onAddEvent: (dateKey: string) => void
    onInspectEvent?: (event: CalendarEvent) => void
    onEditEvent: (event: CalendarEvent) => void
    onDeleteEvent: (id: string) => void
  }

  let {
    selectedDate,
    selectedDateLabel,
    events,
    variant,
    onViewAgenda,
    onAddEvent,
    onInspectEvent,
    onEditEvent,
    onDeleteEvent
  }: Props = $props()
</script>

<div class="calendar-agenda-tray">
  <div class="agenda-tray-header">
    <div class="agenda-tray-title">
      <Clock size={12} />
      <span>{selectedDateLabel}</span>
      {#if events.length > 0}
        <span class="agenda-tray-subtitle">
          • {events.length === 1
            ? $tStore('calendar.event_single', { count: events.length })
            : $tStore('calendar.event_plural', { count: events.length })}
        </span>
      {/if}
    </div>
    <div class="agenda-tray-actions">
      {#if variant === 'page' && events.length > 0}
        <button
          type="button"
          class="tray-agenda-jump-btn"
          onclick={onViewAgenda}
        >
          <span>{$tStore('calendar.view_agenda')}</span>
        </button>
      {/if}
      <button
        type="button"
        class="tray-add-btn"
        onclick={() => onAddEvent(selectedDate)}
      >
        <Plus size={12} />
        <span>{$tStore('calendar.add_event')}</span>
      </button>
    </div>
  </div>

  <div class="calendar-tray-scroll-container">
    {#if events.length === 0}
      <AgendaEventCard isEmpty={true} />
    {:else}
      <ScrollView class="calendar-tray-scroll-view">
        <div class="agenda-tray-list">
          {#each events as event (event.id)}
            <AgendaEventCard
              {event}
              variant="compact"
              onInspect={onInspectEvent}
              onEdit={onEditEvent}
              onDelete={onDeleteEvent}
            />
          {/each}
        </div>
      </ScrollView>
    {/if}
  </div>
</div>

<style src="../styles/calendar/CalendarAgendaTray.css"></style>
