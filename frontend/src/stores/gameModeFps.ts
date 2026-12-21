/**
 * @fileoverview Optional, non-injecting Game Mode FPS readout store.
 *
 * Activates the backend ETW Present counter only while Game Mode is actively
 * running a detected game AND the user enabled the minimal FPS readout toggle.
 */

import { derived, writable } from 'svelte/store'
import { Events } from '$lib/events'
import {
  CheckGameModeFpsPermission,
  SetGameModeFpsMonitor
} from '../../bindings/Vinta/backend/app'
import {
  gameModeEnabledStore,
  gameModeShowFpsMinimalStore,
  gamingStateStore
} from './settings'

export interface GameModeFpsState {
  fps: number
  available: boolean
  permissionRequired: boolean
  onePercentLow: number
  stutters: number
}

export const gameModeFpsStore = writable<GameModeFpsState>({
  fps: 0,
  available: false,
  permissionRequired: false,
  onePercentLow: 0,
  stutters: 0
})

const shouldMonitorFps = derived(
  [gameModeEnabledStore, gamingStateStore, gameModeShowFpsMinimalStore],
  ([$enabled, $gaming, $showFps]) =>
    Boolean($enabled && $gaming.active && $showFps)
)

let active = false
let unsubEvent: (() => void) | null = null

gameModeShowFpsMinimalStore.subscribe((enabled) => {
  if (!enabled) {
    gameModeFpsStore.update((prev) => ({ ...prev, permissionRequired: false }))
    return
  }
  if (typeof CheckGameModeFpsPermission === 'function') {
    void CheckGameModeFpsPermission()
      .then((allowed) => {
        if (!allowed) {
          gameModeFpsStore.update((prev) => ({
            ...prev,
            available: false,
            permissionRequired: true
          }))
        }
      })
      .catch(() => {})
  }
})

shouldMonitorFps.subscribe((nextActive) => {
  if (nextActive === active) return
  active = nextActive

  if (nextActive) {
    if (!unsubEvent) {
      unsubEvent = Events.OnGlobal('gamemode:fps', (ev) => {
        const data = ev?.data as
          | {
              fps?: number
              available?: boolean
              permissionRequired?: boolean
              onePercentLow?: number
              stutters?: number
            }
          | undefined
        if (!data) return
        gameModeFpsStore.set({
          fps:
            typeof data.fps === 'number' ? Math.max(0, Math.round(data.fps)) : 0,
          available: Boolean(data.available),
          permissionRequired: Boolean(data.permissionRequired),
          onePercentLow:
            typeof data.onePercentLow === 'number'
              ? Math.max(0, Math.round(data.onePercentLow))
              : 0,
          stutters:
            typeof data.stutters === 'number'
              ? Math.max(0, Math.round(data.stutters))
              : 0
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
    gameModeFpsStore.set({
      fps: 0,
      available: false,
      permissionRequired: false,
      onePercentLow: 0,
      stutters: 0
    })
    try {
      void SetGameModeFpsMonitor(false).catch(() => {})
    } catch {
      // ignore in non-Wails test environments
    }
  }
})
