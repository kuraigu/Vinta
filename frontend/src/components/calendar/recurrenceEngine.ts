/**
 * @fileoverview Pure RFC 5545-aligned recurrence engine for calendar events.
 *
 * Expands master recurring events, multi-day events, exceptions (exdates),
 * and per-date overrides into concrete CalendarOccurrence instances within a
 * requested date window.
 */

import type { CalendarEvent } from '../../stores/calendarStore'

export type RecurrenceFreq = 'daily' | 'weekly' | 'monthly' | 'yearly'
export type RecurrenceWeekday = 'SU' | 'MO' | 'TU' | 'WE' | 'TH' | 'FR' | 'SA'

export interface RecurrenceRule {
  freq: RecurrenceFreq
  interval: number
  byDay?: RecurrenceWeekday[]
  until?: string // 'YYYY-MM-DD' inclusive
  count?: number
}

export interface CalendarOccurrence {
  /** Concrete event representation (with per-date override merged if present). */
  event: CalendarEvent
  /** Occurrence start date in 'YYYY-MM-DD'. */
  date: string
  /** Occurrence end date for multi-day events in 'YYYY-MM-DD'. */
  endDate?: string
  /** Stable key combining event ID and date. */
  occurrenceId: string
  /** True when expanded from a recurrence rule or Google recurringEventId. */
  isRecurring: boolean
  /** True when this occurrence has a per-date override. */
  isModified?: boolean
}

export const WEEKDAY_CODES: RecurrenceWeekday[] = [
  'SU',
  'MO',
  'TU',
  'WE',
  'TH',
  'FR',
  'SA'
]

const WEEKDAY_SHORT_LABELS: Record<RecurrenceWeekday, string> = {
  SU: 'Sun',
  MO: 'Mon',
  TU: 'Tue',
  WE: 'Wed',
  TH: 'Thu',
  FR: 'Fri',
  SA: 'Sat'
}

const MAX_EXPANSION_STEPS = 2000

/**
 * Parses a 'YYYY-MM-DD' date key into a local-midnight Date instance.
 */
export function parseDateKey(dateKey: string): Date {
  const [y, m, d] = dateKey.split('-').map((n) => parseInt(n, 10))
  return new Date(y || 1970, (m || 1) - 1, d || 1, 0, 0, 0, 0)
}

/**
 * Formats a Date into a local 'YYYY-MM-DD' string.
 */
export function formatDateKeyLocal(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

/**
 * Returns a new 'YYYY-MM-DD' date key offset by delta days.
 */
export function addDaysToKey(dateKey: string, delta: number): string {
  const d = parseDateKey(dateKey)
  d.setDate(d.getDate() + delta)
  return formatDateKeyLocal(d)
}

/**
 * Returns the RFC 5545 two-letter weekday code for a date key.
 */
export function weekdayCodeForDate(dateKey: string): RecurrenceWeekday {
  return WEEKDAY_CODES[parseDateKey(dateKey).getDay()]
}

/**
 * Returns the difference in whole calendar days (b - a).
 */
export function diffDaysKeys(a: string, b: string): number {
  const da = parseDateKey(a)
  const db = parseDateKey(b)
  const utcA = Date.UTC(da.getFullYear(), da.getMonth(), da.getDate())
  const utcB = Date.UTC(db.getFullYear(), db.getMonth(), db.getDate())
  return Math.round((utcB - utcA) / 86400000)
}

function daysInMonth(year: number, monthIndex: number): number {
  return new Date(year, monthIndex + 1, 0).getDate()
}

function applyOverride(
  event: CalendarEvent,
  occDate: string
): { event: CalendarEvent; isModified: boolean } {
  const ov = event.overrides?.[occDate]
  if (!ov) return { event, isModified: false }
  return {
    event: {
      ...event,
      ...ov,
      date: occDate
    },
    isModified: true
  }
}

function buildOccurrence(
  baseEvent: CalendarEvent,
  occDate: string,
  spanDays: number,
  isRecurring: boolean
): CalendarOccurrence {
  const { event, isModified } = applyOverride(baseEvent, occDate)
  const endDate = spanDays > 0 ? addDaysToKey(occDate, spanDays) : undefined
  return {
    event: {
      ...event,
      date: occDate,
      ...(endDate ? { endDate } : {})
    },
    date: occDate,
    endDate,
    occurrenceId: `${baseEvent.id}::${occDate}`,
    isRecurring,
    isModified
  }
}

/**
 * Expands a single event's recurrence occurrences within [rangeStart, rangeEnd] inclusive.
 */
function expandSingleEvent(
  event: CalendarEvent,
  rangeStart: string,
  rangeEnd: string
): CalendarOccurrence[] {
  const results: CalendarOccurrence[] = []
  const spanDays =
    event.endDate && event.endDate > event.date
      ? diffDaysKeys(event.date, event.endDate)
      : 0

  if (!event.recurrence) {
    const effectiveEnd = spanDays > 0 ? event.endDate! : event.date
    if (effectiveEnd < rangeStart || event.date > rangeEnd) {
      return results
    }
    const isRecurring = Boolean(event.recurringEventId)
    if (spanDays === 0) {
      results.push(buildOccurrence(event, event.date, 0, isRecurring))
    } else {
      const clampedStart = event.date > rangeStart ? event.date : rangeStart
      const clampedEnd = effectiveEnd < rangeEnd ? effectiveEnd : rangeEnd
      let cursor = clampedStart
      let guard = 0
      while (cursor <= clampedEnd && guard < MAX_EXPANSION_STEPS) {
        results.push(buildOccurrence(event, cursor, spanDays, isRecurring))
        cursor = addDaysToKey(cursor, 1)
        guard++
      }
    }
    return results
  }

  const rule = event.recurrence
  const interval = Math.max(1, Math.floor(rule.interval || 1))
  const exdateSet = new Set(event.exdates || [])
  const maxCount = rule.count && rule.count > 0 ? rule.count : Infinity
  const hardEnd =
    rule.until && rule.until < rangeEnd ? rule.until : rangeEnd

  if (event.date > hardEnd) return results

  let totalEmitted = 0
  let steps = 0

  const tryEmit = (dateKey: string): boolean => {
    if (dateKey < event.date) return false
    if (rule.until && dateKey > rule.until) return true
    if (dateKey > hardEnd) return true
    if (totalEmitted >= maxCount) return true

    totalEmitted++
    const occEnd = spanDays > 0 ? addDaysToKey(dateKey, spanDays) : dateKey
    if (!exdateSet.has(dateKey) && occEnd >= rangeStart && dateKey <= rangeEnd) {
      results.push(buildOccurrence(event, dateKey, spanDays, true))
    }
    return false
  }

  if (rule.freq === 'daily') {
    let cursor = event.date
    while (steps < MAX_EXPANSION_STEPS) {
      if (tryEmit(cursor)) break
      cursor = addDaysToKey(cursor, interval)
      steps++
    }
    return results
  }

  if (rule.freq === 'weekly') {
    const startDate = parseDateKey(event.date)
    const allowedDays: RecurrenceWeekday[] =
      rule.byDay && rule.byDay.length > 0
        ? rule.byDay
        : [WEEKDAY_CODES[startDate.getDay()]]
    const allowedIndices = Array.from(
      new Set(allowedDays.map((code) => WEEKDAY_CODES.indexOf(code)))
    )
      .filter((i) => i >= 0)
      .sort((a, b) => a - b)

    const weekStart = new Date(startDate)
    weekStart.setDate(weekStart.getDate() - weekStart.getDay())

    let weekOffset = 0
    let done = false
    while (!done && steps < MAX_EXPANSION_STEPS) {
      for (const dayIdx of allowedIndices) {
        const candidate = new Date(weekStart)
        candidate.setDate(candidate.getDate() + weekOffset * 7 + dayIdx)
        const key = formatDateKeyLocal(candidate)
        if (key < event.date) continue
        if (tryEmit(key)) {
          done = true
          break
        }
      }
      weekOffset += interval
      steps++
    }
    return results
  }

  const startDate = parseDateKey(event.date)
  const startYear = startDate.getFullYear()
  const startMonth = startDate.getMonth()
  const anchorDay = startDate.getDate()

  if (rule.freq === 'monthly') {
    let offset = 0
    while (steps < MAX_EXPANSION_STEPS) {
      const totalMonths = startMonth + offset * interval
      const targetYear = startYear + Math.floor(totalMonths / 12)
      const targetMonth = ((totalMonths % 12) + 12) % 12
      const clampedDay = Math.min(anchorDay, daysInMonth(targetYear, targetMonth))
      const key = formatDateKeyLocal(new Date(targetYear, targetMonth, clampedDay))
      if (tryEmit(key)) break
      offset++
      steps++
    }
    return results
  }

  // yearly
  let offset = 0
  while (steps < MAX_EXPANSION_STEPS) {
    const targetYear = startYear + offset * interval
    const clampedDay = Math.min(anchorDay, daysInMonth(targetYear, startMonth))
    const key = formatDateKeyLocal(new Date(targetYear, startMonth, clampedDay))
    if (tryEmit(key)) break
    offset++
    steps++
  }

  return results
}

/**
 * Expands all calendar events into concrete occurrences sorted by date and startTime.
 */
export function expandEventOccurrences(
  events: CalendarEvent[],
  rangeStart: string,
  rangeEnd: string
): CalendarOccurrence[] {
  const expanded: CalendarOccurrence[] = []
  for (const event of events) {
    const items = expandSingleEvent(event, rangeStart, rangeEnd)
    for (const item of items) {
      expanded.push(item)
    }
  }
  expanded.sort((a, b) => {
    const dateCmp = a.date.localeCompare(b.date)
    if (dateCmp !== 0) return dateCmp
    if (a.event.isAllDay && !b.event.isAllDay) return -1
    if (!a.event.isAllDay && b.event.isAllDay) return 1
    return (a.event.startTime || '').localeCompare(b.event.startTime || '')
  })
  return expanded
}

/**
 * Returns the next occurrence date key on or after fromDate, or null if none.
 */
export function getNextOccurrenceOnOrAfter(
  event: CalendarEvent,
  fromDate: string
): string | null {
  if (!event.recurrence) {
    const effEnd = event.endDate && event.endDate > event.date ? event.endDate : event.date
    if (effEnd >= fromDate) return event.date >= fromDate ? event.date : fromDate
    return null
  }
  const rule = event.recurrence
  if (rule.until && rule.until < fromDate) return null

  const horizonEnd = rule.until && rule.until > fromDate ? rule.until : addDaysToKey(fromDate, 730)
  const items = expandSingleEvent(event, fromDate, horizonEnd)
  return items.length > 0 ? items[0].date : null
}

/**
 * Checks whether an event has any active occurrence on or after fromDate.
 */
export function eventHasOccurrenceOnOrAfter(
  event: CalendarEvent,
  fromDate: string
): boolean {
  return getNextOccurrenceOnOrAfter(event, fromDate) !== null
}

/**
 * Parses an RFC 5545 RRULE string (with or without leading "RRULE:") into a RecurrenceRule.
 */
export function parseRRule(rawRule: string): RecurrenceRule | null {
  if (!rawRule) return null
  const cleaned = rawRule.trim().replace(/^RRULE:/i, '')
  const parts = cleaned.split(';')
  const map: Record<string, string> = {}
  for (const part of parts) {
    const eq = part.indexOf('=')
    if (eq === -1) continue
    const k = part.slice(0, eq).trim().toUpperCase()
    const v = part.slice(eq + 1).trim()
    map[k] = v
  }

  const freqRaw = (map.FREQ || '').toLowerCase()
  if (
    freqRaw !== 'daily' &&
    freqRaw !== 'weekly' &&
    freqRaw !== 'monthly' &&
    freqRaw !== 'yearly'
  ) {
    return null
  }

  const interval = Math.max(1, parseInt(map.INTERVAL || '1', 10) || 1)
  const rule: RecurrenceRule = {
    freq: freqRaw,
    interval
  }

  if (map.BYDAY) {
    const days = map.BYDAY.split(',')
      .map((d) => d.trim().replace(/^[+-]?\d+/, '').toUpperCase())
      .filter((d): d is RecurrenceWeekday =>
        WEEKDAY_CODES.includes(d as RecurrenceWeekday)
      )
    if (days.length > 0) {
      rule.byDay = days
    }
  }

  if (map.UNTIL && map.UNTIL.length >= 8) {
    const y = map.UNTIL.slice(0, 4)
    const m = map.UNTIL.slice(4, 6)
    const d = map.UNTIL.slice(6, 8)
    rule.until = `${y}-${m}-${d}`
  }

  if (map.COUNT) {
    const count = parseInt(map.COUNT, 10)
    if (count > 0) rule.count = count
  }

  return rule
}

/**
 * Serializes a RecurrenceRule into an RFC 5545 "RRULE:..." string.
 */
export function serializeRRule(rule: RecurrenceRule): string {
  const parts: string[] = [`FREQ=${rule.freq.toUpperCase()}`]
  const interval = Math.max(1, Math.floor(rule.interval || 1))
  if (interval > 1) {
    parts.push(`INTERVAL=${interval}`)
  }
  if (rule.freq === 'weekly' && rule.byDay && rule.byDay.length > 0) {
    parts.push(`BYDAY=${rule.byDay.join(',')}`)
  }
  if (rule.until) {
    const compact = rule.until.replace(/-/g, '')
    parts.push(`UNTIL=${compact}T235959Z`)
  } else if (rule.count && rule.count > 0) {
    parts.push(`COUNT=${Math.floor(rule.count)}`)
  }
  return `RRULE:${parts.join(';')}`
}

/**
 * Returns a concise human-readable description of a recurrence rule.
 */
export function formatRecurrenceSummary(rule: RecurrenceRule): string {
  const interval = Math.max(1, Math.floor(rule.interval || 1))
  let base = ''

  if (rule.freq === 'daily') {
    base = interval === 1 ? 'Daily' : `Every ${interval} days`
  } else if (rule.freq === 'weekly') {
    const sorted = (rule.byDay || []).slice()
    const isWeekdays =
      interval === 1 &&
      sorted.length === 5 &&
      ['MO', 'TU', 'WE', 'TH', 'FR'].every((d) =>
        sorted.includes(d as RecurrenceWeekday)
      )
    if (isWeekdays) {
      base = 'Every weekday'
    } else if (sorted.length > 0) {
      const names = sorted.map((d) => WEEKDAY_SHORT_LABELS[d]).join(', ')
      base = interval === 1 ? `Weekly on ${names}` : `Every ${interval} weeks on ${names}`
    } else {
      base = interval === 1 ? 'Weekly' : `Every ${interval} weeks`
    }
  } else if (rule.freq === 'monthly') {
    base = interval === 1 ? 'Monthly' : `Every ${interval} months`
  } else {
    base = interval === 1 ? 'Yearly' : `Every ${interval} years`
  }

  if (rule.until) {
    return `${base} until ${rule.until}`
  }
  if (rule.count && rule.count > 0) {
    return `${base}, ${rule.count} times`
  }
  return base
}
