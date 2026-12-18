/**
 * @fileoverview Per-app volume control and audio device switching.
 *
 * Tracks individual volume levels and mute states for running Windows apps,
 * and provides controls to switch default audio output devices.
 */

import { writable } from 'svelte/store'
import { Events } from '../lib/events'
import * as AppApi from '../../bindings/Vinta/backend/app.js'
import {
  GetAppAudioSessions,
  SetAppAudioVolume,
  SetAppAudioMute,
  GetAudioEndpoints,
  SetDefaultAudioEndpoint,
  SetMasterAudioVolume,
  ToggleMasterAudioMute
} from '../../bindings/Vinta/backend/app.js'
import type { AppAudioSession, AudioEndpoint } from '../../bindings/Vinta/backend/services/models.js'

export type AudioMixerTab = 'devices' | 'apps' | 'camera'

export interface MasterVolumeState {
  volume: number
  isMuted: boolean
}

export interface MicState {
  isMuted: boolean
  peak: number
}

interface AudioMixerExtendedApi {
  GetMasterAudioState?: () => Promise<MasterVolumeState>
  GetAudioCaptureEndpoints?: () => Promise<AudioEndpoint[]>
  SetDefaultAudioCaptureEndpoint?: (endpointID: string) => Promise<boolean>
  GetMasterMicState?: () => Promise<MicState>
  ToggleMasterMicMute?: () => Promise<boolean>
}

const extendedAudioApi = AppApi as unknown as AudioMixerExtendedApi

export const audioMixerActiveTabStore = writable<AudioMixerTab>('devices')
export const audioSessionsStore = writable<AppAudioSession[]>([])
export const audioEndpointsStore = writable<AudioEndpoint[]>([])
export const captureEndpointsStore = writable<AudioEndpoint[]>([])
export const masterVolumeStore = writable<number>(100)
export const masterMuteStore = writable<boolean>(false)
export const micMutedStore = writable<boolean>(false)
export const micPeakStore = writable<number>(0)

let mixerSubscriberCount = 0
let mixerUpdateUnsub: (() => void) | null = null

/**
 * Fetches the latest list of active application audio sessions.
 */
export async function refreshAudioSessions(): Promise<void> {
  if (typeof GetAppAudioSessions !== 'function') return
  try {
    const sessions = await GetAppAudioSessions()
    if (sessions) {
      audioSessionsStore.set(sessions)
    }
  } catch {
    // Ignore native bridge query errors
  }
}

/**
 * Fetches the list of active audio output endpoints.
 */
export async function refreshAudioEndpoints(): Promise<void> {
  if (typeof GetAudioEndpoints !== 'function') return
  try {
    const endpoints = await GetAudioEndpoints()
    if (endpoints) {
      audioEndpointsStore.set(endpoints)
    }
  } catch {
    // Ignore native bridge query errors
  }
}

/**
 * Adjusts the volume for a specific application session.
 */
export async function setAppVolume(pid: number, volume: number): Promise<void> {
  audioSessionsStore.update((list) =>
    list.map((item) => (item.pid === pid ? { ...item, volume } : item))
  )
  if (typeof SetAppAudioVolume === 'function') {
    try {
      await SetAppAudioVolume(pid, volume)
    } catch {
      // Ignore IPC error
    }
  }
}

/**
 * Toggles the mute state for a specific application session.
 */
export async function toggleAppMute(pid: number, isCurrentlyMuted: boolean): Promise<void> {
  const nextMute = !isCurrentlyMuted
  audioSessionsStore.update((list) =>
    list.map((item) => (item.pid === pid ? { ...item, isMuted: nextMute } : item))
  )
  if (typeof SetAppAudioMute === 'function') {
    try {
      await SetAppAudioMute(pid, nextMute)
    } catch {
      // Ignore IPC error
    }
  }
}

/**
 * Switches the system default playback endpoint.
 */
export async function switchDefaultEndpoint(endpointId: string): Promise<void> {
  audioEndpointsStore.update((list) =>
    list.map((ep) => ({
      ...ep,
      isDefault: ep.id === endpointId
    }))
  )
  if (typeof SetDefaultAudioEndpoint === 'function') {
    try {
      await SetDefaultAudioEndpoint(endpointId)
      setTimeout(refreshAudioEndpoints, 300)
    } catch {
      // Ignore IPC error
    }
  }
}

/**
 * Adjusts the master audio playback volume.
 */
export async function setMasterVolume(volume: number): Promise<void> {
  const clamped = Math.max(0, Math.min(100, volume))
  masterVolumeStore.set(clamped)
  if (typeof SetMasterAudioVolume === 'function') {
    try {
      await SetMasterAudioVolume(clamped)
    } catch {
      // Ignore IPC error
    }
  }
}

/**
 * Toggles master audio mute.
 */
export async function toggleMasterMute(): Promise<void> {
  masterMuteStore.update((m) => !m)
  if (typeof ToggleMasterAudioMute === 'function') {
    try {
      await ToggleMasterAudioMute()
    } catch {
      // Ignore IPC error
    }
  }
}

/**
 * Fetches active audio capture (microphone) endpoints via native bridge, with
 * WebRTC device enumeration fallback when bindings are not yet regenerated.
 */
export async function refreshCaptureEndpoints(): Promise<void> {
  if (typeof extendedAudioApi.GetAudioCaptureEndpoints === 'function') {
    try {
      const endpoints = await extendedAudioApi.GetAudioCaptureEndpoints()
      if (endpoints && endpoints.length > 0) {
        captureEndpointsStore.set(endpoints)
        return
      }
    } catch {
      // Fall through to browser enumeration
    }
  }
  if (typeof navigator === 'undefined' || !navigator.mediaDevices?.enumerateDevices) {
    return
  }
  try {
    const devices = await navigator.mediaDevices.enumerateDevices()
    const mics = devices
      .filter((d) => d.kind === 'audioinput')
      .map((d, idx) => ({
        id: d.deviceId || `mic-${idx}`,
        name: d.label || `Microphone ${idx + 1}`,
        isDefault: d.deviceId === 'default' || idx === 0,
        flow: 'capture'
      }))
    captureEndpointsStore.set(mics)
  } catch {
    // Ignore enumeration errors
  }
}

/**
 * Switches the system default capture (microphone) endpoint.
 */
export async function switchDefaultCaptureEndpoint(endpointId: string): Promise<void> {
  captureEndpointsStore.update((list) =>
    list.map((ep) => ({
      ...ep,
      isDefault: ep.id === endpointId
    }))
  )
  if (typeof extendedAudioApi.SetDefaultAudioCaptureEndpoint === 'function') {
    try {
      await extendedAudioApi.SetDefaultAudioCaptureEndpoint(endpointId)
      setTimeout(refreshCaptureEndpoints, 300)
    } catch {
      // Ignore IPC error
    }
  }
}

/**
 * Reads the current default microphone mute state and peak level.
 */
export async function refreshMicState(): Promise<void> {
  if (typeof extendedAudioApi.GetMasterMicState !== 'function') return
  try {
    const state = await extendedAudioApi.GetMasterMicState()
    if (state) {
      micMutedStore.set(Boolean(state.isMuted))
      micPeakStore.set(Number(state.peak) || 0)
    }
  } catch {
    // Ignore IPC error
  }
}

/**
 * Toggles the system default microphone mute state.
 */
export async function toggleMicMute(): Promise<void> {
  micMutedStore.update((m) => !m)
  if (typeof extendedAudioApi.ToggleMasterMicMute === 'function') {
    try {
      await extendedAudioApi.ToggleMasterMicMute()
      setTimeout(refreshMicState, 120)
    } catch {
      // Ignore IPC error
    }
  }
}

/**
 * Plays a gentle dual-tone chime through the active default output device.
 */
export function playSpeakerTestChime(): void {
  if (typeof window === 'undefined') return
  const AudioCtx =
    window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!AudioCtx) return
  try {
    const ctx = new AudioCtx()
    const now = ctx.currentTime
    const freqs = [523.25, 659.25]
    freqs.forEach((freq, i) => {
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = 'sine'
      osc.frequency.setValueAtTime(freq, now + i * 0.14)
      gain.gain.setValueAtTime(0.001, now + i * 0.14)
      gain.gain.exponentialRampToValueAtTime(0.12, now + i * 0.14 + 0.03)
      gain.gain.exponentialRampToValueAtTime(0.001, now + i * 0.14 + 0.42)
      osc.connect(gain)
      gain.connect(ctx.destination)
      osc.start(now + i * 0.14)
      osc.stop(now + i * 0.14 + 0.45)
    })
    setTimeout(() => {
      void ctx.close()
    }, 900)
  } catch {
    // Ignore audio context errors
  }
}

/**
 * Reads the actual Windows master output volume and mute state.
 */
export async function refreshMasterAudioState(): Promise<void> {
  if (typeof extendedAudioApi.GetMasterAudioState !== 'function') return
  try {
    const state = await extendedAudioApi.GetMasterAudioState()
    if (state) {
      masterVolumeStore.set(Math.max(0, Math.min(100, Number(state.volume) || 0)))
      masterMuteStore.set(Boolean(state.isMuted))
    }
  } catch {
    // Ignore IPC error
  }
}

function applyMixerState(
  data: { sessions?: AppAudioSession[]; mic?: MicState } | null
): void {
  if (!data) return
  if (Array.isArray(data.sessions)) {
    audioSessionsStore.set(data.sessions)
  }
  if (data.mic) {
    micMutedStore.set(Boolean(data.mic.isMuted))
    micPeakStore.set(Number(data.mic.peak) || 0)
  }
}

function handleMixerUpdate(rawEvent: unknown): void {
  const event = rawEvent as { data?: unknown } | undefined
  const data =
    event?.data !== undefined
      ? Array.isArray(event.data)
        ? event.data[0]
        : event.data
      : event
  applyMixerState(data as { sessions?: AppAudioSession[]; mic?: MicState })
}

/**
 * Subscribes to backend audio mixer updates when an audio mixer UI is opened.
 */
export function startMixerEvents(): () => void {
  mixerSubscriberCount++
  if (mixerSubscriberCount === 1) {
    void refreshAudioSessions()
    void refreshAudioEndpoints()
    void refreshCaptureEndpoints()
    void refreshMasterAudioState()
    void refreshMicState()
    mixerUpdateUnsub = Events.OnGlobal('audio-mixer-update', handleMixerUpdate)
    Events.Emit('audio-mixer-watch', true)
  }

  return () => {
    mixerSubscriberCount = Math.max(0, mixerSubscriberCount - 1)
    if (mixerSubscriberCount === 0) {
      mixerUpdateUnsub?.()
      mixerUpdateUnsub = null
      Events.Emit('audio-mixer-watch', false)
    }
  }
}

