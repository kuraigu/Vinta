/**
 * @fileoverview Store for non-blocking stacked banners inside the expanded island.
 */

import { writable } from 'svelte/store'

export const MAX_VISIBLE_BANNERS = 4
export const DEFAULT_BANNER_DURATION_MS = 6000

export type BannerVariant = 'resume' | 'auto-pin' | 'pinned-hint'
export type BannerPriority = 'high' | 'normal' | 'low'

export const BANNER_PRIORITY_RANK: Record<BannerPriority, number> = {
  high: 3,
  normal: 2,
  low: 1
}

export interface BannerItem {
  id: string
  variant: BannerVariant
  priority?: BannerPriority
  message: string
  icon?: any
  actionLabel?: string
  actionIcon?: any
  onAction?: () => void
  secondaryActionLabel?: string
  onSecondaryAction?: () => void
  durationMs?: number
  createdAt: number
}

/**
 * Resolves the effective priority for a banner item.
 */
export function getBannerPriority(
  item: Pick<BannerItem, 'variant' | 'priority'>
): BannerPriority {
  if (item.priority) return item.priority
  if (item.variant === 'auto-pin') return 'high'
  if (item.variant === 'pinned-hint') return 'low'
  return 'normal'
}

/**
 * Compares two banners by priority descending, then newest first.
 */
export function compareBanners(a: BannerItem, b: BannerItem): number {
  const rankDiff =
    BANNER_PRIORITY_RANK[getBannerPriority(b)] -
    BANNER_PRIORITY_RANK[getBannerPriority(a)]
  if (rankDiff !== 0) return rankDiff
  return b.createdAt - a.createdAt
}

export const bannerStore = writable<BannerItem[]>([])

/**
 * Adds or refreshes a banner in the stack, keeping higher-priority and newer
 * banners when enforcing MAX_VISIBLE_BANNERS.
 */
export function pushBanner(item: Omit<BannerItem, 'createdAt'>): void {
  const entry: BannerItem = {
    ...item,
    createdAt: Date.now()
  }

  bannerStore.update((items) => {
    const filtered = items.filter((existing) => {
      if (existing.id === entry.id) return false
      if (entry.variant === 'resume' && existing.variant === 'resume') return false
      return true
    })
    const next = [...filtered, entry].sort(compareBanners)
    if (next.length > MAX_VISIBLE_BANNERS) {
      return next.slice(0, MAX_VISIBLE_BANNERS)
    }
    return next
  })
}

/**
 * Dismisses a single banner by id.
 */
export function dismissBanner(id: string): void {
  bannerStore.update((items) => items.filter((item) => item.id !== id))
}

/**
 * Removes all banners matching the given variant.
 */
export function clearBannersByVariant(variant: BannerVariant): void {
  bannerStore.update((items) => items.filter((item) => item.variant !== variant))
}

/**
 * Clears all active banners.
 */
export function clearAllBanners(): void {
  bannerStore.set([])
}
