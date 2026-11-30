/**
 * @fileoverview Pure event grouping utilities for Calendar.
 */

import type { CalendarEvent } from '../../stores/calendarStore'

export interface MonthGroup {
  key: string
  label: string
  items: CalendarEvent[]
}

export function groupEventsByMonth(items: CalendarEvent[]): MonthGroup[] {
  const groups: MonthGroup[] = []
  const byKey: Record<string, MonthGroup> = {}
  for (const item of items) {
    const monthKey = item.date.slice(0, 7)
    let group = byKey[monthKey]
    if (!group) {
      const [y, m] = monthKey.split('-').map(Number)
      const d = new Date(y || new Date().getFullYear(), (m || 1) - 1, 1)
      const label = isNaN(d.getTime())
        ? monthKey
        : d.toLocaleDateString(undefined, { month: 'long', year: 'numeric' })
      group = { key: monthKey, label, items: [] }
      byKey[monthKey] = group
      groups.push(group)
    }
    group.items.push(item)
  }
  return groups
}
