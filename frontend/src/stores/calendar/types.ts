/**
 * @fileoverview Shared types for calendar events and Google Calendar integration.
 */

import type { GoogleCalendarStatus } from '../../../bindings/Vinta/backend/models.js'
import type { RecurrenceRule } from '../../components/calendar/recurrenceEngine'

export type { RecurrenceRule }

export type GoogleCalendarStatusExt = GoogleCalendarStatus

export interface GoogleCalendarInfo {
  id: string
  summary: string
  primary: boolean
  selected: boolean
  backgroundColor: string
  accessRole: string
  isHoliday: boolean
  canEdit: boolean
}

export interface GoogleEventWriteInput {
  title: string
  description?: string
  date: string
  endDate?: string
  startTime?: string
  endTime?: string
  isAllDay: boolean
  location?: string
  recurrence?: RecurrenceRule
  reminderMinutes?: number | null
}

export interface CalendarEvent {
  id: string
  title: string
  description?: string
  date: string // Format: 'YYYY-MM-DD'
  endDate?: string // Format: 'YYYY-MM-DD' for multi-day events
  startTime: string // Format: 'HH:mm' or empty for all-day
  endTime?: string // Format: 'HH:mm'
  isAllDay?: boolean
  color: 'indigo' | 'emerald' | 'amber' | 'purple' | 'rose' | 'sky'
  locationUrl?: string
  location?: string
  source: 'local' | 'synced' | 'google' | 'holiday'
  isHoliday?: boolean
  feedId?: string
  notified?: boolean
  notifiedOccurrences?: string[]
  recurrence?: RecurrenceRule
  exdates?: string[]
  overrides?: Record<
    string,
    Partial<
      Pick<
        CalendarEvent,
        | 'title'
        | 'description'
        | 'startTime'
        | 'endTime'
        | 'isAllDay'
        | 'location'
        | 'locationUrl'
        | 'color'
      >
    >
  >
  reminderMinutes?: number | null
  calendarId?: string
  calendarSummary?: string
  calendarColor?: string
  googleEventId?: string
  recurringEventId?: string
  canEdit?: boolean
  htmlLink?: string
}
