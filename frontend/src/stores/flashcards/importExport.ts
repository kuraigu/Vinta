/**
 * @fileoverview Pure JSON/CSV/Markdown/bulk parsing, cloze, and answer-checking helpers for flashcards.
 */

import type {
  CardKind,
  ClozeSegment,
  FlashcardDeck,
  ParsedImportCard
} from './types'

const CLOZE_RE = /\{\{([^{}]+)\}\}/g

export function normalizeTags(tags: unknown): string[] {
  const rawList = Array.isArray(tags)
    ? tags
    : typeof tags === 'string'
      ? tags.split(/[;,]/)
      : []
  const seen = new Set<string>()
  const out: string[] = []
  for (const item of rawList) {
    if (typeof item !== 'string') continue
    const cleaned = item.trim().toLowerCase().slice(0, 24)
    if (!cleaned || seen.has(cleaned)) continue
    seen.add(cleaned)
    out.push(cleaned)
  }
  return out
}

/**
 * Splits text containing {{answer}} cloze markers into visible and blank segments.
 */
export function parseClozeSegments(text: string): ClozeSegment[] {
  const segments: ClozeSegment[] = []
  let lastIndex = 0
  CLOZE_RE.lastIndex = 0
  let match: RegExpExecArray | null
  while ((match = CLOZE_RE.exec(text)) !== null) {
    if (match.index > lastIndex) {
      segments.push({ text: text.slice(lastIndex, match.index), isBlank: false })
    }
    segments.push({ text: match[1].trim(), isBlank: true })
    lastIndex = match.index + match[0].length
  }
  if (lastIndex < text.length) {
    segments.push({ text: text.slice(lastIndex), isBlank: false })
  }
  return segments
}

export function extractClozeAnswers(text: string): string[] {
  return parseClozeSegments(text)
    .filter((s) => s.isBlank)
    .map((s) => s.text)
}

/**
 * Compares a typed answer against the expected answer ignoring case and extra whitespace.
 */
export function checkTypedAnswer(userInput: string, expected: string): boolean {
  const norm = (s: string) => s.trim().replace(/\s+/g, ' ').toLowerCase()
  const a = norm(userInput)
  const b = norm(expected)
  return Boolean(a) && a === b
}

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
 * Serializes a deck to JSON or CSV preserving kind, tags, and image references.
 */
export function serializeDeck(
  deck: FlashcardDeck,
  format: 'json' | 'csv'
): string {
  if (format === 'json') {
    return JSON.stringify(
      {
        name: deck.name,
        cards: deck.cards.map((c) => ({
          front: c.front,
          back: c.back,
          ...(c.kind && c.kind !== 'basic' ? { kind: c.kind } : {}),
          ...(c.tags && c.tags.length > 0 ? { tags: c.tags } : {}),
          ...(c.frontImage ? { frontImage: c.frontImage } : {}),
          ...(c.backImage ? { backImage: c.backImage } : {})
        }))
      },
      null,
      2
    )
  }
  const lines = ['"front","back","tags"']
  for (const c of deck.cards) {
    lines.push(
      `${escapeCsvCell(c.front)},${escapeCsvCell(c.back)},${escapeCsvCell((c.tags ?? []).join(';'))}`
    )
  }
  return lines.join('\n')
}

/**
 * Parses flashcards from JSON, CSV, bulk `front | back` lines, Markdown `## Q` blocks, or `Q:/A:` pairs.
 */
export function parseImportText(raw: string): ParsedImportCard[] {
  const trimmed = raw.trim()
  if (!trimmed) return []

  // JSON format
  if (trimmed.startsWith('{') || trimmed.startsWith('[')) {
    try {
      const parsed = JSON.parse(trimmed) as
        | Array<Record<string, unknown>>
        | { cards?: Array<Record<string, unknown>> }
      const list = Array.isArray(parsed)
        ? parsed
        : Array.isArray(parsed.cards)
          ? parsed.cards
          : []
      const out: ParsedImportCard[] = []
      for (const item of list) {
        const front = typeof item?.front === 'string' ? item.front.trim() : ''
        const back = typeof item?.back === 'string' ? item.back.trim() : ''
        if (!front || (!back && item?.kind !== 'cloze')) continue
        const kind: CardKind = item?.kind === 'cloze' ? 'cloze' : 'basic'
        out.push({
          front,
          back: back || front,
          kind,
          tags: normalizeTags(item?.tags),
          frontImage:
            typeof item?.frontImage === 'string' ? item.frontImage : undefined,
          backImage:
            typeof item?.backImage === 'string' ? item.backImage : undefined
        })
      }
      return out
    } catch {
      return []
    }
  }

  // Markdown heading blocks: ## Question\nAnswer
  if (/^#{1,3}\s+/m.test(trimmed)) {
    const out: ParsedImportCard[] = []
    const sections = trimmed.split(/(?=^#{1,3}\s+)/m)
    for (const sec of sections) {
      const lines = sec.split(/\r?\n/)
      const head = lines[0]?.replace(/^#{1,3}\s+/, '').trim() ?? ''
      const body = lines.slice(1).join('\n').trim()
      if (head && body) {
        out.push({ front: head, back: body, kind: 'basic' })
      }
    }
    if (out.length > 0) return out
  }

  // Q: / A: pairs
  if (/^Q\s*:/im.test(trimmed) && /^A\s*:/im.test(trimmed)) {
    const out: ParsedImportCard[] = []
    const lines = trimmed.split(/\r?\n/)
    let q = ''
    let a = ''
    const flush = () => {
      if (q.trim() && a.trim()) {
        out.push({ front: q.trim(), back: a.trim(), kind: 'basic' })
      }
      q = ''
      a = ''
    }
    for (const line of lines) {
      if (/^Q\s*:/i.test(line)) {
        if (q && a) flush()
        q = line.replace(/^Q\s*:\s*/i, '')
      } else if (/^A\s*:/i.test(line)) {
        a = line.replace(/^A\s*:\s*/i, '')
      } else if (a) {
        a += '\n' + line
      } else if (q) {
        q += '\n' + line
      }
    }
    flush()
    if (out.length > 0) return out
  }

  // Bulk `front | back` lines
  const nonEmptyLines = trimmed
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean)
  if (
    nonEmptyLines.length > 0 &&
    nonEmptyLines.every((l) => l.includes('|') || l.includes('\t'))
  ) {
    const out: ParsedImportCard[] = []
    for (const line of nonEmptyLines) {
      const sep = line.includes('|') ? '|' : '\t'
      const parts = line.split(sep)
      const front = (parts[0] ?? '').trim()
      const back = (parts[1] ?? '').trim()
      const tags = normalizeTags(parts[2] ?? '')
      if (front && back) {
        out.push({ front, back, kind: 'basic', tags })
      }
    }
    if (out.length > 0) return out
  }

  // CSV fallback
  const rows = parseCsvRows(trimmed)
  const out: ParsedImportCard[] = []
  for (let i = 0; i < rows.length; i++) {
    const [rawFront = '', rawBack = '', rawTags = ''] = rows[i]
    const f = rawFront.trim()
    const b = rawBack.trim()
    if (i === 0 && f.toLowerCase() === 'front' && b.toLowerCase() === 'back') {
      continue
    }
    if (f && b) {
      out.push({
        front: f,
        back: b,
        kind: 'basic',
        tags: normalizeTags(rawTags)
      })
    }
  }
  return out
}

/**
 * Legacy wrapper returning front/back pairs.
 */
export function parseImportedPairs(
  raw: string
): Array<{ front: string; back: string }> {
  return parseImportText(raw).map((c) => ({ front: c.front, back: c.back }))
}
