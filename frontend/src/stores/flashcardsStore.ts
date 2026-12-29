/**
 * @fileoverview Spaced-repetition flashcards store persisted in %APPDATA%/FreeMatrix Studios/Vinta/flashcards.json.
 */

import { currentMinuteStore } from './clockStore'
import { writable, derived, get } from 'svelte/store'
import {
  GetFlashcardsData,
  SaveFlashcardsData
} from '../../bindings/Vinta/backend/app.js'
import type {
  Flashcard,
  FlashcardDeck,
  FlashcardOptions,
  FlashcardsState,
  ParsedImportCard,
  ReviewLogEntry,
  ReviewRating
} from './flashcards/types'
import {
  normalizeTags,
  parseImportText,
  serializeDeck
} from './flashcards/importExport'

export * from './flashcards/types'
export {
  checkTypedAnswer,
  escapeCsvCell,
  extractClozeAnswers,
  normalizeTags,
  parseClozeSegments,
  parseCsvRows,
  parseImportText,
  parseImportedPairs,
  serializeDeck
} from './flashcards/importExport'
export { computeFlashcardStats } from './flashcards/stats'

const STORAGE_FALLBACK_KEY = 'vinta_flashcards_fallback'
const MAX_REVIEW_LOG_ENTRIES = 5000

function createStarterDecks(): FlashcardDeck[] {
  const now = Date.now()
  return [
    {
      id: 'starter-quickstart',
      name: 'Quick Start',
      createdAt: now,
      cards: [
        {
          id: 'qs-1',
          front: 'What is the 20-20-20 eye rule?',
          back: 'Every 20 minutes, look 20 feet away for 20 seconds.',
          kind: 'basic',
          tags: ['wellness'],
          intervalDays: 0,
          ease: 2.5,
          reps: 0,
          dueAt: now
        },
        {
          id: 'qs-2',
          front: 'How do you open Desktop Apps from anywhere?',
          back: 'Press Alt+Shift+K from any window.',
          kind: 'basic',
          tags: ['shortcuts'],
          intervalDays: 0,
          ease: 2.5,
          reps: 0,
          dueAt: now
        },
        {
          id: 'qs-3',
          front: 'A Pomodoro sprint is {{25 minutes}} of focus followed by a {{5-minute}} break.',
          back: '25 minutes, 5-minute',
          kind: 'cloze',
          tags: ['focus'],
          intervalDays: 0,
          ease: 2.5,
          reps: 0,
          dueAt: now
        }
      ]
    }
  ]
}

/**
 * Returns a short human-readable next interval label for a rating button (e.g. "10m", "1d", "3d").
 */
export function getNextIntervalLabel(
  card: Flashcard,
  rating: ReviewRating
): string {
  if (rating === 'again') return '10m'
  if (rating === 'good') {
    const days =
      card.reps === 0
        ? 1
        : card.reps === 1
          ? 3
          : Math.max(1, Math.round(card.intervalDays * card.ease))
    return `${days}d`
  }
  const nextEase = Math.min(3.0, card.ease + 0.15)
  const days =
    card.reps === 0
      ? 3
      : Math.max(2, Math.round(card.intervalDays * nextEase * 1.35))
  return `${days}d`
}

export const flashcardsStore = writable<FlashcardsState>({
  decks: [],
  activeDeckId: null,
  dailyGoal: 20,
  reviewLog: [],
  focusDeckId: null,
  initialized: false
})

export const dueFlashcardsCount = derived(
  [flashcardsStore, currentMinuteStore],
  ([$state]) => {
    const now = Date.now()
    let count = 0
    for (const deck of $state.decks) {
      for (const card of deck.cards) {
        if (card.dueAt <= now) count++
      }
    }
    return count
  }
)

let saveTimer: ReturnType<typeof setTimeout> | null = null

function persistFlashcards(state: FlashcardsState): void {
  if (!state.initialized) return
  if (saveTimer) clearTimeout(saveTimer)
  saveTimer = setTimeout(() => {
    const payload = JSON.stringify({
      decks: state.decks,
      activeDeckId: state.activeDeckId,
      dailyGoal: state.dailyGoal,
      reviewLog: state.reviewLog.slice(-MAX_REVIEW_LOG_ENTRIES),
      focusDeckId: state.focusDeckId
    })
    try {
      localStorage.setItem(STORAGE_FALLBACK_KEY, payload)
    } catch {
      // ignore storage quota errors
    }
    if (typeof SaveFlashcardsData === 'function') {
      void SaveFlashcardsData(payload).catch(() => {})
    }
  }, 250)
}

/**
 * Loads flashcard decks once from flashcards.json (with localStorage fallback).
 */
export async function initFlashcardsStore(): Promise<void> {
  if (get(flashcardsStore).initialized) return

  let raw = ''
  try {
    if (typeof GetFlashcardsData === 'function') {
      raw = await GetFlashcardsData()
    }
  } catch {
    // fallback below
  }

  if (!raw || raw === '{}') {
    try {
      raw = localStorage.getItem(STORAGE_FALLBACK_KEY) || ''
    } catch {
      raw = ''
    }
  }

  let decks: FlashcardDeck[] = []
  let activeDeckId: string | null = null
  let dailyGoal = 20
  let reviewLog: ReviewLogEntry[] = []
  let focusDeckId: string | null = null

  let parsedOk = false
  let hadNonEmptyDisk = false

  if (raw && raw !== '{}') {
    hadNonEmptyDisk = true
    try {
      const parsed = JSON.parse(raw) as {
        decks?: FlashcardDeck[]
        activeDeckId?: string | null
        dailyGoal?: number
        reviewLog?: ReviewLogEntry[]
        focusDeckId?: string | null
      }
      if (Array.isArray(parsed.decks)) {
        decks = parsed.decks
      }
      if (typeof parsed.activeDeckId === 'string') {
        activeDeckId = parsed.activeDeckId
      }
      if (typeof parsed.dailyGoal === 'number' && parsed.dailyGoal >= 1) {
        dailyGoal = Math.min(500, Math.round(parsed.dailyGoal))
      }
      if (Array.isArray(parsed.reviewLog)) {
        reviewLog = parsed.reviewLog.slice(-MAX_REVIEW_LOG_ENTRIES)
      }
      if (typeof parsed.focusDeckId === 'string') {
        focusDeckId = parsed.focusDeckId
      }
      parsedOk = true
    } catch {
      // Fall back to localStorage before giving up
      try {
        const fb = localStorage.getItem(STORAGE_FALLBACK_KEY) || ''
        if (fb && fb !== '{}') {
          const parsed = JSON.parse(fb) as {
            decks?: FlashcardDeck[]
            activeDeckId?: string | null
            dailyGoal?: number
            reviewLog?: ReviewLogEntry[]
            focusDeckId?: string | null
          }
          if (Array.isArray(parsed.decks)) decks = parsed.decks
          if (typeof parsed.activeDeckId === 'string') activeDeckId = parsed.activeDeckId
          if (typeof parsed.dailyGoal === 'number' && parsed.dailyGoal >= 1) {
            dailyGoal = Math.min(500, Math.round(parsed.dailyGoal))
          }
          if (Array.isArray(parsed.reviewLog)) {
            reviewLog = parsed.reviewLog.slice(-MAX_REVIEW_LOG_ENTRIES)
          }
          if (typeof parsed.focusDeckId === 'string') focusDeckId = parsed.focusDeckId
          parsedOk = true
        }
      } catch {
        // Leave parsedOk false so corrupt disk file is not clobbered
      }
    }
  }

  if (
    decks.length === 0 ||
    (decks.length === 1 &&
      ((decks[0].id === 'starter-shortcuts' && decks[0].cards.length === 0) ||
        decks[0].id === 'starter-essentials'))
  ) {
    decks = createStarterDecks()
    activeDeckId = decks[0].id
  } else if (!activeDeckId || !decks.some((d) => d.id === activeDeckId)) {
    activeDeckId = decks[0]?.id ?? null
  }

  const nextState: FlashcardsState = {
    decks,
    activeDeckId,
    dailyGoal,
    reviewLog,
    focusDeckId,
    initialized: true
  }
  flashcardsStore.set(nextState)
  if (!hadNonEmptyDisk || parsedOk) {
    persistFlashcards(nextState)
  }
}

function updateAndPersist(
  updater: (prev: FlashcardsState) => FlashcardsState
): void {
  flashcardsStore.update((prev) => {
    const next = updater(prev)
    persistFlashcards(next)
    return next
  })
}

export function setActiveFlashcardDeck(deckId: string): void {
  updateAndPersist((prev) => ({ ...prev, activeDeckId: deckId }))
}

export function setDailyGoal(goal: number): void {
  const clamped = Math.max(1, Math.min(500, Math.round(Number(goal) || 20)))
  updateAndPersist((prev) => ({ ...prev, dailyGoal: clamped }))
}

export function setFocusDeckId(deckId: string | null): void {
  updateAndPersist((prev) => ({ ...prev, focusDeckId: deckId }))
}

export function createFlashcardDeck(name: string): string {
  const trimmed = name.trim()
  if (!trimmed) return ''
  const id = `deck-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`
  updateAndPersist((prev) => ({
    ...prev,
    activeDeckId: id,
    decks: [
      ...prev.decks,
      { id, name: trimmed, cards: [], createdAt: Date.now() }
    ]
  }))
  return id
}

export function deleteFlashcardDeck(deckId: string): void {
  updateAndPersist((prev) => {
    const decks = prev.decks.filter((d) => d.id !== deckId)
    const activeDeckId =
      prev.activeDeckId === deckId
        ? (decks[0]?.id ?? null)
        : prev.activeDeckId
    const focusDeckId =
      prev.focusDeckId === deckId ? null : prev.focusDeckId
    return { ...prev, decks, activeDeckId, focusDeckId }
  })
}

export function renameFlashcardDeck(deckId: string, name: string): void {
  const trimmed = name.trim()
  if (!trimmed) return
  updateAndPersist((prev) => ({
    ...prev,
    decks: prev.decks.map((d) =>
      d.id === deckId ? { ...d, name: trimmed } : d
    )
  }))
}

export function restoreStarterDeck(): void {
  const starter = createStarterDecks()[0]
  updateAndPersist((prev) => {
    const filtered = prev.decks.filter((d) => d.id !== starter.id)
    return {
      ...prev,
      activeDeckId: starter.id,
      decks: [starter, ...filtered]
    }
  })
}

export function addFlashcard(
  deckId: string,
  front: string,
  back: string,
  opts?: FlashcardOptions
): void {
  const f = front.trim()
  const kind = opts?.kind === 'cloze' ? 'cloze' : 'basic'
  const b = kind === 'cloze' ? back.trim() || f : back.trim()
  if (!f || !b) return
  const card: Flashcard = {
    id: `card-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
    front: f,
    back: b,
    kind,
    tags: normalizeTags(opts?.tags),
    frontImage: opts?.frontImage || undefined,
    backImage: opts?.backImage || undefined,
    intervalDays: 0,
    ease: 2.5,
    reps: 0,
    dueAt: Date.now()
  }
  updateAndPersist((prev) => ({
    ...prev,
    decks: prev.decks.map((d) =>
      d.id === deckId ? { ...d, cards: [...d.cards, card] } : d
    )
  }))
}

export function deleteFlashcard(deckId: string, cardId: string): void {
  updateAndPersist((prev) => ({
    ...prev,
    decks: prev.decks.map((d) =>
      d.id === deckId
        ? { ...d, cards: d.cards.filter((c) => c.id !== cardId) }
        : d
    )
  }))
}

export function restoreFlashcard(
  deckId: string,
  card: Flashcard,
  index = -1
): void {
  updateAndPersist((prev) => ({
    ...prev,
    decks: prev.decks.map((d) => {
      if (d.id !== deckId || d.cards.some((c) => c.id === card.id)) return d
      const nextCards = [...d.cards]
      if (index >= 0 && index <= nextCards.length) {
        nextCards.splice(index, 0, card)
      } else {
        nextCards.push(card)
      }
      return { ...d, cards: nextCards }
    })
  }))
}

export function updateFlashcard(
  deckId: string,
  cardId: string,
  front: string,
  back: string,
  opts?: FlashcardOptions
): void {
  const f = front.trim()
  const b = back.trim()
  if (!f || !b) return
  updateAndPersist((prev) => ({
    ...prev,
    decks: prev.decks.map((d) =>
      d.id === deckId
        ? {
            ...d,
            cards: d.cards.map((c) => {
              if (c.id !== cardId) return c
              return {
                ...c,
                front: f,
                back: b,
                kind: opts?.kind ?? c.kind,
                tags:
                  opts?.tags !== undefined ? normalizeTags(opts.tags) : c.tags,
                frontImage:
                  opts?.frontImage !== undefined
                    ? opts.frontImage || undefined
                    : c.frontImage,
                backImage:
                  opts?.backImage !== undefined
                    ? opts.backImage || undefined
                    : c.backImage
              }
            })
          }
        : d
    )
  }))
}

export function exportFlashcardDeck(
  deckId: string,
  format: 'json' | 'csv'
): string {
  const deck = get(flashcardsStore).decks.find((d) => d.id === deckId)
  if (!deck) return ''
  return serializeDeck(deck, format)
}

export function importParsedCards(
  deckId: string,
  cards: ParsedImportCard[]
): number {
  if (!cards || cards.length === 0) return 0
  const now = Date.now()
  const newCards: Flashcard[] = cards.map((p, idx) => ({
    id: `card-${now}-${idx}-${Math.random().toString(36).slice(2, 6)}`,
    front: p.front,
    back: p.back || p.front,
    kind: p.kind === 'cloze' ? 'cloze' : 'basic',
    tags: normalizeTags(p.tags),
    frontImage: p.frontImage || undefined,
    backImage: p.backImage || undefined,
    intervalDays: 0,
    ease: 2.5,
    reps: 0,
    dueAt: now
  }))

  updateAndPersist((prev) => ({
    ...prev,
    decks: prev.decks.map((d) =>
      d.id === deckId ? { ...d, cards: [...d.cards, ...newCards] } : d
    )
  }))
  return newCards.length
}

export function importCardsIntoDeck(deckId: string, raw: string): number {
  return importParsedCards(deckId, parseImportText(raw))
}

/**
 * Applies spaced-repetition scheduling for a reviewed flashcard and appends a review log entry.
 */
export function reviewFlashcard(
  deckId: string,
  cardId: string,
  rating: ReviewRating
): void {
  const now = Date.now()
  const dayMs = 24 * 60 * 60 * 1000
  updateAndPersist((prev) => {
    const nextLog: ReviewLogEntry[] = [
      ...prev.reviewLog,
      { ts: now, cardId, deckId, rating }
    ].slice(-MAX_REVIEW_LOG_ENTRIES)

    return {
      ...prev,
      reviewLog: nextLog,
      decks: prev.decks.map((d) => {
        if (d.id !== deckId) return d
        return {
          ...d,
          cards: d.cards.map((c) => {
            if (c.id !== cardId) return c
            if (rating === 'again') {
              return {
                ...c,
                reps: 0,
                intervalDays: 0,
                ease: Math.max(1.3, c.ease - 0.2),
                dueAt: now + 10 * 60 * 1000
              }
            }
            const nextReps = c.reps + 1
            let nextInterval = 1
            let nextEase = c.ease
            if (rating === 'good') {
              nextInterval =
                c.reps === 0
                  ? 1
                  : c.reps === 1
                    ? 3
                    : Math.max(1, Math.round(c.intervalDays * c.ease))
            } else {
              nextEase = Math.min(3.0, c.ease + 0.15)
              nextInterval =
                c.reps === 0
                  ? 3
                  : Math.max(2, Math.round(c.intervalDays * nextEase * 1.35))
            }
            return {
              ...c,
              reps: nextReps,
              intervalDays: nextInterval,
              ease: nextEase,
              dueAt: now + nextInterval * dayMs
            }
          })
        }
      })
    }
  })
}
