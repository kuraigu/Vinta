/**
 * @fileoverview Frontend RPC wrapper for Vinta's native mechanical keyboard sound engine.
 *
 * Bridges Settings UI and persistent stores to the Go backend soundpack manager via
 * Wails `Call.ByName`, with safe fallbacks so dev previews and unit tests never crash.
 */

import { Call } from '@wailsio/runtime'

export interface KeyboardSoundConfig {
  enabled: boolean
  packId: string
  volume: number
  pitchVariance: number
  keyUpEnabled: boolean
  pauseInGameMode: boolean
}

export interface KeyboardSoundpackInfo {
  id: string
  name: string
  author: string
  version: string
  isBuiltIn: boolean
  format: 'builtin' | 'vinta' | 'mechvibes'
}

export const BUILTIN_KEYBOARD_SOUNDPACKS: KeyboardSoundpackInfo[] = [
  {
    id: 'builtin-thock',
    name: 'Deep Thock',
    author: 'Vinta',
    version: '1.0.0',
    isBuiltIn: true,
    format: 'builtin'
  },
  {
    id: 'builtin-tactile',
    name: 'Crisp Tactile',
    author: 'Vinta',
    version: '1.0.0',
    isBuiltIn: true,
    format: 'builtin'
  },
  {
    id: 'builtin-clicky',
    name: 'Clicky Switch',
    author: 'Vinta',
    version: '1.0.0',
    isBuiltIn: true,
    format: 'builtin'
  },
  {
    id: 'builtin-typewriter',
    name: 'Vintage Typewriter',
    author: 'Vinta',
    version: '1.0.0',
    isBuiltIn: true,
    format: 'builtin'
  }
]

/**
 * Lists built-in and user-installed mechanical keyboard sound packs from the backend.
 */
export async function listKeyboardSoundpacks(): Promise<
  KeyboardSoundpackInfo[]
> {
  try {
    if (typeof Call?.ByName !== 'function') {
      return BUILTIN_KEYBOARD_SOUNDPACKS
    }
    const res = (await Call.ByName(
      'Vinta/backend.App.ListKeyboardSoundpacks'
    )) as KeyboardSoundpackInfo[] | null
    if (Array.isArray(res) && res.length > 0) {
      return res
    }
    return BUILTIN_KEYBOARD_SOUNDPACKS
  } catch (err) {
    if (import.meta.env.DEV) {
      console.error('Failed to list keyboard soundpacks:', err)
    }
    return BUILTIN_KEYBOARD_SOUNDPACKS
  }
}

/**
 * Applies the active keyboard sound configuration to the native backend engine.
 */
export async function applyKeyboardSoundConfig(
  cfg: KeyboardSoundConfig
): Promise<void> {
  try {
    if (typeof Call?.ByName !== 'function') return
    await Call.ByName('Vinta/backend.App.ApplyKeyboardSoundConfig', cfg)
  } catch (err) {
    if (import.meta.env.DEV) {
      console.error('Failed to apply keyboard sound config:', err)
    }
  }
}

/**
 * Plays a short typing cadence preview for the given sound pack ID.
 */
export async function previewKeyboardSound(packId: string): Promise<void> {
  try {
    if (typeof Call?.ByName !== 'function') return
    await Call.ByName('Vinta/backend.App.PreviewKeyboardSound', packId)
  } catch (err) {
    if (import.meta.env.DEV) {
      console.error('Failed to preview keyboard sound:', err)
    }
  }
}

/**
 * Triggers a single keydown or keyup test sound for the given scancode.
 */
export async function triggerKeyboardTestKey(
  packId: string,
  makeCode: number,
  isKeyUp = false
): Promise<void> {
  try {
    if (typeof Call?.ByName !== 'function') return
    await Call.ByName(
      'Vinta/backend.App.TriggerKeyboardTestKey',
      packId,
      makeCode,
      isKeyUp
    )
  } catch (err) {
    if (import.meta.env.DEV) {
      console.error('Failed to trigger keyboard test key:', err)
    }
  }
}

/**
 * Opens a native file dialog to import a `.vintasound`, `.zip`, or Mechvibes pack.
 * Returns the imported pack ID, or an empty string if canceled or unavailable.
 */
export async function importKeyboardSoundpack(): Promise<string> {
  try {
    if (typeof Call?.ByName !== 'function') return ''
    const res = (await Call.ByName(
      'Vinta/backend.App.ImportKeyboardSoundpack'
    )) as string | null
    return typeof res === 'string' ? res : ''
  } catch (err) {
    if (import.meta.env.DEV) {
      console.error('Failed to import keyboard soundpack:', err)
    }
    return ''
  }
}

/**
 * Removes a user-imported keyboard sound pack from disk.
 */
export async function deleteKeyboardSoundpack(
  packId: string
): Promise<boolean> {
  try {
    if (typeof Call?.ByName !== 'function') return false
    await Call.ByName('Vinta/backend.App.DeleteKeyboardSoundpack', packId)
    return true
  } catch (err) {
    if (import.meta.env.DEV) {
      console.error('Failed to delete keyboard soundpack:', err)
    }
    return false
  }
}

/**
 * Opens the user soundpacks directory in File Explorer.
 */
export async function openKeyboardSoundpacksFolder(): Promise<boolean> {
  try {
    if (typeof Call?.ByName !== 'function') return false
    await Call.ByName('Vinta/backend.App.OpenKeyboardSoundpacksFolder')
    return true
  } catch (err) {
    if (import.meta.env.DEV) {
      console.error('Failed to open keyboard soundpacks folder:', err)
    }
    return false
  }
}
