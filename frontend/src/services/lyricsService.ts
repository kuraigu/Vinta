/**
 * @fileoverview Lightweight lyrics fetcher backed by LRCLIB with LRC timestamp
 * parsing, an in-memory LRU cache, and persistent disk caching in app data.
 */

import {
  GetCachedLyrics,
  SaveCachedLyrics
} from '../../bindings/Vinta/backend/app.js'

export interface LyricWord {
  timeMs: number
  text: string
}

export interface LyricLine {
  timeMs: number
  text: string
  words?: LyricWord[]
}

export interface LyricsResult {
  status: 'found' | 'not_found'
  lines: LyricLine[]
  plainText: string
}

export interface FetchLyricsOptions {
  forceRefresh?: boolean
}

interface LrcLibResponse {
  syncedLyrics?: string | null
  plainLyrics?: string | null
}

const MAX_CACHE_ENTRIES = 30
const lyricsCache = new Map<string, LyricsResult>()

const LRC_TIME_RE = /\[(\d{1,2}):(\d{2})(?:\.(\d{1,3}))?\]/g
const ENHANCED_WORD_TIME_RE = /<(\d{1,2}):(\d{2})(?:\.(\d{1,3}))?>/g

/**
 * Splits a lyric line into word-boundary chunks that physically fit within maxWidthPx.
 * Falls back to character slicing for unspaced scripts such as CJK.
 */
export function splitLyricByWidth(
  text: string,
  maxWidthPx: number,
  measure: (sample: string) => number
): string[] {
  const clean = text.trim()
  if (!clean) return []
  if (maxWidthPx <= 0 || measure(clean) <= maxWidthPx) return [clean]

  if (!clean.includes(' ')) {
    const chunks: string[] = []
    let current = ''
    for (const ch of clean) {
      const next = current + ch
      if (current && measure(next) > maxWidthPx) {
        chunks.push(current)
        current = ch
      } else {
        current = next
      }
    }
    if (current) chunks.push(current)
    return chunks
  }

  const words = clean.split(/\s+/)
  const chunks: string[] = []
  let current = ''
  for (const word of words) {
    const next = current ? `${current} ${word}` : word
    if (current && measure(next) > maxWidthPx) {
      chunks.push(current)
      current = word
    } else {
      current = next
    }
  }
  if (current) chunks.push(current)
  return chunks
}

/**
 * Splits a lyric line into display tokens (words for spaced text, chars for CJK).
 */
export function getLyricTokens(text: string): string[] {
  const clean = text.trim()
  if (!clean) return []
  return clean.includes(' ') ? clean.split(/\s+/) : Array.from(clean)
}

/**
 * Returns the active word index using real enhanced LRC word timestamps.
 * Returns -1 when playback has not reached the first word timestamp.
 */
export function getActiveWordIndexFromTimestamps(
  words: LyricWord[] | undefined,
  posMs: number
): number {
  if (!words || words.length === 0) return -1
  let active = -1
  for (let i = 0; i < words.length; i++) {
    if (posMs >= words[i].timeMs) {
      active = i
    } else {
      break
    }
  }
  return active
}

/**
 * Returns the estimated active word/character index inside a line window when
 * enhanced LRC word timestamps are unavailable.
 */
export function getActiveWordIndex(
  tokens: string[],
  startMs: number,
  endMs: number,
  posMs: number
): number {
  if (tokens.length <= 1) return tokens.length === 1 ? 0 : -1
  const fullSpan = Math.max(120, endMs - startMs)
  const activeSpan = Math.max(80, fullSpan * 0.88)
  const elapsed = Math.max(0, posMs - startMs)
  if (elapsed >= activeSpan) return tokens.length - 1
  const totalWeight = tokens.reduce((sum, t) => sum + Math.max(1, t.length), 0)
  let acc = 0
  for (let i = 0; i < tokens.length; i++) {
    acc += (Math.max(1, tokens[i].length) / totalWeight) * activeSpan
    if (elapsed < acc) return i
  }
  return tokens.length - 1
}

/**
 * Picks the active chunk and its local time window from pre-split chunks.
 */
export function pickLyricChunkWithWindow(
  chunks: string[],
  startMs: number,
  endMs: number,
  posMs: number
): { text: string; startMs: number; endMs: number } {
  if (chunks.length <= 1) {
    return { text: chunks[0] ?? '', startMs, endMs }
  }
  const span = Math.max(120, endMs - startMs)
  const elapsed = Math.max(0, Math.min(span - 1, posMs - startMs))
  const totalWeight = chunks.reduce((sum, c) => sum + Math.max(1, c.length), 0)
  let acc = 0
  for (const chunk of chunks) {
    const chunkSpan = (Math.max(1, chunk.length) / totalWeight) * span
    if (elapsed < acc + chunkSpan) {
      return {
        text: chunk,
        startMs: startMs + acc,
        endMs: startMs + acc + chunkSpan
      }
    }
    acc += chunkSpan
  }
  const last = chunks[chunks.length - 1]
  const lastSpan = (Math.max(1, last.length) / totalWeight) * span
  return { text: last, startMs: endMs - lastSpan, endMs }
}

/**
 * Picks the active chunk from pre-split chunks based on elapsed progress within a line window.
 */
export function pickLyricChunk(
  chunks: string[],
  startMs: number,
  endMs: number,
  posMs: number
): string {
  return pickLyricChunkWithWindow(chunks, startMs, endMs, posMs).text
}

/**
 * Parses enhanced LRC word tags (<mm:ss.xx>) inside a line body.
 */
function parseEnhancedWords(body: string): {
  cleanText: string
  words?: LyricWord[]
} {
  const matches = Array.from(body.matchAll(ENHANCED_WORD_TIME_RE))
  if (matches.length === 0) {
    return { cleanText: body.trim() }
  }
  const words: LyricWord[] = []
  for (let i = 0; i < matches.length; i++) {
    const m = matches[i]
    const timeMs =
      Number(m[1]) * 60_000 +
      Number(m[2]) * 1000 +
      Number((m[3] ?? '0').padEnd(3, '0').slice(0, 3))
    const start = (m.index ?? 0) + m[0].length
    const end =
      i + 1 < matches.length ? (matches[i + 1].index ?? body.length) : body.length
    const wordText = body.slice(start, end).trim()
    if (wordText) {
      words.push({ timeMs, text: wordText })
    }
  }
  const cleanText = body
    .replace(ENHANCED_WORD_TIME_RE, '')
    .replace(/\s+/g, ' ')
    .trim()
  return { cleanText, words: words.length > 0 ? words : undefined }
}

/**
 * Parses LRC-formatted synced lyrics into sorted timestamped lines.
 */
export function parseLrc(raw: string): LyricLine[] {
  const lines: LyricLine[] = []
  for (const rawLine of raw.split(/\r?\n/)) {
    const matches = Array.from(rawLine.matchAll(LRC_TIME_RE))
    if (matches.length === 0) continue
    const body = rawLine.replace(LRC_TIME_RE, '').trim()
    const { cleanText, words } = parseEnhancedWords(body)
    for (const match of matches) {
      const minutes = Number(match[1])
      const seconds = Number(match[2])
      const fracRaw = match[3] ?? '0'
      const fracMs = Number(fracRaw.padEnd(3, '0').slice(0, 3))
      const timeMs = minutes * 60_000 + seconds * 1000 + fracMs
      lines.push({ timeMs, text: cleanText || '···', words })
    }
  }
  lines.sort((a, b) => a.timeMs - b.timeMs)
  return lines
}

/**
 * Computes the normalized artist|title cache key used by disk cache and per-track offsets.
 */
export function getLyricsCacheKey(title: string, artist: string): string {
  return `${artist.trim().toLowerCase()}|${title.trim().toLowerCase()}`
}

function setCached(key: string, value: LyricsResult): void {
  if (lyricsCache.has(key)) {
    lyricsCache.delete(key)
  } else if (lyricsCache.size >= MAX_CACHE_ENTRIES) {
    const oldest = lyricsCache.keys().next().value
    if (oldest) lyricsCache.delete(oldest)
  }
  lyricsCache.set(key, value)
}

async function readDiskCache(key: string): Promise<LyricsResult | null> {
  if (typeof GetCachedLyrics !== 'function') return null
  try {
    const raw = await GetCachedLyrics(key)
    if (!raw || typeof raw !== 'string') return null
    const parsed = JSON.parse(raw) as Partial<LyricsResult>
    if (
      parsed &&
      parsed.status === 'found' &&
      Array.isArray(parsed.lines) &&
      typeof parsed.plainText === 'string'
    ) {
      return {
        status: 'found',
        lines: parsed.lines,
        plainText: parsed.plainText
      }
    }
  } catch {
    // Ignore corrupt or unavailable disk cache entries
  }
  return null
}

function writeDiskCache(key: string, value: LyricsResult): void {
  if (value.status !== 'found' || typeof SaveCachedLyrics !== 'function') return
  try {
    void SaveCachedLyrics(key, JSON.stringify(value)).catch(() => {})
  } catch {
    // Ignore disk write failures outside Wails runtime
  }
}

function toLyricsResult(
  data: LrcLibResponse | null | undefined
): LyricsResult | null {
  if (!data) return null
  const synced =
    typeof data.syncedLyrics === 'string' ? data.syncedLyrics.trim() : ''
  const plain =
    typeof data.plainLyrics === 'string' ? data.plainLyrics.trim() : ''

  if (synced) {
    const parsed = parseLrc(synced)
    if (parsed.length > 0) {
      return { status: 'found', lines: parsed, plainText: plain }
    }
  }
  if (plain) {
    return { status: 'found', lines: [], plainText: plain }
  }
  return null
}

/**
 * Fetches synced or plain lyrics for the active track, reading from memory and
 * disk cache first unless forceRefresh is true.
 */
export async function fetchLyrics(
  title: string,
  artist: string,
  durationMs: number,
  signal?: AbortSignal,
  options?: FetchLyricsOptions
): Promise<LyricsResult> {
  const cleanTitle = title.trim()
  const cleanArtist = artist.trim()
  if (!cleanTitle) {
    return { status: 'not_found', lines: [], plainText: '' }
  }

  const key = getLyricsCacheKey(cleanTitle, cleanArtist)
  const forceRefresh = Boolean(options?.forceRefresh)

  if (!forceRefresh) {
    const cached = lyricsCache.get(key)
    if (cached) {
      setCached(key, cached)
      return cached
    }

    const diskCached = await readDiskCache(key)
    if (signal?.aborted) {
      throw new DOMException('Aborted', 'AbortError')
    }
    if (diskCached) {
      setCached(key, diskCached)
      return diskCached
    }
  }

  const durationSec = durationMs > 0 ? Math.round(durationMs / 1000) : 0
  const params = new URLSearchParams({ track_name: cleanTitle })
  if (cleanArtist) params.set('artist_name', cleanArtist)
  if (durationSec > 0) params.set('duration', String(durationSec))

  try {
    const getRes = await fetch(`https://lrclib.net/api/get?${params.toString()}`, {
      signal
    })
    if (getRes.ok) {
      const data = (await getRes.json()) as LrcLibResponse
      const parsed = toLyricsResult(data)
      if (parsed) {
        setCached(key, parsed)
        writeDiskCache(key, parsed)
        return parsed
      }
    }

    const searchParams = new URLSearchParams({ track_name: cleanTitle })
    if (cleanArtist) searchParams.set('artist_name', cleanArtist)
    const searchRes = await fetch(
      `https://lrclib.net/api/search?${searchParams.toString()}`,
      { signal }
    )
    if (searchRes.ok) {
      const list = (await searchRes.json()) as LrcLibResponse[]
      if (Array.isArray(list) && list.length > 0) {
        const syncedMatch = list.find((item) => Boolean(item.syncedLyrics))
        const parsed = toLyricsResult(syncedMatch ?? list[0])
        if (parsed) {
          setCached(key, parsed)
          writeDiskCache(key, parsed)
          return parsed
        }
      }
    }
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw err
    }
  }

  const miss: LyricsResult = { status: 'not_found', lines: [], plainText: '' }
  setCached(key, miss)
  return miss
}
