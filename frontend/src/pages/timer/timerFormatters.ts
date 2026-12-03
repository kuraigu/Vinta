/**
 * @fileoverview Pure time and alarm formatting utilities for TimerPage.
 */

import type { AlarmItem } from '../../store'

export const DAY_SHORT = ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa']

export function formatDigitalTime(totalSecs: number): string {
  const s = Math.max(0, totalSecs)
  const hrs = Math.floor(s / 3600)
  const mins = Math.floor((s % 3600) / 60)
  const secs = s % 60

  if (hrs > 0) {
    return `${hrs.toString().padStart(2, '0')}:${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
  }
  return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`
}

export function formatStopwatchDigits(totalMs: number): {
  main: string
  frac: string
} {
  const ms = Math.max(0, totalMs)
  const totalSecs = Math.floor(ms / 1000)
  const mins = Math.floor(totalSecs / 60)
  const secs = totalSecs % 60
  const hundredths = Math.floor((ms % 1000) / 10)

  return {
    main: `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`,
    frac: `.${hundredths.toString().padStart(2, '0')}`
  }
}

export function formatAlarmDisplayTime(
  timeStr: string,
  use24H: boolean
): string {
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

export function formatTriggeredTime(
  timestamp: number,
  use24H: boolean
): string {
  const d = new Date(timestamp)
  const h24 = d.getHours()
  const m = d.getMinutes().toString().padStart(2, '0')
  if (use24H) {
    return `${h24.toString().padStart(2, '0')}:${m}`
  }
  const h12 = h24 % 12 || 12
  const ampm = h24 >= 12 ? 'PM' : 'AM'
  return `${h12}:${m} ${ampm}`
}

export function formatAlarmRepeatBadge(
  alarm: AlarmItem,
  t: (key: string) => string
): string {
  if (alarm.repeat === 'once') return t('timer.once')
  if (alarm.repeat === 'daily') return t('timer.every_day')
  if (alarm.repeat === 'weekdays') return t('timer.weekdays')
  if (!alarm.days || alarm.days.length === 0) return t('timer.custom')
  if (alarm.days.length === 7) return t('timer.every_day')
  return alarm.days.map((d) => DAY_SHORT[d]).join(', ')
}
