/**
 * @fileoverview Reactive translation and localization service.
 *
 * Handles translation lookups, {token} interpolation, English fallbacks,
 * and loads user-added JSON translation files from `%APPDATA%/FreeMatrix Studios/Vinta/locales`.
 */

import { writable, derived, get } from 'svelte/store'
import { localeStore } from '../stores/settings'
import enCatalog from '../locales/en.json'
import {
  GetCustomLocales,
  OpenLocalesFolder
} from '../../bindings/Vinta/backend/app.js'

export interface LocaleOption {
  id: string
  name: string
  flag?: string
  isCustom?: boolean
}

export interface LocaleMetadata {
  authors: string[]
  lastUpdated: string
  version: number
  baseVersion: number
  isVersionBehind: boolean
  translatedCount: number
  totalCount: number
  untranslatedCount: number
  coveragePct: number
}

/** Standard embedded locale metadata */
export const BUILTIN_LOCALES: LocaleOption[] = [
  { id: 'en', name: 'English (US)', flag: 'en' },
  { id: 'en-GB', name: 'English (UK)', flag: 'en-gb' },
  { id: 'fil', name: 'Filipino', flag: 'fil' },
  { id: 'de', name: 'Deutsch', flag: 'de' },
  { id: 'uk', name: 'Українська', flag: 'uk' }
]

type TranslationCatalog = Record<string, any>

const embeddedCatalogs: Record<string, TranslationCatalog> = {
  en: enCatalog
}

const localeModules = import.meta.glob<{ default: TranslationCatalog }>([
  '../locales/*.json',
  '!../locales/en.json'
])

const localeLoaders: Record<
  string,
  () => Promise<{ default: TranslationCatalog }>
> = {}

for (const [filePath, loader] of Object.entries(localeModules)) {
  const match = filePath.match(/\/([^/]+)\.json$/)
  if (!match) continue
  const id = match[1]
  localeLoaders[id.toLowerCase()] = loader
}

if (localeLoaders.fil) {
  localeLoaders.tl = localeLoaders.fil
}

const inFlightLocaleLoads = new Map<string, Promise<void>>()
export const loadedLocaleVersionStore = writable<number>(0)

/**
 * Ensures a built-in locale catalog is dynamically imported and cached.
 */
export function ensureLocaleLoaded(locale: string): Promise<void> {
  const normalized = (locale || 'en').toLowerCase()
  if (normalized === 'en' || embeddedCatalogs[normalized]) {
    return Promise.resolve()
  }
  const loader =
    localeLoaders[normalized] ||
    (normalized.includes('-') ? localeLoaders[normalized.split('-')[0]] : undefined)
  if (!loader) {
    return Promise.resolve()
  }
  const existing = inFlightLocaleLoads.get(normalized)
  if (existing) return existing

  const task = loader()
    .then((mod) => {
      const data = mod.default
      embeddedCatalogs[normalized] = data
      embeddedCatalogs[locale] = data
      if (normalized === 'fil' || normalized === 'tl') {
        embeddedCatalogs.fil = data
        embeddedCatalogs.tl = data
      }
      if (normalized === 'en-gb') {
        embeddedCatalogs['en-GB'] = data
      }
      loadedLocaleVersionStore.update((v) => v + 1)
    })
    .catch(() => {})
    .finally(() => {
      inFlightLocaleLoads.delete(normalized)
    })

  inFlightLocaleLoads.set(normalized, task)
  return task
}

localeStore.subscribe((locale) => {
  if (locale && locale.toLowerCase() !== 'en') {
    void ensureLocaleLoaded(locale)
  }
})

/** Reactive store for custom drop-in translations loaded from disk */
export const customCatalogsStore = writable<Record<string, TranslationCatalog>>(
  {}
)

/**
 * Derived list of all available languages (built-in + local community drop-ins).
 */
export const availableLocalesStore = derived(
  customCatalogsStore,
  ($customCatalogs) => {
    const list: LocaleOption[] = [...BUILTIN_LOCALES]
    const customKeys = Object.keys($customCatalogs)

    for (const key of customKeys) {
      if (!list.some((l) => l.id.toLowerCase() === key.toLowerCase())) {
        list.push({
          id: key,
          name: `${key.toUpperCase()} (Custom)`,
          flag: key,
          isCustom: true
        })
      }
    }
    return list
  }
)

/**
 * Resolves a nested dot-notation path inside a catalog object.
 *
 * @param catalog - Translation dictionary.
 * @param path - Dot-delimited path (e.g. 'home.good_morning').
 * @returns Resolved string value or undefined.
 */
function resolvePath(
  catalog: TranslationCatalog | undefined,
  path: string
): string | undefined {
  if (!catalog) return undefined
  const parts = path.split('.')
  let current: any = catalog

  for (const part of parts) {
    if (current && typeof current === 'object' && part in current) {
      current = current[part]
    } else {
      return undefined
    }
  }

  return typeof current === 'string' ? current : undefined
}

/**
 * Interpolates tokens like {name} or {count} within a translation string.
 *
 * @param text - Raw translation string.
 * @param params - Key-value replacements.
 * @returns Formatted string.
 */
function interpolate(
  text: string,
  params?: Record<string, string | number>
): string {
  if (!params) return text
  return text.replace(/\{(\w+)\}/g, (_, key) => {
    return params[key] !== undefined ? String(params[key]) : `{${key}}`
  })
}

/**
 * Looks up a translation key through the full fallback chain:
 * custom drop-in -> embedded locale -> regional base language -> embedded English -> raw key.
 */
function lookupTranslation(
  locale: string,
  customCatalogs: Record<string, TranslationCatalog>,
  key: string,
  params?: Record<string, string | number>
): string {
  const activeLocale = locale || 'en'
  const normalizedKey = activeLocale.toLowerCase()

  const customCatalog =
    customCatalogs[activeLocale] || customCatalogs[normalizedKey]
  const embeddedCatalog =
    embeddedCatalogs[activeLocale] || embeddedCatalogs[normalizedKey]

  let result =
    resolvePath(customCatalog, key) ?? resolvePath(embeddedCatalog, key)

  // Fall back to regional base language (e.g. es-419 -> es/es-ES) before English.
  if (!result && normalizedKey.includes('-')) {
    const baseLang = normalizedKey.split('-')[0]
    if (baseLang && baseLang !== 'en') {
      const baseCatalog = customCatalogs[baseLang] || embeddedCatalogs[baseLang]
      result = resolvePath(baseCatalog, key)
    }
  }

  if (!result && normalizedKey !== 'en') {
    result = resolvePath(embeddedCatalogs.en, key)
  }

  return interpolate(result ?? key, params)
}

/**
 * Synchronous lookup function using the currently active locale.
 *
 * @param key - Translation key in dot notation (e.g. 'common.save').
 * @param params - Optional token interpolation values.
 * @returns Translated string with regional and English fallbacks.
 */
export function t(
  key: string,
  params?: Record<string, string | number>
): string {
  return lookupTranslation(
    get(localeStore) || 'en',
    get(customCatalogsStore),
    key,
    params
  )
}

/**
 * Reactive Svelte translation store: `$tStore('common.save')`.
 * Re-evaluates automatically when the language is changed or custom translations reload.
 */
export const tStore = derived(
  [localeStore, customCatalogsStore, loadedLocaleVersionStore],
  ([$locale, $customCatalogs]) => {
    return (key: string, params?: Record<string, string | number>): string =>
      lookupTranslation($locale || 'en', $customCatalogs, key, params)
  }
)

/**
 * Scans %APPDATA%/FreeMatrix Studios/Vinta/locales/ via the Go backend
 * and loads any drop-in JSON files into memory.
 */
export async function loadCustomLocales(): Promise<void> {
  if (typeof GetCustomLocales !== 'function') return

  try {
    const rawMap = await GetCustomLocales()
    if (rawMap && typeof rawMap === 'object') {
      const parsed: Record<string, TranslationCatalog> = {}

      for (const [code, jsonStr] of Object.entries(rawMap)) {
        try {
          const data = JSON.parse(jsonStr)
          if (data && typeof data === 'object') {
            parsed[code] = data
          }
        } catch {
          // Ignore invalid JSON drop-in files
        }
      }

      customCatalogsStore.set(parsed)
    }
  } catch {
    // Ignore backend query failure
  }
}

/**
 * Opens the local community translations directory in Windows Explorer.
 */
export async function openTranslationsFolder(): Promise<void> {
  if (typeof OpenLocalesFolder === 'function') {
    try {
      await OpenLocalesFolder()
    } catch {
      // Ignore open folder failure
    }
  }
}

function computeCatalogCoverage(
  localeId: string,
  catalog: TranslationCatalog | undefined
): { translatedCount: number; totalCount: number } {
  let totalCount = 0
  let translatedCount = 0
  const isEnglish = localeId.toLowerCase().startsWith('en')

  function walk(baseNode: unknown, targetNode: unknown) {
    if (!baseNode || typeof baseNode !== 'object' || Array.isArray(baseNode)) {
      return
    }
    for (const [k, baseVal] of Object.entries(baseNode)) {
      if (k === '@metadata') continue
      const targetVal =
        targetNode &&
        typeof targetNode === 'object' &&
        !Array.isArray(targetNode)
          ? (targetNode as Record<string, unknown>)[k]
          : undefined

      if (baseVal && typeof baseVal === 'object' && !Array.isArray(baseVal)) {
        walk(baseVal, targetVal)
      } else if (typeof baseVal === 'string') {
        totalCount++
        if (typeof targetVal === 'string' && targetVal.trim() !== '') {
          const looksUntranslated =
            !isEnglish && targetVal === baseVal && /[a-zA-Z]{2,}/.test(baseVal)
          if (!looksUntranslated) {
            translatedCount++
          }
        }
      }
    }
  }

  walk(enCatalog, catalog)
  return { translatedCount, totalCount }
}

/**
 * Returns @metadata (authors, last-updated, version) and translation coverage for a given locale ID.
 */
export function getLocaleMetadata(
  localeId: string,
  customCatalogs: Record<string, TranslationCatalog> = get(customCatalogsStore)
): LocaleMetadata | null {
  const normalized = localeId.toLowerCase()
  const catalog =
    customCatalogs[localeId] ||
    customCatalogs[normalized] ||
    embeddedCatalogs[localeId] ||
    embeddedCatalogs[normalized]
  if (!catalog) return null

  const meta =
    catalog['@metadata'] && typeof catalog['@metadata'] === 'object'
      ? catalog['@metadata']
      : {}
  const baseMeta = (enCatalog as TranslationCatalog)['@metadata']
  const baseVersion =
    typeof baseMeta?.version === 'number' && Number.isFinite(baseMeta.version)
      ? baseMeta.version
      : 1
  const version =
    typeof meta.version === 'number' && Number.isFinite(meta.version)
      ? meta.version
      : 0

  const authors = Array.isArray(meta.authors)
    ? meta.authors.filter(
        (a: unknown): a is string =>
          typeof a === 'string' && a.trim().length > 0
      )
    : []
  const lastUpdated =
    typeof meta['last-updated'] === 'string' ? meta['last-updated'] : ''

  const { translatedCount, totalCount } = computeCatalogCoverage(
    localeId,
    catalog
  )
  const untranslatedCount = Math.max(0, totalCount - translatedCount)
  const coveragePct =
    totalCount > 0 ? Math.round((translatedCount / totalCount) * 100) : 100
  const isVersionBehind = normalized !== 'en' && version < baseVersion

  return {
    authors,
    lastUpdated,
    version,
    baseVersion,
    isVersionBehind,
    translatedCount,
    totalCount,
    untranslatedCount,
    coveragePct
  }
}

/**
 * Detects the user's preferred language from host system environment.
 */
export function detectSystemLocale(): string {
  if (typeof navigator === 'undefined' || !navigator.language) {
    return 'en'
  }

  const raw = navigator.language.toLowerCase().replace(/_/g, '-')
  const available = get(availableLocalesStore)

  const exact = available.find((l) => l.id.toLowerCase() === raw)
  if (exact) return exact.id

  const base = raw.split('-')[0]
  if (base === 'tl') return 'fil'
  const baseMatch = available.find((l) => l.id.toLowerCase() === base)
  return baseMatch ? baseMatch.id : 'en'
}

// Automatically load custom drop-in translations on client startup
if (typeof window !== 'undefined') {
  setTimeout(() => {
    void loadCustomLocales()
  }, 100)
}
