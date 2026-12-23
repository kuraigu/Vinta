/**
 * @fileoverview Shared types and constants for the Habits/Routines store.
 */

export type HabitColor =
  | 'emerald'
  | 'blue'
  | 'indigo'
  | 'purple'
  | 'amber'
  | 'rose'

export const ALL_WEEK_DAYS: readonly number[] = [0, 1, 2, 3, 4, 5, 6]

export const VALID_HABIT_COLORS = new Set<HabitColor>([
  'emerald',
  'blue',
  'indigo',
  'purple',
  'amber',
  'rose'
])

export interface HabitItem {
  id: string
  title: string
  reminderMinutes: number
  reminderTime?: string
  targetCount: number
  todayCount: number
  lastCountDate: string
  activeDays: number[]
  color: HabitColor
  streak: number
  bestStreak: number
  lastCompletedDate: string
  completedDates: string[]
  lastRemindedAt: number
  snoozedUntil?: number
}

export interface HabitOptions {
  reminderMinutes?: number
  reminderTime?: string
  targetCount?: number
  activeDays?: number[]
  color?: HabitColor
}

export interface HabitsState {
  enabled: boolean
  habits: HabitItem[]
  initialized: boolean
}
