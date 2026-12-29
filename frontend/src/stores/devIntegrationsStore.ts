/**
 * @fileoverview Reactive store for Google/Firebase Cloud Sync, GitHub Developer Hub,
 * and DPAPI-backed AI provider telemetry.
 */
import { get, writable } from 'svelte/store'
import { Call } from '@wailsio/runtime'
import { Events } from '$lib/events'
import {
  GetIntegrationCapabilities,
  GetGoogleAccountStatus,
  SignInWithGoogle,
  SignOutGoogle,
  PushCloudSync,
  PullCloudSync,
  GetGitHubStatus,
  ConnectGitHubWithPAT,
  StartGitHubDeviceFlow,
  PollGitHubDeviceFlow,
  CancelGitHubDeviceFlow,
  DisconnectGitHub,
  GetGitHubDashboard,
  GetAIKeysStatus,
  SaveAIProviderKey,
  DeleteAIProviderKey,
  GetAIUsageOverview,
  GetAIAgentHooks,
  ClearAIAgentHooks,
  GetAIAgentIntegrations,
  ConnectAIAgentHook,
  DisconnectAIAgentHook
} from '../../bindings/Vinta/backend/app.js'
import type {
  IntegrationCapabilities,
  GoogleAccountStatus,
  CloudSyncResult,
  GitHubStatus,
  GitHubDeviceCodeInfo,
  GitHubDashboard,
  AIKeysStatus,
  AIProviderUsage,
  AIAgentHooksSnapshot,
  AIAgentIntegrationInfo
} from '../../bindings/Vinta/backend/models.js'
import {
  googleCalendarStatusStore,
  refreshGoogleCalendarStatus,
  syncGoogleCalendar
} from './calendarStore'
import { autoCloudBackupStore, cloudSyncCategoriesStore } from './settings'
import { beginAuthSignIn, endAuthSignIn } from './ui'

export const integrationCapabilitiesStore = writable<IntegrationCapabilities>({
  hasGoogleOAuth: false,
  hasFirebase: false,
  hasGitHubOAuth: false,
  hasRelay: false
})

export const googleAccountStore = writable<GoogleAccountStatus>({
  connected: false,
  email: '',
  name: '',
  picture: '',
  hasGoogleClientId: false,
  firebaseEnabled: false,
  cloudSyncReady: false,
  lastCloudSyncAt: 0,
  firebaseUid: ''
})

export const githubStatusStore = writable<GitHubStatus>({
  connected: false,
  username: '',
  avatarUrl: '',
  hasOAuthClientId: false
})

export const githubDashboardStore = writable<GitHubDashboard | null>(null)

export const aiKeysStatusStore = writable<AIKeysStatus>({
  hasClaude: false,
  hasOpenAI: false
})

export const aiUsageStore = writable<AIProviderUsage[]>([])
export const aiAgentHooksStore = writable<AIAgentHooksSnapshot | null>(null)
export const aiAgentIntegrationsStore = writable<AIAgentIntegrationInfo[]>([])
export const devHubActiveTabStore = writable<'github' | 'ai'>('github')

let hooksListenerBound = false

function formatError(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message) return err.message
  if (typeof err === 'string' && err.trim()) return err
  return fallback
}

/**
 * Loads initial account, GitHub, and AI key states from the Go DPAPI vault.
 */
export async function initDevIntegrations(): Promise<void> {
  try {
    const [caps, google, github, aiKeys] = await Promise.all([
      typeof GetIntegrationCapabilities === 'function'
        ? GetIntegrationCapabilities()
        : Promise.resolve(null),
      typeof GetGoogleAccountStatus === 'function'
        ? GetGoogleAccountStatus()
        : Promise.resolve(null),
      typeof GetGitHubStatus === 'function'
        ? GetGitHubStatus()
        : Promise.resolve(null),
      typeof GetAIKeysStatus === 'function'
        ? GetAIKeysStatus()
        : Promise.resolve(null)
    ])
    if (caps) integrationCapabilitiesStore.set(caps)
    if (google) googleAccountStore.set(google)
    if (github) {
      githubStatusStore.set(github)
      if (github.connected) {
        void refreshGitHubDashboard(false)
      }
    }
    if (aiKeys) aiKeysStatusStore.set(aiKeys)
    void refreshAIUsage(false)
    initAIAgentHooksListener()
    void refreshAIAgentIntegrations()
  } catch {
    // Non-fatal in browser-only preview mode
  }
}

/**
 * Binds the global `ai-hooks-updated` listener once and seeds initial hook state.
 */
export function initAIAgentHooksListener(): void {
  void refreshAIAgentHooks()
  void refreshAIAgentIntegrations()
  if (hooksListenerBound) return
  hooksListenerBound = true
  try {
    Events.OnGlobal('ai-hooks-updated', (rawEv: unknown) => {
      const rawData = (rawEv as { data?: unknown })?.data ?? rawEv
      const snap = (
        Array.isArray(rawData) ? rawData[0] : rawData
      ) as AIAgentHooksSnapshot | undefined
      if (snap && Array.isArray(snap.sessions)) {
        aiAgentHooksStore.set(snap)
      }
    })
  } catch {
    // Non-fatal in browser-only preview mode
  }
}

export async function signInGoogleAccount(): Promise<{
  ok: boolean
  error?: string
}> {
  if (typeof SignInWithGoogle !== 'function') {
    return { ok: false, error: 'Google sign-in unavailable in preview mode' }
  }
  beginAuthSignIn()
  try {
    const status = await SignInWithGoogle()
    if (status) googleAccountStore.set(status)
    await refreshGoogleCalendarStatus()
    if (status?.connected && get(googleCalendarStatusStore).connected) {
      void syncGoogleCalendar()
    }
    return { ok: true }
  } catch (err) {
    return { ok: false, error: formatError(err, 'Google sign-in failed') }
  } finally {
    endAuthSignIn()
  }
}

export async function signOutGoogleAccount(): Promise<void> {
  if (typeof SignOutGoogle === 'function') {
    await SignOutGoogle()
  }
  const status =
    typeof GetGoogleAccountStatus === 'function'
      ? await GetGoogleAccountStatus()
      : null
  if (status) googleAccountStore.set(status)
  await refreshGoogleCalendarStatus()
}

export async function pushCloudBackup(selectedKeys?: string[]): Promise<{
  ok: boolean
  result?: CloudSyncResult
  error?: string
}> {
  try {
    const result = selectedKeys
      ? ((await Call.ByName(
          'Vinta/backend.App.PushCloudSyncSelected',
          selectedKeys
        )) as CloudSyncResult)
      : await PushCloudSync()
    const status = await GetGoogleAccountStatus()
    if (status) googleAccountStore.set(status)
    return { ok: true, result }
  } catch (err) {
    return { ok: false, error: formatError(err, 'Cloud backup failed') }
  }
}

let autoBackupInFlight = false
let autoBackupLastAttemptAt = 0
let autoBackupCheckedUtcDay = ''
const AUTO_BACKUP_RETRY_COOLDOWN_MS = 30 * 60 * 1000

function getUtcDayKey(unixMs: number): string {
  const d = new Date(unixMs)
  return `${d.getUTCFullYear()}-${d.getUTCMonth() + 1}-${d.getUTCDate()}`
}

function isUtcDayBeforeToday(unixSec: number): boolean {
  if (!unixSec) return true
  const last = new Date(unixSec * 1000)
  const now = new Date()
  return (
    last.getUTCFullYear() < now.getUTCFullYear() ||
    (last.getUTCFullYear() === now.getUTCFullYear() &&
      (last.getUTCMonth() < now.getUTCMonth() ||
        (last.getUTCMonth() === now.getUTCMonth() &&
          last.getUTCDate() < now.getUTCDate())))
  )
}

/**
 * Runs an upload-only cloud backup when Daily Auto Backup is enabled and either
 * the account has never been backed up or the last backup was on an earlier UTC day.
 */
export async function maybeRunAutoCloudBackup(
  forceFirstCheck = false
): Promise<void> {
  if (autoBackupInFlight) return
  if (!get(autoCloudBackupStore)) return
  const status = get(googleAccountStore)
  if (!status?.connected || !status?.cloudSyncReady) return
  const selected = get(cloudSyncCategoriesStore)
  if (!Array.isArray(selected) || selected.length === 0) return

  const nowMs = Date.now()
  const todayUtcKey = getUtcDayKey(nowMs)
  const lastSync = status.lastCloudSyncAt || 0
  if (!forceFirstCheck) {
    if (!isUtcDayBeforeToday(lastSync)) return
    if (autoBackupCheckedUtcDay === todayUtcKey) return
    if (nowMs - autoBackupLastAttemptAt < AUTO_BACKUP_RETRY_COOLDOWN_MS) return
  } else if (lastSync > 0 && !isUtcDayBeforeToday(lastSync)) {
    return
  }

  autoBackupInFlight = true
  autoBackupLastAttemptAt = nowMs
  try {
    const res = await pushCloudBackup(selected)
    if (res.ok && res.result?.message === 'ALREADY_UP_TO_DATE') {
      autoBackupCheckedUtcDay = todayUtcKey
    }
  } finally {
    autoBackupInFlight = false
  }
}

/**
 * Runs Daily Auto Cloud Backup after startup and re-checks on wake/focus across UTC day rollovers.
 */
export function initAutoCloudBackupScheduler(): () => void {
  const startupTimer = window.setTimeout(async () => {
    if (!get(autoCloudBackupStore)) return
    try {
      if (typeof GetGoogleAccountStatus === 'function') {
        const google = await GetGoogleAccountStatus()
        if (google) googleAccountStore.set(google)
      }
      await maybeRunAutoCloudBackup()
    } catch {
      // Non-fatal in preview or offline mode
    }
  }, 10000)

  const handleWakeCheck = () => {
    if (document.visibilityState === 'hidden') return
    void maybeRunAutoCloudBackup()
  }
  window.addEventListener('focus', handleWakeCheck)
  document.addEventListener('visibilitychange', handleWakeCheck)

  return () => {
    window.clearTimeout(startupTimer)
    window.removeEventListener('focus', handleWakeCheck)
    document.removeEventListener('visibilitychange', handleWakeCheck)
  }
}

export async function pullCloudBackup(
  selectedKeys?: string[],
  force = false
): Promise<{
  ok: boolean
  result?: CloudSyncResult
  error?: string
  versionMismatch?: { cloudVersion: string; localVersion: string }
}> {
  try {
    const method = force
      ? 'Vinta/backend.App.PullCloudSyncSelectedForce'
      : 'Vinta/backend.App.PullCloudSyncSelected'
    const result = selectedKeys
      ? ((await Call.ByName(method, selectedKeys)) as CloudSyncResult)
      : await PullCloudSync()
    const status = await GetGoogleAccountStatus()
    if (status) googleAccountStore.set(status)
    return { ok: true, result }
  } catch (err) {
    const msg = formatError(err, 'Cloud restore failed')
    const match = msg.match(/VERSION_MISMATCH:([^:]+):([^\s]+)/)
    if (match) {
      return {
        ok: false,
        versionMismatch: { cloudVersion: match[1], localVersion: match[2] }
      }
    }
    return { ok: false, error: msg }
  }
}

export async function deleteCloudBackup(): Promise<{
  ok: boolean
  error?: string
}> {
  try {
    await Call.ByName('Vinta/backend.App.DeleteCloudSync')
    const status = await GetGoogleAccountStatus()
    if (status) googleAccountStore.set(status)
    return { ok: true }
  } catch (err) {
    return { ok: false, error: formatError(err, 'Cloud backup delete failed') }
  }
}

export async function connectGitHubPAT(
  token: string
): Promise<{ ok: boolean; error?: string }> {
  if (typeof ConnectGitHubWithPAT !== 'function') {
    return { ok: false, error: 'GitHub integration unavailable' }
  }
  try {
    const status = await ConnectGitHubWithPAT(token)
    if (status) githubStatusStore.set(status)
    await refreshGitHubDashboard(true)
    return { ok: true }
  } catch (err) {
    return { ok: false, error: formatError(err, 'GitHub connection failed') }
  }
}

export interface GitHubAuthScopeOptions {
  includeNotifications?: boolean
  includePrivateRepos?: boolean
}

let githubAuthPinHeld = false

export async function startGitHubDeviceAuth(
  options: GitHubAuthScopeOptions = {}
): Promise<{
  ok: boolean
  info?: GitHubDeviceCodeInfo
  error?: string
}> {
  if (typeof StartGitHubDeviceFlow !== 'function') {
    return { ok: false, error: 'GitHub Device Flow unavailable' }
  }
  if (!githubAuthPinHeld) {
    githubAuthPinHeld = true
    beginAuthSignIn()
  }
  try {
    const info = await StartGitHubDeviceFlow(
      Boolean(options.includeNotifications),
      Boolean(options.includePrivateRepos)
    )
    return { ok: true, info }
  } catch (err) {
    if (githubAuthPinHeld) {
      githubAuthPinHeld = false
      endAuthSignIn()
    }
    return {
      ok: false,
      error: formatError(err, 'Could not start GitHub sign-in')
    }
  }
}

export async function completeGitHubDeviceAuth(
  deviceCode: string,
  interval: number
): Promise<{ ok: boolean; error?: string }> {
  if (typeof PollGitHubDeviceFlow !== 'function') {
    if (githubAuthPinHeld) {
      githubAuthPinHeld = false
      endAuthSignIn()
    }
    return { ok: false, error: 'GitHub Device Flow unavailable' }
  }
  try {
    const status = await PollGitHubDeviceFlow(deviceCode, interval)
    if (status) githubStatusStore.set(status)
    if (status?.connected) {
      await refreshGitHubDashboard(true)
    }
    return { ok: true }
  } catch (err) {
    return {
      ok: false,
      error: formatError(err, 'GitHub sign-in did not complete')
    }
  } finally {
    if (githubAuthPinHeld) {
      githubAuthPinHeld = false
      endAuthSignIn()
    }
  }
}

export async function cancelGitHubDeviceAuth(): Promise<void> {
  if (typeof CancelGitHubDeviceFlow === 'function') {
    await CancelGitHubDeviceFlow().catch(() => {})
  }
  if (githubAuthPinHeld) {
    githubAuthPinHeld = false
    endAuthSignIn()
  }
}

export async function disconnectGitHubAccount(): Promise<void> {
  if (typeof DisconnectGitHub === 'function') {
    await DisconnectGitHub()
  }
  githubDashboardStore.set(null)
  const status =
    typeof GetGitHubStatus === 'function' ? await GetGitHubStatus() : null
  if (status) githubStatusStore.set(status)
}

export async function refreshGitHubDashboard(
  forceRefresh = false
): Promise<void> {
  if (typeof GetGitHubDashboard !== 'function') return
  try {
    const dash = await GetGitHubDashboard(forceRefresh)
    if (dash) githubDashboardStore.set(dash)
  } catch {
    githubDashboardStore.update((prev) =>
      prev
        ? { ...prev, isStale: true, staleReason: prev.staleReason || 'offline' }
        : prev
    )
  }
}

export async function saveAIKey(
  provider: 'claude' | 'openai',
  apiKey: string
): Promise<{ ok: boolean; error?: string }> {
  if (typeof SaveAIProviderKey !== 'function') {
    return { ok: false, error: 'Credential vault unavailable' }
  }
  try {
    await SaveAIProviderKey(provider, apiKey)
    const keys = await GetAIKeysStatus()
    if (keys) aiKeysStatusStore.set(keys)
    await refreshAIUsage(true)
    return { ok: true }
  } catch (err) {
    return { ok: false, error: formatError(err, 'Failed to save API key') }
  }
}

export async function deleteAIKey(
  provider: 'claude' | 'openai'
): Promise<void> {
  if (typeof DeleteAIProviderKey === 'function') {
    await DeleteAIProviderKey(provider)
  }
  const keys =
    typeof GetAIKeysStatus === 'function' ? await GetAIKeysStatus() : null
  if (keys) aiKeysStatusStore.set(keys)
  await refreshAIUsage(true)
}

export async function refreshAIUsage(forceRefresh = false): Promise<void> {
  if (typeof GetAIUsageOverview !== 'function') return
  try {
    const list = await GetAIUsageOverview(forceRefresh)
    if (Array.isArray(list)) aiUsageStore.set(list)
  } catch {
    // ignore
  }
}

export async function refreshAIAgentHooks(): Promise<void> {
  if (typeof GetAIAgentHooks !== 'function') return
  try {
    const snap = await GetAIAgentHooks()
    if (snap) aiAgentHooksStore.set(snap)
  } catch {
    // ignore
  }
}

export async function clearAIAgentHooks(): Promise<void> {
  if (typeof ClearAIAgentHooks !== 'function') return
  try {
    const snap = await ClearAIAgentHooks()
    if (snap) aiAgentHooksStore.set(snap)
  } catch {
    // ignore
  }
}

export async function dismissAIAgentSession(sessionId: string): Promise<void> {
  if (!sessionId) return
  try {
    const snap = (await Call.ByName(
      'Vinta/backend.App.DismissAIAgentSession',
      sessionId
    )) as Parameters<typeof aiAgentHooksStore.set>[0] | null
    if (snap) aiAgentHooksStore.set(snap)
  } catch {
    // ignore
  }
}

export async function triggerTestAIAgentHook(
  eventName: string = 'Stop',
  agentName: string = 'Claude Code'
): Promise<void> {
  try {
    const snap = (await Call.ByName(
      'Vinta/backend.App.TriggerTestAIAgentHook',
      eventName,
      agentName
    )) as Parameters<typeof aiAgentHooksStore.set>[0] | null
    if (snap) aiAgentHooksStore.set(snap)
  } catch {
    // ignore
  }
}

export async function refreshAIAgentIntegrations(): Promise<void> {
  if (typeof GetAIAgentIntegrations !== 'function') return
  try {
    const list = await GetAIAgentIntegrations()
    if (Array.isArray(list)) aiAgentIntegrationsStore.set(list)
  } catch {
    // ignore
  }
}

export async function connectAIAgent(
  agentId: string
): Promise<{ ok: boolean; error?: string }> {
  if (typeof ConnectAIAgentHook !== 'function') {
    return { ok: false, error: 'Agent hook setup unavailable' }
  }
  try {
    const list = await ConnectAIAgentHook(agentId)
    if (Array.isArray(list)) aiAgentIntegrationsStore.set(list)
    return { ok: true }
  } catch (err) {
    return { ok: false, error: formatError(err, 'Failed to connect agent') }
  }
}

export async function disconnectAIAgent(
  agentId: string
): Promise<{ ok: boolean; error?: string }> {
  if (typeof DisconnectAIAgentHook !== 'function') {
    return { ok: false, error: 'Agent hook setup unavailable' }
  }
  try {
    const list = await DisconnectAIAgentHook(agentId)
    if (Array.isArray(list)) aiAgentIntegrationsStore.set(list)
    return { ok: true }
  } catch (err) {
    return { ok: false, error: formatError(err, 'Failed to disconnect agent') }
  }
}
