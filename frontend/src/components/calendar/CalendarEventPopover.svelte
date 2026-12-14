<!--
  @component CalendarEventPopover
  @description Read-first detail modal for inspecting any calendar event (local, Google, iCal, or holiday)
  with meeting join action, recurrence summary, and explicit Google Calendar edit/delete labels.
-->
<script lang="ts">
  import {
    Calendar,
    Clock,
    MapPin,
    Pencil,
    Repeat,
    Trash2,
    Video,
    ExternalLink,
    Flag,
    Lock
  } from 'lucide-svelte'
  import {
    dateFormatStore,
    formatUserDate,
    timeFormatStore,
    tStore
  } from '../../store'
  import {
    extractMeetingUrl,
    type CalendarEvent
  } from '../../stores/calendarStore'
  import { formatRecurrenceSummary } from './recurrenceEngine'
  import { OpenURL } from '../../../bindings/Vinta/backend/app.js'
  import EditorModal from '../EditorModal.svelte'
  import ScrollView from '../ScrollView.svelte'

  interface Props {
    isOpen: boolean
    event: CalendarEvent | null
    occurrenceDate: string
    canWriteGoogle: boolean
    onClose: () => void
    onEdit: (event: CalendarEvent, occDate: string) => void
    onDelete: (event: CalendarEvent, occDate: string) => void
  }

  let {
    isOpen = false,
    event,
    occurrenceDate,
    canWriteGoogle,
    onClose,
    onEdit,
    onDelete
  }: Props = $props()

  function formatTime(timeStr?: string): string {
    if (!timeStr) return ''
    if ($timeFormatStore === '24h') return timeStr
    const [hStr, mStr] = timeStr.split(':')
    const h = parseInt(hStr, 10)
    if (isNaN(h)) return timeStr
    return `${h % 12 || 12}:${mStr} ${h >= 12 ? 'PM' : 'AM'}`
  }

  function openLink(url: string) {
    if (typeof OpenURL === 'function') {
      void OpenURL(url)
    } else {
      window.open(url, '_blank', 'noopener,noreferrer')
    }
  }

  let meetingUrl = $derived(event ? extractMeetingUrl(event) : null)
  let isHoliday = $derived(
    event ? Boolean(event.isHoliday || event.source === 'holiday') : false
  )
  let isEditableGoogle = $derived(
    Boolean(
      event &&
        event.source === 'google' &&
        !isHoliday &&
        event.canEdit &&
        canWriteGoogle
    )
  )
  let canModify = $derived(
    Boolean(event && (event.source === 'local' || isEditableGoogle))
  )
  let sourceBadge = $derived.by(() => {
    if (!event) return ''
    if (isHoliday) return $tStore('calendar.badge_holiday')
    if (event.source === 'google') {
      return event.calendarSummary
        ? `${$tStore('calendar.src_google')} · ${event.calendarSummary}`
        : $tStore('calendar.src_google')
    }
    if (event.source === 'synced') return $tStore('calendar.src_ical')
    return $tStore('calendar.src_local')
  })
  let recurrenceText = $derived.by(() => {
    if (!event) return ''
    if (event.recurrence) return formatRecurrenceSummary(event.recurrence)
    if (event.recurringEventId) return $tStore('calendar.recurring_google_label')
    return ''
  })
  let timeText = $derived.by(() => {
    if (!event) return ''
    if (event.isAllDay) return $tStore('calendar.all_day')
    if (event.startTime) {
      return `${formatTime(event.startTime)}${event.endTime ? ` - ${formatTime(event.endTime)}` : ''}`
    }
    return $tStore('calendar.all_day')
  })
</script>

{#if event}
  <EditorModal {isOpen} title={event.title} {onClose}>
    <ScrollView class="event-popover-scroll">
      <div class="event-popover-body">
        <div class="event-popover-badges">
          <span class="event-popover-color-dot {event.color}"></span>
          <span class="event-popover-source-pill">
            {#if isHoliday}
              <Flag size={12} />
            {/if}
            {sourceBadge}
          </span>
          {#if !canModify}
            <span class="event-popover-readonly-pill">
              <Lock size={12} />
              {$tStore('calendar.read_only')}
            </span>
          {/if}
        </div>

        <div class="event-popover-row">
          <Calendar size={14} class="event-popover-icon" />
          <span>{formatUserDate(occurrenceDate || event.date, $dateFormatStore)}</span>
        </div>

        <div class="event-popover-row">
          <Clock size={14} class="event-popover-icon" />
          <span>{timeText}</span>
        </div>

        {#if recurrenceText}
          <div class="event-popover-row">
            <Repeat size={14} class="event-popover-icon" />
            <span>{recurrenceText}</span>
          </div>
        {/if}

        {#if event.location}
          <div class="event-popover-row">
            <MapPin size={14} class="event-popover-icon" />
            <span class="event-popover-wrap-text">{event.location}</span>
          </div>
        {/if}

        {#if meetingUrl}
          <button
            type="button"
            class="event-popover-join-btn"
            onclick={() => openLink(meetingUrl)}
          >
            <Video size={14} />
            <span>{$tStore('calendar.join_meeting')}</span>
          </button>
        {/if}

        {#if event.description}
          <div class="event-popover-desc">{event.description}</div>
        {/if}

        {#if event.htmlLink}
          <button
            type="button"
            class="event-popover-link-btn"
            onclick={() => openLink(event.htmlLink!)}
          >
            <ExternalLink size={12} />
            <span>{$tStore('calendar.open_in_google')}</span>
          </button>
        {/if}

        {#if event.source === 'google' && !isHoliday && !canWriteGoogle && event.canEdit}
          <div class="event-popover-note">
            {$tStore('calendar.google_readonly_reconnect_hint')}
          </div>
        {/if}
      </div>
    </ScrollView>

    {#snippet footer()}
      {#if canModify}
        <button
          type="button"
          class="modal-btn-delete"
          onclick={() => onDelete(event, occurrenceDate || event.date)}
        >
          <Trash2 size={14} />
          <span>
            {event.source === 'google'
              ? $tStore('calendar.delete_google_short')
              : $tStore('calendar.delete')}
          </span>
        </button>
      {:else}
        <div></div>
      {/if}

      <div class="modal-footer-right">
        <button type="button" class="modal-btn-cancel" onclick={onClose}>
          {$tStore('calendar.cancel')}
        </button>
        {#if canModify}
          <button
            type="button"
            class="modal-btn-submit event-popover-edit-btn"
            onclick={() => onEdit(event, occurrenceDate || event.date)}
          >
            <Pencil size={12} />
            <span>
              {event.source === 'google'
                ? $tStore('calendar.edit_google_short')
                : $tStore('calendar.edit_event')}
            </span>
          </button>
        {/if}
      </div>
    {/snippet}
  </EditorModal>
{/if}

<style src="../styles/calendar/CalendarEventPopover.css"></style>
