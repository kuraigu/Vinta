/**
 * @fileoverview Coordinates Game Mode backend configuration, stutter stabilizer activation,
 * and Vinta quiet-mode side effects whenever gaming state or settings change.
 */

import { get } from 'svelte/store'
import {
  ConfigureGameModeStabilizer,
  SetGameModeConfig,
  SetGameModeFpsTargetExe,
  SetGameModeStabilizerActive,
  TrimMemory
} from '../../bindings/Vinta/backend/app'
import {
  gameLibraryStore,
  gameModeAutoPowerPlanStore,
  gameModeBelowNormalStore,
  gameModeBgAppsStore,
  gameModeEcoQoSStore,
  gameModeEnabledStore,
  gameModeFullscreenFallbackStore,
  gameModeHideVintaStore,
  gameModePauseSoundsStore,
  gameModeSuppressTimersStore,
  gamingStateStore
} from '../store'
import { setGameModeAudioGuard } from './audioService'

export const BACKGROUND_APP_PRESETS = [
  'chrome.exe',
  'msedge.exe',
  'brave.exe',
  'firefox.exe',
  'steamwebhelper.exe',
  'EpicWebHelper.exe'
] as const

export function syncGameModeConfigToBackend(): void {
  if (typeof SetGameModeConfig !== 'function') return
  const enabledExes = get(gameLibraryStore)
    .filter((g) => g.enabled && g.exeName)
    .map((g) => g.exeName)
  const fallback = get(gameModeFullscreenFallbackStore)
  void SetGameModeConfig(enabledExes, fallback).catch(() => {})
}

export function syncStabilizerConfigToBackend(): void {
  if (typeof ConfigureGameModeStabilizer !== 'function') return
  void ConfigureGameModeStabilizer({
    backgroundApps: get(gameModeBgAppsStore),
    ecoQoS: get(gameModeEcoQoSStore),
    belowNormal: get(gameModeBelowNormalStore),
    autoPowerPlan: get(gameModeAutoPowerPlanStore)
  }).catch(() => {})
}

export function startGameModeSync(opts?: {
  onHideVinta?: () => void
  onShowVinta?: () => void
}): () => void {
  syncGameModeConfigToBackend()
  syncStabilizerConfigToBackend()
  setGameModeAudioGuard({
    shouldPauseSounds: () =>
      get(gameModeEnabledStore) &&
      get(gamingStateStore).active &&
      get(gameModePauseSoundsStore),
    shouldSuppressTimers: () =>
      get(gameModeEnabledStore) &&
      get(gamingStateStore).active &&
      get(gameModeSuppressTimersStore)
  })

  let wasActive = false
  let hidForGame = false

  const unsubLib = gameLibraryStore.subscribe(() => {
    syncGameModeConfigToBackend()
  })
  const unsubFallback = gameModeFullscreenFallbackStore.subscribe(() => {
    syncGameModeConfigToBackend()
  })
  const unsubBgApps = gameModeBgAppsStore.subscribe(() => {
    syncStabilizerConfigToBackend()
  })
  const unsubEco = gameModeEcoQoSStore.subscribe(() => {
    syncStabilizerConfigToBackend()
  })
  const unsubBelow = gameModeBelowNormalStore.subscribe(() => {
    syncStabilizerConfigToBackend()
  })
  const unsubPower = gameModeAutoPowerPlanStore.subscribe(() => {
    syncStabilizerConfigToBackend()
  })

  const reconcileActiveState = () => {
    const gaming = get(gamingStateStore)
    const enabled = get(gameModeEnabledStore)
    const active = enabled && gaming.active

    if (active === wasActive) return
    wasActive = active

    if (typeof SetGameModeFpsTargetExe === 'function') {
      void SetGameModeFpsTargetExe(active ? gaming.exeName || '' : '').catch(
        () => {}
      )
    }

    if (typeof SetGameModeStabilizerActive === 'function') {
      void SetGameModeStabilizerActive(active, gaming.exeName || '').catch(
        () => {}
      )
    }

    if (active) {
      if (typeof TrimMemory === 'function') {
        void TrimMemory().catch(() => {})
      }
      if (get(gameModeHideVintaStore)) {
        hidForGame = true
        opts?.onHideVinta?.()
      }
    } else if (hidForGame) {
      hidForGame = false
      opts?.onShowVinta?.()
    }
  }

  const unsubGaming = gamingStateStore.subscribe(reconcileActiveState)
  const unsubEnabled = gameModeEnabledStore.subscribe(reconcileActiveState)

  return () => {
    unsubLib()
    unsubFallback()
    unsubBgApps()
    unsubEco()
    unsubBelow()
    unsubPower()
    unsubGaming()
    unsubEnabled()
    if (wasActive && typeof SetGameModeStabilizerActive === 'function') {
      void SetGameModeStabilizerActive(false, '').catch(() => {})
    }
  }
}
