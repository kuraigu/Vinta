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

export const FPS_HISTORY_LIMIT = 24

export interface GameModeFpsState {
  fps: number
  available: boolean
  permissionRequired: boolean
  onePercentLow: number
  stutters: number
  avgFrameMs: number
  p99FrameMs: number
  fpsHistory: number[]
  frameTimeHistory: number[]
  sessionStartedAt: number | null
  sessionAvgFps: number
  sessionPeakFps: number
}

function createInitialState(permissionRequired = false): GameModeFpsState {
  return {
    fps: 0,
    available: false,
    permissionRequired,
    onePercentLow: 0,
    stutters: 0,
    avgFrameMs: 0,
    p99FrameMs: 0,
    fpsHistory: [],
    frameTimeHistory: [],
    sessionStartedAt: null,
    sessionAvgFps: 0,
    sessionPeakFps: 0
  }
}

function appendBounded(list: number[], value: number): number[] {
  if (list.length >= FPS_HISTORY_LIMIT) {
    return [...list.slice(-(FPS_HISTORY_LIMIT - 1)), value]
  }
  return [...list, value]
}

function roundOneDecimal(value: unknown): number {
  if (typeof value !== 'number' || !Number.isFinite(value) || value <= 0) {
    return 0
  }
  return Math.round(value * 10) / 10
}

export const gameModeFpsStore = writable<GameModeFpsState>(createInitialState())

const shouldMonitorFps = derived(
  [gameModeEnabledStore, gamingStateStore, gameModeShowFpsMinimalStore],
  ([$enabled, $gaming, $showFps]) =>
    Boolean($enabled && $gaming.active && $showFps)
)

let active = false
let unsubEvent: (() => void) | null = null
let currentProcessKey = ''
let sessionSampleCount = 0
let sessionFpsSum = 0
let sessionPeakFps = 0
let sessionStartedAt: number | null = null

function resetSessionTracking() {
  sessionSampleCount = 0
  sessionFpsSum = 0
  sessionPeakFps = 0
  sessionStartedAt = null
}

gamingStateStore.subscribe(($gaming) => {
  const nextKey = $gaming.active
    ? ($gaming.exeName || $gaming.appName || '').trim().toLowerCase()
    : ''
  if (!$gaming.active || nextKey !== currentProcessKey) {
    currentProcessKey = nextKey
    resetSessionTracking()
    if ($gaming.active) {
      sessionStartedAt = Date.now()
    }
    gameModeFpsStore.update((prev) => ({
      ...createInitialState(prev.permissionRequired),
      available: $gaming.active ? prev.available : false,
      sessionStartedAt
    }))
  }
})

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
    if (sessionStartedAt === null) {
      sessionStartedAt = Date.now()
      gameModeFpsStore.update((prev) => ({
        ...prev,
        sessionStartedAt
      }))
    }
    if (!unsubEvent) {
      unsubEvent = Events.OnGlobal('gamemode:fps', (ev) => {
        const data = ev?.data as
          | {
              fps?: number
              available?: boolean
              permissionRequired?: boolean
              onePercentLow?: number
              stutters?: number
              avgFrameMs?: number
              p99FrameMs?: number
            }
          | undefined
        if (!data) return
        const fps =
          typeof data.fps === 'number' ? Math.max(0, Math.round(data.fps)) : 0
        const avgFrameMs = roundOneDecimal(data.avgFrameMs)
        const p99FrameMs = roundOneDecimal(data.p99FrameMs)

        gameModeFpsStore.update((prev) => {
          let fpsHistory = prev.fpsHistory
          let frameTimeHistory = prev.frameTimeHistory
          let sessionAvgFps = prev.sessionAvgFps
          let peakFps = prev.sessionPeakFps

          if (fps > 0) {
            if (sessionStartedAt === null) {
              sessionStartedAt = Date.now()
            }
            sessionSampleCount += 1
            sessionFpsSum += fps
            if (fps > sessionPeakFps) {
              sessionPeakFps = fps
            }
            sessionAvgFps = Math.round(sessionFpsSum / sessionSampleCount)
            peakFps = sessionPeakFps
            const frameTimePoint =
              avgFrameMs > 0
                ? avgFrameMs
                : Math.round((1000 / fps) * 10) / 10
            fpsHistory = appendBounded(prev.fpsHistory, fps)
            frameTimeHistory = appendBounded(
              prev.frameTimeHistory,
              frameTimePoint
            )
          }

          return {
            fps,
            available: Boolean(data.available),
            permissionRequired: Boolean(data.permissionRequired),
            onePercentLow:
              typeof data.onePercentLow === 'number'
                ? Math.max(0, Math.round(data.onePercentLow))
                : 0,
            stutters:
              typeof data.stutters === 'number'
                ? Math.max(0, Math.round(data.stutters))
                : 0,
            avgFrameMs,
            p99FrameMs,
            fpsHistory,
            frameTimeHistory,
            sessionStartedAt,
            sessionAvgFps,
            sessionPeakFps: peakFps
          }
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
    resetSessionTracking()
    gameModeFpsStore.set(createInitialState(false))
    try {
      void SetGameModeFpsMonitor(false).catch(() => {})
    } catch {
      // ignore in non-Wails test environments
    }
  }
})
