/**
 * @fileoverview Shared reactive wall-clock stores that stay accurate across midnight,
 * DST transitions, and PC sleep/hibernate without continuous polling.
 */
import { writable } from 'svelte/store'

function toDateKey(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

const initialNow = new Date()

/** Reactive local date key (`YYYY-MM-DD`), updated at midnight and on wake/focus. */
export const currentDateKeyStore = writable<string>(toDateKey(initialNow))

/** Reactive epoch timestamp rounded to the current minute, updated at minute boundaries and on wake/focus. */
export const currentMinuteStore = writable<number>(initialNow.getTime())

let minuteTimer: ReturnType<typeof setTimeout> | null = null
let midnightTimer: ReturnType<typeof setTimeout> | null = null
let lastDateKey = toDateKey(initialNow)
let lastMinuteBucket = Math.floor(initialNow.getTime() / 60_000)
let initialized = false

function syncClock(): boolean {
  const now = new Date()
  let changed = false
  const key = toDateKey(now)
  if (key !== lastDateKey) {
    lastDateKey = key
    currentDateKeyStore.set(key)
    changed = true
  }
  const bucket = Math.floor(now.getTime() / 60_000)
  if (bucket !== lastMinuteBucket) {
    lastMinuteBucket = bucket
    currentMinuteStore.set(now.getTime())
    changed = true
  }
  return changed
}

function scheduleNextMinute(): void {
  if (minuteTimer) clearTimeout(minuteTimer)
  const now = new Date()
  const msUntilNext = (60 - now.getSeconds()) * 1000 - now.getMilliseconds() + 50
  minuteTimer = setTimeout(() => {
    minuteTimer = null
    syncClock()
    scheduleNextMinute()
  }, Math.max(500, msUntilNext))
}

function scheduleNextMidnight(): void {
  if (midnightTimer) clearTimeout(midnightTimer)
  const now = new Date()
  const next = new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate() + 1,
    0,
    0,
    0,
    100
  ).getTime()
  midnightTimer = setTimeout(() => {
    midnightTimer = null
    syncClock()
    scheduleNextMidnight()
  }, Math.max(1000, next - now.getTime()))
}

function handleWake(): void {
  if (typeof document !== 'undefined' && document.visibilityState === 'hidden') {
    return
  }
  if (syncClock() || !minuteTimer || !midnightTimer) {
    scheduleNextMinute()
    scheduleNextMidnight()
  }
}

if (typeof window !== 'undefined' && !initialized) {
  initialized = true
  scheduleNextMinute()
  scheduleNextMidnight()
  window.addEventListener('focus', handleWake)
  document.addEventListener('visibilitychange', handleWake)
}
