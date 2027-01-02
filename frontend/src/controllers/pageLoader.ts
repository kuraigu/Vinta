/**
 * @fileoverview Zero-cycle page registry storage and dynamic loader helpers.
 *
 * Leaf widgets, tabs, and controllers import from this module so they never
 * create a static circular dependency on eager page components in pageRegistry.ts.
 */

import type { Component } from 'svelte'
import { writable } from 'svelte/store'
import type { IslandConfig, PageVisibility } from '../store'

export interface PageEntry {
  page: Component
  config: IslandConfig
}

interface LazyPageModule {
  default: Component
  config: IslandConfig
}

export const LAZY_PAGE_LOADERS: Record<string, () => Promise<LazyPageModule>> = {
  notes: () => import('../pages/NotesPage.svelte') as Promise<LazyPageModule>,
  calculator: () =>
    import('../pages/CalculatorPage.svelte') as Promise<LazyPageModule>,
  colorpicker: () =>
    import('../pages/ColorPickerPage.svelte') as Promise<LazyPageModule>,
  calendar: () =>
    import('../pages/CalendarPage.svelte') as Promise<LazyPageModule>,
  weather: () =>
    import('../pages/WeatherPage.svelte') as Promise<LazyPageModule>,
  clipboard: () =>
    import('../pages/ClipboardPage.svelte') as Promise<LazyPageModule>,
  capture: () =>
    import('../pages/CapturePage.svelte') as Promise<LazyPageModule>,
  actioncenter: () =>
    import('../pages/ActionCenterPage.svelte') as Promise<LazyPageModule>,
  flashcards: () =>
    import('../pages/FlashcardsPage.svelte') as Promise<LazyPageModule>,
  habits: () =>
    import('../pages/HabitsPage.svelte') as Promise<LazyPageModule>,
  audiomixer: () =>
    import('../pages/AudioMixerPage.svelte') as Promise<LazyPageModule>,
  keyboardsounds: () =>
    import('../pages/KeyboardSoundsPage.svelte') as Promise<LazyPageModule>
}

export const VISIBILITY_KEY_BY_ID: Partial<
  Record<string, keyof PageVisibility>
> = {
  media: 'media',
  notifications: 'notifications',
  notes: 'notes',
  calculator: 'calculator',
  timer: 'timer',
  calendar: 'calendar',
  weather: 'weather',
  fileshelf: 'fileshelf',
  clipboard: 'clipboard',
  capture: 'capture',
  flashcards: 'flashcards',
  habits: 'habits',
  webapps: 'webapps',
  actioncenter: 'actioncenter',
  devhub: 'devhub',
  gamemode: 'gamemode',
  audiomixer: 'audiomixer',
  keyboardsounds: 'keyboardsounds'
}

export const PAGE_MAPPINGS: Record<string, PageEntry> = {}
export const PAGE_ID_BY_COMPONENT = new Map<Component, string>()
export const PAGE_VISIBILITY_KEY_BY_COMPONENT = new Map<
  Component,
  keyof PageVisibility
>()

/** Increments whenever a lazy page resolves so derived split-view state re-evaluates. */
export const pageRegistryRevision = writable(0)

const pendingPageLoads = new Map<string, Promise<PageEntry | null>>()

/**
 * Registers an eagerly imported page component into the shared lookup maps.
 */
export function registerEagerPage(
  id: string,
  page: Component,
  config: IslandConfig
): void {
  PAGE_MAPPINGS[id] = { page, config }
  PAGE_ID_BY_COMPONENT.set(page, id)
  const visKey = VISIBILITY_KEY_BY_ID[id]
  if (visKey) {
    PAGE_VISIBILITY_KEY_BY_COMPONENT.set(page, visKey)
  }
}

/**
 * Resolves a page component and its config by ID, dynamically importing standalone pages on demand.
 */
export function loadPageEntry(id: string): Promise<PageEntry | null> {
  const existing = PAGE_MAPPINGS[id]
  if (existing) return Promise.resolve(existing)

  const loader = LAZY_PAGE_LOADERS[id]
  if (!loader) return Promise.resolve(null)

  const inflight = pendingPageLoads.get(id)
  if (inflight) return inflight

  const promise = loader()
    .then((mod) => {
      const entry: PageEntry = { page: mod.default, config: mod.config }
      PAGE_MAPPINGS[id] = entry
      PAGE_ID_BY_COMPONENT.set(entry.page, id)
      const visKey = VISIBILITY_KEY_BY_ID[id]
      if (visKey) {
        PAGE_VISIBILITY_KEY_BY_COMPONENT.set(entry.page, visKey)
      }
      pageRegistryRevision.update((n) => n + 1)
      return entry
    })
    .catch(() => null)
    .finally(() => {
      pendingPageLoads.delete(id)
    })

  pendingPageLoads.set(id, promise)
  return promise
}

/**
 * Navigates to a page by ID synchronously when already loaded, or after its lazy chunk resolves.
 */
export function navigateToPageById(
  id: string,
  navigate: (page: Component, config: IslandConfig, expand?: boolean) => void,
  expand = true
): void {
  const existing = PAGE_MAPPINGS[id]
  if (existing) {
    navigate(existing.page, existing.config, expand)
    return
  }
  void loadPageEntry(id).then((entry) => {
    if (entry) {
      navigate(entry.page, entry.config, expand)
    }
  })
}
