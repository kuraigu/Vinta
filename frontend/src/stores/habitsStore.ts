/**
 * @fileoverview Routines store persisted in %APPDATA%/FreeMatrix Studios/Vinta/habits.json for backwards compatibility.
 */

import { currentDateKeyStore } from './clockStore'
import { writable, derived, get } from 'svelte/store'
import {
  GetHabitsData,
  SaveHabitsData
} from '../../bindings/Vinta/backend/app.js'
import {
  ALL_WEEK_DAYS,
  VALID_HABIT_COLORS,
  VALID_ROUTINE_CADENCES,
  VALID_ROUTINE_TYPES,
  type HabitColor,
  type HabitItem,
  type HabitOptions,
  type HabitsState,
  type RoutineCadence,
  type RoutineType
} from './habits/types'
import {
  createStarterHabits,
  getPeriodKey,
  getRoutineEntry,
  getTodayDateKey,
  isHabitScheduledOnDate,
  isRoutineCompleteOnDate,
  normalizeActiveDays,
  normalizeHabit,
  normalizeSubtasks,
  recomputeRoutineStreaks
} from './habits/helpers'

export * from './habits/types'
export * from './habits/helpers'

const STORAGE_FALLBACK_KEY = 'vinta_habits_fallback'

export const habitsStore = writable<HabitsState>({
  enabled: false,
  habits: [],
  initialized: false
})

export const habitsProgress = derived(
  [habitsStore, currentDateKeyStore],
  ([$state]) => {
    const now = new Date()
    const today = getTodayDateKey(now)
    const scheduled = $state.habits.filter((h) => isHabitScheduledOnDate(h, now))
    const total = scheduled.length
    const done = scheduled.filter((h) => isRoutineCompleteOnDate(h, today)).length
    return { done, total }
  }
)

let saveTimer: ReturnType<typeof setTimeout> | null = null

function persistHabits(state: HabitsState): void {
  if (!state.initialized) return
  if (saveTimer) clearTimeout(saveTimer)
  saveTimer = setTimeout(() => {
    const payload = JSON.stringify({
      enabled: state.enabled,
      habits: state.habits
    })
    try {
      localStorage.setItem(STORAGE_FALLBACK_KEY, payload)
    } catch {
      // ignore
    }
    if (typeof SaveHabitsData === 'function') {
      void SaveHabitsData(payload).catch(() => {})
    }
  }, 250)
}

/**
 * Loads routines once from habits.json (with localStorage fallback).
 */
export async function initHabitsStore(): Promise<void> {
  if (get(habitsStore).initialized) return

  let raw = ''
  try {
    if (typeof GetHabitsData === 'function') {
      raw = await GetHabitsData()
    }
  } catch {
    // fallback below
  }

  if (!raw || raw === '{}') {
    try {
      raw = localStorage.getItem(STORAGE_FALLBACK_KEY) || ''
    } catch {
      raw = ''
    }
  }

  let enabled = false
  let habits: HabitItem[] = []
  let parsedOk = false
  let hadNonEmptyDisk = false

  if (raw && raw !== '{}') {
    hadNonEmptyDisk = true
    try {
      const parsed = JSON.parse(raw) as {
        enabled?: unknown
        habits?: Partial<HabitItem>[]
      }
      if (parsed.enabled === true) {
        enabled = true
      }
      if (Array.isArray(parsed.habits)) {
        habits = parsed.habits
          .map(normalizeHabit)
          .filter((h) => h.title.trim().length > 0)
      }
      parsedOk = true
    } catch {
      // Fall back to localStorage before giving up
      try {
        const fb = localStorage.getItem(STORAGE_FALLBACK_KEY) || ''
        if (fb && fb !== '{}') {
          const parsed = JSON.parse(fb) as {
            enabled?: unknown
            habits?: Partial<HabitItem>[]
          }
          if (parsed.enabled === true) enabled = true
          if (Array.isArray(parsed.habits)) {
            habits = parsed.habits
              .map(normalizeHabit)
              .filter((h) => h.title.trim().length > 0)
          }
          parsedOk = true
        }
      } catch {
        // Leave parsedOk false so corrupt disk file is not clobbered
      }
    }
  }

  if (habits.length === 0) {
    habits = createStarterHabits()
  }

  const nextState: HabitsState = { enabled, habits, initialized: true }
  habitsStore.set(nextState)
  if (!hadNonEmptyDisk || parsedOk) {
    persistHabits(nextState)
  }
}

/**
 * Enables or disables daily routine reminders globally.
 */
export function setHabitsEnabled(enabled: boolean): void {
  const now = Date.now()
  updateAndPersist((prev) => ({
    ...prev,
    enabled,
    habits: enabled
      ? prev.habits.map((h) => ({ ...h, lastRemindedAt: now }))
      : prev.habits
  }))
}

function updateAndPersist(updater: (prev: HabitsState) => HabitsState): void {
  habitsStore.update((prev) => {
    const next = updater(prev)
    persistHabits(next)
    return next
  })
}

export function addHabit(
  title: string,
  reminderOrOptions: number | HabitOptions = 0
): void {
  const trimmed = title.trim()
  if (!trimmed) return
  const opts: HabitOptions =
    typeof reminderOrOptions === 'number'
      ? { reminderMinutes: reminderOrOptions }
      : reminderOrOptions
  const type: RoutineType =
    opts.type && VALID_ROUTINE_TYPES.has(opts.type) ? opts.type : 'counter'
  const cadence: RoutineCadence =
    type === 'value'
      ? 'daily'
      : opts.cadence && VALID_ROUTINE_CADENCES.has(opts.cadence)
        ? opts.cadence
        : 'daily'
  const reminderMinutes =
    typeof opts.reminderMinutes === 'number' && opts.reminderMinutes > 0
      ? Math.round(opts.reminderMinutes)
      : 0
  const reminderTime =
    typeof opts.reminderTime === 'string' &&
    /^\d{2}:\d{2}$/.test(opts.reminderTime)
      ? opts.reminderTime
      : undefined
  const targetCount =
    typeof opts.targetCount === 'number' && opts.targetCount >= 1
      ? Math.min(99, Math.round(opts.targetCount))
      : 1
  const activeDays = normalizeActiveDays(opts.activeDays)
  const color: HabitColor =
    opts.color && VALID_HABIT_COLORS.has(opts.color) ? opts.color : 'indigo'
  const subtasks =
    type === 'checklist' ? normalizeSubtasks(opts.subtasks) : undefined
  const unit =
    type === 'value' && opts.unit?.trim()
      ? opts.unit.trim().slice(0, 16)
      : undefined

  updateAndPersist((prev) => ({
    ...prev,
    habits: [
      ...prev.habits,
      {
        id: `habit-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
        title: trimmed,
        type,
        cadence,
        subtasks,
        unit,
        entries: {},
        reminderMinutes: reminderTime ? 0 : reminderMinutes,
        reminderTime,
        targetCount,
        todayCount: 0,
        lastCountDate: '',
        activeDays,
        color,
        streak: 0,
        bestStreak: 0,
        lastCompletedDate: '',
        completedDates: [],
        lastRemindedAt: reminderMinutes > 0 ? Date.now() : 0
      }
    ]
  }))
}

/**
 * Updates an existing routine's title, type, cadence, subtasks, unit, schedule, target count, color, or reminder.
 */
export function updateHabit(
  id: string,
  patch: { title?: string } & HabitOptions
): void {
  updateAndPersist((prev) => ({
    ...prev,
    habits: prev.habits.map((h) => {
      if (h.id !== id) return h
      const nextTitle =
        typeof patch.title === 'string' ? patch.title.trim() : h.title
      if (!nextTitle) return h
      const nextType: RoutineType =
        patch.type && VALID_ROUTINE_TYPES.has(patch.type) ? patch.type : h.type
      const nextCadence: RoutineCadence =
        nextType === 'value'
          ? 'daily'
          : patch.cadence && VALID_ROUTINE_CADENCES.has(patch.cadence)
            ? patch.cadence
            : h.cadence
      const nextSubtasks =
        nextType === 'checklist'
          ? patch.subtasks !== undefined
            ? normalizeSubtasks(patch.subtasks)
            : h.subtasks ?? []
          : undefined
      const nextUnit =
        nextType === 'value'
          ? patch.unit !== undefined
            ? patch.unit.trim().slice(0, 16) || undefined
            : h.unit
          : undefined
      const nextTime =
        patch.reminderTime !== undefined
          ? /^\d{2}:\d{2}$/.test(patch.reminderTime || '')
            ? patch.reminderTime
            : undefined
          : h.reminderTime
      const nextReminder =
        typeof patch.reminderMinutes === 'number'
          ? nextTime
            ? 0
            : Math.max(0, Math.round(patch.reminderMinutes))
          : nextTime
            ? 0
            : h.reminderMinutes
      const nextTarget =
        typeof patch.targetCount === 'number' && patch.targetCount >= 1
          ? Math.min(99, Math.round(patch.targetCount))
          : h.targetCount
      const nextDays =
        patch.activeDays !== undefined
          ? normalizeActiveDays(patch.activeDays)
          : h.activeDays ?? [...ALL_WEEK_DAYS]
      const nextColor =
        patch.color && VALID_HABIT_COLORS.has(patch.color)
          ? patch.color
          : h.color
      return recomputeRoutineStreaks({
        ...h,
        title: nextTitle,
        type: nextType,
        cadence: nextCadence,
        subtasks: nextSubtasks,
        unit: nextUnit,
        reminderMinutes: nextReminder,
        reminderTime: nextTime,
        targetCount: nextTarget,
        activeDays: nextDays,
        color: nextColor,
        lastRemindedAt:
          nextReminder > 0 && h.reminderMinutes === 0
            ? Date.now()
            : h.lastRemindedAt,
        snoozedUntil:
          nextReminder <= 0 && !nextTime ? undefined : h.snoozedUntil
      })
    })
  }))
}

export function deleteHabit(id: string): void {
  updateAndPersist((prev) => ({
    ...prev,
    habits: prev.habits.filter((h) => h.id !== id)
  }))
}

/**
 * Restores a previously deleted routine (used by the undo banner).
 */
export function restoreHabit(habit: HabitItem, index = -1): void {
  updateAndPersist((prev) => {
    if (prev.habits.some((h) => h.id === habit.id)) return prev
    const next = [...prev.habits]
    const normalized = normalizeHabit(habit)
    if (index >= 0 && index <= next.length) {
      next.splice(index, 0, normalized)
    } else {
      next.push(normalized)
    }
    return { ...prev, habits: next }
  })
}

/**
 * Snoozes a routine's reminder for the specified number of minutes (default 15m).
 */
export function snoozeHabitReminder(id: string, minutes = 15): void {
  const until = Date.now() + minutes * 60 * 1000
  updateAndPersist((prev) => ({
    ...prev,
    habits: prev.habits.map((h) =>
      h.id === id ? { ...h, snoozedUntil: until, lastRemindedAt: Date.now() } : h
    )
  }))
}

/**
 * Toggles a single checklist subtask for the given date (or active week if weekly cadence).
 */
export function toggleChecklistSubtask(
  id: string,
  subtaskId: string,
  dateKey = getTodayDateKey()
): void {
  updateAndPersist((prev) => ({
    ...prev,
    habits: prev.habits.map((h) => {
      if (h.id !== id || h.type !== 'checklist') return h
      const pKey = getPeriodKey(dateKey, h.cadence)
      const existing = h.entries?.[pKey] ?? {}
      const checkedSet = new Set(existing.checkedIds ?? [])
      if (checkedSet.has(subtaskId)) {
        checkedSet.delete(subtaskId)
      } else {
        checkedSet.add(subtaskId)
      }
      const subs = h.subtasks ?? []
      const checkedIds = Array.from(checkedSet)
      const completed =
        subs.length > 0 && subs.every((s) => checkedSet.has(s.id))
      const nextEntries = {
        ...h.entries,
        [pKey]: { checkedIds, completed }
      }
      return recomputeRoutineStreaks({
        ...h,
        entries: nextEntries,
        snoozedUntil: completed ? undefined : h.snoozedUntil
      })
    })
  }))
}

/**
 * Increments or decrements a counter routine for the given date (or active week if weekly cadence).
 */
export function stepCounterRoutine(
  id: string,
  delta: number,
  dateKey = getTodayDateKey()
): void {
  updateAndPersist((prev) => ({
    ...prev,
    habits: prev.habits.map((h) => {
      if (h.id !== id || h.type !== 'counter') return h
      const pKey = getPeriodKey(dateKey, h.cadence)
      const target = Math.max(1, h.targetCount || 1)
      const prevCount = getRoutineEntry(h, dateKey).count ?? 0
      const nextCount = Math.max(0, Math.min(999, prevCount + delta))
      const completed = nextCount >= target
      const nextEntries = { ...h.entries }
      if (nextCount === 0) {
        delete nextEntries[pKey]
      } else {
        nextEntries[pKey] = { count: nextCount, completed }
      }
      return recomputeRoutineStreaks({
        ...h,
        entries: nextEntries,
        snoozedUntil: completed ? undefined : h.snoozedUntil
      })
    })
  }))
}

/**
 * Sets or clears a numeric value log entry for the given date.
 */
export function setValueLogEntry(
  id: string,
  value: number | null,
  dateKey = getTodayDateKey()
): void {
  updateAndPersist((prev) => ({
    ...prev,
    habits: prev.habits.map((h) => {
      if (h.id !== id || h.type !== 'value') return h
      const pKey = getPeriodKey(dateKey, 'daily')
      const nextEntries = { ...h.entries }
      if (value === null || !Number.isFinite(value)) {
        delete nextEntries[pKey]
      } else {
        nextEntries[pKey] = { value, completed: true }
      }
      return recomputeRoutineStreaks({
        ...h,
        entries: nextEntries,
        snoozedUntil: value !== null ? undefined : h.snoozedUntil
      })
    })
  }))
}

/**
 * Toggles or advances a routine for the given date (defaults to today).
 */
export function toggleHabitToday(
  id: string,
  dateKey = getTodayDateKey()
): void {
  const item = get(habitsStore).habits.find((h) => h.id === id)
  if (!item) return

  if (item.type === 'value') return

  if (item.type === 'checklist') {
    const subs = item.subtasks ?? []
    const pKey = getPeriodKey(dateKey, item.cadence)
    const isDone = isRoutineCompleteOnDate(item, dateKey)
    updateAndPersist((prev) => ({
      ...prev,
      habits: prev.habits.map((h) => {
        if (h.id !== id) return h
        const nextEntries = { ...h.entries }
        if (isDone) {
          delete nextEntries[pKey]
        } else {
          nextEntries[pKey] = {
            checkedIds: subs.map((s) => s.id),
            completed: true
          }
        }
        return recomputeRoutineStreaks({
          ...h,
          entries: nextEntries,
          snoozedUntil: !isDone ? undefined : h.snoozedUntil
        })
      })
    }))
    return
  }

  const isDone = isRoutineCompleteOnDate(item, dateKey)
  if (isDone) {
    stepCounterRoutine(id, -(getRoutineEntry(item, dateKey).count ?? 1), dateKey)
  } else {
    stepCounterRoutine(id, 1, dateKey)
  }
}

/**
 * Checks due routine reminders piggybacking on the existing 60-second clock ticker.
 */
export function collectDueHabitReminders(now = Date.now()): HabitItem[] {
  const state = get(habitsStore)
  if (!state.initialized || !state.enabled) return []
  const nowDate = new Date(now)
  const today = getTodayDateKey(nowDate)
  const currentHHMM = `${String(nowDate.getHours()).padStart(2, '0')}:${String(
    nowDate.getMinutes()
  ).padStart(2, '0')}`
  const due: HabitItem[] = []

  for (const h of state.habits) {
    if (!isHabitScheduledOnDate(h, nowDate)) continue
    if (isRoutineCompleteOnDate(h, today)) continue
    if (h.snoozedUntil && now < h.snoozedUntil) continue

    if (h.reminderTime && /^\d{2}:\d{2}$/.test(h.reminderTime)) {
      const lastRemindedDay = h.lastRemindedAt
        ? getTodayDateKey(new Date(h.lastRemindedAt))
        : ''
      if (lastRemindedDay !== today && currentHHMM >= h.reminderTime) {
        due.push(h)
      }
      continue
    }

    if (h.reminderMinutes <= 0) continue
    const intervalMs = h.reminderMinutes * 60 * 1000
    if (now - (h.lastRemindedAt || 0) >= intervalMs) {
      due.push(h)
    }
  }

  if (due.length > 0) {
    const dueIds = new Set(due.map((d) => d.id))
    updateAndPersist((prev) => ({
      ...prev,
      habits: prev.habits.map((h) =>
        dueIds.has(h.id) ? { ...h, lastRemindedAt: now } : h
      )
    }))
  }

  return due
}
