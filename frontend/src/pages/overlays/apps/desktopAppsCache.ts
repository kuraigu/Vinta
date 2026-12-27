/**
 * @fileoverview Module-level cache and background event sync for installed Windows Desktop Apps.
 *
 * Persists the loaded catalog across AppsOverlayPage mount/unmount cycles so re-opening
 * Desktop Apps renders immediately with zero loading flash, and subscribes once to
 * Wails `desktop-apps-updated` events to apply background catalog refreshes silently.
 */

import { get, writable } from 'svelte/store'
import { Events } from '$lib/events'
import { GetInstalledWindowsApps } from '../../../../bindings/Vinta/backend/app.js'
import {
  nativeIconsStore,
  requestNativeAppIcon
} from '../../../services/iconService'
import type { DesktopAppItem } from './appsRegistry'

export const DESKTOP_APPS_UPDATED_EVENT = 'desktop-apps-updated'
const DESKTOP_APPS_STORAGE_KEY = 'vinta_desktop_apps_cache_v1'
const PREWARM_ICON_COUNT = 12

function readPersistedCatalog(): DesktopAppItem[] {
  if (typeof localStorage === 'undefined') return []
  try {
    const raw = localStorage.getItem(DESKTOP_APPS_STORAGE_KEY)
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    if (
      Array.isArray(parsed) &&
      (parsed.length === 0 || isDesktopAppItem(parsed[0]))
    ) {
      return parsed as DesktopAppItem[]
    }
  } catch {
    // ignore storage read errors
  }
  return []
}

function writePersistedCatalog(apps: DesktopAppItem[]): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(DESKTOP_APPS_STORAGE_KEY, JSON.stringify(apps))
  } catch {
    // ignore storage quota/write errors
  }
}

const initialCachedApps = readPersistedCatalog()

export const desktopAppsStore = writable<DesktopAppItem[]>(initialCachedApps)
export const desktopAppsLoadedStore = writable<boolean>(false)
export const desktopAppsLoadingStore = writable<boolean>(false)

let catalogLoaded = false
let inFlightLoad: Promise<DesktopAppItem[]> | null = null
let subscribedToUpdates = false
const requestedDesktopIconKeys = new Set<string>()

/**
 * Resolves the icon extraction target (AUMID or shortcut path) for a desktop app.
 */
export function getDesktopAppIconTarget(app: DesktopAppItem): string {
  return app.appId || (app.kind === 'shortcut' ? app.target : '')
}

/**
 * Computes the normalized native icon cache key matching `iconService`.
 */
export function getDesktopAppIconKey(app: DesktopAppItem): string {
  const target = getDesktopAppIconTarget(app)
  return `${app.sourceApp.toLowerCase()}|${target.toLowerCase()}`
}

/**
 * Returns whether an icon extraction has already been dispatched for this key.
 */
export function hasRequestedDesktopIcon(key: string): boolean {
  return requestedDesktopIconKeys.has(key)
}

/**
 * Marks an icon key as already requested so it is not re-dispatched across opens.
 */
export function markDesktopIconRequested(key: string): void {
  if (key) requestedDesktopIconKeys.add(key)
}

function isDesktopAppItem(value: unknown): value is DesktopAppItem {
  return (
    typeof value === 'object' &&
    value !== null &&
    typeof (value as { id?: unknown }).id === 'string' &&
    typeof (value as { name?: unknown }).name === 'string'
  )
}

function extractDesktopAppsPayload(ev: unknown): DesktopAppItem[] | null {
  const raw =
    ev && typeof ev === 'object' && 'data' in ev
      ? (ev as { data?: unknown }).data
      : ev

  if (Array.isArray(raw)) {
    if (raw.length === 1 && Array.isArray(raw[0])) {
      const inner = raw[0] as unknown[]
      if (inner.length === 0 || isDesktopAppItem(inner[0])) {
        return inner as DesktopAppItem[]
      }
    }
    if (
      raw.length === 1 &&
      raw[0] &&
      typeof raw[0] === 'object' &&
      'apps' in raw[0] &&
      Array.isArray((raw[0] as { apps?: unknown }).apps)
    ) {
      return (raw[0] as { apps: DesktopAppItem[] }).apps
    }
    if (raw.length === 0 || isDesktopAppItem(raw[0])) {
      return raw as DesktopAppItem[]
    }
  }

  if (
    raw &&
    typeof raw === 'object' &&
    'apps' in raw &&
    Array.isArray((raw as { apps?: unknown }).apps)
  ) {
    return (raw as { apps: DesktopAppItem[] }).apps
  }

  return null
}

/**
 * Subscribes once at module scope to backend background-refresh events.
 */
export function ensureDesktopAppsEventSubscription(): void {
  if (subscribedToUpdates) return
  subscribedToUpdates = true

  Events.OnGlobal(DESKTOP_APPS_UPDATED_EVENT, (ev: unknown) => {
    const updated = extractDesktopAppsPayload(ev)
    if (!updated) return
    desktopAppsStore.set(updated)
    writePersistedCatalog(updated)
    catalogLoaded = true
    desktopAppsLoadedStore.set(true)
  })
}

/**
 * Loads the Desktop Apps catalog, returning the in-memory cache immediately
 * unless `forceRefresh` is requested or the catalog has not been loaded yet.
 */
export async function loadDesktopApps(
  forceRefresh = false
): Promise<DesktopAppItem[]> {
  ensureDesktopAppsEventSubscription()

  if (!forceRefresh && catalogLoaded) {
    return get(desktopAppsStore)
  }

  if (inFlightLoad && !forceRefresh) {
    return inFlightLoad
  }

  const showLoading = forceRefresh || get(desktopAppsStore).length === 0
  if (showLoading) {
    desktopAppsLoadingStore.set(true)
  }

  const request = (async () => {
    try {
      const list = await GetInstalledWindowsApps(forceRefresh)
      if (Array.isArray(list)) {
        desktopAppsStore.set(list)
        writePersistedCatalog(list)
        catalogLoaded = true
        desktopAppsLoadedStore.set(true)
        return list
      }
      return get(desktopAppsStore)
    } catch {
      return get(desktopAppsStore)
    } finally {
      if (inFlightLoad === request) {
        inFlightLoad = null
      }
      if (showLoading) {
        desktopAppsLoadingStore.set(false)
      }
    }
  })()

  inFlightLoad = request
  return request
}

/**
 * Requests native icons for pinned desktop apps and the first batch of desktop apps
 * so switching to or opening the Desktop Apps tab renders icons immediately.
 */
function prewarmTopDesktopIcons(
  apps: DesktopAppItem[],
  pinnedIds: readonly string[]
): void {
  if (apps.length === 0) return
  const pinnedSet = new Set(pinnedIds)
  const candidates: DesktopAppItem[] = []
  const seenIds = new Set<string>()

  for (const app of apps) {
    if (pinnedSet.has(`desktop:${app.id}`) && !seenIds.has(app.id)) {
      seenIds.add(app.id)
      candidates.push(app)
    }
  }
  for (let i = 0; i < apps.length && i < PREWARM_ICON_COUNT; i++) {
    const app = apps[i]
    if (!seenIds.has(app.id)) {
      seenIds.add(app.id)
      candidates.push(app)
    }
  }

  const cachedIcons = get(nativeIconsStore)
  for (const app of candidates) {
    const key = getDesktopAppIconKey(app)
    if (!key || hasRequestedDesktopIcon(key) || cachedIcons[key]) continue
    markDesktopIconRequested(key)
    requestNativeAppIcon(app.sourceApp, getDesktopAppIconTarget(app))
  }
}

/**
 * Pre-warms the Desktop Apps catalog and top/pinned native icons silently
 * without showing any loading indicator when cached apps exist.
 */
export function prewarmDesktopApps(pinnedIds: readonly string[] = []): void {
  ensureDesktopAppsEventSubscription()
  const existing = get(desktopAppsStore)
  if (existing.length > 0) {
    prewarmTopDesktopIcons(existing, pinnedIds)
  }
  void loadDesktopApps(false).then((list) => {
    if (list.length > 0) {
      prewarmTopDesktopIcons(list, pinnedIds)
    }
  })
}
