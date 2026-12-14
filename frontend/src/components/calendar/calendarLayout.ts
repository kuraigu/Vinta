/**
 * @fileoverview Pure layout and date-axis helpers for Day, Work-Week, Week, and Month views.
 */

import {
  formatDateKeyLocal,
  type CalendarOccurrence
} from './recurrenceEngine'

export type FirstDayOfWeek = 'sunday' | 'monday'

export interface PositionedTimedEvent {
  occ: CalendarOccurrence
  startMin: number
  endMin: number
  topPct: number
  heightPct: number
  col: number
  totalCols: number
}

/**
 * Converts an 'HH:mm' string to minutes since midnight.
 */
export function timeToMinutes(timeStr?: string): number {
  if (!timeStr) return 0
  const [hStr, mStr] = timeStr.split(':')
  const h = parseInt(hStr, 10)
  const m = parseInt(mStr, 10)
  if (isNaN(h) || isNaN(m)) return 0
  return Math.max(0, Math.min(24 * 60, h * 60 + m))
}

/**
 * Computes non-overlapping side-by-side layout coordinates for timed events in one day column.
 */
export function layoutDayTimedEvents(
  occurrences: CalendarOccurrence[]
): PositionedTimedEvent[] {
  const timed = occurrences
    .filter((o) => !o.event.isAllDay && Boolean(o.event.startTime))
    .map((occ) => {
      const startMin = timeToMinutes(occ.event.startTime)
      const rawEnd = occ.event.endTime
        ? timeToMinutes(occ.event.endTime)
        : startMin + 60
      const endMin = Math.max(startMin + 25, Math.min(24 * 60, rawEnd > startMin ? rawEnd : startMin + 60))
      return { occ, startMin, endMin }
    })
    .sort((a, b) => {
      if (a.startMin !== b.startMin) return a.startMin - b.startMin
      return b.endMin - a.endMin
    })

  const positioned: PositionedTimedEvent[] = []
  let cluster: typeof timed = []
  let clusterEnd = -1

  const flushCluster = () => {
    if (cluster.length === 0) return
    const colEnds: number[] = []
    const assignments: { item: (typeof timed)[number]; col: number }[] = []

    for (const item of cluster) {
      let placedCol = -1
      for (let i = 0; i < colEnds.length; i++) {
        if (colEnds[i] <= item.startMin) {
          placedCol = i
          break
        }
      }
      if (placedCol === -1) {
        placedCol = colEnds.length
        colEnds.push(item.endMin)
      } else {
        colEnds[placedCol] = item.endMin
      }
      assignments.push({ item, col: placedCol })
    }

    const totalCols = Math.max(1, colEnds.length)
    for (const { item, col } of assignments) {
      positioned.push({
        occ: item.occ,
        startMin: item.startMin,
        endMin: item.endMin,
        topPct: (item.startMin / 1440) * 100,
        heightPct: Math.max(((item.endMin - item.startMin) / 1440) * 100, 1.8),
        col,
        totalCols
      })
    }
    cluster = []
    clusterEnd = -1
  }

  for (const item of timed) {
    if (cluster.length === 0) {
      cluster.push(item)
      clusterEnd = item.endMin
    } else if (item.startMin < clusterEnd) {
      cluster.push(item)
      if (item.endMin > clusterEnd) clusterEnd = item.endMin
    } else {
      flushCluster()
      cluster.push(item)
      clusterEnd = item.endMin
    }
  }
  flushCluster()

  return positioned
}

/**
 * Returns the starting Date of the week containing anchorDate.
 */
export function getWeekStartDate(
  anchorDate: Date,
  firstDay: FirstDayOfWeek
): Date {
  const start = new Date(
    anchorDate.getFullYear(),
    anchorDate.getMonth(),
    anchorDate.getDate()
  )
  const day = start.getDay()
  const diff = firstDay === 'monday' ? (day === 0 ? -6 : 1 - day) : -day
  start.setDate(start.getDate() + diff)
  return start
}

/**
 * Returns 'YYYY-MM-DD' keys for a week or Mon-Fri work week containing anchorDate.
 */
export function getWeekDateKeys(
  anchorDate: Date,
  firstDay: FirstDayOfWeek,
  workWeekOnly: boolean
): string[] {
  if (workWeekOnly) {
    const mon = getWeekStartDate(anchorDate, 'monday')
    return Array.from({ length: 5 }, (_, i) => {
      const d = new Date(mon)
      d.setDate(d.getDate() + i)
      return formatDateKeyLocal(d)
    })
  }
  const start = getWeekStartDate(anchorDate, firstDay)
  return Array.from({ length: 7 }, (_, i) => {
    const d = new Date(start)
    d.setDate(d.getDate() + i)
    return formatDateKeyLocal(d)
  })
}

/**
 * Returns ordered short weekday labels honoring first day of week preference.
 */
export function getOrderedWeekdayLabels(firstDay: FirstDayOfWeek): string[] {
  return firstDay === 'monday'
    ? ['Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa', 'Su']
    : ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa']
}

/**
 * Computes the leading blank slot count for a month grid honoring firstDay preference.
 */
export function getMonthLeadingBlanks(
  year: number,
  monthIndex: number,
  firstDay: FirstDayOfWeek
): number {
  const raw = new Date(year, monthIndex, 1).getDay()
  if (firstDay === 'monday') {
    return raw === 0 ? 6 : raw - 1
  }
  return raw
}
