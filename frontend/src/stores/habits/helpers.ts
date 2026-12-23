/**
 * @fileoverview Pure date, schedule, and normalization helpers for the Habits/Routines store.
 */

import {
  ALL_WEEK_DAYS,
  VALID_HABIT_COLORS,
  type HabitColor,
  type HabitItem
} from './types'

export function getTodayDateKey(date = new Date()): string {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

export function getYesterdayDateKey(): string {
  const dt = new Date()
  dt.setDate(dt.getDate() - 1)
  return getTodayDateKey(dt)
}

/**
 * Returns the last 7 calendar date keys in chronological order ending with today.
 */
export function getLast7DayKeys(refDate = new Date()): string[] {
  const keys: string[] = []
  for (let offset = 6; offset >= 0; offset--) {
    const dt = new Date(refDate)
    dt.setDate(dt.getDate() - offset)
    keys.push(getTodayDateKey(dt))
  }
  return keys
}

export function normalizeCompletedDates(
  dates: unknown,
  lastCompletedDate: string
): string[] {
  const set = new Set<string>()
  if (Array.isArray(dates)) {
    for (const d of dates) {
      if (typeof d === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(d)) {
        set.add(d)
      }
    }
  }
  if (
    typeof lastCompletedDate === 'string' &&
    /^\d{4}-\d{2}-\d{2}$/.test(lastCompletedDate)
  ) {
    set.add(lastCompletedDate)
  }
  return Array.from(set).sort()
}

export function normalizeActiveDays(days: unknown): number[] {
  if (!Array.isArray(days)) return [...ALL_WEEK_DAYS]
  const filtered = Array.from(
    new Set(
      days.filter((d): d is number => typeof d === 'number' && d >= 0 && d <= 6)
    )
  ).sort((a, b) => a - b)
  return filtered.length > 0 ? filtered : [...ALL_WEEK_DAYS]
}

export function isHabitScheduledOnDate(
  habit: HabitItem,
  date = new Date()
): boolean {
  const days =
    Array.isArray(habit.activeDays) && habit.activeDays.length > 0
      ? habit.activeDays
      : ALL_WEEK_DAYS
  return days.includes(date.getDay())
}

export function getHabitTodayCount(
  habit: HabitItem,
  today = getTodayDateKey()
): number {
  if (habit.lastCompletedDate === today) {
    return Math.max(habit.targetCount || 1, habit.todayCount || 1)
  }
  return habit.lastCountDate === today ? Math.max(0, habit.todayCount || 0) : 0
}

export function normalizeHabit(raw: Partial<HabitItem>): HabitItem {
  const lastCompletedDate =
    typeof raw.lastCompletedDate === 'string' ? raw.lastCompletedDate : ''
  const completedDates = normalizeCompletedDates(
    raw.completedDates,
    lastCompletedDate
  )
  const effectiveLast =
    completedDates.length > 0
      ? completedDates[completedDates.length - 1]
      : lastCompletedDate
  const streak = typeof raw.streak === 'number' && raw.streak >= 0 ? raw.streak : 0
  const bestStreak = Math.max(
    typeof raw.bestStreak === 'number' ? raw.bestStreak : 0,
    streak
  )
  const targetCount =
    typeof raw.targetCount === 'number' && raw.targetCount >= 1
      ? Math.min(99, Math.round(raw.targetCount))
      : 1
  const today = getTodayDateKey()
  const lastCountDate =
    typeof raw.lastCountDate === 'string' ? raw.lastCountDate : ''
  const todayCount =
    lastCountDate === today && typeof raw.todayCount === 'number'
      ? Math.max(0, raw.todayCount)
      : effectiveLast === today
        ? targetCount
        : 0
  const color: HabitColor =
    typeof raw.color === 'string' && VALID_HABIT_COLORS.has(raw.color as HabitColor)
      ? (raw.color as HabitColor)
      : 'indigo'
  const reminderTime =
    typeof raw.reminderTime === 'string' &&
    /^\d{2}:\d{2}$/.test(raw.reminderTime)
      ? raw.reminderTime
      : undefined
  return {
    id:
      typeof raw.id === 'string' && raw.id
        ? raw.id
        : `habit-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
    title: typeof raw.title === 'string' ? raw.title : '',
    reminderMinutes:
      typeof raw.reminderMinutes === 'number' && raw.reminderMinutes >= 0
        ? Math.round(raw.reminderMinutes)
        : 0,
    reminderTime,
    targetCount,
    todayCount,
    lastCountDate: lastCountDate || (effectiveLast === today ? today : ''),
    activeDays: normalizeActiveDays(raw.activeDays),
    color,
    streak,
    bestStreak,
    lastCompletedDate: effectiveLast,
    completedDates,
    lastRemindedAt:
      typeof raw.lastRemindedAt === 'number' ? raw.lastRemindedAt : 0,
    snoozedUntil:
      typeof raw.snoozedUntil === 'number' ? raw.snoozedUntil : undefined
  }
}

export function createStarterHabits(): HabitItem[] {
  return [
    {
      id: 'habit-hydrate',
      title: 'Drink Water',
      reminderMinutes: 480,
      targetCount: 8,
      todayCount: 0,
      lastCountDate: '',
      activeDays: [...ALL_WEEK_DAYS],
      color: 'blue',
      streak: 0,
      bestStreak: 0,
      lastCompletedDate: '',
      completedDates: [],
      lastRemindedAt: Date.now()
    }
  ]
}
