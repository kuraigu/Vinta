/**
 * @fileoverview Manages calendar events and remote iCal feed subscriptions.
 *
 * Stores local events, fetches remote calendar subscriptions, triggers reminder
 * notifications, and automatically removes past events when configured.
 */

import { writable, get } from 'svelte/store'
import * as AppBindings from '../../bindings/Vinta/backend/app.js'
import {
  GetCalendarData,
  SaveCalendarData,
  GetPublicHolidays,
  GetAvailableHolidayCountries,
  GetGoogleCalendarStatus,
  ConnectGoogleCalendar,
  DisconnectGoogleCalendar,
  FetchGoogleCalendarEvents
} from '../../bindings/Vinta/backend/app.js'
import type {
  PublicHoliday,
  HolidayCountry
} from '../../bindings/Vinta/backend/models.js'
import {
  notifyCalendarEvent,
  sendVintaNotification
} from '../services/vintaNotification'
import { beginAuthSignIn, endAuthSignIn } from './ui'
import {
  collectDueHabitReminders,
  habitsStore,
  initHabitsStore,
  isHabitScheduledOnDate,
  isRoutineCompleteOnDate
} from './habitsStore'
import { currentDateKeyStore } from './clockStore'
import {
  autoDiscardPastEventsStore,
  holidaySourceStore,
  holidayCountryStore,
  hiddenGoogleCalendarIdsStore,
  localeStore
} from './settings'
import {
  addDaysToKey,
  eventHasOccurrenceOnOrAfter,
  expandEventOccurrences,
  serializeRRule
} from '../components/calendar/recurrenceEngine'

import type {
  CalendarEvent,
  GoogleCalendarInfo,
  GoogleCalendarStatusExt,
  GoogleEventWriteInput
} from './calendar/types'
import { parseICSContent } from './calendar/icsParser'

export * from './calendar/types'
export { parseICSContent } from './calendar/icsParser'

export const googleCalendarStatusStore = writable<GoogleCalendarStatusExt>({
  connected: false,
  email: '',
  hasClientId: false,
  lastSyncedAt: 0,
  hasWriteAccess: false,
  scopes: ''
})

export const googleCalendarsStore = writable<GoogleCalendarInfo[]>([])

export function toggleGoogleCalendarVisibility(calendarId: string): void {
  hiddenGoogleCalendarIdsStore.update((ids) =>
    ids.includes(calendarId)
      ? ids.filter((id) => id !== calendarId)
      : [...ids, calendarId]
  )
}

const GOOGLE_RANGE_TTL_MS = 15 * 60 * 1000
const MAX_GOOGLE_RANGES = 24
const fetchedGoogleRanges = new Map<string, number>()

export const holidayCountriesStore = writable<HolidayCountry[]>([])

const MEETING_URL_REGEX =
  /https?:\/\/(?:[\w.-]*zoom\.us\/j\/[^\s<>"]+|meet\.google\.com\/[a-z-]+|teams\.microsoft\.com\/l\/meetup-join\/[^\s<>"]+)/i

/**
 * Extracts a Zoom, Google Meet, or Microsoft Teams meeting URL from a calendar event.
 */
export function extractMeetingUrl(evt: CalendarEvent): string | null {
  const candidates = [evt.locationUrl, evt.location, evt.description]
  for (const text of candidates) {
    if (!text) continue
    const match = text.match(MEETING_URL_REGEX)
    if (match?.[0]) return match[0]
  }
  return null
}

export interface CalendarFeed {
  id: string
  name: string
  url: string
  color: 'indigo' | 'emerald' | 'amber' | 'purple' | 'rose' | 'sky'
  lastSyncedAt?: number
  enabled: boolean
}

export interface CalendarAppState {
  events: CalendarEvent[]
  feeds: CalendarFeed[]
  selectedDate: string // 'YYYY-MM-DD'
  isSyncing: boolean
  lastSyncError?: string
}

export interface CalendarPendingAction {
  action: 'add'
  date?: string
}

export const calendarPendingActionStore = writable<CalendarPendingAction | null>(null)

const STORAGE_KEY_EVENTS = 'vinta_calendar_events'
const STORAGE_KEY_FEEDS = 'vinta_calendar_feeds'

let isInitialCalendarDiskLoadComplete = false
let saveCalendarTimeout: ReturnType<typeof setTimeout> | null = null

/**
 * Persists the current calendar events and feeds to disk.
 *
 * @param state - Active calendar state.
 */
function syncCalendarToDisk(state: CalendarAppState) {
  if (saveCalendarTimeout) clearTimeout(saveCalendarTimeout)
  saveCalendarTimeout = setTimeout(() => {
    try {
      if (typeof SaveCalendarData === 'function') {
        const payload = JSON.stringify({
          events: state.events,
          feeds: state.feeds
        })
        SaveCalendarData(payload).catch(() => {})
      }
    } catch {
      // Ignore disk write failure
    }
  }, 300)
}

/**
 * Formats a Date object to YYYY-MM-DD local format.
 *
 * @param d - Target Date.
 * @returns Local ISO formatted date string.
 */
export function formatDateKey(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function loadInitialEvents(): CalendarEvent[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_EVENTS)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed)) {
        return parsed
      }
    }
  } catch {
    // Fall back to empty array on storage error
  }
  return []
}

function loadInitialFeeds(): CalendarFeed[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_FEEDS)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed)) {
        return parsed
      }
    }
  } catch {
    // Fall back to empty list
  }
  return []
}

const initialState: CalendarAppState = {
  events: loadInitialEvents(),
  feeds: loadInitialFeeds(),
  selectedDate: formatDateKey(new Date()),
  isSyncing: false
}

export const calendarStore = writable<CalendarAppState>(initialState)

calendarStore.subscribe((state) => {
  try {
    localStorage.setItem(STORAGE_KEY_EVENTS, JSON.stringify(state.events))
    localStorage.setItem(STORAGE_KEY_FEEDS, JSON.stringify(state.feeds))
  } catch {
    // Ignore storage failure
  }

  if (isInitialCalendarDiskLoadComplete) {
    syncCalendarToDisk(state)
  }
})

if (typeof window !== 'undefined') {
  setTimeout(async () => {
    try {
      if (typeof GetCalendarData === 'function') {
        const json = await GetCalendarData()
        if (json && json !== '{}') {
          const parsed = JSON.parse(json)
          const diskEvents: CalendarEvent[] = Array.isArray(parsed.events)
            ? parsed.events
            : []
          const diskFeeds: CalendarFeed[] = Array.isArray(parsed.feeds)
            ? parsed.feeds
            : []

          calendarStore.update((state) => ({
            ...state,
            events: diskEvents,
            feeds: diskFeeds
          }))
        } else {
          const currentState = get(calendarStore)
          if (currentState.events.length > 0 || currentState.feeds.length > 0) {
            syncCalendarToDisk(currentState)
          }
        }
      }
    } catch {
      // Fallback to local storage state on disk read error
    } finally {
      isInitialCalendarDiskLoadComplete = true
      if (get(autoDiscardPastEventsStore)) {
        discardPastCalendarEvents(true)
      }
    }
  }, 0)
}

autoDiscardPastEventsStore.subscribe((enabled) => {
  if (enabled && isInitialCalendarDiskLoadComplete) {
    discardPastCalendarEvents(false)
  }
})

/**
 * Calculates an implied 1-hour end time for an event with start time but no end time.
 */
function getImpliedEndTime(startTime: string): string {
  const [hStr, mStr] = startTime.split(':')
  const h = parseInt(hStr, 10)
  const m = parseInt(mStr, 10)
  if (isNaN(h) || isNaN(m)) return startTime
  const totalM = h * 60 + m + 60
  if (totalM >= 24 * 60) return '23:59'
  const endH = String(Math.floor(totalM / 60)).padStart(2, '0')
  const endM = String(totalM % 60).padStart(2, '0')
  return `${endH}:${endM}`
}

/**
 * Evaluates whether a calendar event has passed based on current local date and time.
 *
 * An event is past if:
 * 1. Its scheduled date precedes today.
 * 2. Its scheduled date is today, it is not an all-day event, and its end time has passed.
 *
 * @param evt - Target calendar event to evaluate.
 * @param now - Reference timestamp (default: current system time).
 * @returns True if event is in the past.
 */
export function isCalendarEventPast(evt: CalendarEvent, now = new Date()): boolean {
  const todayKey = formatDateKey(now)
  if (evt.recurrence) {
    return !eventHasOccurrenceOnOrAfter(evt, todayKey)
  }
  const effectiveDate = evt.endDate && evt.endDate > evt.date ? evt.endDate : evt.date
  if (effectiveDate < todayKey) {
    return true
  }
  if (effectiveDate > todayKey) {
    return false
  }
  if (evt.isAllDay) {
    return false
  }
  const currentHours = String(now.getHours()).padStart(2, '0')
  const currentMinutes = String(now.getMinutes()).padStart(2, '0')
  const currentTimeKey = `${currentHours}:${currentMinutes}`

  const effectiveEnd =
    evt.endTime?.trim() || (evt.startTime ? getImpliedEndTime(evt.startTime) : '')
  if (effectiveEnd) {
    return currentTimeKey >= effectiveEnd
  }
  return false
}

/**
 * Updates the currently active selected date on the calendar.
 *
 * @param dateStr - Target date in YYYY-MM-DD format.
 */
export function setSelectedCalendarDate(dateStr: string) {
  calendarStore.update((state) => ({
    ...state,
    selectedDate: dateStr
  }))
}

/**
 * Inserts a new event into the calendar schedule.
 *
 * @param eventData - Event parameters without identifier.
 */
export function addCalendarEvent(
  eventData: Omit<CalendarEvent, 'id' | 'source'> & { source?: 'local' | 'synced' }
) {
  const newEvent: CalendarEvent = {
    source: 'local',
    ...eventData,
    notified: false,
    id: `evt-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`
  }
  calendarStore.update((state) => ({
    ...state,
    events: [...state.events, newEvent]
  }))
}

/**
 * Modifies an existing calendar event.
 *
 * @param id - Event identifier.
 * @param updates - Fields to mutate.
 */
export function updateCalendarEvent(
  id: string,
  updates: Partial<Omit<CalendarEvent, 'id'>>
) {
  calendarStore.update((state) => ({
    ...state,
    events: state.events.map((evt) => {
      if (evt.id !== id) return evt
      const timeOrDateChanged =
        (updates.date && updates.date !== evt.date) ||
        (updates.startTime && updates.startTime !== evt.startTime)
      return {
        ...evt,
        ...updates,
        ...(timeOrDateChanged ? { notified: false } : {})
      }
    })
  }))
}

/**
 * Removes an event from the schedule.
 *
 * @param id - Event identifier to delete.
 */
export function deleteCalendarEvent(id: string) {
  calendarStore.update((state) => ({
    ...state,
    events: state.events.filter((evt) => evt.id !== id)
  }))
}

/**
 * Skips a single occurrence of a recurring event by recording an exception date.
 */
export function deleteEventOccurrence(eventId: string, occDate: string) {
  calendarStore.update((state) => ({
    ...state,
    events: state.events.map((evt) => {
      if (evt.id !== eventId) return evt
      const exdates = Array.from(new Set([...(evt.exdates || []), occDate]))
      const nextOverrides = evt.overrides ? { ...evt.overrides } : undefined
      if (nextOverrides) delete nextOverrides[occDate]
      return { ...evt, exdates, overrides: nextOverrides }
    })
  }))
}

/**
 * Truncates a recurring series so it ends the day before fromDate.
 * If fromDate is on or before the series start date, deletes the entire series.
 */
export function deleteSeriesFromDate(eventId: string, fromDate: string) {
  calendarStore.update((state) => ({
    ...state,
    events: state.events.flatMap((evt) => {
      if (evt.id !== eventId) return [evt]
      if (!evt.recurrence || fromDate <= evt.date) return []
      const newUntil = addDaysToKey(fromDate, -1)
      return [
        {
          ...evt,
          recurrence: { ...evt.recurrence, until: newUntil, count: undefined }
        }
      ]
    })
  }))
}

/**
 * Stores a per-date override on a recurring event so only that occurrence changes.
 */
export function updateEventOccurrence(
  eventId: string,
  occDate: string,
  updates: Partial<
    Pick<
      CalendarEvent,
      | 'title'
      | 'description'
      | 'startTime'
      | 'endTime'
      | 'isAllDay'
      | 'location'
      | 'locationUrl'
      | 'color'
    >
  >
) {
  calendarStore.update((state) => ({
    ...state,
    events: state.events.map((evt) => {
      if (evt.id !== eventId) return evt
      const occKey = `${eventId}::${occDate}`
      const nextNotified = (evt.notifiedOccurrences || []).filter((k) => k !== occKey)
      return {
        ...evt,
        notifiedOccurrences: nextNotified,
        overrides: {
          ...(evt.overrides || {}),
          [occDate]: {
            ...(evt.overrides?.[occDate] || {}),
            ...updates
          }
        }
      }
    })
  }))
}

/**
 * Splits a recurring series at fromDate: truncates the original series to the day
 * before fromDate and creates a new series starting at fromDate with the updates.
 */
export function splitRecurringSeries(
  eventId: string,
  fromDate: string,
  updates: Partial<Omit<CalendarEvent, 'id'>>
) {
  calendarStore.update((state) => {
    const target = state.events.find((e) => e.id === eventId)
    if (!target) return state
    if (!target.recurrence || fromDate <= target.date) {
      return {
        ...state,
        events: state.events.map((evt) =>
          evt.id === eventId ? { ...evt, ...updates, notifiedOccurrences: [] } : evt
        )
      }
    }
    const truncated: CalendarEvent = {
      ...target,
      recurrence: {
        ...target.recurrence,
        until: addDaysToKey(fromDate, -1),
        count: undefined
      }
    }
    const forked: CalendarEvent = {
      ...target,
      ...updates,
      id: `evt-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`,
      date: updates.date || fromDate,
      exdates: [],
      overrides: {},
      notified: false,
      notifiedOccurrences: []
    }
    return {
      ...state,
      events: state.events.map((e) => (e.id === eventId ? truncated : e)).concat(forked)
    }
  })
}

/**
 * Prunes calendar events whose scheduled date or time has passed.
 *
 * @param onlyNotified - When true, only purges past events that have already been notified.
 * @returns Total count of removed past events.
 */
export function discardPastCalendarEvents(onlyNotified = false): number {
  const now = new Date()
  let count = 0
  calendarStore.update((state) => {
    const retained = state.events.filter((evt) => {
      if (isCalendarEventPast(evt, now)) {
        if (onlyNotified && !evt.notified) {
          return true
        }
        count++
        return false
      }
      return true
    })
    return {
      ...state,
      events: retained
    }
  })
  return count
}

/**
 * Registers an external read-only calendar feed (e.g. Google Calendar or Outlook iCal feed).
 *
 * @param name - Display label for the subscription.
 * @param rawUrl - Subscription URL (supports webcal:// and https://).
 * @param color - Color badge for imported events.
 */
export function addCalendarFeed(
  name: string,
  rawUrl: string,
  color: CalendarFeed['color'] = 'sky'
) {
  const cleanUrl = rawUrl.trim().replace(/^webcal:\/\//i, 'https://')
  const newFeed: CalendarFeed = {
    id: `feed-${Date.now()}`,
    name: name.trim() || 'Subscribed Calendar',
    url: cleanUrl,
    color,
    enabled: true
  }
  calendarStore.update((state) => ({
    ...state,
    feeds: [...state.feeds, newFeed]
  }))
}

/**
 * Removes a calendar feed subscription and prunes its associated events.
 *
 * @param feedId - Identifier of feed to remove.
 */
export function removeCalendarFeed(feedId: string) {
  calendarStore.update((state) => ({
    ...state,
    feeds: state.feeds.filter((f) => f.id !== feedId),
    events: state.events.filter((evt) => evt.feedId !== feedId)
  }))
}

const ICAL_FETCH_TIMEOUT_MS = 10_000

/**
 * Fetches and parses a single iCal feed with a bounded abort timeout.
 */
async function fetchCalendarFeed(
  feed: CalendarFeed
): Promise<{ feedId: string; syncedAt: number; events: CalendarEvent[] }> {
  const controller = new AbortController()
  const timeoutId = setTimeout(() => controller.abort(), ICAL_FETCH_TIMEOUT_MS)
  try {
    const response = await fetch(feed.url, { signal: controller.signal })
    if (!response.ok) {
      throw new Error(`HTTP ${response.status} ${response.statusText}`)
    }
    const text = await response.text()
    const events = parseICSContent(text, feed)
    return { feedId: feed.id, syncedAt: Date.now(), events }
  } finally {
    clearTimeout(timeoutId)
  }
}

/**
 * Synchronizes all registered external feeds over HTTP/HTTPS.
 */
export async function syncAllCalendarFeeds() {
  const state = get(calendarStore)
  if (state.feeds.length === 0) return

  calendarStore.update((s) => ({ ...s, isSyncing: true, lastSyncError: undefined }))

  try {
    const enabledFeeds = state.feeds.filter((feed) => feed.enabled)
    const results = await Promise.allSettled(
      enabledFeeds.map((feed) => fetchCalendarFeed(feed))
    )

    const feedSyncTimes = new Map<string, number>()
    const failedFeedIds = new Set<string>()
    const allSyncedEvents: CalendarEvent[] = []

    results.forEach((result, index) => {
      const feed = enabledFeeds[index]
      if (result.status === 'fulfilled') {
        feedSyncTimes.set(result.value.feedId, result.value.syncedAt)
        allSyncedEvents.push(...result.value.events)
      } else {
        failedFeedIds.add(feed.id)
      }
    })

    calendarStore.update((s) => {
      const activeFeedIds = new Set(s.feeds.map((f) => f.id))
      const updatedFeeds = s.feeds.map((f) => {
        const syncedAt = feedSyncTimes.get(f.id)
        return syncedAt !== undefined ? { ...f, lastSyncedAt: syncedAt } : f
      })
      const validFreshEvents = allSyncedEvents.filter(
        (e) => !e.feedId || activeFeedIds.has(e.feedId)
      )
      const mergedSynced = preserveNotificationState(s.events, validFreshEvents)
      const retainedEvents = s.events.filter((e) => {
        if (e.source !== 'synced') return true
        return Boolean(
          e.feedId && failedFeedIds.has(e.feedId) && activeFeedIds.has(e.feedId)
        )
      })
      return {
        ...s,
        feeds: updatedFeeds,
        // Retain local, google, holiday, and temporarily failed feed events while updating synced iCal ones
        events: [...retainedEvents, ...mergedSynced],
        isSyncing: false
      }
    })
  } catch (err) {
    calendarStore.update((s) => ({
      ...s,
      isSyncing: false,
      lastSyncError: err instanceof Error ? err.message : 'Calendar sync failed'
    }))
  }
}

function normalizeHolidayKey(date: string, title: string): string {
  const norm = title
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, ' ')
    .trim()
  return `${date}|${norm}`
}

/**
 * Loads supported Nager.Date countries once into holidayCountriesStore.
 */
export async function loadHolidayCountries(): Promise<void> {
  if (get(holidayCountriesStore).length > 0) return
  if (typeof GetAvailableHolidayCountries !== 'function') return
  try {
    const list = await GetAvailableHolidayCountries()
    if (Array.isArray(list)) {
      holidayCountriesStore.set(list)
    }
  } catch {
    // ignore offline error
  }
}

const HOLIDAY_COLORS: CalendarEvent['color'][] = [
  'indigo',
  'emerald',
  'amber',
  'purple',
  'rose',
  'sky'
]

function pickHolidayColor(seed: string): CalendarEvent['color'] {
  let hash = 0
  for (let i = 0; i < seed.length; i++) {
    hash = (hash * 31 + seed.charCodeAt(i)) >>> 0
  }
  return HOLIDAY_COLORS[hash % HOLIDAY_COLORS.length]
}

const COUNTRY_LOCAL_LANGS: Record<string, string[]> = {
  PH: ['fil', 'tl'],
  DE: ['de'],
  AT: ['de'],
  CH: ['de', 'fr', 'it'],
  US: ['en'],
  GB: ['en'],
  CA: ['en', 'fr'],
  AU: ['en'],
  NZ: ['en'],
  IE: ['en'],
  SG: ['en'],
  JP: ['ja'],
  KR: ['ko'],
  FR: ['fr'],
  BE: ['fr', 'nl', 'de'],
  ES: ['es'],
  MX: ['es'],
  AR: ['es'],
  CO: ['es'],
  IT: ['it'],
  PT: ['pt'],
  BR: ['pt'],
  NL: ['nl']
}

function pickHolidayDisplay(
  h: PublicHoliday,
  locale: string
): { title: string; description: string } {
  const baseLang = (locale || 'en').toLowerCase().split('-')[0]
  const countryLangs = COUNTRY_LOCAL_LANGS[(h.countryCode || '').toUpperCase()] || []
  const useLocal = baseLang !== 'en' && countryLangs.includes(baseLang)
  const local = (h.localName || '').trim()
  const english = (h.name || '').trim()
  const title = useLocal ? local || english : english || local
  const alternate = useLocal ? english : local
  const description =
    alternate && alternate !== title ? alternate : 'Public Holiday'
  return { title, description }
}

/**
 * Syncs annual public holidays from Nager.Date and applies anti-doubling rules against Google holidays.
 */
export async function syncPublicHolidays(
  year = new Date().getFullYear(),
  countryCode = get(holidayCountryStore)
): Promise<void> {
  const mode = get(holidaySourceStore)
  if (mode === 'off' || mode === 'google') {
    calendarStore.update((s) => ({
      ...s,
      events: s.events.filter((e) => e.source !== 'holiday')
    }))
    return
  }
  if (typeof GetPublicHolidays !== 'function') return

  try {
    const raw: PublicHoliday[] = await GetPublicHolidays(year, countryCode)
    if (!Array.isArray(raw)) return
    const activeLocale = get(localeStore)

    calendarStore.update((s) => {
      const googleHolidayKeys = new Set(
        s.events
          .filter((e) => e.source === 'google' && e.isHoliday)
          .map((e) => normalizeHolidayKey(e.date, e.title))
      )
      const nonHoliday = s.events.filter((e) => e.source !== 'holiday')
      const mapped: CalendarEvent[] = []
      for (const h of raw) {
        const { title, description } = pickHolidayDisplay(h, activeLocale)
        if (!h.date || !title) continue
        if (
          mode === 'auto' &&
          (googleHolidayKeys.has(normalizeHolidayKey(h.date, title)) ||
            googleHolidayKeys.has(normalizeHolidayKey(h.date, h.localName || '')) ||
            googleHolidayKeys.has(normalizeHolidayKey(h.date, h.name || '')))
        ) {
          continue
        }
        mapped.push({
          id: `holiday-${h.countryCode}-${h.date}-${(h.name || title).toLowerCase().replace(/\s+/g, '-')}`,
          title,
          description,
          date: h.date,
          startTime: '',
          isAllDay: true,
          color: pickHolidayColor(`${h.date}|${title}`),
          source: 'holiday',
          isHoliday: true,
          notified: true
        })
      }
      return {
        ...s,
        events: [...nonHoliday, ...mapped]
      }
    })
  } catch {
    // ignore offline error
  }
}

localeStore.subscribe(() => {
  if (isInitialCalendarDiskLoadComplete) {
    void syncPublicHolidays()
  }
})

/**
 * Refreshes Google Calendar OAuth connection status from the DPAPI vault.
 */
export async function refreshGoogleCalendarStatus(): Promise<void> {
  if (typeof GetGoogleCalendarStatus !== 'function') return
  try {
    const status = (await GetGoogleCalendarStatus()) as GoogleCalendarStatusExt
    if (status) {
      googleCalendarStatusStore.set({
        ...status,
        hasWriteAccess: Boolean(status.hasWriteAccess),
        scopes: status.scopes || ''
      })
      if (status.connected) {
        void loadGoogleCalendars()
      }
    }
  } catch {
    // ignore
  }
}

/**
 * Loads the accessible Google Calendar list if backend bindings include GetGoogleCalendars.
 */
export async function loadGoogleCalendars(): Promise<void> {
  const fn = (AppBindings as Record<string, unknown>).GetGoogleCalendars
  if (typeof fn !== 'function') return
  try {
    const list = (await (fn as () => Promise<GoogleCalendarInfo[]>)()) || []
    if (Array.isArray(list)) {
      googleCalendarsStore.set(list)
    }
  } catch {
    // ignore
  }
}

/**
 * Runs RFC 8252 loopback PKCE Google Calendar connection and immediately syncs events.
 */
export async function connectGoogleCalendar(clientId = ''): Promise<void> {
  if (typeof ConnectGoogleCalendar !== 'function') return
  calendarStore.update((s) => ({ ...s, isSyncing: true, lastSyncError: '' }))
  beginAuthSignIn()
  try {
    const status = (await ConnectGoogleCalendar(clientId)) as GoogleCalendarStatusExt
    if (status) {
      googleCalendarStatusStore.set({
        ...status,
        hasWriteAccess: Boolean(status.hasWriteAccess),
        scopes: status.scopes || ''
      })
    }
    fetchedGoogleRanges.clear()
    await syncGoogleCalendar()
  } catch (err) {
    calendarStore.update((s) => ({
      ...s,
      isSyncing: false,
      lastSyncError:
        err instanceof Error
          ? err.message
          : typeof err === 'string' && err.trim()
            ? err
            : 'Google Calendar connection failed'
    }))
  } finally {
    endAuthSignIn()
  }
}

/**
 * Disconnects Google Calendar and removes synced Google events.
 */
export async function disconnectGoogleCalendar(): Promise<void> {
  if (typeof DisconnectGoogleCalendar === 'function') {
    await DisconnectGoogleCalendar()
  }
  fetchedGoogleRanges.clear()
  googleCalendarsStore.set([])
  googleCalendarStatusStore.set({
    connected: false,
    email: '',
    hasClientId: false,
    lastSyncedAt: 0,
    hasWriteAccess: false,
    scopes: ''
  })
  calendarStore.update((s) => ({
    ...s,
    events: s.events.filter((e) => e.source !== 'google')
  }))
  await syncPublicHolidays()
}

type ExtendedGoogleEventDTO = {
  id: string
  title: string
  description?: string
  date: string
  endDate?: string
  startTime?: string
  endTime?: string
  isAllDay: boolean
  location?: string
  hangoutLink?: string
  isHoliday: boolean
  calendarId: string
  calendarSummary?: string
  calendarColor?: string
  recurringEventId?: string
  canEdit?: boolean
  htmlLink?: string
}

function mapGoogleDTOToEvent(ev: ExtendedGoogleEventDTO): CalendarEvent {
  return {
    id: `gcal-${ev.calendarId}-${ev.id}`,
    googleEventId: ev.id,
    calendarId: ev.calendarId,
    calendarSummary: ev.calendarSummary || '',
    calendarColor: ev.calendarColor || '',
    recurringEventId: ev.recurringEventId || undefined,
    canEdit: Boolean(ev.canEdit && !ev.isHoliday),
    htmlLink: ev.htmlLink || undefined,
    title: ev.title || 'Untitled Event',
    description: ev.description || '',
    date: ev.date,
    endDate: ev.endDate || undefined,
    startTime: ev.startTime || '',
    endTime: ev.endTime || '',
    isAllDay: ev.isAllDay,
    location: ev.location || '',
    locationUrl: ev.hangoutLink || undefined,
    color: ev.isHoliday ? 'emerald' : 'sky',
    source: 'google',
    isHoliday: ev.isHoliday
  }
}

/**
 * Copies prior reminder delivery state onto freshly synced events so re-syncs
 * never re-fire dismissed or already-delivered notifications.
 */
function preserveNotificationState(
  existing: CalendarEvent[],
  incoming: CalendarEvent[]
): CalendarEvent[] {
  const byId = new Map<string, CalendarEvent>()
  for (const e of existing) {
    byId.set(e.id, e)
  }
  return incoming.map((evt) => {
    const prev = byId.get(evt.id)
    if (!prev) return evt
    if (
      !prev.notified &&
      (!prev.notifiedOccurrences || prev.notifiedOccurrences.length === 0)
    ) {
      return evt
    }
    return {
      ...evt,
      notified: Boolean(prev.notified),
      notifiedOccurrences: prev.notifiedOccurrences
        ? [...prev.notifiedOccurrences]
        : evt.notifiedOccurrences
    }
  })
}

const GOOGLE_AUTO_SYNC_COOLDOWN_MS = 30_000
let lastGoogleSyncAttemptMs = 0

/**
 * Fetches Google Calendar events and applies holiday anti-doubling rules.
 */
export async function syncGoogleCalendar(daysAhead = 90): Promise<void> {
  if (typeof FetchGoogleCalendarEvents !== 'function') return
  if (get(calendarStore).isSyncing) return
  lastGoogleSyncAttemptMs = Date.now()
  fetchedGoogleRanges.clear()
  calendarStore.update((s) => ({ ...s, isSyncing: true, lastSyncError: '' }))
  try {
    const raw = (await FetchGoogleCalendarEvents(daysAhead)) as ExtendedGoogleEventDTO[]
    const mode = get(holidaySourceStore)
    const googleEvents: CalendarEvent[] = (raw || [])
      .filter((ev) => {
        if (!ev.isHoliday) return true
        return mode !== 'off' && mode !== 'nager'
      })
      .map(mapGoogleDTOToEvent)

    calendarStore.update((s) => ({
      ...s,
      events: [
        ...s.events.filter((e) => e.source !== 'google'),
        ...preserveNotificationState(s.events, googleEvents)
      ],
      isSyncing: false
    }))
    await refreshGoogleCalendarStatus()
    await syncPublicHolidays()
  } catch (err) {
    calendarStore.update((s) => ({
      ...s,
      isSyncing: false,
      lastSyncError:
        err instanceof Error ? err.message : 'Google Calendar sync failed'
    }))
  }
}

/**
 * Triggers a throttled Google Calendar sync when connected and outside the cooldown window.
 */
export function maybeAutoSyncGoogleCalendar(
  minIntervalMs = GOOGLE_AUTO_SYNC_COOLDOWN_MS
): void {
  if (!get(googleCalendarStatusStore).connected) return
  if (get(calendarStore).isSyncing) return
  if (Date.now() - lastGoogleSyncAttemptMs < minIntervalMs) return
  void syncGoogleCalendar()
}

/**
 * Lazily fetches a Google Calendar range when navigating beyond the default sync window.
 */
export async function ensureGoogleRangeLoaded(
  rangeStart: string,
  rangeEnd: string
): Promise<void> {
  if (!get(googleCalendarStatusStore).connected) return
  const fn = (AppBindings as Record<string, unknown>).FetchGoogleCalendarEventsRange
  if (typeof fn !== 'function') return

  const key = `${rangeStart}|${rangeEnd}`
  const cachedAt = fetchedGoogleRanges.get(key)
  if (cachedAt && Date.now() - cachedAt < GOOGLE_RANGE_TTL_MS) return
  if (fetchedGoogleRanges.size >= MAX_GOOGLE_RANGES) {
    const oldestKey = fetchedGoogleRanges.keys().next().value
    if (oldestKey) fetchedGoogleRanges.delete(oldestKey)
  }
  fetchedGoogleRanges.set(key, Date.now())

  try {
    const timeMin = new Date(`${rangeStart}T00:00:00`).toISOString()
    const timeMax = new Date(`${rangeEnd}T23:59:59`).toISOString()
    const raw = (await (
      fn as (minISO: string, maxISO: string) => Promise<ExtendedGoogleEventDTO[]>
    )(timeMin, timeMax)) || []
    const mode = get(holidaySourceStore)
    const mapped = raw
      .filter((ev) => !ev.isHoliday || (mode !== 'off' && mode !== 'nager'))
      .map(mapGoogleDTOToEvent)

    calendarStore.update((s) => {
      const preserved = preserveNotificationState(s.events, mapped)
      const byId = new Map(s.events.map((e) => [e.id, e]))
      for (const ev of preserved) byId.set(ev.id, ev)
      return { ...s, events: Array.from(byId.values()) }
    })
  } catch {
    fetchedGoogleRanges.delete(key)
  }
}

function toGoEventInput(input: GoogleEventWriteInput) {
  return {
    title: input.title,
    description: input.description || '',
    date: input.date,
    endDate: input.endDate || '',
    startTime: input.startTime || '',
    endTime: input.endTime || '',
    isAllDay: input.isAllDay,
    location: input.location || '',
    recurrenceRule: input.recurrence ? serializeRRule(input.recurrence) : '',
    reminderMinutes:
      typeof input.reminderMinutes === 'number'
        ? input.reminderMinutes
        : input.reminderMinutes === null
          ? -1
          : null
  }
}

export async function createGoogleCalendarEvent(
  calendarId: string,
  input: GoogleEventWriteInput
): Promise<boolean> {
  const fn = (AppBindings as Record<string, unknown>).CreateGoogleCalendarEvent
  if (typeof fn !== 'function') {
    throw new Error('Rebuild required to enable Google Calendar write bindings.')
  }
  const dto = await (
    fn as (calId: string, payload: unknown) => Promise<ExtendedGoogleEventDTO>
  )(calendarId, toGoEventInput(input))
  if (dto?.id) {
    const mapped = mapGoogleDTOToEvent(dto)
    calendarStore.update((s) => ({ ...s, events: [...s.events, mapped] }))
  }
  await syncGoogleCalendar()
  return true
}

export async function updateGoogleCalendarEvent(
  calendarId: string,
  googleEventId: string,
  input: GoogleEventWriteInput
): Promise<boolean> {
  const fn = (AppBindings as Record<string, unknown>).UpdateGoogleCalendarEvent
  if (typeof fn !== 'function') {
    throw new Error('Rebuild required to enable Google Calendar write bindings.')
  }
  await (
    fn as (
      calId: string,
      evId: string,
      payload: unknown
    ) => Promise<ExtendedGoogleEventDTO>
  )(calendarId, googleEventId, toGoEventInput(input))
  await syncGoogleCalendar()
  return true
}

export async function deleteGoogleCalendarEvent(
  calendarId: string,
  googleEventId: string
): Promise<boolean> {
  const fn = (AppBindings as Record<string, unknown>).DeleteGoogleCalendarEvent
  if (typeof fn !== 'function') {
    throw new Error('Rebuild required to enable Google Calendar write bindings.')
  }
  await (fn as (calId: string, evId: string) => Promise<void>)(
    calendarId,
    googleEventId
  )
  calendarStore.update((s) => ({
    ...s,
    events: s.events.filter(
      (e) =>
        !(
          e.source === 'google' &&
          e.calendarId === calendarId &&
          (e.googleEventId === googleEventId ||
            e.recurringEventId === googleEventId)
        )
    )
  }))
  return true
}

// ============================================================================
// Event Reminder Watcher
// ============================================================================
let reminderWatcherTimeout: ReturnType<typeof setTimeout> | null = null

/**
 * Checks upcoming, in-progress, and concluded calendar events against current system time
 * and dispatches one-shot Vinta notifications when scheduled times arrive or when launching
 * after scheduled events have already started.
 * Do not gate on calendar UI visibility: hiding the tab or widget must not silence reminders.
 */
let lastHabitReminderCheckAt = 0

export function checkCalendarEventReminders(fromWatcher = false): void {
  const nowMs = Date.now()
  if (fromWatcher || nowMs - lastHabitReminderCheckAt >= 60000) {
    lastHabitReminderCheckAt = nowMs
    for (const habit of collectDueHabitReminders(nowMs)) {
      sendVintaNotification({
        title: habit.title,
        message: 'Daily habit reminder',
        icon: 'vinta-icon:habit',
        dedupeKey: `habit-reminder:${habit.id}`
      })
    }
  }

  const state = get(calendarStore)
  if (!state.events || state.events.length === 0) return

  const now = new Date()
  const todayKey = formatDateKey(now)
  const tomorrowKey = addDaysToKey(todayKey, 1)
  const currentTotalMin = now.getHours() * 60 + now.getMinutes()
  const currentHours = String(now.getHours()).padStart(2, '0')
  const currentMinutes = String(now.getMinutes()).padStart(2, '0')
  const currentTimeKey = `${currentHours}:${currentMinutes}`

  const expanded = expandEventOccurrences(state.events, todayKey, tomorrowKey)
  const notifiedByEvent = new Map<string, Set<string>>()

  for (const occ of expanded) {
    const evt = occ.event
    const master = state.events.find((e) => e.id === evt.id) || evt
    if (master.reminderMinutes === null) continue
    if (!master.recurrence && master.notified) continue

    const alreadySet = new Set(master.notifiedOccurrences || [])
    if (alreadySet.has(occ.occurrenceId)) continue

    const isAllDay = Boolean(evt.isAllDay)
    const leadMin =
      typeof master.reminderMinutes === 'number' ? master.reminderMinutes : 0
    let shouldNotify = false
    let statusPrefix = ''

    if (occ.date === todayKey && isAllDay) {
      if (currentTimeKey >= '09:00') {
        shouldNotify = true
        statusPrefix = 'All Day'
      }
    } else if (!isAllDay && evt.startTime) {
      const [hStr, mStr] = evt.startTime.split(':')
      const h = parseInt(hStr, 10)
      const m = parseInt(mStr, 10)
      if (!isNaN(h) && !isNaN(m)) {
        const startTotalMin =
          h * 60 + m + (occ.date === tomorrowKey ? 1440 : 0)
        const triggerMin = startTotalMin - leadMin
        if (currentTotalMin >= triggerMin) {
          shouldNotify = true
          const endMin = evt.endTime
            ? (() => {
                const [eh, em] = evt.endTime.split(':').map(Number)
                return eh * 60 + em + (occ.date === tomorrowKey ? 1440 : 0)
              })()
            : startTotalMin + 60
          if (currentTotalMin >= endMin) {
            statusPrefix = 'Missed event'
          } else if (currentTotalMin < startTotalMin) {
            const minsUntil = startTotalMin - currentTotalMin
            statusPrefix = `In ${minsUntil} min`
          } else if (currentTotalMin === startTotalMin) {
            statusPrefix = 'Starting now'
          } else {
            statusPrefix = 'In progress'
          }
        }
      }
    }

    if (!shouldNotify) continue

    let bucket = notifiedByEvent.get(evt.id)
    if (!bucket) {
      bucket = new Set<string>()
      notifiedByEvent.set(evt.id, bucket)
    }
    bucket.add(occ.occurrenceId)

    const timeRangeStr = evt.startTime
      ? `${evt.startTime}${evt.endTime ? ` - ${evt.endTime}` : ''}`
      : 'Scheduled'
    const parts: string[] = [
      statusPrefix ? `${statusPrefix} (${timeRangeStr})` : timeRangeStr
    ]
    if (evt.location?.trim()) parts.push(evt.location.trim())
    if (evt.description?.trim()) parts.push(evt.description.trim())

    const meetingUrl = extractMeetingUrl(evt)
    notifyCalendarEvent({
      title: evt.title,
      message: parts.join(' • '),
      meetingUrl: meetingUrl ?? undefined
    })
  }

  // Mark past non-recurring events as notified to avoid stale spam
  const staleOneOffIds = new Set<string>()
  for (const evt of state.events) {
    if (evt.recurrence || evt.notified) continue
    if (evt.date < todayKey) staleOneOffIds.add(evt.id)
  }

  if (notifiedByEvent.size > 0 || staleOneOffIds.size > 0) {
    calendarStore.update((s) => ({
      ...s,
      events: s.events.map((e) => {
        const added = notifiedByEvent.get(e.id)
        const isStale = staleOneOffIds.has(e.id)
        if (!added && !isStale) return e
        const merged = added
          ? Array.from(new Set([...(e.notifiedOccurrences || []), ...added])).slice(-200)
          : e.notifiedOccurrences
        return {
          ...e,
          notified: !e.recurrence ? true : e.notified,
          notifiedOccurrences: merged
        }
      })
    }))
  }

  // If auto-discard setting is active, prune past events that have been notified
  if (get(autoDiscardPastEventsStore)) {
    discardPastCalendarEvents(true)
  }
}

function parseReminderTime(time: string): { hours: number; minutes: number } | null {
  const match = /^(\d{1,2}):(\d{2})$/.exec(time)
  if (!match) return null
  const hours = parseInt(match[1], 10)
  const minutes = parseInt(match[2], 10)
  if (!Number.isFinite(hours) || !Number.isFinite(minutes)) return null
  return { hours, minutes }
}

/**
 * Returns the earliest upcoming reminder check time, capped by the next local midnight.
 */
function nextCalendarReminderTimestamp(nowMs: number): number {
  const now = new Date(nowMs)
  const nextMidnight = new Date(
    now.getFullYear(),
    now.getMonth(),
    now.getDate() + 1,
    0,
    0,
    0,
    150
  ).getTime()
  let next = nextMidnight
  const consider = (ts: number) => {
    if (ts < next) next = ts
  }
  const todayKey = formatDateKey(now)
  const tomorrowKey = addDaysToKey(todayKey, 1)

  const habitsState = get(habitsStore)
  if (habitsState.initialized && habitsState.enabled) {
    for (const habit of habitsState.habits) {
      if (!isHabitScheduledOnDate(habit, now)) continue
      if (isRoutineCompleteOnDate(habit, todayKey)) continue

    if (habit.snoozedUntil && habit.snoozedUntil > nowMs) {
      consider(habit.snoozedUntil + 250)
      continue
    }

    if (habit.reminderTime) {
      const parts = parseReminderTime(habit.reminderTime)
      if (!parts) continue
      const lastRemindedDay = habit.lastRemindedAt
        ? formatDateKey(new Date(habit.lastRemindedAt))
        : ''
      if (lastRemindedDay === todayKey) continue
      const candidate = new Date(
        now.getFullYear(),
        now.getMonth(),
        now.getDate(),
        parts.hours,
        parts.minutes,
        0,
        250
      ).getTime()
      consider(candidate <= nowMs ? nowMs + 60_000 : candidate)
      continue
    }

      if (habit.reminderMinutes > 0) {
        const candidate =
          (habit.lastRemindedAt || 0) + habit.reminderMinutes * 60 * 1000
        consider(candidate <= nowMs ? nowMs + 60_000 : candidate)
      }
    }
  }

  const state = get(calendarStore)
  if (state.events.length > 0) {
    const expanded = expandEventOccurrences(state.events, todayKey, tomorrowKey)
    for (const occ of expanded) {
      const evt = occ.event
      const master = state.events.find((e) => e.id === evt.id) || evt
      if (master.reminderMinutes === null) continue
      if (!master.recurrence && master.notified) continue
      const alreadyNotified = new Set(master.notifiedOccurrences || [])
      if (alreadyNotified.has(occ.occurrenceId)) continue

      const isAllDay = Boolean(evt.isAllDay)
      if (occ.date === todayKey && isAllDay) {
        const candidate = new Date(
          now.getFullYear(),
          now.getMonth(),
          now.getDate(),
          9,
          0,
          0,
          250
        ).getTime()
        consider(candidate <= nowMs ? nowMs + 60_000 : candidate)
        continue
      }
      if (isAllDay || !evt.startTime) continue
      const parts = parseReminderTime(evt.startTime)
      if (!parts) continue
      const [year, month, day] = occ.date.split('-').map(Number)
      const startTs = new Date(
        year,
        month - 1,
        day,
        parts.hours,
        parts.minutes,
        0,
        250
      ).getTime()
      const leadMin =
        typeof master.reminderMinutes === 'number' ? master.reminderMinutes : 0
      const candidate = startTs - leadMin * 60 * 1000
      consider(candidate <= nowMs ? nowMs + 60_000 : candidate)
    }
  }

  return next
}

const MAX_REMINDER_TIMEOUT_MS = 6 * 60 * 60 * 1000

function syncReminderWatcherState(): void {
  if (reminderWatcherTimeout) {
    clearTimeout(reminderWatcherTimeout)
    reminderWatcherTimeout = null
  }
  const needsWatcher =
    get(calendarStore).events.length > 0 || get(habitsStore).enabled
  if (!needsWatcher) return

  const nowMs = Date.now()
  const nextMs = nextCalendarReminderTimestamp(nowMs)
  const rawDelay = Number.isFinite(nextMs)
    ? nextMs - nowMs
    : MAX_REMINDER_TIMEOUT_MS
  const delay = Math.min(Math.max(1000, rawDelay), MAX_REMINDER_TIMEOUT_MS)
  reminderWatcherTimeout = setTimeout(() => {
    reminderWatcherTimeout = null
    checkCalendarEventReminders(true)
    syncReminderWatcherState()
  }, delay)
}

/**
 * Starts the calendar and habit reminder watcher, scheduled to the next due reminder.
 */
export function startCalendarReminderWatcher(): void {
  void initHabitsStore()
  syncReminderWatcherState()
}

const GOOGLE_SYNC_INTERVAL_MS = 120_000
let googleSyncRefCount = 0
let googleSyncInterval: ReturnType<typeof setInterval> | null = null

function handleGoogleSyncWindowFocus(): void {
  maybeAutoSyncGoogleCalendar()
}

function handleGoogleSyncVisibilityChange(): void {
  if (document.visibilityState === 'visible') {
    maybeAutoSyncGoogleCalendar()
  }
}

/**
 * Acquires a shared, ref-counted Google Calendar sync scheduler.
 *
 * Returns a release function that clears the interval and detaches listeners
 * once the last active consumer unmounts.
 */
export function acquireGoogleCalendarSync(): () => void {
  if (typeof window === 'undefined') {
    return () => {}
  }

  googleSyncRefCount += 1
  if (googleSyncRefCount === 1) {
    window.addEventListener('focus', handleGoogleSyncWindowFocus)
    document.addEventListener(
      'visibilitychange',
      handleGoogleSyncVisibilityChange
    )
    googleSyncInterval = setInterval(() => {
      if (document.visibilityState === 'visible') {
        maybeAutoSyncGoogleCalendar(90_000)
      }
    }, GOOGLE_SYNC_INTERVAL_MS)
  }

  let released = false
  return () => {
    if (released) return
    released = true
    googleSyncRefCount = Math.max(0, googleSyncRefCount - 1)
    if (googleSyncRefCount === 0) {
      if (googleSyncInterval) {
        clearInterval(googleSyncInterval)
        googleSyncInterval = null
      }
      window.removeEventListener('focus', handleGoogleSyncWindowFocus)
      document.removeEventListener(
        'visibilitychange',
        handleGoogleSyncVisibilityChange
      )
    }
  }
}

let lastHolidayYear = new Date().getFullYear()

if (typeof window !== 'undefined') {
  calendarStore.subscribe(syncReminderWatcherState)
  habitsStore.subscribe(syncReminderWatcherState)
  currentDateKeyStore.subscribe((key) => {
    const year = Number(key.slice(0, 4))
    if (Number.isFinite(year) && year !== lastHolidayYear) {
      lastHolidayYear = year
      void syncPublicHolidays(year)
    }
  })
  let lastReminderWakeAt = 0
  const handleReminderWake = () => {
    if (document.visibilityState === 'hidden') return
    const now = Date.now()
    if (now - lastReminderWakeAt < 30_000) return
    lastReminderWakeAt = now
    checkCalendarEventReminders(true)
    syncReminderWatcherState()
  }
  window.addEventListener('focus', handleReminderWake)
  document.addEventListener('visibilitychange', handleReminderWake)
  startCalendarReminderWatcher()
}
