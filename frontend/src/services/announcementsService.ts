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
  GetReleaseNotes,
  MarkAnnouncementsRead
} from '../../bindings/Vinta/backend/app'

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
const ANNOUNCEMENTS_TTL_MS = 10 * 60 * 1000
let inMemoryAnnouncements: AnnouncementsPayload | null = null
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
}

function isBundledFallbackNotes(body: string): boolean {
  const trimmed = body.trim()
  return (
    trimmed.startsWith("## What's New in v") &&
    trimmed.includes('Thanks for trying out Vinta!')
  )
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
    return 'Release notes are currently unavailable.'
  }
}

/**
 * Fetches release notes for the current version and all earlier patch releases
 * in the same major.minor series (e.g. 0.8.1-beta -> 0.8.1-beta, 0.8.0-beta).
 */
export async function getReleaseNotesSeries(
  version: string
): Promise<ReleaseNotesEntry[]> {
  const clean = version.trim().replace(/^v+/i, '')
  const match = clean.match(/^(\d+)\.(\d+)\.(\d+)(.*)$/)
  if (!match) {
    const body = await getReleaseNotes(version)
    return body ? [{ version: clean || '0.1.0', body }] : []
  }

  const major = Number(match[1])
  const minor = Number(match[2])
  const patch = Number(match[3])
  const suffix = match[4] || ''
  const minPatch = Math.max(0, patch - 9)

  const versions: string[] = [clean]
  for (let p = patch - 1; p >= minPatch; p -= 1) {
    versions.push(`${major}.${minor}.${p}${suffix}`)
  }

  const bodies = await Promise.all(versions.map((ver) => getReleaseNotes(ver)))
  const entries: ReleaseNotesEntry[] = []

  for (let i = 0; i < versions.length; i += 1) {
    const body = bodies[i]
    if (!body) continue
    if (i > 0 && isBundledFallbackNotes(body)) {
      continue
    }
    entries.push({ version: versions[i], body })
  }

  return entries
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
