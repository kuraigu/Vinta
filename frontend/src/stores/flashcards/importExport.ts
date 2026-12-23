/**
 * @fileoverview Pure JSON/CSV serialization and parsing helpers for flashcard decks.
 */

import type { FlashcardDeck } from './types'

export function escapeCsvCell(value: string): string {
  const normalized = value.replace(/\r?\n/g, ' ')
  return `"${normalized.replace(/"/g, '""')}"`
}

export function parseCsvRows(raw: string): string[][] {
  const rows: string[][] = []
  let row: string[] = []
  let cell = ''
  let inQuotes = false

  for (let i = 0; i < raw.length; i++) {
    const ch = raw[i]
    if (inQuotes) {
      if (ch === '"') {
        if (raw[i + 1] === '"') {
          cell += '"'
          i++
        } else {
          inQuotes = false
        }
      } else {
        cell += ch
      }
    } else if (ch === '"') {
      inQuotes = true
    } else if (ch === ',') {
      row.push(cell)
      cell = ''
    } else if (ch === '\n' || ch === '\r') {
      if (ch === '\r' && raw[i + 1] === '\n') i++
      row.push(cell)
      if (row.some((c) => c.trim().length > 0)) rows.push(row)
      row = []
      cell = ''
    } else {
      cell += ch
    }
  }
  row.push(cell)
  if (row.some((c) => c.trim().length > 0)) rows.push(row)
  return rows
}

/**
 * Serializes a deck to JSON or CSV for clipboard/file export.
 */
export function serializeDeck(
  deck: FlashcardDeck,
  format: 'json' | 'csv'
): string {
  if (format === 'json') {
    return JSON.stringify(
      {
        name: deck.name,
        cards: deck.cards.map((c) => ({ front: c.front, back: c.back }))
      },
      null,
      2
    )
  }
  const lines = ['"front","back"']
  for (const c of deck.cards) {
    lines.push(`${escapeCsvCell(c.front)},${escapeCsvCell(c.back)}`)
  }
  return lines.join('\n')
}

/**
 * Parses imported front/back card pairs from JSON or CSV text.
 */
export function parseImportedPairs(
  raw: string
): Array<{ front: string; back: string }> {
  const trimmed = raw.trim()
  if (!trimmed) return []

  const pairs: Array<{ front: string; back: string }> = []
  if (trimmed.startsWith('{') || trimmed.startsWith('[')) {
    try {
      const parsed = JSON.parse(trimmed) as
        | Array<{ front?: unknown; back?: unknown }>
        | { cards?: Array<{ front?: unknown; back?: unknown }> }
      const list = Array.isArray(parsed)
        ? parsed
        : Array.isArray(parsed.cards)
          ? parsed.cards
          : []
      for (const item of list) {
        const front = typeof item?.front === 'string' ? item.front.trim() : ''
        const back = typeof item?.back === 'string' ? item.back.trim() : ''
        if (front && back) pairs.push({ front, back })
      }
    } catch {
      return []
    }
  } else {
    const rows = parseCsvRows(trimmed)
    for (let i = 0; i < rows.length; i++) {
      const [rawFront = '', rawBack = ''] = rows[i]
      const f = rawFront.trim()
      const b = rawBack.trim()
      if (i === 0 && f.toLowerCase() === 'front' && b.toLowerCase() === 'back') {
        continue
      }
      if (f && b) pairs.push({ front: f, back: b })
    }
  }
  return pairs
}
