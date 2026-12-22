/**
 * @fileoverview Pure sorting, snippet extraction, and timestamp formatting helpers for NotesPage.
 */

export interface NoteSortable {
  pinned?: boolean
  order?: number
  modTime: number
  createdAt: number
}

export function compareNotes<T extends NoteSortable>(a: T, b: T): number {
  if (Boolean(a.pinned) !== Boolean(b.pinned)) {
    return a.pinned ? -1 : 1
  }
  const orderA = typeof a.order === 'number' ? a.order : Number.MAX_SAFE_INTEGER
  const orderB = typeof b.order === 'number' ? b.order : Number.MAX_SAFE_INTEGER
  if (orderA !== orderB) {
    return orderA - orderB
  }
  return (b.modTime || b.createdAt) - (a.modTime || a.createdAt)
}

export function extractSnippet(html: string, emptyFallback: string): string {
  if (!html) return emptyFallback
  const text = html
    .replace(/<[^>]*>/g, ' ')
    .replace(/&nbsp;/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  return text || emptyFallback
}

export function hasImage(html: string): boolean {
  return Boolean(html && html.includes('<img'))
}

export function formatTimeAgo(
  timestamp: number,
  t: (key: string, params?: Record<string, string | number>) => string
): string {
  const diff = Math.floor((Date.now() - timestamp) / 1000)
  if (diff < 60) return t('notes.just_now')
  if (diff < 3600) {
    return t('common.mins_ago', { count: Math.floor(diff / 60) })
  }
  if (diff < 86400) {
    return t('common.hours_ago', { count: Math.floor(diff / 3600) })
  }
  return t('notes.days_ago', { count: Math.floor(diff / 86400) })
}
