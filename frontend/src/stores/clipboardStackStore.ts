/**
 * @fileoverview Lightweight clipboard text snippet history for FileShelfPage.
 */

import { writable, get } from 'svelte/store'
import { Events } from '$lib/events'
import {
  SetClipboardSnippetAutoCapture,
  SaveClipboardImageFile,
  DeleteClipboardImageFile,
  GetClipboardHistory,
  SaveClipboardHistory
} from '../../bindings/Vinta/backend/app'
import { activePageIdStore, t } from '../store'
import { showClipboardSatellite } from './notificationSatellite'

export interface ClipboardSnippet {
  id: string
  kind?: 'text' | 'image'
  text: string
  imageData?: string
  imagePath?: string
  thumbData?: string
  width?: number
  height?: number
  createdAt: number
  pinned?: boolean
  label?: string
}

const STORAGE_KEY = 'vinta_clipboard_snippets'
const AUTO_CAPTURE_KEY = 'vinta_clipboard_auto_capture'
const MAX_SNIPPETS = 20
const MAX_IMAGES = 4
const MAX_TOTAL_IMAGE_BYTES = 4 * 1024 * 1024
const MAX_TEXT_CHARS = 8192

function parseSnippetArray(raw: string): ClipboardSnippet[] {
  if (!raw || raw === '[]') return []
  try {
    const parsed = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed
      .filter(
        (item): item is ClipboardSnippet =>
          Boolean(item) &&
          typeof item.id === 'string' &&
          typeof item.text === 'string' &&
          item.text.trim().length > 0
      )
      .slice(0, MAX_SNIPPETS)
  } catch {
    return []
  }
}

function readLegacyLocalStorageSnippets(): ClipboardSnippet[] {
  if (typeof localStorage === 'undefined') return []
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? parseSnippetArray(raw) : []
  } catch {
    return []
  }
}

function purgeLegacyLocalStorageSnippets(): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.removeItem(STORAGE_KEY)
  } catch {
    // ignore storage removal errors
  }
}

function loadAutoCaptureEnabled(): boolean {
  if (typeof localStorage === 'undefined') return false
  try {
    return localStorage.getItem(AUTO_CAPTURE_KEY) === 'true'
  } catch {
    return false
  }
}

let saveClipboardTimeout: ReturnType<typeof setTimeout> | null = null

function persistSnippets(items: ClipboardSnippet[]): void {
  if (typeof SaveClipboardHistory !== 'function') return
  if (saveClipboardTimeout) clearTimeout(saveClipboardTimeout)
  saveClipboardTimeout = setTimeout(() => {
    void SaveClipboardHistory(JSON.stringify(items)).catch(() => {})
  }, 250)
}

function deleteOrphanedImageFiles(
  removed: ClipboardSnippet[],
  remaining: ClipboardSnippet[]
): void {
  if (removed.length === 0 || typeof DeleteClipboardImageFile !== 'function') {
    return
  }
  const keptPaths = new Set<string>()
  for (const item of remaining) {
    if (item.imagePath) keptPaths.add(item.imagePath)
  }
  for (const item of removed) {
    if (item.imagePath && !keptPaths.has(item.imagePath)) {
      keptPaths.add(item.imagePath)
      void DeleteClipboardImageFile(item.imagePath).catch(() => {})
    }
  }
}

function applyCapacity(items: ClipboardSnippet[]): ClipboardSnippet[] {
  const pinned = items.filter((item) => item.pinned)
  const unpinned = items.filter((item) => !item.pinned)
  const remainingSlots = Math.max(0, MAX_SNIPPETS - pinned.length)
  const combined = [...pinned, ...unpinned.slice(0, remainingSlots)]

  const result: ClipboardSnippet[] = []
  let keptImages = 0
  let totalImageBytes = 0
  for (const item of combined) {
    if (item.kind !== 'image') {
      result.push(item)
      continue
    }
    const imgBytes = item.thumbData?.length ?? item.imageData?.length ?? 0
    if (
      item.pinned ||
      (keptImages < MAX_IMAGES &&
        totalImageBytes + imgBytes <= MAX_TOTAL_IMAGE_BYTES)
    ) {
      result.push(item)
      keptImages++
      totalImageBytes += imgBytes
    }
  }
  const keptIds = new Set(result.map((i) => i.id))
  const evicted = items.filter((i) => !keptIds.has(i.id))
  deleteOrphanedImageFiles(evicted, result)
  return result
}

export const clipboardStackStore = writable<ClipboardSnippet[]>([])

// Hydrate clipboard snippets from DPAPI-encrypted backend storage and migrate any legacy plaintext localStorage data
if (typeof GetClipboardHistory === 'function') {
  GetClipboardHistory()
    .then((jsonStr) => {
      const fromDisk = parseSnippetArray(jsonStr)
      const fromLegacy =
        fromDisk.length === 0 ? readLegacyLocalStorageSnippets() : []
      purgeLegacyLocalStorageSnippets()

      const hydrated = fromDisk.length > 0 ? fromDisk : fromLegacy
      if (hydrated.length === 0) return

      const existing = get(clipboardStackStore)
      const seen = new Set(existing.map((i) => i.id))
      const merged = applyCapacity([
        ...existing,
        ...hydrated.filter((i) => !seen.has(i.id))
      ])
      clipboardStackStore.set(merged)

      if (fromLegacy.length > 0 && typeof SaveClipboardHistory === 'function') {
        void SaveClipboardHistory(JSON.stringify(merged)).catch(() => {})
      }
    })
    .catch(() => {})
}

export const clipboardAutoCaptureStore = writable<boolean>(
  loadAutoCaptureEnabled()
)

let autoCaptureUnsub: (() => void) | null = null
let lastAutoCaptureEnabled = false

function syncAutoCaptureSubscription(enabled: boolean): void {
  if (enabled === lastAutoCaptureEnabled) return
  lastAutoCaptureEnabled = enabled

  if (typeof localStorage !== 'undefined') {
    try {
      localStorage.setItem(AUTO_CAPTURE_KEY, enabled ? 'true' : 'false')
    } catch {
      // ignore storage write errors
    }
  }

  try {
    void SetClipboardSnippetAutoCapture(enabled).catch(() => {})
  } catch {
    // ignore binding errors in non-Wails test environments
  }

  if (enabled && !autoCaptureUnsub) {
    autoCaptureUnsub = Events.OnGlobal('clipboard:entry-captured', (ev) => {
      const data = ev?.data as
        | {
            kind?: string
            text?: string
            imageData?: string
            width?: number
            height?: number
          }
        | undefined
      if (!data) return
      if (data.kind === 'image' && typeof data.imageData === 'string' && data.imageData) {
        addClipboardImage(data.imageData, data.width, data.height)
        if (get(activePageIdStore) !== 'clipboard') {
          showClipboardSatellite(t('fileshelf.image_copied'))
        }
        return
      }
      if (typeof data.text === 'string' && data.text.trim()) {
        addClipboardSnippet(data.text)
        if (get(activePageIdStore) !== 'clipboard') {
          showClipboardSatellite(data.text)
        }
      }
    })
  } else if (!enabled && autoCaptureUnsub) {
    autoCaptureUnsub()
    autoCaptureUnsub = null
  }
}

clipboardAutoCaptureStore.subscribe((enabled) => {
  syncAutoCaptureSubscription(enabled)
})

/**
 * Toggles opt-in Win32 clipboard auto-capture.
 */
export function setClipboardAutoCapture(enabled: boolean): void {
  clipboardAutoCaptureStore.set(enabled)
}

/**
 * Adds a text snippet to the quick-stack, deduplicating existing entries while keeping pinned items.
 */
export function addClipboardSnippet(rawText: string, label?: string): void {
  const text = rawText.trim().slice(0, MAX_TEXT_CHARS)
  if (!text) return
  clipboardStackStore.update((prev) => {
    const existing = prev.find((item) => item.kind !== 'image' && item.text === text)
    const filtered = prev.filter((item) => !(item.kind !== 'image' && item.text === text))
    const created: ClipboardSnippet = {
      id:
        existing?.id ||
        `clip-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
      kind: 'text',
      text,
      createdAt: Date.now(),
      pinned: existing?.pinned ?? false,
      label: label ?? existing?.label
    }
    const next = applyCapacity([created, ...filtered])
    persistSnippets(next)
    return next
  })
}

/**
 * Persists a captured PNG image to disk via the backend and stores only its path
 * and a lightweight thumbnail in clipboard history.
 */
export function addClipboardImage(
  imageData: string,
  width?: number,
  height?: number
): void {
  if (!imageData) return
  if (typeof SaveClipboardImageFile === 'function') {
    void SaveClipboardImageFile(imageData)
      .then((saved) => {
        if (!saved?.filePath) return
        const resolvedW = saved.width || width
        const resolvedH = saved.height || height
        const labelText =
          resolvedW && resolvedH
            ? `Image ${resolvedW}x${resolvedH}`
            : t('fileshelf.clipboard_image')
        const isSameFile = (item: ClipboardSnippet) =>
          item.kind === 'image' && item.imagePath === saved.filePath
        clipboardStackStore.update((prev) => {
          const existing = prev.find(isSameFile)
          const filtered = prev.filter((item) => !isSameFile(item))
          const created: ClipboardSnippet = {
            id:
              existing?.id ||
              `clip-img-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
            kind: 'image',
            text: labelText,
            imagePath: saved.filePath,
            thumbData: saved.thumbData || undefined,
            width: resolvedW,
            height: resolvedH,
            createdAt: Date.now(),
            pinned: existing?.pinned ?? false,
            label: existing?.label
          }
          const next = applyCapacity([created, ...filtered])
          persistSnippets(next)
          return next
        })
      })
      .catch(() => {})
    return
  }

  const labelText =
    width && height ? `Image ${width}x${height}` : 'Clipboard Image'
  const isSameImage = (item: ClipboardSnippet) =>
    item.kind === 'image' &&
    item.imageData?.length === imageData.length &&
    item.imageData === imageData
  clipboardStackStore.update((prev) => {
    const existing = prev.find(isSameImage)
    const filtered = prev.filter((item) => !isSameImage(item))
    const created: ClipboardSnippet = {
      id:
        existing?.id ||
        `clip-img-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
      kind: 'image',
      text: labelText,
      imageData,
      width,
      height,
      createdAt: Date.now(),
      pinned: existing?.pinned ?? false,
      label: existing?.label
    }
    const next = applyCapacity([created, ...filtered])
    persistSnippets(next)
    return next
  })
}

/**
 * Toggles pinned state for a snippet; pinned snippets are sorted first and never evicted.
 */
export function togglePinSnippet(id: string): void {
  clipboardStackStore.update((prev) => {
    const updated = prev.map((item) =>
      item.id === id ? { ...item, pinned: !item.pinned } : item
    )
    const next = applyCapacity(updated)
    persistSnippets(next)
    return next
  })
}

/**
 * Updates the text and optional label of an existing snippet.
 */
export function updateSnippet(id: string, rawText: string, label?: string): void {
  const text = rawText.trim()
  if (!text) return
  clipboardStackStore.update((prev) => {
    const next = prev.map((item) =>
      item.id === id
        ? { ...item, text, label: label !== undefined ? label : item.label }
        : item
    )
    persistSnippets(next)
    return next
  })
}

/**
 * Removes a single snippet from the quick-stack by id.
 */
export function removeClipboardSnippet(id: string): void {
  clipboardStackStore.update((prev) => {
    const removed = prev.filter((item) => item.id === id)
    const next = prev.filter((item) => item.id !== id)
    deleteOrphanedImageFiles(removed, next)
    persistSnippets(next)
    return next
  })
}

/**
 * Clears all unpinned (or all) saved clipboard snippets.
 */
export function clearClipboardSnippets(): void {
  clipboardStackStore.update((prev) => {
    const pinnedOnly = prev.filter((item) => item.pinned)
    const next = pinnedOnly.length === prev.length ? [] : pinnedOnly
    const keptIds = new Set(next.map((i) => i.id))
    const removed = prev.filter((i) => !keptIds.has(i.id))
    deleteOrphanedImageFiles(removed, next)
    persistSnippets(next)
    return next
  })
}

const snippetRelativeTimeFormatter = new Intl.RelativeTimeFormat(undefined, {
  numeric: 'auto'
})

/**
 * Formats a snippet creation timestamp as a compact localized relative time label.
 */
export function formatSnippetRelativeTime(timestamp: number): string {
  if (!timestamp) return ''
  const diffSeconds = Math.round((timestamp - Date.now()) / 1000)
  const absSeconds = Math.abs(diffSeconds)

  if (absSeconds < 60) {
    return snippetRelativeTimeFormatter.format(diffSeconds, 'second')
  }
  const diffMinutes = Math.round(diffSeconds / 60)
  if (Math.abs(diffMinutes) < 60) {
    return snippetRelativeTimeFormatter.format(diffMinutes, 'minute')
  }
  const diffHours = Math.round(diffMinutes / 60)
  if (Math.abs(diffHours) < 24) {
    return snippetRelativeTimeFormatter.format(diffHours, 'hour')
  }
  return snippetRelativeTimeFormatter.format(Math.round(diffHours / 24), 'day')
}
