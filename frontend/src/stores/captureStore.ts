/**
 * @fileoverview Frontend state for island screenshot capture preview shelf and recording indicator.
 */

import { writable, get } from 'svelte/store'
import { Events } from '$lib/events'
import {
  CaptureMonitorScreenshot,
  CaptureRegionScreenshot,
  ChooseCaptureSaveFolder,
  CopyCapturedScreenshot,
  OpenCapturedScreenshot,
  OpenScreenshotsFolder,
  PinCapturedScreenshot,
  SaveCapturedScreenshot,
  StartScreenRecording,
  StopScreenRecording,
  ToggleRecordingMicMute,
  ToggleRecordingPause,
  UnpinCapturedScreenshot
} from '../../bindings/Vinta/backend/app'
import {
  captureAutoCopyStore,
  captureAutoSaveStore,
  capturePreviewSecondsStore,
  captureSaveDirStore
} from './settings'

export interface CapturePreviewItem {
  id: string
  dataUrl: string
  width: number
  height: number
  capturedAt: number
  savedPath?: string
}

export interface RecordingIndicatorState {
  active: boolean
  paused: boolean
  muted: boolean
  elapsedSeconds: number
  source: string
}

export const capturePreviewStore = writable<CapturePreviewItem | null>(null)
export const captureHistoryStore = writable<CapturePreviewItem[]>([])
export const pinnedCaptureIdsStore = writable<Set<string>>(new Set())
export const captureActiveTabStore = writable<'captures' | 'settings'>('captures')
export const recordingStateStore = writable<RecordingIndicatorState>({
  active: false,
  paused: false,
  muted: false,
  elapsedSeconds: 0,
  source: ''
})

const MAX_CAPTURE_HISTORY = 6
let dismissTimer: ReturnType<typeof setTimeout> | null = null
let remainingMs = 8000
let timerStart = 0

function getPreviewDurationMs(): number {
  const sec = get(capturePreviewSecondsStore)
  if (typeof sec === 'number' && sec >= 3 && sec <= 30) {
    return sec * 1000
  }
  return 8000
}

function clearPreviewTimer() {
  if (dismissTimer) {
    clearTimeout(dismissTimer)
    dismissTimer = null
  }
}

export function dismissCapturePreview(): void {
  clearPreviewTimer()
  capturePreviewStore.set(null)
  remainingMs = getPreviewDurationMs()
}

export function pauseCapturePreviewTimer(): void {
  if (dismissTimer) {
    clearPreviewTimer()
    const elapsed = Date.now() - timerStart
    remainingMs = Math.max(1500, remainingMs - elapsed)
  }
}

export function resumeCapturePreviewTimer(): void {
  if (!get(capturePreviewStore) || dismissTimer) return
  timerStart = Date.now()
  dismissTimer = setTimeout(dismissCapturePreview, remainingMs)
}

function showCapturePreview(item: CapturePreviewItem): void {
  clearPreviewTimer()
  remainingMs = getPreviewDurationMs()
  timerStart = Date.now()
  capturePreviewStore.set(item)
  captureHistoryStore.update((prev) =>
    [item, ...prev.filter((x) => x.id !== item.id)].slice(
      0,
      MAX_CAPTURE_HISTORY
    )
  )
  dismissTimer = setTimeout(dismissCapturePreview, remainingMs)

  if (get(captureAutoCopyStore)) {
    void CopyCapturedScreenshot(item.dataUrl).catch(() => {})
  }
  if (get(captureAutoSaveStore)) {
    void SaveCapturedScreenshot(item.dataUrl, get(captureSaveDirStore))
      .then((savedPath) => {
        if (!savedPath) return
        capturePreviewStore.update((cur) =>
          cur && cur.id === item.id ? { ...cur, savedPath } : cur
        )
        captureHistoryStore.update((prev) =>
          prev.map((x) => (x.id === item.id ? { ...x, savedPath } : x))
        )
      })
      .catch(() => {})
  }
}

export function removeCaptureHistoryItem(id: string): void {
  captureHistoryStore.update((prev) => prev.filter((item) => item.id !== id))
}

export function clearCaptureHistory(): void {
  captureHistoryStore.set([])
}

export async function openScreenshotsFolder(): Promise<void> {
  await OpenScreenshotsFolder(get(captureSaveDirStore))
}

export async function chooseCaptureSaveFolder(): Promise<string> {
  const chosen = await ChooseCaptureSaveFolder()
  if (chosen) {
    captureSaveDirStore.set(chosen)
  }
  return chosen || ''
}

Events.OnGlobal('capture:pin-closed', (ev) => {
  const data = ev?.data as { id?: string } | undefined
  if (!data?.id) return
  pinnedCaptureIdsStore.update((prev) => {
    if (!prev.has(data.id!)) return prev
    const next = new Set(prev)
    next.delete(data.id!)
    return next
  })
})

Events.OnGlobal('capture:recording-state', (ev) => {
  const data = ev?.data as Partial<RecordingIndicatorState> | undefined
  if (!data) return
  recordingStateStore.set({
    active: Boolean(data.active),
    paused: Boolean(data.paused),
    muted: Boolean(data.muted),
    elapsedSeconds:
      typeof data.elapsedSeconds === 'number' ? data.elapsedSeconds : 0,
    source: typeof data.source === 'string' ? data.source : ''
  })
})

export async function triggerFullScreenshot(): Promise<void> {
  try {
    const res = await CaptureMonitorScreenshot()
    if (res?.dataUrl) {
      showCapturePreview({
        id: res.id,
        dataUrl: res.dataUrl,
        width: res.width,
        height: res.height,
        capturedAt: res.capturedAt
      })
    }
  } catch (err) {
    if (import.meta.env.DEV) console.error('Fullscreen capture failed:', err)
  }
}

export async function triggerRegionScreenshot(): Promise<void> {
  try {
    const res = await CaptureRegionScreenshot()
    if (res?.dataUrl) {
      showCapturePreview({
        id: res.id,
        dataUrl: res.dataUrl,
        width: res.width,
        height: res.height,
        capturedAt: res.capturedAt
      })
    }
  } catch (err) {
    if (import.meta.env.DEV) console.error('Region capture failed:', err)
  }
}

export async function copyActiveCapture(): Promise<boolean> {
  const item = get(capturePreviewStore)
  if (!item?.dataUrl) return false
  await CopyCapturedScreenshot(item.dataUrl)
  return true
}

export async function saveActiveCapture(): Promise<string | null> {
  const item = get(capturePreviewStore)
  if (!item?.dataUrl) return null
  if (item.savedPath) return item.savedPath
  const saved = await SaveCapturedScreenshot(
    item.dataUrl,
    get(captureSaveDirStore)
  )
  capturePreviewStore.update((cur) =>
    cur && cur.id === item.id ? { ...cur, savedPath: saved } : cur
  )
  captureHistoryStore.update((prev) =>
    prev.map((x) => (x.id === item.id ? { ...x, savedPath: saved } : x))
  )
  return saved
}

export async function togglePinCapture(
  item: CapturePreviewItem
): Promise<boolean> {
  if (!item?.id || !item.dataUrl) return false
  const isPinned = get(pinnedCaptureIdsStore).has(item.id)
  if (isPinned) {
    await UnpinCapturedScreenshot(item.id)
    pinnedCaptureIdsStore.update((prev) => {
      if (!prev.has(item.id)) return prev
      const next = new Set(prev)
      next.delete(item.id)
      return next
    })
    return false
  }
  await PinCapturedScreenshot(item.id, item.dataUrl)
  pinnedCaptureIdsStore.update((prev) => {
    const next = new Set(prev)
    next.add(item.id)
    return next
  })
  return true
}

export async function togglePinActiveCapture(): Promise<boolean> {
  const item = get(capturePreviewStore)
  if (!item?.dataUrl) return false
  return togglePinCapture(item)
}

export async function openActiveCapture(): Promise<void> {
  const item = get(capturePreviewStore)
  if (!item?.dataUrl) return
  await OpenCapturedScreenshot(
    item.dataUrl,
    item.savedPath || '',
    get(captureSaveDirStore)
  )
  dismissCapturePreview()
}

export async function toggleScreenRecording(): Promise<void> {
  const current = get(recordingStateStore)
  if (current.active) {
    await StopScreenRecording()
  } else {
    await StartScreenRecording()
  }
}

export async function toggleRecordingPause(): Promise<void> {
  await ToggleRecordingPause()
}

export async function toggleRecordingMicMute(): Promise<void> {
  await ToggleRecordingMicMute()
}

export async function stopScreenRecording(): Promise<void> {
  await StopScreenRecording()
}
