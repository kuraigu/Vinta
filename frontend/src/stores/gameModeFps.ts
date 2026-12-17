/**
 * @fileoverview Optional, non-injecting Game Mode FPS readout store.
 *
 * Activates the backend ETW Present counter only while Game Mode is actively
 * running a detected game AND the user enabled the minimal FPS readout toggle.
 */

import { derived, writable } from 'svelte/store'
import { Events } from '$lib/events'
import { SetGameModeFpsMonitor } from '../../bindings/Vinta/backend/app'
import {
  gameModeEnabledStore,
  gameModeShowFpsMinimalStore,
  gamingStateStore
} from './settings'

export interface GameModeFpsState {
  fps: number
  available: boolean
}

export const gameModeFpsStore = writable<GameModeFpsState>({
  fps: 0,
  available: false
})

const shouldMonitorFps = derived(
  [gameModeEnabledStore, gamingStateStore, gameModeShowFpsMinimalStore],
  ([$enabled, $gaming, $showFps]) =>
    Boolean($enabled && $gaming.active && $showFps)
)

let active = false
let unsubEvent: (() => void) | null = null

shouldMonitorFps.subscribe((nextActive) => {
  if (nextActive === active) return
  active = nextActive

  if (nextActive) {
    if (!unsubEvent) {
      unsubEvent = Events.OnGlobal('gamemode:fps', (ev) => {
        const data = ev?.data as
          | { fps?: number; available?: boolean }
          | undefined
        if (!data) return
        gameModeFpsStore.set({
          fps: typeof data.fps === 'number' ? Math.max(0, Math.round(data.fps)) : 0,
          available: Boolean(data.available)
        })
      })
    }
    try {
      void SetGameModeFpsMonitor(true).catch(() => {})
    } catch {
      // ignore in non-Wails test environments
    }
  } else {
    if (unsubEvent) {
      unsubEvent()
      unsubEvent = null
    }
    gameModeFpsStore.set({ fps: 0, available: false })
    try {
      void SetGameModeFpsMonitor(false).catch(() => {})
    } catch {
      // ignore in non-Wails test environments
    }
  }
})
