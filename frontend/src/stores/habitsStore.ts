/**
 * @fileoverview Daily habits and micro-routine reminders store persisted in %APPDATA%/FreeMatrix Studios/Vinta/habits.json.
 */

import { writable, derived, get } from 'svelte/store'
import {
  GetHabitsData,
  SaveHabitsData
} from '../../bindings/Vinta/backend/app.js'
import {
  ALL_WEEK_DAYS,
  VALID_HABIT_COLORS,
  type HabitColor,
  type HabitItem,
  type HabitOptions,
  type HabitsState
} from './habits/types'
import {
  createStarterHabits,
  getHabitTodayCount,
  getTodayDateKey,
  getYesterdayDateKey,
  isHabitScheduledOnDate,
  normalizeActiveDays,
  normalizeCompletedDates,
  normalizeHabit
} from './habits/helpers'

export * from './habits/types'
export * from './habits/helpers'

const STORAGE_FALLBACK_KEY = 'vinta_habits_fallback'

export const habitsStore = writable<HabitsState>({
  enabled: false,
  habits: [],
  initialized: false
})

export const habitsProgress = derived(habitsStore, ($state) => {
  const now = new Date()
  const today = getTodayDateKey(now)
  const scheduled = $state.habits.filter((h) => isHabitScheduledOnDate(h, now))
  const total = scheduled.length
  const done = scheduled.filter((h) => h.lastCompletedDate === today).length
  return { done, total }
})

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
 * Loads habits once from habits.json (with localStorage fallback).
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
  if (raw && raw !== '{}') {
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
    } catch {
      // ignore
    }
  }

  if (habits.length === 0) {
    habits = createStarterHabits()
  }

  const nextState: HabitsState = { enabled, habits, initialized: true }
  habitsStore.set(nextState)
  persistHabits(nextState)
}

/**
 * Enables or disables daily habit reminders globally.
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
  updateAndPersist((prev) => ({
    ...prev,
    habits: [
      ...prev.habits,
      {
        id: `habit-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
        title: trimmed,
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
 * Updates an existing habit's title, schedule, target count, color, or reminder.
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
      return {
        ...h,
        title: nextTitle,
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
      }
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
 * Restores a previously deleted habit (used by the undo banner).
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
 * Snoozes a habit's reminder for the specified number of minutes (default 15m).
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

export function toggleHabitToday(id: string): void {
  const today = getTodayDateKey()
  const yesterday = getYesterdayDateKey()
  updateAndPersist((prev) => ({
    ...prev,
    habits: prev.habits.map((h) => {
      if (h.id !== id) return h
      const target = Math.max(1, h.targetCount || 1)
      const existingDates = normalizeCompletedDates(
        h.completedDates,
        h.lastCompletedDate
      )
      if (h.lastCompletedDate === today) {
        const nextDates = existingDates.filter((d) => d !== today)
        const prevDate =
          nextDates.length > 0 ? nextDates[nextDates.length - 1] : ''
        return {
          ...h,
          todayCount: 0,
          lastCountDate: today,
          completedDates: nextDates,
          lastCompletedDate: prevDate,
          streak: Math.max(0, h.streak - 1)
        }
      }
      const prevCount = getHabitTodayCount(h, today)
      const nextCount = prevCount + 1
      if (nextCount < target) {
        return {
          ...h,
          todayCount: nextCount,
          lastCountDate: today
        }
      }
      const nextDates = normalizeCompletedDates([...existingDates, today], today)
      const nextStreak =
        h.lastCompletedDate === yesterday ? h.streak + 1 : 1
      const nextBest = Math.max(h.bestStreak || 0, nextStreak)
      return {
        ...h,
        todayCount: target,
        lastCountDate: today,
        completedDates: nextDates,
        lastCompletedDate: today,
        streak: nextStreak,
        bestStreak: nextBest,
        snoozedUntil: undefined
      }
    })
  }))
}

/**
 * Checks due habit reminders piggybacking on the existing 60-second clock ticker.
 * Returns habit titles whose reminder interval or daily scheduled time has elapsed.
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
    if (h.lastCompletedDate === today) continue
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
