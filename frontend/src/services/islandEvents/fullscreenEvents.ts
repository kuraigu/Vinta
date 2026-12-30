/**
 * @fileoverview Fullscreen, game mode, and multi-monitor relocation event listeners.
 */

import { get } from 'svelte/store'
import type { MonitorInfo } from '../../../bindings/Vinta/backend/models.js'
import {
  displayLayoutStore,
  dndStore,
  gameModeEnabledStore,
  gamingStateStore,
  hiddenPillOffsetXStore,
  resolveEffectiveGameMode
} from '../../store'
import { notifyAutoHidden, notifyDisplayRelocated } from '../vintaNotification.js'
import type { EventRegistrar } from './hardwareSync'

export interface FullscreenEventCallbacks {
  getIsHidden: () => boolean
  hideWidget: () => void
  showWidget: () => void
  onRefreshDisplay: () => void
  onRelocateOffset?: (newOffset: number) => void
}

/**
 * Registers fullscreen hide/exit, monitor relocation, gaming state, and display-change listeners.
 */
export function registerFullscreenEvents(
  onEvent: EventRegistrar,
  callbacks: FullscreenEventCallbacks
): void {
  // Track last auto-hide notification timestamp per application to prevent spamming
  const MAX_AUTOHIDE_NOTIF_APPS = 64
  const lastAutoHideNotifPerApp = new Map<string, number>()
  const AUTO_HIDE_NOTIF_COOLDOWN_MS = 5 * 60 * 1000 // 5 minutes

  // Fullscreen / Game Mode Handling
  let wasHiddenBeforeGameMode = false
  onEvent('game-mode-enter', (payload: unknown) => {
    if (callbacks.getIsHidden()) {
      wasHiddenBeforeGameMode = true
    } else {
      wasHiddenBeforeGameMode = false
      callbacks.hideWidget()
    }

    let reason = ''
    let appName = ''
    let exeName = ''
    let exePath = ''
    if (payload && typeof payload === 'object') {
      const p = payload as Record<string, unknown>
      reason = String(p.reason || '')
      appName = String(p.appName || '')
      exeName = String(p.exeName || '')
      exePath = String(p.exePath || '')
    } else if (typeof payload === 'string') {
      reason = payload
    }

    const targetAppName = appName || 'Vinta'
    const now = Date.now()
    const lastSent = lastAutoHideNotifPerApp.get(targetAppName) || 0

    // Only dispatch notification if Vinta was visible and cooldown has elapsed for this application
    if (
      !wasHiddenBeforeGameMode &&
      now - lastSent >= AUTO_HIDE_NOTIF_COOLDOWN_MS
    ) {
      lastAutoHideNotifPerApp.delete(targetAppName)
      lastAutoHideNotifPerApp.set(targetAppName, now)
      if (lastAutoHideNotifPerApp.size > MAX_AUTOHIDE_NOTIF_APPS) {
        for (const [k, ts] of lastAutoHideNotifPerApp) {
          if (now - ts >= AUTO_HIDE_NOTIF_COOLDOWN_MS) {
            lastAutoHideNotifPerApp.delete(k)
          }
        }
        while (lastAutoHideNotifPerApp.size > MAX_AUTOHIDE_NOTIF_APPS) {
          const oldest = lastAutoHideNotifPerApp.keys().next().value
          if (!oldest) break
          lastAutoHideNotifPerApp.delete(oldest)
        }
      }
      void notifyAutoHidden({ appName, exeName, exePath, reason })
    }
  })

  onEvent('game-mode-exit', () => {
    if (!wasHiddenBeforeGameMode && callbacks.getIsHidden()) {
      callbacks.showWidget()
    }
  })

  let lastRelocateTime = 0
  onEvent('game-mode-relocate', (payload: unknown) => {
    const p = payload as {
      appName?: string
      targetOffset?: number
      targetMonitor?: MonitorInfo
      originalMonitor?: MonitorInfo
      reason?: string
    }
    const appName = p?.appName || ''
    const targetName = p?.targetMonitor?.name || 'Secondary Display'
    const targetOffset = p?.targetOffset ?? 0
    const reason = p?.reason || ''

    if (callbacks.onRelocateOffset) {
      callbacks.onRelocateOffset(targetOffset)
    } else {
      hiddenPillOffsetXStore.set(targetOffset)
    }

    const now = Date.now()
    if (now - lastRelocateTime > 5000) {
      lastRelocateTime = now
      notifyDisplayRelocated({ targetName, appName, reason })
    }
  })

  onEvent('game-mode-exit-relocate', (payload: unknown) => {
    const p = payload as {
      restoreOffset?: number
      restoredMonitor?: string
    }

    if (callbacks.onRelocateOffset) {
      callbacks.onRelocateOffset(p?.restoreOffset ?? 0)
    } else if (p?.restoreOffset !== undefined) {
      hiddenPillOffsetXStore.set(p.restoreOffset)
    }
  })

  let dndSavedBeforeGame: boolean | null = null

  onEvent('vinta:gaming-state', (payload: unknown) => {
    const p = payload as {
      active?: boolean
      appName?: string
      exeName?: string
      reason?: string
      games?: Array<{ appName?: string; exeName?: string; reason?: string }>
    }
    const active = Boolean(p?.active)
    const appName = String(p?.appName || '')
    const exeName = String(p?.exeName || '')
    const reason = String(p?.reason || '')
    const rawGames = Array.isArray(p?.games) ? p.games : []
    const games = rawGames
      .map((g) => ({
        appName: String(g?.appName || ''),
        exeName: String(g?.exeName || ''),
        reason: String(g?.reason || '')
      }))
      .filter((g) => g.appName || g.exeName)
    if (active && games.length === 0 && (appName || exeName)) {
      games.push({ appName, exeName, reason })
    }
    gamingStateStore.set({
      active,
      appName,
      exeName,
      reason,
      games
    })
    const gameDndEnabled =
      get(gameModeEnabledStore) && resolveEffectiveGameMode(exeName).dnd
    if (gameDndEnabled) {
      if (active && dndSavedBeforeGame === null) {
        dndSavedBeforeGame = get(dndStore)
        if (!dndSavedBeforeGame) {
          dndStore.set(true)
        }
      } else if (!active && dndSavedBeforeGame !== null) {
        dndStore.set(dndSavedBeforeGame)
        dndSavedBeforeGame = null
      }
    } else if (dndSavedBeforeGame !== null) {
      dndStore.set(dndSavedBeforeGame)
      dndSavedBeforeGame = null
    }
  })

  onEvent('active-monitor-follow', (payload: unknown) => {
    const p = payload as {
      targetOffset?: number
      targetMonitor?: MonitorInfo
    }
    const targetOffset = p?.targetOffset ?? 0
    if (callbacks.onRelocateOffset) {
      callbacks.onRelocateOffset(targetOffset)
    } else {
      hiddenPillOffsetXStore.set(targetOffset)
    }
    if (p?.targetMonitor) {
      displayLayoutStore.update((layout) => ({
        ...layout,
        currentMonitor: p.targetMonitor as MonitorInfo
      }))
    }
  })

  onEvent('display-layout-changed', () => {
    callbacks.onRefreshDisplay?.()
  })
}
