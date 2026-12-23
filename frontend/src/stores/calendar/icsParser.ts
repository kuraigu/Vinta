/**
 * @fileoverview Pure RFC 5545 iCalendar (ICS) VEVENT parser supporting RRULE, EXDATE, UID, and UTC Z conversion.
 */

import {
  addDaysToKey,
  parseRRule
} from '../../components/calendar/recurrenceEngine'
import type { CalendarEvent } from './types'

export interface CalendarFeedLike {
  id: string
  color: CalendarEvent['color']
}

function formatDateKeyLocal(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function parseICSTimestamp(raw: string): {
  dateKey: string
  time: string
  isAllDay: boolean
} | null {
  const val = raw.trim()
  if (val.length < 8) return null
  const y = parseInt(val.slice(0, 4), 10)
  const m = parseInt(val.slice(4, 6), 10)
  const d = parseInt(val.slice(6, 8), 10)
  if (isNaN(y) || isNaN(m) || isNaN(d)) return null

  if (!val.includes('T')) {
    return {
      dateKey: `${String(y).padStart(4, '0')}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`,
      time: '',
      isAllDay: true
    }
  }
  const timePart = val.split('T')[1] || ''
  const hh = parseInt(timePart.slice(0, 2), 10)
  const mm = parseInt(timePart.slice(2, 4), 10)
  const ss = parseInt(timePart.slice(4, 6), 10) || 0
  if (isNaN(hh) || isNaN(mm)) return null

  if (val.endsWith('Z')) {
    const dt = new Date(Date.UTC(y, m - 1, d, hh, mm, ss))
    return {
      dateKey: formatDateKeyLocal(dt),
      time: `${String(dt.getHours()).padStart(2, '0')}:${String(dt.getMinutes()).padStart(2, '0')}`,
      isAllDay: false
    }
  }
  return {
    dateKey: `${String(y).padStart(4, '0')}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`,
    time: `${String(hh).padStart(2, '0')}:${String(mm).padStart(2, '0')}`,
    isAllDay: false
  }
}

/**
 * iCalendar (RFC 5545) VEVENT parser supporting RRULE, EXDATE, UID, and UTC Z conversion.
 */
export function parseICSContent(
  icsText: string,
  feed: CalendarFeedLike
): CalendarEvent[] {
  const events: CalendarEvent[] = []
  // Unfold RFC 5545 folded lines
  const unfolded = icsText.replace(/\r?\n[ \t]/g, '')
  const veventBlocks = unfolded.split(/BEGIN:VEVENT/i).slice(1)

  for (const block of veventBlocks) {
    const endIdx = block.search(/END:VEVENT/i)
    const content = endIdx !== -1 ? block.slice(0, endIdx) : block

    const getProp = (name: string): string => {
      const regex = new RegExp(`(?:^|\\r?\\n)${name}(?:;[^:]*)?:([^\\r\\n]+)`, 'i')
      const match = content.match(regex)
      return match ? match[1].trim() : ''
    }

    const summary = getProp('SUMMARY') || 'Untitled Event'
    const uid = getProp('UID')
    const description = getProp('DESCRIPTION')
    const location = getProp('LOCATION')
    const dtstartRaw = getProp('DTSTART')
    const dtendRaw = getProp('DTEND')
    const rruleRaw = getProp('RRULE')

    const startParsed = parseICSTimestamp(dtstartRaw)
    if (!startParsed) continue

    const endParsed = dtendRaw ? parseICSTimestamp(dtendRaw) : null
    let endDate: string | undefined
    if (startParsed.isAllDay && endParsed && endParsed.dateKey > startParsed.dateKey) {
      const inclusive = addDaysToKey(endParsed.dateKey, -1)
      if (inclusive > startParsed.dateKey) endDate = inclusive
    }

    const recurrence = rruleRaw ? parseRRule(rruleRaw) || undefined : undefined

    const exdates: string[] = []
    const exRegex = /(?:^|\r?\n)EXDATE(?:;[^:]*)?:([^\r\n]+)/gi
    let exMatch: RegExpExecArray | null
    while ((exMatch = exRegex.exec(content)) !== null) {
      for (const token of exMatch[1].split(',')) {
        const parsedEx = parseICSTimestamp(token)
        if (parsedEx) exdates.push(parsedEx.dateKey)
      }
    }

    events.push({
      id: `synced-${feed.id}-${uid || `${events.length}-${startParsed.dateKey}`}`,
      title: summary.replace(/\\,/g, ',').replace(/\\;/g, ';'),
      description: description ? description.replace(/\\n/g, '\n') : undefined,
      date: startParsed.dateKey,
      endDate,
      startTime: startParsed.time,
      endTime: endParsed && !endParsed.isAllDay ? endParsed.time : '',
      isAllDay: startParsed.isAllDay,
      color: feed.color,
      location: location || undefined,
      locationUrl: location || undefined,
      source: 'synced',
      feedId: feed.id,
      recurrence,
      exdates: exdates.length > 0 ? exdates : undefined
    })
  }

  return events
}
