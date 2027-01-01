/**
 * @fileoverview Fetches developer announcements and GitHub release notes.
 *
 * Pulls update changelogs and announcements through the backend, caches the results
 * in memory and localStorage for instant synchronous hydration on startup, and tracks
 * whether the user has unread announcements to show a badge on the home feed.
 */

import { writable } from 'svelte/store'
import {
  GetDeveloperAnnouncements,
  GetRecentReleases,
  GetReleaseNotes,
  MarkAnnouncementsRead
} from '../../bindings/Vinta/backend/app'
import { t } from './i18n'
import { notifyNewAnnouncement } from './vintaNotification'

/**
 * Announcement item representation.
 */
export interface AnnouncementItem {
  id: string
  title: string
  body: string
  url: string
  publishedAt: string
  authorName?: string
  authorAvatar?: string
  isUnread: boolean
}

/**
 * Payload returning announcement feed items and unread status.
 */
export interface AnnouncementsPayload {
  items: AnnouncementItem[]
  hasUnread: boolean
}

const ANNOUNCEMENTS_CACHE_KEY = 'vinta_announcements_cache_v1'
const RECENT_RELEASES_CACHE_KEY = 'vinta_recent_releases_cache_v1'
const ANNOUNCEMENTS_TTL_MS = 10 * 60 * 1000
const DEFAULT_RECENT_RELEASES = 6
let inMemoryAnnouncements: AnnouncementsPayload | null = null
let inMemoryRecentReleases: ReleaseNotesEntry[] | null = null
let lastAnnouncementsFetchMs = 0
let inFlightAnnouncementsPromise: Promise<AnnouncementsPayload> | null = null

export const announcementsUnreadStore = writable<boolean>(false)
export const announcementsUnreadCountStore = writable<number>(0)
export const announcementsFetchErrorStore = writable<boolean>(false)
export const targetAnnouncementIdStore = writable<string | null>(null)

const MARKDOWN_IMAGE_RE = /!\[[^\]]*\]\(\s*(https:\/\/[^\s)]+)(?:\s+["'][^"']*["'])?\s*\)/i
const HTML_IMAGE_RE = /<img[^>]+src=["'](https:\/\/[^"']+)["'][^>]*>/i

/**
 * Extracts the first HTTPS image URL from announcement Markdown or HTML content.
 */
export function extractFirstAnnouncementImage(body?: string | null): string | null {
  if (!body) return null
  const mdMatch = body.match(MARKDOWN_IMAGE_RE)
  if (mdMatch?.[1]) return mdMatch[1]
  const htmlMatch = body.match(HTML_IMAGE_RE)
  if (htmlMatch?.[1]) return htmlMatch[1]
  return null
}

/**
 * Formats an ISO or RFC date string as a compact localized relative time label.
 */
export function formatRelativeAnnouncementDate(dateStr?: string | null): string {
  if (!dateStr) return ''
  const timestamp = Date.parse(dateStr)
  if (Number.isNaN(timestamp)) return ''

  const diffSeconds = Math.round((timestamp - Date.now()) / 1000)
  const absSeconds = Math.abs(diffSeconds)
  const rtf = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' })

  if (absSeconds < 60) {
    return rtf.format(diffSeconds, 'second')
  }
  const diffMinutes = Math.round(diffSeconds / 60)
  if (Math.abs(diffMinutes) < 60) {
    return rtf.format(diffMinutes, 'minute')
  }
  const diffHours = Math.round(diffMinutes / 60)
  if (Math.abs(diffHours) < 24) {
    return rtf.format(diffHours, 'hour')
  }
  const diffDays = Math.round(diffHours / 24)
  if (Math.abs(diffDays) < 30) {
    return rtf.format(diffDays, 'day')
  }
  const diffMonths = Math.round(diffDays / 30)
  if (Math.abs(diffMonths) < 12) {
    return rtf.format(diffMonths, 'month')
  }
  return rtf.format(Math.round(diffDays / 365), 'year')
}

function computeUnreadCount(payload: AnnouncementsPayload | null): number {
  if (!payload) return 0
  const explicit = Array.isArray(payload.items)
    ? payload.items.filter((item) => item.isUnread).length
    : 0
  if (explicit > 0) return explicit
  return payload.hasUnread ? 1 : 0
}

function syncUnreadStores(payload: AnnouncementsPayload | null): void {
  announcementsUnreadStore.set(Boolean(payload?.hasUnread))
  announcementsUnreadCountStore.set(computeUnreadCount(payload))
}

/**
 * Synchronously returns the cached announcements payload from memory or localStorage
 * so Home feed glance cards render at their exact height on frame 0 without layout shift.
 */
export function getCachedAnnouncements(): AnnouncementsPayload | null {
  if (inMemoryAnnouncements) {
    syncUnreadStores(inMemoryAnnouncements)
    return inMemoryAnnouncements
  }
  if (typeof localStorage === 'undefined') return null
  try {
    const raw = localStorage.getItem(ANNOUNCEMENTS_CACHE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw) as AnnouncementsPayload
    if (parsed && Array.isArray(parsed.items)) {
      inMemoryAnnouncements = parsed
      syncUnreadStores(parsed)
      return parsed
    }
  } catch {
    // Ignore storage read errors
  }
  return null
}

function saveCachedAnnouncements(payload: AnnouncementsPayload): void {
  inMemoryAnnouncements = payload
  syncUnreadStores(payload)
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(ANNOUNCEMENTS_CACHE_KEY, JSON.stringify(payload))
  } catch {
    // Ignore storage write errors
  }
}

export interface ReleaseNotesEntry {
  version: string
  body: string
  publishedAt?: string
  url?: string
}

/**
 * Synchronously returns cached recent release notes from memory or localStorage
 * for immediate hydration when opening the Releases tab.
 */
export function getCachedRecentReleases(): ReleaseNotesEntry[] {
  if (inMemoryRecentReleases) return inMemoryRecentReleases
  if (typeof localStorage === 'undefined') return []
  try {
    const raw = localStorage.getItem(RECENT_RELEASES_CACHE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw) as ReleaseNotesEntry[]
    if (Array.isArray(parsed) && parsed.length > 0) {
      inMemoryRecentReleases = parsed
      return parsed
    }
  } catch {
    // Ignore storage read errors
  }
  return []
}

function saveCachedRecentReleases(entries: ReleaseNotesEntry[]): void {
  inMemoryRecentReleases = entries
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(RECENT_RELEASES_CACHE_KEY, JSON.stringify(entries))
  } catch {
    // Ignore storage write errors
  }
}

/**
 * Fetches release notes markdown for a specific version tag.
 */
export async function getReleaseNotes(version: string): Promise<string> {
  try {
    const res = await GetReleaseNotes(version)
    return String(res || '')
  } catch (err) {
    if (import.meta.env.DEV)
      console.error('Failed to retrieve release notes:', err)
    return t('release_notes.unavailable')
  }
}

/**
 * Fetches the latest published releases across minor versions in a single request,
 * falling back to cached entries or single-version notes when unavailable.
 */
export async function getReleaseNotesSeries(
  version: string,
  limit: number = DEFAULT_RECENT_RELEASES
): Promise<ReleaseNotesEntry[]> {
  try {
    const res = await GetRecentReleases(limit)
    if (Array.isArray(res) && res.length > 0) {
      const entries: ReleaseNotesEntry[] = res
        .filter((item) => item && item.version && item.body)
        .map((item) => ({
          version: String(item.version).trim().replace(/^v+/i, ''),
          body: String(item.body),
          publishedAt: item.publishedAt ? String(item.publishedAt) : undefined,
          url: item.url ? String(item.url) : undefined
        }))
      if (entries.length > 0) {
        saveCachedRecentReleases(entries)
        return entries
      }
    }
  } catch (err) {
    if (import.meta.env.DEV)
      console.error('Failed to retrieve recent releases:', err)
  }

  const cached = getCachedRecentReleases()
  if (cached.length > 0) return cached

  const clean = version.trim().replace(/^v+/i, '') || '0.1.0'
  const body = await getReleaseNotes(version)
  return body ? [{ version: clean, body }] : []
}

/**
 * Fetches announcements from the release feed and updates the persistent cache,
 * deduplicating concurrent calls and respecting a 10-minute TTL unless forced.
 */
export async function getDeveloperAnnouncements(
  forceRefresh: boolean = false
): Promise<AnnouncementsPayload> {
  if (
    !forceRefresh &&
    inMemoryAnnouncements &&
    Date.now() - lastAnnouncementsFetchMs < ANNOUNCEMENTS_TTL_MS
  ) {
    return inMemoryAnnouncements
  }
  if (inFlightAnnouncementsPromise) {
    return inFlightAnnouncementsPromise
  }

  inFlightAnnouncementsPromise = (async () => {
    try {
      const res = await GetDeveloperAnnouncements()
      const payload = (res as AnnouncementsPayload) || {
        items: [],
        hasUnread: false
      }
      lastAnnouncementsFetchMs = Date.now()
      announcementsFetchErrorStore.set(false)
      if (Array.isArray(payload.items) && payload.items.length > 0) {
        saveCachedAnnouncements(payload)
        const newestUnread = payload.items.find((item) => item.isUnread)
        if (newestUnread) {
          notifyNewAnnouncement(newestUnread)
        }
      } else {
        const unreadCount = 0
        announcementsUnreadStore.set(Boolean(payload.hasUnread))
        announcementsUnreadCountStore.set(unreadCount)
      }
      return payload
    } catch (err) {
      if (import.meta.env.DEV)
        console.error('Failed to retrieve developer announcements:', err)
      announcementsFetchErrorStore.set(true)
      return getCachedAnnouncements() || { items: [], hasUnread: false }
    } finally {
      inFlightAnnouncementsPromise = null
    }
  })()

  return inFlightAnnouncementsPromise
}

/**
 * Marks announcements as read by saving the current content hash.
 */
export async function markAnnouncementsRead(): Promise<void> {
  announcementsUnreadStore.set(false)
  announcementsUnreadCountStore.set(0)
  try {
    await MarkAnnouncementsRead()
    if (inMemoryAnnouncements) {
      saveCachedAnnouncements({
        ...inMemoryAnnouncements,
        hasUnread: false,
        items: inMemoryAnnouncements.items.map((item) => ({
          ...item,
          isUnread: false
        }))
      })
    }
  } catch (err) {
    if (import.meta.env.DEV)
      console.error('Failed to mark announcements as read:', err)
  }
}
