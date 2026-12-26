/**
 * @fileoverview Sliding-window burst shield and summary state for incoming notifications.
 *
 * Prevents noisy apps (e.g. active Discord channels) from repeatedly stealing
 * the island minimal view, playing chimes, or thrashing window bounds animations.
 * During a burst, the minimal pill stays mounted and updates an in-place summary
 * count (e.g. "12 new messages") while shielded alerts route silently to the inbox.
 */

import { writable } from 'svelte/store'

export interface BurstShieldOptions {
  /** Sliding window duration in milliseconds. */
  windowMs?: number
  /** Max notifications per app allowed to animate individually within windowMs. */
  perAppLimit?: number
  /** Max notifications across all apps allowed to animate individually within windowMs. */
  globalLimit?: number
  /** Quiet cooldown in milliseconds before a tripped shield re-arms. */
  cooldownMs?: number
}

export interface BurstShieldResult {
  /** True when this notification is in burst mode (no wake/chime/glow/re-animation). */
  shielded: boolean
  /** True only on the transition into shielded state. */
  justTripped: boolean
  /** Cumulative notification count for this source during the current burst. */
  burstCount: number
}

export interface NotifBurstSummary {
  appKey: string
  appName: string
  count: number
}

export const notifBurstSummaryStore = writable<NotifBurstSummary | null>(null)

export function clearNotifBurstSummary(): void {
  notifBurstSummaryStore.set(null)
}

interface SourceTracker {
  timestamps: number[]
  shieldedUntil: number
  burstCount: number
}

const DEFAULT_WINDOW_MS = 8000
const DEFAULT_PER_APP_LIMIT = 5
const DEFAULT_GLOBAL_LIMIT = 8
const DEFAULT_COOLDOWN_MS = 10000
const MAX_TRACKED_SOURCES = 64

/**
 * Creates a per-app and global sliding-window notification burst shield.
 */
export function createNotificationBurstShield(
  options: BurstShieldOptions = {}
) {
  const windowMs = options.windowMs ?? DEFAULT_WINDOW_MS
  const perAppLimit = options.perAppLimit ?? DEFAULT_PER_APP_LIMIT
  const globalLimit = options.globalLimit ?? DEFAULT_GLOBAL_LIMIT
  const cooldownMs = options.cooldownMs ?? DEFAULT_COOLDOWN_MS

  const appTrackers = new Map<string, SourceTracker>()
  let globalTimestamps: number[] = []
  let globalShieldedUntil = 0

  function evaluate(sourceKey: string, now = Date.now()): BurstShieldResult {
    const key = (sourceKey || 'unknown').trim().toLowerCase() || 'unknown'
    const cutoff = now - windowMs

    const wasGlobalShielded = now < globalShieldedUntil
    globalTimestamps = globalTimestamps.filter((ts) => ts >= cutoff)
    globalTimestamps.push(now)

    let tracker = appTrackers.get(key)
    if (!tracker) {
      if (appTrackers.size >= MAX_TRACKED_SOURCES) {
        const oldestKey = appTrackers.keys().next().value
        if (oldestKey !== undefined) appTrackers.delete(oldestKey)
      }
      tracker = { timestamps: [], shieldedUntil: 0, burstCount: 0 }
      appTrackers.set(key, tracker)
    }

    const wasAppShielded = now < tracker.shieldedUntil
    tracker.timestamps = tracker.timestamps.filter((ts) => ts >= cutoff)
    tracker.timestamps.push(now)

    const appShielded =
      wasAppShielded || tracker.timestamps.length > perAppLimit
    if (appShielded) {
      tracker.shieldedUntil = now + cooldownMs
      tracker.burstCount = wasAppShielded
        ? tracker.burstCount + 1
        : tracker.timestamps.length
    } else {
      tracker.burstCount = tracker.timestamps.length
    }

    const globalShielded =
      wasGlobalShielded || globalTimestamps.length > globalLimit
    if (globalShielded) {
      globalShieldedUntil = now + cooldownMs
    }

    const shielded = appShielded || globalShielded
    const justTripped = shielded && !wasAppShielded && !wasGlobalShielded

    return {
      shielded,
      justTripped,
      burstCount: Math.max(tracker.burstCount, tracker.timestamps.length)
    }
  }

  function reset(): void {
    appTrackers.clear()
    globalTimestamps = []
    globalShieldedUntil = 0
  }

  return { evaluate, reset }
}
