/**
 * @fileoverview Lightweight clipboard text snippet history for FileShelfPage.
 */

import { writable } from 'svelte/store'

export interface ClipboardSnippet {
  id: string
  text: string
  createdAt: number
}

const STORAGE_KEY = 'vinta_clipboard_snippets'
const MAX_SNIPPETS = 15

function loadInitialSnippets(): ClipboardSnippet[] {
  if (typeof localStorage === 'undefined') return []
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return []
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

function persistSnippets(items: ClipboardSnippet[]): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
  } catch {
    // ignore storage quota errors
  }
}

export const clipboardStackStore = writable<ClipboardSnippet[]>(
  loadInitialSnippets()
)

/**
 * Adds a text snippet to the top of the quick-stack, deduplicating existing entries.
 */
export function addClipboardSnippet(rawText: string): void {
  const text = rawText.trim()
  if (!text) return
  clipboardStackStore.update((prev) => {
    const filtered = prev.filter((item) => item.text !== text)
    const next: ClipboardSnippet[] = [
      {
        id: `clip-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
        text,
        createdAt: Date.now()
      },
      ...filtered
    ].slice(0, MAX_SNIPPETS)
    persistSnippets(next)
    return next
  })
}

/**
 * Removes a single snippet from the quick-stack by id.
 */
export function removeClipboardSnippet(id: string): void {
  clipboardStackStore.update((prev) => {
    const next = prev.filter((item) => item.id !== id)
    persistSnippets(next)
    return next
  })
}

/**
 * Clears all saved clipboard snippets.
 */
export function clearClipboardSnippets(): void {
  clipboardStackStore.set([])
  persistSnippets([])
}
