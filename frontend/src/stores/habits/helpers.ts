/**
 * @fileoverview Pure date, schedule, migration, and stats helpers for the Routines store.
 */

import {
  ALL_WEEK_DAYS,
  VALID_HABIT_COLORS,
  VALID_ROUTINE_CADENCES,
  VALID_ROUTINE_TYPES,
  type ChecklistSubtask,
  type HabitColor,
  type HabitItem,
  type RoutineCadence,
  type RoutineDayState,
  type RoutineEntry,
  type RoutineMonthCell,
  type RoutineStats,
  type RoutineType,
  type RoutineValuePoint
} from './types'

const DATE_KEY_RE = /^\d{4}-\d{2}-\d{2}$/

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

export function parseDateKey(dateKey: string): Date {
  if (!DATE_KEY_RE.test(dateKey)) return new Date()
  const [y, m, d] = dateKey.split('-').map(Number)
  return new Date(y, m - 1, d)
}

/**
 * Returns the period storage key for a given date: YYYY-MM-DD for daily, or ISO Monday YYYY-MM-DD for weekly.
 */
export function getPeriodKey(
  dateKey: string,
  cadence: RoutineCadence = 'daily'
): string {
  if (cadence !== 'weekly') return dateKey
  const dt = parseDateKey(dateKey)
  const day = dt.getDay()
  const diffToMonday = day === 0 ? -6 : 1 - day
  dt.setDate(dt.getDate() + diffToMonday)
  return getTodayDateKey(dt)
}

/**
 * Returns the last 7 calendar date keys in chronological order ending with refDate.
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
      if (typeof d === 'string' && DATE_KEY_RE.test(d)) {
        set.add(d)
      }
    }
  }
  if (typeof lastCompletedDate === 'string' && DATE_KEY_RE.test(lastCompletedDate)) {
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

export function normalizeSubtasks(raw: unknown): ChecklistSubtask[] {
  if (!Array.isArray(raw)) return []
  const out: ChecklistSubtask[] = []
  const seen = new Set<string>()
  for (const item of raw) {
    if (!item || typeof item !== 'object') continue
    const rec = item as Partial<ChecklistSubtask>
    const label = typeof rec.label === 'string' ? rec.label.trim() : ''
    if (!label) continue
    const id =
      typeof rec.id === 'string' && rec.id && !seen.has(rec.id)
        ? rec.id
        : `sub-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
    seen.add(id)
    out.push({ id, label })
  }
  return out
}

export function isHabitScheduledOnDate(
  habit: HabitItem,
  date = new Date()
): boolean {
  if (habit.cadence === 'weekly') return true
  const days =
    Array.isArray(habit.activeDays) && habit.activeDays.length > 0
      ? habit.activeDays
      : ALL_WEEK_DAYS
  return days.includes(date.getDay())
}

export function getRoutineEntry(
  habit: HabitItem,
  dateKey = getTodayDateKey()
): RoutineEntry {
  const key = getPeriodKey(dateKey, habit.cadence || 'daily')
  return habit.entries?.[key] ?? {}
}

export function getHabitTodayCount(
  habit: HabitItem,
  dateKey = getTodayDateKey()
): number {
  const entry = getRoutineEntry(habit, dateKey)
  if (habit.type === 'checklist') {
    const validIds = new Set((habit.subtasks ?? []).map((s) => s.id))
    if (validIds.size === 0) return entry.completed ? 1 : 0
    return (entry.checkedIds ?? []).filter((id) => validIds.has(id)).length
  }
  if (habit.type === 'value') {
    return typeof entry.value === 'number' && Number.isFinite(entry.value)
      ? 1
      : 0
  }
  if (typeof entry.count === 'number' && entry.count >= 0) {
    return entry.count
  }
  if (habit.lastCompletedDate === dateKey) {
    return Math.max(habit.targetCount || 1, habit.todayCount || 1)
  }
  return habit.lastCountDate === dateKey ? Math.max(0, habit.todayCount || 0) : 0
}

export function isRoutineCompleteOnDate(
  habit: HabitItem,
  dateKey = getTodayDateKey()
): boolean {
  const entry = getRoutineEntry(habit, dateKey)
  if (habit.type === 'checklist') {
    const subs = habit.subtasks ?? []
    if (subs.length === 0) return Boolean(entry.completed)
    const checked = new Set(entry.checkedIds ?? [])
    return subs.every((s) => checked.has(s.id))
  }
  if (habit.type === 'value') {
    return typeof entry.value === 'number' && Number.isFinite(entry.value)
  }
  const target = Math.max(1, habit.targetCount || 1)
  return (entry.count ?? 0) >= target || Boolean(entry.completed)
}

export function isRoutinePartialOnDate(
  habit: HabitItem,
  dateKey = getTodayDateKey()
): boolean {
  if (isRoutineCompleteOnDate(habit, dateKey)) return false
  if (habit.type === 'value') return false
  return getHabitTodayCount(habit, dateKey) > 0
}

/**
 * Recomputes legacy mirror fields (completedDates, lastCompletedDate, streak, bestStreak, todayCount) from entries.
 */
export function recomputeRoutineStreaks(
  habit: HabitItem,
  refDate = new Date()
): HabitItem {
  const today = getTodayDateKey(refDate)
  const completedSet = new Set<string>()
  const cadence = habit.cadence || 'daily'

  for (const key of Object.keys(habit.entries || {})) {
    if (!DATE_KEY_RE.test(key)) continue
    if (isRoutineCompleteOnDate(habit, key)) {
      completedSet.add(key)
    }
  }

  const completedDates = Array.from(completedSet).sort()
  const lastCompletedDate =
    completedDates.length > 0 ? completedDates[completedDates.length - 1] : ''

  let currentStreak = 0
  let bestStreak = 0

  if (cadence === 'weekly') {
    const thisWeekKey = getPeriodKey(today, 'weekly')
    const prevWeekDt = parseDateKey(thisWeekKey)
    prevWeekDt.setDate(prevWeekDt.getDate() - 7)
    const prevWeekKey = getTodayDateKey(prevWeekDt)

    if (completedSet.has(thisWeekKey) || completedSet.has(prevWeekKey)) {
      const cursor = parseDateKey(
        completedSet.has(thisWeekKey) ? thisWeekKey : prevWeekKey
      )
      while (completedSet.has(getTodayDateKey(cursor))) {
        currentStreak++
        cursor.setDate(cursor.getDate() - 7)
      }
    }

    let run = 0
    let prevMs = -Infinity
    for (const key of completedDates) {
      const ms = parseDateKey(key).getTime()
      const diffDays = Math.round((ms - prevMs) / 86400000)
      run = diffDays === 7 ? run + 1 : 1
      if (run > bestStreak) bestStreak = run
      prevMs = ms
    }
  } else {
    const cursor = new Date(
      refDate.getFullYear(),
      refDate.getMonth(),
      refDate.getDate()
    )
    if (!completedSet.has(getTodayDateKey(cursor))) {
      cursor.setDate(cursor.getDate() - 1)
    }
    while (completedSet.has(getTodayDateKey(cursor))) {
      currentStreak++
      cursor.setDate(cursor.getDate() - 1)
    }

    let run = 0
    let prevMs = -Infinity
    for (const key of completedDates) {
      const ms = parseDateKey(key).getTime()
      const diffDays = Math.round((ms - prevMs) / 86400000)
      run = diffDays === 1 ? run + 1 : 1
      if (run > bestStreak) bestStreak = run
      prevMs = ms
    }
  }

  bestStreak = Math.max(bestStreak, currentStreak, habit.bestStreak || 0)
  const todayCount = getHabitTodayCount(habit, today)

  return {
    ...habit,
    entries: { ...habit.entries },
    completedDates,
    lastCompletedDate,
    streak: currentStreak,
    bestStreak,
    todayCount,
    lastCountDate: todayCount > 0 ? today : habit.lastCountDate
  }
}

export function normalizeHabit(raw: Partial<HabitItem>): HabitItem {
  const type: RoutineType =
    typeof raw.type === 'string' && VALID_ROUTINE_TYPES.has(raw.type as RoutineType)
      ? (raw.type as RoutineType)
      : 'counter'
  const cadence: RoutineCadence =
    type === 'value'
      ? 'daily'
      : typeof raw.cadence === 'string' &&
          VALID_ROUTINE_CADENCES.has(raw.cadence as RoutineCadence)
        ? (raw.cadence as RoutineCadence)
        : 'daily'
  const targetCount =
    typeof raw.targetCount === 'number' && raw.targetCount >= 1
      ? Math.min(99, Math.round(raw.targetCount))
      : 1
  const lastCompletedDate =
    typeof raw.lastCompletedDate === 'string' ? raw.lastCompletedDate : ''
  const completedDates = normalizeCompletedDates(
    raw.completedDates,
    lastCompletedDate
  )
  const today = getTodayDateKey()
  const lastCountDate =
    typeof raw.lastCountDate === 'string' ? raw.lastCountDate : ''
  const rawTodayCount =
    lastCountDate === today && typeof raw.todayCount === 'number'
      ? Math.max(0, raw.todayCount)
      : 0

  const entries: Record<string, RoutineEntry> = {}
  if (raw.entries && typeof raw.entries === 'object') {
    for (const [key, val] of Object.entries(raw.entries)) {
      if (!DATE_KEY_RE.test(key) || !val || typeof val !== 'object') continue
      const entry: RoutineEntry = {}
      if (Array.isArray(val.checkedIds)) {
        entry.checkedIds = Array.from(
          new Set(val.checkedIds.filter((s): s is string => typeof s === 'string'))
        )
      }
      if (typeof val.count === 'number' && Number.isFinite(val.count)) {
        entry.count = Math.max(0, Math.round(val.count))
      }
      if (typeof val.value === 'number' && Number.isFinite(val.value)) {
        entry.value = val.value
      }
      if (typeof val.completed === 'boolean') {
        entry.completed = val.completed
      }
      entries[key] = entry
    }
  }

  // Migrate legacy completedDates & todayCount into entries
  for (const dateKey of completedDates) {
    const pKey = getPeriodKey(dateKey, cadence)
    if (!entries[pKey]) {
      entries[pKey] =
        type === 'counter'
          ? { count: targetCount, completed: true }
          : { completed: true }
    }
  }
  if (lastCountDate && DATE_KEY_RE.test(lastCountDate) && rawTodayCount > 0) {
    const pKey = getPeriodKey(lastCountDate, cadence)
    if (!entries[pKey]) {
      entries[pKey] = {
        count: rawTodayCount,
        completed: rawTodayCount >= targetCount
      }
    }
  }

  const color: HabitColor =
    typeof raw.color === 'string' && VALID_HABIT_COLORS.has(raw.color as HabitColor)
      ? (raw.color as HabitColor)
      : 'indigo'
  const reminderTime =
    typeof raw.reminderTime === 'string' &&
    /^\d{2}:\d{2}$/.test(raw.reminderTime)
      ? raw.reminderTime
      : undefined
  const unit =
    typeof raw.unit === 'string' && raw.unit.trim()
      ? raw.unit.trim().slice(0, 16)
      : undefined
  const subtasks =
    type === 'checklist' ? normalizeSubtasks(raw.subtasks) : undefined

  const base: HabitItem = {
    id:
      typeof raw.id === 'string' && raw.id
        ? raw.id
        : `habit-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
    title: typeof raw.title === 'string' ? raw.title : '',
    type,
    cadence,
    subtasks,
    unit,
    entries,
    reminderMinutes:
      typeof raw.reminderMinutes === 'number' && raw.reminderMinutes >= 0
        ? Math.round(raw.reminderMinutes)
        : 0,
    reminderTime,
    targetCount,
    todayCount: rawTodayCount,
    lastCountDate,
    activeDays: normalizeActiveDays(raw.activeDays),
    color,
    streak: typeof raw.streak === 'number' && raw.streak >= 0 ? raw.streak : 0,
    bestStreak:
      typeof raw.bestStreak === 'number' && raw.bestStreak >= 0
        ? raw.bestStreak
        : 0,
    lastCompletedDate,
    completedDates,
    lastRemindedAt:
      typeof raw.lastRemindedAt === 'number' ? raw.lastRemindedAt : 0,
    snoozedUntil:
      typeof raw.snoozedUntil === 'number' ? raw.snoozedUntil : undefined
  }

  return recomputeRoutineStreaks(base)
}

export function getRoutineMonthGrid(
  habit: HabitItem,
  year: number,
  month: number,
  refDate = new Date()
): RoutineMonthCell[] {
  const todayKey = getTodayDateKey(refDate)
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  const cells: RoutineMonthCell[] = []

  for (let day = 1; day <= daysInMonth; day++) {
    const dt = new Date(year, month, day)
    const dateKey = getTodayDateKey(dt)
    const isToday = dateKey === todayKey
    const isFuture = dateKey > todayKey
    const entry = getRoutineEntry(habit, dateKey)
    const hasValue =
      habit.type === 'value' &&
      typeof entry.value === 'number' &&
      Number.isFinite(entry.value)

    let state: RoutineDayState = 'missed'
    if (isFuture) {
      state = 'future'
    } else if (hasValue) {
      state = 'value'
    } else if (isRoutineCompleteOnDate(habit, dateKey)) {
      state = 'done'
    } else if (isRoutinePartialOnDate(habit, dateKey)) {
      state = 'partial'
    } else if (!isHabitScheduledOnDate(habit, dt)) {
      state = 'unscheduled'
    }

    cells.push({
      dateKey,
      day,
      state,
      value: hasValue ? entry.value : undefined,
      isToday
    })
  }
  return cells
}

export function computeRoutineStats(
  habit: HabitItem,
  refDate = new Date()
): RoutineStats {
  const ref = recomputeRoutineStreaks(habit, refDate)
  let total7d = 0
  let total30d = 0
  let scheduled30d = 0
  let done30d = 0

  for (let offset = 0; offset < 30; offset++) {
    const dt = new Date(refDate)
    dt.setDate(dt.getDate() - offset)
    const key = getTodayDateKey(dt)
    const isDone = isRoutineCompleteOnDate(ref, key)
    if (isHabitScheduledOnDate(ref, dt)) {
      scheduled30d++
      if (isDone) done30d++
    }
    if (ref.type === 'counter') {
      const c = getRoutineEntry(ref, key).count ?? 0
      total30d += c
      if (offset < 7) total7d += c
    } else {
      if (isDone) {
        total30d += 1
        if (offset < 7) total7d += 1
      }
    }
  }

  const completionRate =
    scheduled30d > 0 ? Math.round((done30d / scheduled30d) * 100) : 0

  const valueSeries: RoutineValuePoint[] = []
  if (ref.type === 'value') {
    for (const [key, entry] of Object.entries(ref.entries || {})) {
      if (
        DATE_KEY_RE.test(key) &&
        typeof entry.value === 'number' &&
        Number.isFinite(entry.value)
      ) {
        valueSeries.push({ dateKey: key, value: entry.value })
      }
    }
    valueSeries.sort((a, b) => a.dateKey.localeCompare(b.dateKey))
  }

  const recentSeries = valueSeries.slice(-30)
  let latestValue: number | null = null
  let avgValue: number | null = null
  let minValue: number | null = null
  let maxValue: number | null = null

  if (recentSeries.length > 0) {
    latestValue = recentSeries[recentSeries.length - 1].value
    let sum = 0
    minValue = recentSeries[0].value
    maxValue = recentSeries[0].value
    for (const pt of recentSeries) {
      sum += pt.value
      if (pt.value < minValue) minValue = pt.value
      if (pt.value > maxValue) maxValue = pt.value
    }
    avgValue = Math.round((sum / recentSeries.length) * 100) / 100
  }

  return {
    completionRate,
    currentStreak: ref.streak,
    bestStreak: ref.bestStreak,
    total7d,
    total30d,
    latestValue,
    avgValue,
    minValue,
    maxValue,
    valueSeries: recentSeries
  }
}

export function createStarterHabits(): HabitItem[] {
  return [
    {
      id: 'habit-hydrate',
      title: 'Drink Water',
      type: 'counter',
      cadence: 'daily',
      entries: {},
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
