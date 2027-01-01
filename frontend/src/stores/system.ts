/**
 * @fileoverview Hardware and OS telemetry state.
 *
 * Holds reactive stores for Windows notifications, active media player sessions,
 * battery charge status, Wi-Fi and Bluetooth state, and display monitor layouts.
 */

import { get, writable } from 'svelte/store'
import type { DisplayLayout } from '../../bindings/Vinta/backend/models.js'
import {
  GetArchivedNotifications,
  GetNotifications,
  SaveArchivedNotifications,
  SaveNotifications
} from '../../bindings/Vinta/backend/app.js'

// ============================================================================
// Notifications
// ============================================================================
export type AppNotification = {
  id: number
  nativeId?: number
  appName?: string
  aumid?: string
  icon?: string
  appLogo?: string
  title: string
  message: string
  heroImage?: string
  timestamp: number
  canOpen?: boolean
  isUpdate?: boolean
  announcementId?: string
}

export const MAX_NOTIFICATIONS = 300
export const MAX_ARCHIVED_NOTIFICATIONS = 500
export const NOTIFICATION_ARCHIVE_RETENTION_MS = 30 * 24 * 60 * 60 * 1000
const BURST_SOURCE_SOFT_LIMIT = 25

export const notifData = writable<AppNotification[]>([])
export const archivedNotifData = writable<AppNotification[]>([])
export const notificationPermissionDenied = writable<boolean>(false)
export const suppressExternalNotifications = writable<boolean>(false)
export const screenShareDetectedStore = writable<boolean>(false)
export const windowsDndActiveStore = writable<boolean>(false)

/**
 * Optional simulated clock override for promotional showcases and automated scenes.
 * When null, digital clocks use live system time.
 */
export const simulatedClockStore = writable<Date | null>(null)

let saveNotificationsTimeout: ReturnType<typeof setTimeout> | null = null
let saveArchivedNotificationsTimeout: ReturnType<typeof setTimeout> | null =
  null

function getNotificationSourceKey(item: AppNotification): string {
  return (item.aumid || item.appName || 'unknown').trim().toLowerCase()
}

function pruneExpiredNotifications(
  items: AppNotification[],
  now: number
): AppNotification[] {
  const cutoff = now - NOTIFICATION_ARCHIVE_RETENTION_MS
  return items.filter(
    (item) => typeof item.timestamp !== 'number' || item.timestamp >= cutoff
  )
}

function mergeArchivedNotifications(
  overflow: AppNotification[],
  existingArchive: AppNotification[],
  now: number
): AppNotification[] {
  const seen = new Set<number>()
  const merged: AppNotification[] = []
  for (const item of [...overflow, ...existingArchive]) {
    if (seen.has(item.id)) continue
    seen.add(item.id)
    merged.push(item)
  }
  const fresh = pruneExpiredNotifications(merged, now)
  fresh.sort((a, b) => (b.timestamp || 0) - (a.timestamp || 0))
  return fresh.slice(0, MAX_ARCHIVED_NOTIFICATIONS)
}

/**
 * Enforces the active notification cap (300) and moves overflow items into the
 * 30-day bounded archive while protecting important alerts from noisy app bursts.
 */
export function enforceNotificationLimits(
  active: AppNotification[],
  existingArchive: AppNotification[],
  now = Date.now()
): { active: AppNotification[]; archived: AppNotification[] } {
  const prunedArchive = pruneExpiredNotifications(existingArchive, now)
  const freshActive = pruneExpiredNotifications(active, now)
  if (freshActive.length <= MAX_NOTIFICATIONS) {
    return {
      active: freshActive,
      archived: prunedArchive.slice(0, MAX_ARCHIVED_NOTIFICATIONS)
    }
  }

  const kept = [...freshActive]
  const overflow: AppNotification[] = []

  // Pass 1: evict oldest non-update items from noisy sources exceeding the burst soft limit
  if (kept.length > MAX_NOTIFICATIONS) {
    const sourceCounts = new Map<string, number>()
    for (const item of kept) {
      const key = getNotificationSourceKey(item)
      sourceCounts.set(key, (sourceCounts.get(key) || 0) + 1)
    }

    for (let i = kept.length - 1; i >= 0 && kept.length > MAX_NOTIFICATIONS; i--) {
      const item = kept[i]
      if (item.isUpdate) continue
      const key = getNotificationSourceKey(item)
      const count = sourceCounts.get(key) || 0
      if (count > BURST_SOURCE_SOFT_LIMIT) {
        overflow.push(item)
        kept.splice(i, 1)
        sourceCounts.set(key, count - 1)
      }
    }
  }

  // Pass 2: evict oldest non-update items if still above MAX_NOTIFICATIONS
  for (let i = kept.length - 1; i >= 0 && kept.length > MAX_NOTIFICATIONS; i--) {
    if (kept[i].isUpdate) continue
    overflow.push(kept[i])
    kept.splice(i, 1)
  }

  // Pass 3: hard cap fallback if even update alerts exceed MAX_NOTIFICATIONS
  while (kept.length > MAX_NOTIFICATIONS) {
    const popped = kept.pop()
    if (popped) overflow.push(popped)
  }

  return {
    active: kept,
    archived: mergeArchivedNotifications(overflow, prunedArchive, now)
  }
}

/**
 * Updates active notifications while archiving overflow and pruning stale archive entries.
 */
export function commitNotifications(
  updater: (items: AppNotification[]) => AppNotification[]
): void {
  const prevArchive = get(archivedNotifData)
  const nextRaw = updater(get(notifData))
  const { active, archived } = enforceNotificationLimits(nextRaw, prevArchive)
  notifData.set(active)
  const archiveChanged =
    archived.length !== prevArchive.length ||
    (archived.length > 0 &&
      (archived[0]?.id !== prevArchive[0]?.id ||
        archived[archived.length - 1]?.id !==
          prevArchive[prevArchive.length - 1]?.id))
  if (archiveChanged) {
    archivedNotifData.set(archived)
  }
}

export function dismissArchivedNotification(id: number): void {
  archivedNotifData.update((items) => items.filter((item) => item.id !== id))
}

export function clearArchivedNotifications(): void {
  archivedNotifData.set([])
}

function syncNotificationsToDisk(items: AppNotification[]) {
  if (typeof SaveNotifications === 'function') {
    if (saveNotificationsTimeout) clearTimeout(saveNotificationsTimeout)
    saveNotificationsTimeout = setTimeout(() => {
      SaveNotifications(
        JSON.stringify(items.slice(0, MAX_NOTIFICATIONS))
      ).catch(() => {})
    }, 2000)
  }
}

function syncArchivedNotificationsToDisk(items: AppNotification[]) {
  if (typeof SaveArchivedNotifications === 'function') {
    if (saveArchivedNotificationsTimeout) {
      clearTimeout(saveArchivedNotificationsTimeout)
    }
    saveArchivedNotificationsTimeout = setTimeout(() => {
      SaveArchivedNotifications(
        JSON.stringify(items.slice(0, MAX_ARCHIVED_NOTIFICATIONS))
      ).catch(() => {})
    }, 2000)
  }
}

// Hydrate persisted active and archived notifications from DPAPI-encrypted backend storage on launch
if (typeof GetNotifications === 'function') {
  Promise.all([
    GetNotifications().catch(() => '[]'),
    typeof GetArchivedNotifications === 'function'
      ? GetArchivedNotifications().catch(() => '[]')
      : Promise.resolve('[]')
  ])
    .then(([activeStr, archiveStr]) => {
      // Purge legacy plaintext notifications from localStorage if present
      try {
        localStorage.removeItem('vinta_notifications')
      } catch {
        // Ignore storage removal errors
      }

      let parsedActive: AppNotification[] = []
      let parsedArchive: AppNotification[] = []

      if (activeStr && activeStr !== '[]') {
        try {
          const parsed = JSON.parse(activeStr)
          if (Array.isArray(parsed)) parsedActive = parsed
        } catch {
          // Ignore parse errors from corrupted storage
        }
      }

      if (archiveStr && archiveStr !== '[]') {
        try {
          const parsed = JSON.parse(archiveStr)
          if (Array.isArray(parsed)) parsedArchive = parsed
        } catch {
          // Ignore parse errors from corrupted storage
        }
      }

      const { active, archived } = enforceNotificationLimits(
        parsedActive,
        parsedArchive
      )
      if (active.length > 0) {
        notifData.set(active)
      }
      if (archived.length > 0) {
        archivedNotifData.set(archived)
      }
    })
    .catch(() => {})
}

// Subscribe to persist active notification list changes capped at MAX_NOTIFICATIONS
notifData.subscribe((items) => {
  if (Array.isArray(items)) {
    const capped = items.slice(0, MAX_NOTIFICATIONS)
    syncNotificationsToDisk(capped)
  }
})

// Subscribe to persist archived notification list changes capped at MAX_ARCHIVED_NOTIFICATIONS
archivedNotifData.subscribe((items) => {
  if (Array.isArray(items)) {
    const capped = items.slice(0, MAX_ARCHIVED_NOTIFICATIONS)
    syncArchivedNotificationsToDisk(capped)
  }
})

// ============================================================================
// Media Player & Audio Peaks
// ============================================================================
export interface MediaSessionItem {
  id: string
  title: string
  artist: string
  sourceApp: string
  isPlaying: boolean
}

export interface MediaData {
  isAvailable: boolean
  sourceApp?: string
  appName?: string
  appIcon?: string
  title: string
  artist: string
  album: string
  albumArt: string
  isPlaying: boolean
  audioPeak?: number
  positionMs: number
  durationMs: number
  playbackRate?: number
  capturedAtMs?: number
  volume?: number
  isMuted?: boolean
  canGoNext: boolean
  canGoPrev: boolean
  isShuffleActive?: boolean
  autoRepeatMode?: number // 0: None, 1: Track, 2: List
  isShuffleEnabled?: boolean
  isRepeatEnabled?: boolean
  sessions?: MediaSessionItem[]
  activeSessionId?: string
}

export const globalMediaStore = writable<MediaData>({
  isAvailable: false,
  sourceApp: '',
  appName: 'Media Player',
  appIcon: '',
  title: '',
  artist: '',
  album: '',
  albumArt: '',
  isPlaying: false,
  audioPeak: 0,
  positionMs: 0,
  durationMs: 0,
  volume: 50,
  isMuted: false,
  canGoNext: true,
  canGoPrev: true,
  isShuffleActive: false,
  autoRepeatMode: 0
})

export const audioPeakStore = writable<number>(0)

// ============================================================================
// Battery
// ============================================================================
export interface BatteryData {
  hasBattery: boolean
  isCharging: boolean
  percentage: number
  batterySaver: boolean
  lifeTimeSeconds: number
  state: 'charging' | 'discharging' | 'full' | 'desktop' | 'unknown'
}

export const defaultBatteryData: BatteryData = {
  hasBattery: false,
  isCharging: true,
  percentage: 100,
  batterySaver: false,
  lifeTimeSeconds: -1,
  state: 'desktop'
}

export const batteryDataStore = writable<BatteryData>(defaultBatteryData)

// ============================================================================
// Wireless (Wi-Fi & Bluetooth)
// ============================================================================
export interface WirelessData {
  hasWifi: boolean
  wifiEnabled: boolean
  wifiConnected: boolean
  wifiSsid: string
  wifiSignal: number // 0-100

  hasBluetooth: boolean
  bluetoothEnabled: boolean
  bluetoothConnected: boolean
  bluetoothDeviceName: string
  bluetoothBattery?: number

  airplaneMode: boolean
}

export const defaultWirelessData: WirelessData = {
  hasWifi: true,
  wifiEnabled: true,
  wifiConnected: true,
  wifiSsid: 'Wi-Fi',
  wifiSignal: 85,

  hasBluetooth: false,
  bluetoothEnabled: false,
  bluetoothConnected: false,
  bluetoothDeviceName: '',
  bluetoothBattery: undefined,

  airplaneMode: false
}

export const wirelessDataStore = writable<WirelessData>(defaultWirelessData)

// ============================================================================
// Multi-Monitor Display Layout
// ============================================================================
export const defaultDisplayLayout: DisplayLayout = {
  virtualLeft: 0,
  virtualTop: 0,
  virtualWidth: 1920,
  virtualHeight: 1080,
  primaryCenter: 960,
  currentMonitor: {
    id: 1,
    name: 'Primary Display',
    left: 0,
    top: 0,
    width: 1920,
    height: 1080,
    workLeft: 0,
    workTop: 0,
    workWidth: 1920,
    workHeight: 1080,
    isPrimary: true,
    isPortrait: false,
    dpiScale: 1.0
  },
  monitors: []
}

export const displayLayoutStore = writable<DisplayLayout>(defaultDisplayLayout)
