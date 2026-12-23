/**
 * @fileoverview Pure formatting and recurrence helpers for scheduled alarms.
 */

import type { AlarmRepeat } from './types'

/**
 * Formats a 24-hour HH:MM time string according to user 12-hour or 24-hour preference.
 *
 * @param timeStr Stored HH:MM string.
 * @param use24H Whether 24-hour format is preferred.
 * @returns Formatted time string.
 */
export function formatTimeBySetting(timeStr: string, use24H: boolean): string {
  if (!timeStr) return ''
  const [hStr, mStr] = timeStr.split(':')
  const h24 = parseInt(hStr, 10) || 0
  const m = (mStr || '00').padStart(2, '0')

  if (use24H) {
    return `${h24.toString().padStart(2, '0')}:${m}`
  }

  const h12 = h24 % 12 || 12
  const ampm = h24 >= 12 ? 'PM' : 'AM'
  return `${h12}:${m} ${ampm}`
}

/**
 * Returns human-readable repetition description for an alarm reminder.
 *
 * @param repeat Recurrence rule.
 * @param days Active day numbers.
 * @returns Human-readable recurrence string.
 */
export function formatAlarmRepeatDescription(
  repeat: AlarmRepeat,
  days: number[] = []
): string {
  if (repeat === 'once') return 'One-time reminder'
  if (repeat === 'daily') return 'Every day'
  if (repeat === 'weekdays') return 'Mon - Fri'
  if (!days || days.length === 0) return 'Custom days'
  if (days.length === 7) return 'Every day'
  const names = ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa']
  return days.map((d) => names[d]).join(', ')
}
