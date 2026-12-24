/**
 * @fileoverview Shared types for the spaced-repetition flashcards store.
 */

export type ReviewRating = 'again' | 'good' | 'easy'

export type CardKind = 'basic' | 'cloze'

export interface Flashcard {
  id: string
  front: string
  back: string
  kind?: CardKind
  tags?: string[]
  frontImage?: string
  backImage?: string
  intervalDays: number
  ease: number
  reps: number
  dueAt: number
}

export interface FlashcardOptions {
  kind?: CardKind
  tags?: string[]
  frontImage?: string
  backImage?: string
}

export interface FlashcardDeck {
  id: string
  name: string
  cards: Flashcard[]
  createdAt: number
}

export interface ReviewLogEntry {
  ts: number
  cardId: string
  deckId: string
  rating: ReviewRating
}

export interface FlashcardsState {
  decks: FlashcardDeck[]
  activeDeckId: string | null
  dailyGoal: number
  reviewLog: ReviewLogEntry[]
  focusDeckId: string | null
  initialized: boolean
}

export interface ParsedImportCard {
  front: string
  back: string
  kind?: CardKind
  tags?: string[]
  frontImage?: string
  backImage?: string
}

export interface ClozeSegment {
  text: string
  isBlank: boolean
}

export interface HeatmapDay {
  dateKey: string
  count: number
}

export interface ForecastDay {
  dateKey: string
  label: string
  count: number
}

export interface DeckStatRow {
  deckId: string
  name: string
  total: number
  due: number
  reviewed: number
}

export interface FlashcardStats {
  heatmap: HeatmapDay[]
  streak: number
  reviewedToday: number
  ratingCounts: Record<ReviewRating, number>
  dueForecast: ForecastDay[]
  perDeck: DeckStatRow[]
}
