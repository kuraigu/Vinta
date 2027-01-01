/**
 * @fileoverview Single registry and dispatcher for all internal Vinta notifications.
 *
 * Keeps notification copy, deduplication rules, avatar resolution, and sound settings
 * in one place so internal alerts stay consistent under the unified `Vinta` sender.
 */

import { get } from 'svelte/store'
import { Events } from '$lib/events'
import appIcon from '@appicon'
import {
  commitNotifications,
  effectiveDndStore,
  gamingStateStore,
  lastNotifiedAnnouncementIdStore,
  lastNotifiedUpdateVersionStore,
  notifSoundStore,
  notifVolumeStore,
  notifSatelliteEnabledStore,
  pageVisibilityStore,
  activeOverlayStore,
  activePageIdStore,
  suppressExternalNotifications,
  t
} from '../store'
import { showSatelliteNotification } from '../stores/notificationSatellite'
import { playNotifChime } from './audioService'
import { getNativeAppIcon } from './iconService'

export interface VintaNotificationOptions {
  title: string
  message: string
  icon?: string
  playSound?: boolean
  emitNativeToast?: boolean
  canOpen?: boolean
  isUpdate?: boolean
  announcementId?: string
  dedupeKey?: string
}

/**
 * Pushes a Vinta alert to the notification feed, desktop toast bridge, and chime player.
 */
export function sendVintaNotification(options: VintaNotificationOptions): void {
  if (get(suppressExternalNotifications)) {
    return
  }
  const {
    title,
    message,
    playSound = true,
    emitNativeToast = true,
    canOpen,
    isUpdate,
    announcementId,
    dedupeKey
  } = options
  const icon = options.icon || appIcon
  const appName = 'Vinta'

  const newItem = {
    id: Date.now() + Math.floor(Math.random() * 1000),
    appName,
    title,
    message,
    icon,
    appLogo: appIcon,
    canOpen,
    isUpdate,
    announcementId,
    dedupeKey,
    timestamp: Date.now()
  }

  commitNotifications((items) => {
    const filtered = items.filter((item) => {
      if (dedupeKey && (item as { dedupeKey?: string }).dedupeKey) {
        return (item as { dedupeKey?: string }).dedupeKey !== dedupeKey
      }
      return !(
        item.title === title &&
        (item.appName === appName || item.appName.startsWith('Vinta'))
      )
    })
    return [newItem, ...filtered]
  })

  if (
    !get(effectiveDndStore) &&
    get(pageVisibilityStore).notifications &&
    get(notifSatelliteEnabledStore) &&
    get(activeOverlayStore) !== 'notifications' &&
    get(activePageIdStore) !== 'notifications'
  ) {
    showSatelliteNotification(newItem)
  }

  if (emitNativeToast) {
    try {
      Events.Emit('send-native-notification', { title, message })
    } catch {
      // Ignore native notification event failure
    }
  }

  if (playSound && get(notifSoundStore) && !get(effectiveDndStore)) {
    try {
      playNotifChime(get(notifVolumeStore))
    } catch {
      // Ignore audio playback failure
    }
  }
}

/**
 * Sends an auto-hide notice and attaches the foreground app's cached icon as the avatar.
 */
async function resolveAppAvatarIcon(params: {
  exePath?: string
  exeName?: string
  appName?: string
}): Promise<string> {
  const candidates = [params.exePath, params.exeName, params.appName]
  for (const raw of candidates) {
    const candidate = raw?.trim()
    if (!candidate) continue
    try {
      const uri = await getNativeAppIcon(candidate)
      if (uri) return uri
    } catch {
      // Try next fallback candidate
    }
  }
  return ''
}

export async function notifyAutoHidden(params: {
  appName?: string
  exeName?: string
  exePath?: string
  reason?: string
}): Promise<void> {
  const appName = params.appName?.trim() || ''
  const reason = params.reason || ''

  let message = appName
    ? `Hid Vinta while ${appName} is in exclusive fullscreen. Switch it to borderless fullscreen if you want Vinta to stay visible.`
    : 'Hid Vinta for exclusive fullscreen. Switch the app to borderless fullscreen if you want Vinta to stay visible.'

  if (reason === 'presentation_mode') {
    message = appName
      ? `Hid Vinta while ${appName} is in presentation mode.`
      : 'Hid Vinta while presentation mode is active.'
  } else if (
    reason === 'unsupported_app' ||
    reason === 'fullscreen_busy'
  ) {
    message = appName
      ? `Hid Vinta because ${appName} doesn't support overlays.`
      : "Hid Vinta because the active app doesn't support overlays."
  } else if (reason === 'borderless_fullscreen') {
    message = appName
      ? `Hid Vinta while ${appName} is in borderless fullscreen. You can change this in Settings > Behavior.`
      : 'Hid Vinta while borderless fullscreen is active. You can change this in Settings > Behavior.'
  }

  const avatarIcon = await resolveAppAvatarIcon({
    exePath: params.exePath,
    exeName: params.exeName,
    appName
  })

  sendVintaNotification({
    title: 'Auto-Hidden',
    message,
    icon: avatarIcon || 'vinta-icon:autohide',
    dedupeKey: `auto-hide:${appName || 'Vinta'}`,
    playSound: false
  })
}

/**
 * Sends a notice when Vinta relocates to another monitor to avoid fullscreen conflicts.
 */
export async function notifyDisplayRelocated(params: {
  targetName: string
  appName?: string
  exeName?: string
  exePath?: string
  reason?: string
}): Promise<void> {
  const targetName = params.targetName || 'Secondary Display'
  const appName = params.appName?.trim() || ''
  const reason = params.reason || ''

  let message = appName
    ? `Moved to ${targetName} to stay clear of ${appName}.`
    : `Moved to ${targetName} to stay clear of fullscreen.`

  if (
    reason === 'unsupported_app' ||
    reason === 'fullscreen_busy'
  ) {
    message = appName
      ? `Moved to ${targetName} because ${appName} doesn't support overlays.`
      : `Moved to ${targetName} because the active app doesn't support overlays.`
  } else if (reason === 'borderless_fullscreen') {
    message = appName
      ? `Moved to ${targetName} while ${appName} is in borderless fullscreen.`
      : `Moved to ${targetName} while borderless fullscreen is active.`
  } else if (reason === 'exclusive_fullscreen') {
    message = appName
      ? `Moved to ${targetName} while ${appName} is in exclusive fullscreen.`
      : `Moved to ${targetName} while exclusive fullscreen is active.`
  } else if (reason === 'presentation_mode') {
    message = appName
      ? `Moved to ${targetName} while ${appName} is in presentation mode.`
      : `Moved to ${targetName} while presentation mode is active.`
  }

  const avatarIcon = await resolveAppAvatarIcon({
    exePath: params.exePath,
    exeName: params.exeName,
    appName
  })

  sendVintaNotification({
    title: `Moved to ${targetName}`,
    message,
    icon: avatarIcon || 'vinta-icon:display',
    dedupeKey: 'display-relocate'
  })
}

/**
 * Sends a one-shot in-app alert when a newer Vinta release is ready to install.
 * Respects DND and Game Mode, and remembers the last notified version to avoid nagging.
 */
export function notifyUpdateAvailable(latestVersion: string): void {
  const version = latestVersion.trim()
  if (!version) return
  if (get(lastNotifiedUpdateVersionStore) === version) return
  if (get(effectiveDndStore) || get(gamingStateStore)?.active) return

  lastNotifiedUpdateVersionStore.set(version)
  sendVintaNotification({
    title: t('update_alerts.available_title', { version }),
    message: t('update_alerts.available_body'),
    icon: 'vinta-icon:update',
    canOpen: true,
    isUpdate: true,
    playSound: false,
    emitNativeToast: false,
    dedupeKey: 'vinta-update-available'
  })
}

/**
 * Sends an in-app notice right after Vinta finishes updating to a new version.
 */
export function notifyPostUpdateInstalled(newVersion: string): void {
  sendVintaNotification({
    title: t('update_alerts.installed_title', { version: newVersion }),
    message: t('update_alerts.installed_body'),
    icon: 'vinta-icon:updated',
    canOpen: true,
    isUpdate: true,
    playSound: false,
    emitNativeToast: false,
    dedupeKey: 'vinta-post-update'
  })
}

/**
 * Sends a calendar reminder alert under the unified Vinta sender.
 */
export function notifyCalendarEvent(params: {
  title?: string
  message: string
  meetingUrl?: string
}): void {
  const fullMessage = params.meetingUrl
    ? `${params.message} • Join: ${params.meetingUrl}`
    : params.message
  sendVintaNotification({
    title: params.title?.trim() || 'Calendar Event',
    message: fullMessage,
    icon: 'vinta-icon:calendar',
    canOpen: Boolean(params.meetingUrl)
  })
}

/**
 * Sends a timer, alarm, or reminder alert under the unified Vinta sender.
 */
export function notifyTimerAlert(title: string, message: string): void {
  sendVintaNotification({ title, message, icon: 'vinta-icon:timer' })
}

/**
 * Sends a one-shot in-app alert when a new unread developer announcement is fetched.
 * Respects DND and Game Mode, and remembers the last notified announcement ID.
 */
function summarizeAnnouncementBody(body?: string): string {
  if (!body) return ''
  const plain = body
    .replace(/!\[[^\]]*\]\([^)]*\)/g, '')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/<[^>]+>/g, ' ')
    .replace(/[#>*_`~]+/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  if (plain.length <= 140) return plain
  return `${plain.slice(0, 137).trimEnd()}...`
}

export function notifyNewAnnouncement(item: {
  id: string
  title: string
  body?: string
}): void {
  const id = item.id.trim()
  const title = item.title.trim()
  if (!id || !title) return
  if (get(lastNotifiedAnnouncementIdStore) === id) return
  if (get(effectiveDndStore) || get(gamingStateStore)?.active) return

  lastNotifiedAnnouncementIdStore.set(id)
  const preview =
    summarizeAnnouncementBody(item.body) ||
    t('announcements.notif_body_fallback')
  sendVintaNotification({
    title: t('announcements.notif_title', { title }),
    message: preview,
    icon: 'vinta-icon:announcement',
    canOpen: true,
    announcementId: id,
    playSound: false,
    emitNativeToast: false,
    dedupeKey: `vinta-announcement-${id}`
  })
}

/**
 * Sends a memory cleaned alert under the unified Vinta sender.
 */
export function notifyMemoryCleaned(message: string): void {
  sendVintaNotification({
    title: t('gamemode.mem_clean_done'),
    message,
    icon: 'vinta-icon:memory',
    playSound: false,
    emitNativeToast: false,
    dedupeKey: 'vinta-mem-clean'
  })
}
