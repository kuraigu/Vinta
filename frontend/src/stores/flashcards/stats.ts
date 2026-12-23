/**
 * @fileoverview Pure statistics calculation helpers for flashcards (heatmap, streak, ratings, forecast, per-deck breakdown).
 */

import type {
  DeckStatRow,
  FlashcardsState,
  FlashcardStats,
  ForecastDay,
  HeatmapDay,
  ReviewRating
} from './types'

function toDateKey(date: Date): string {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

/**
 * Computes study analytics from the current flashcards store state.
 */
export function computeFlashcardStats(
  state: FlashcardsState,
  refNow = Date.now()
): FlashcardStats {
  const refDate = new Date(refNow)
  const todayKey = toDateKey(refDate)
  const countsByDay = new Map<string, number>()
  const ratingCounts: Record<ReviewRating, number> = {
    again: 0,
    good: 0,
    easy: 0
  }
  const reviewedByDeck = new Map<string, number>()

  for (const entry of state.reviewLog || []) {
    const key = toDateKey(new Date(entry.ts))
    countsByDay.set(key, (countsByDay.get(key) ?? 0) + 1)
    if (entry.rating === 'again' || entry.rating === 'good' || entry.rating === 'easy') {
      ratingCounts[entry.rating] += 1
    }
    reviewedByDeck.set(
      entry.deckId,
      (reviewedByDeck.get(entry.deckId) ?? 0) + 1
    )
  }

  // 12-week (84-day) heatmap ending today
  const heatmap: HeatmapDay[] = []
  for (let offset = 83; offset >= 0; offset--) {
    const dt = new Date(refDate.getFullYear(), refDate.getMonth(), refDate.getDate())
    dt.setDate(dt.getDate() - offset)
    const dateKey = toDateKey(dt)
    heatmap.push({ dateKey, count: countsByDay.get(dateKey) ?? 0 })
  }

  // Current study streak
  let streak = 0
  const cursor = new Date(refDate.getFullYear(), refDate.getMonth(), refDate.getDate())
  if ((countsByDay.get(toDateKey(cursor)) ?? 0) === 0) {
    cursor.setDate(cursor.getDate() - 1)
  }
  while ((countsByDay.get(toDateKey(cursor)) ?? 0) > 0) {
    streak += 1
    cursor.setDate(cursor.getDate() - 1)
  }

  // 7-day due forecast
  const dayStart = new Date(refDate.getFullYear(), refDate.getMonth(), refDate.getDate()).getTime()
  const dayMs = 24 * 60 * 60 * 1000
  const dueForecast: ForecastDay[] = []
  for (let i = 0; i < 7; i++) {
    const start = dayStart + i * dayMs
    const end = start + dayMs
    const dt = new Date(start)
    let count = 0
    for (const deck of state.decks) {
      for (const card of deck.cards) {
        if (i === 0 ? card.dueAt < end : card.dueAt >= start && card.dueAt < end) {
          count += 1
        }
      }
    }
    dueForecast.push({
      dateKey: toDateKey(dt),
      label: new Intl.DateTimeFormat(undefined, { weekday: 'short' })
        .format(dt)
        .slice(0, 2),
      count
    })
  }

  const perDeck: DeckStatRow[] = state.decks.map((deck) => {
    let due = 0
    for (const card of deck.cards) {
      if (card.dueAt <= refNow) due += 1
    }
    return {
      deckId: deck.id,
      name: deck.name,
      total: deck.cards.length,
      due,
      reviewed: reviewedByDeck.get(deck.id) ?? 0
    }
  })

  return {
    heatmap,
    streak,
    reviewedToday: countsByDay.get(todayKey) ?? 0,
    ratingCounts,
    dueForecast,
    perDeck
  }
}
