/**
 * @fileoverview Notification banner wake/fold coordination for App.svelte.
 */

import type { Component } from 'svelte'
import Notification from '../components/Notification.svelte'
import type { IslandConfig } from '../store'
import { getFallbackPage } from '../utils/navigation'

export interface NotificationPopupContext {
  getActivePage: () => Component
  getExpanded: () => boolean
  getWasHiddenBeforeNotif: () => boolean
  setWasHiddenBeforeNotif: (val: boolean) => void
  clearHideTimeout: () => void
  hideWidget: (reason?: 'manual' | 'auto') => void
  navigateTo: (page: Component, config: IslandConfig, expand?: boolean) => void
}

/**
 * Creates notification popup fold/restore helpers for the minimized notification banner.
 */
export function createNotificationPopupController(
  ctx: NotificationPopupContext
) {
  function foldMinimizedNotification(): void {
    ctx.clearHideTimeout()
    if (ctx.getActivePage() === Notification && !ctx.getExpanded()) {
      if (ctx.getWasHiddenBeforeNotif()) {
        ctx.setWasHiddenBeforeNotif(false)
        ctx.hideWidget('auto')
      } else {
        const fallback = getFallbackPage()
        ctx.navigateTo(fallback.page as Component, fallback.config, false)
      }
    }
  }

  return {
    foldMinimizedNotification
  }
}
