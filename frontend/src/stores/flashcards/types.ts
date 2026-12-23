/**
 * @fileoverview Shared types for the spaced-repetition flashcards store.
 */

export type ReviewRating = 'again' | 'good' | 'easy'

export interface Flashcard {
  id: string
  front: string
  back: string
  intervalDays: number
  ease: number
  reps: number
  dueAt: number
}

export interface FlashcardDeck {
  id: string
  name: string
  cards: Flashcard[]
  createdAt: number
}

export interface FlashcardsState {
  decks: FlashcardDeck[]
  activeDeckId: string | null
  initialized: boolean
}
