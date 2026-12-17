/**
 * @fileoverview Store for non-blocking stacked banners inside the expanded island.
 */

import { writable } from 'svelte/store'

export const MAX_VISIBLE_BANNERS = 4
export const DEFAULT_BANNER_DURATION_MS = 6000

export type BannerVariant = 'resume' | 'auto-pin' | 'pinned-hint'

export interface BannerItem {
  id: string
  variant: BannerVariant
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

export const bannerStore = writable<BannerItem[]>([])

/**
 * Adds or refreshes a banner in the stack, enforcing MAX_VISIBLE_BANNERS.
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
    const next = [...filtered, entry]
    if (next.length > MAX_VISIBLE_BANNERS) {
      return next.slice(next.length - MAX_VISIBLE_BANNERS)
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
