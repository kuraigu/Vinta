/**
 * @fileoverview State store for side-by-side Split View inside the expanded island,
 * including permanently saved split groups and optional active-split persistence.
 */

import { get, writable } from 'svelte/store'

export type SplitGroupPair = [string, string]

export const SPLIT_CAPABLE_PAGE_IDS = [
  'notes',
  'timer',
  'calculator',
  'calendar',
  'audiomixer',
  'weather',
  'fileshelf',
  'clipboard',
  'capture',
  'habits',
  'flashcards',
  'performance',
  'webapps'
] as const

const GROUPS_STORAGE_KEY = 'vinta_split_groups'
const ACTIVE_STORAGE_KEY = 'vinta_active_split'
const ACTIVE_PAIR_STORAGE_KEY = 'vinta_active_split_pair'

function loadSavedGroups(): SplitGroupPair[] {
  if (typeof window === 'undefined') return []
  try {
    const raw = window.localStorage.getItem(GROUPS_STORAGE_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter(
      (entry): entry is SplitGroupPair =>
        Array.isArray(entry) &&
        entry.length === 2 &&
        typeof entry[0] === 'string' &&
        typeof entry[1] === 'string' &&
        entry[0] !== entry[1] &&
        isSplitCapablePageId(entry[0]) &&
        isSplitCapablePageId(entry[1])
    )
  } catch {
    return []
  }
}

function loadActiveSplit(): string | null {
  if (typeof window === 'undefined') return null
  try {
    const raw = window.localStorage.getItem(ACTIVE_STORAGE_KEY)
    return raw && isSplitCapablePageId(raw) ? raw : null
  } catch {
    return null
  }
}

function persistSavedGroups(groups: SplitGroupPair[]): void {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(GROUPS_STORAGE_KEY, JSON.stringify(groups))
  } catch {
    // Ignore storage quota errors
  }
}

function persistActiveSplit(secondaryId: string | null): void {
  if (typeof window === 'undefined') return
  try {
    if (secondaryId && isSplitCapablePageId(secondaryId)) {
      window.localStorage.setItem(ACTIVE_STORAGE_KEY, secondaryId)
    } else {
      window.localStorage.removeItem(ACTIVE_STORAGE_KEY)
    }
  } catch {
    // Ignore storage quota errors
  }
}

function loadActivePair(): SplitGroupPair | null {
  if (typeof window === 'undefined') return null
  try {
    const raw = window.localStorage.getItem(ACTIVE_PAIR_STORAGE_KEY)
    if (!raw) return null
    const parsed = JSON.parse(raw)
    if (
      Array.isArray(parsed) &&
      parsed.length === 2 &&
      typeof parsed[0] === 'string' &&
      typeof parsed[1] === 'string' &&
      parsed[0] !== parsed[1] &&
      isSplitCapablePageId(parsed[0]) &&
      isSplitCapablePageId(parsed[1])
    ) {
      return [parsed[0], parsed[1]]
    }
    return null
  } catch {
    return null
  }
}

function persistActivePair(pair: SplitGroupPair | null): void {
  if (typeof window === 'undefined') return
  try {
    if (
      pair &&
      pair[0] !== pair[1] &&
      isSplitCapablePageId(pair[0]) &&
      isSplitCapablePageId(pair[1])
    ) {
      window.localStorage.setItem(ACTIVE_PAIR_STORAGE_KEY, JSON.stringify(pair))
    } else {
      window.localStorage.removeItem(ACTIVE_PAIR_STORAGE_KEY)
    }
  } catch {
    // Ignore storage quota errors
  }
}

export const splitSecondaryPageIdStore = writable<string | null>(loadActiveSplit())
export const splitPairStore = writable<SplitGroupPair | null>(loadActivePair())
export const savedSplitGroupsStore = writable<SplitGroupPair[]>(loadSavedGroups())

/**
 * Returns true if the given page ID supports side-by-side Split View.
 */
export function isSplitCapablePageId(id: string | null | undefined): boolean {
  if (!id) return false
  return (SPLIT_CAPABLE_PAGE_IDS as readonly string[]).includes(id)
}

export function pairMatches(a: SplitGroupPair, x: string, y: string): boolean {
  return (a[0] === x && a[1] === y) || (a[0] === y && a[1] === x)
}

/**
 * Returns true if the given pair is permanently saved.
 */
export function isSplitGroupSaved(primaryId: string, secondaryId: string): boolean {
  return get(savedSplitGroupsStore).some((g) => pairMatches(g, primaryId, secondaryId))
}

/**
 * Opens a secondary split pane and persists it as the active split view.
 * When primaryId is provided, records the full ordered pair so shell chrome
 * (such as the Dock) can restore and render the group while minimized or on Home.
 */
export function openSplit(secondaryId: string, primaryId?: string): void {
  if (!isSplitCapablePageId(secondaryId)) return
  splitSecondaryPageIdStore.set(secondaryId)
  persistActiveSplit(secondaryId)
  if (primaryId && isSplitCapablePageId(primaryId) && primaryId !== secondaryId) {
    const pair: SplitGroupPair = [primaryId, secondaryId]
    splitPairStore.set(pair)
    persistActivePair(pair)
  }
}

/**
 * Saves or removes a split group pair permanently.
 */
export function toggleSaveSplitGroup(primaryId: string, secondaryId: string): boolean {
  if (!isSplitCapablePageId(primaryId) || !isSplitCapablePageId(secondaryId) || primaryId === secondaryId) {
    return false
  }
  const current = get(savedSplitGroupsStore)
  const exists = current.some((g) => pairMatches(g, primaryId, secondaryId))
  const next: SplitGroupPair[] = exists
    ? current.filter((g) => !pairMatches(g, primaryId, secondaryId))
    : ([[primaryId, secondaryId], ...current] as SplitGroupPair[]).slice(0, 6)
  savedSplitGroupsStore.set(next)
  persistSavedGroups(next)
  return !exists
}

/**
 * Removes a saved split group pair.
 */
export function removeSavedSplitGroup(primaryId: string, secondaryId: string): void {
  const next = get(savedSplitGroupsStore).filter(
    (g) => !pairMatches(g, primaryId, secondaryId)
  )
  savedSplitGroupsStore.set(next)
  persistSavedGroups(next)
}

/**
 * Closes the secondary split pane and clears the active split persistence.
 * Saved groups remain preserved.
 */
export function closeSplit(): void {
  splitSecondaryPageIdStore.set(null)
  persistActiveSplit(null)
  splitPairStore.set(null)
  persistActivePair(null)
}
