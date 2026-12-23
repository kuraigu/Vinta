/**
 * @fileoverview Shared types and constants for the Routines store (persisted under habits.json for backwards compatibility).
 */

export type HabitColor =
  | 'emerald'
  | 'blue'
  | 'indigo'
  | 'purple'
  | 'amber'
  | 'rose'

export type RoutineType = 'checklist' | 'counter' | 'value'

export type RoutineCadence = 'daily' | 'weekly'

export interface ChecklistSubtask {
  id: string
  label: string
}

export interface RoutineEntry {
  checkedIds?: string[]
  count?: number
  value?: number
  completed?: boolean
}

export type RoutineDayState =
  | 'done'
  | 'partial'
  | 'missed'
  | 'unscheduled'
  | 'future'
  | 'value'

export interface RoutineMonthCell {
  dateKey: string
  day: number
  state: RoutineDayState
  value?: number
  isToday: boolean
}

export interface RoutineValuePoint {
  dateKey: string
  value: number
}

export interface RoutineStats {
  completionRate: number
  currentStreak: number
  bestStreak: number
  total7d: number
  total30d: number
  latestValue: number | null
  avgValue: number | null
  minValue: number | null
  maxValue: number | null
  valueSeries: RoutineValuePoint[]
}

export const ALL_WEEK_DAYS: readonly number[] = [0, 1, 2, 3, 4, 5, 6]

export const VALID_HABIT_COLORS = new Set<HabitColor>([
  'emerald',
  'blue',
  'indigo',
  'purple',
  'amber',
  'rose'
])

export const VALID_ROUTINE_TYPES = new Set<RoutineType>([
  'checklist',
  'counter',
  'value'
])

export const VALID_ROUTINE_CADENCES = new Set<RoutineCadence>([
  'daily',
  'weekly'
])

export interface HabitItem {
  id: string
  title: string
  type: RoutineType
  cadence: RoutineCadence
  subtasks?: ChecklistSubtask[]
  unit?: string
  entries: Record<string, RoutineEntry>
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
  type?: RoutineType
  cadence?: RoutineCadence
  subtasks?: ChecklistSubtask[]
  unit?: string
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
