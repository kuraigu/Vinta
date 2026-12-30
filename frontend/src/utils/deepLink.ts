/**
 * @fileoverview Centralized deep-link router for Vinta workspaces, sub-tabs, and overlays.
 */

import { Events } from '$lib/events'
import DevHubPage, { config as devhubConfig } from '../pages/DevHubPage.svelte'
import MediaPage, { config as mediaConfig } from '../pages/MediaPage.svelte'
import SettingsPage, {
  config as settingsConfig
} from '../pages/SettingsPage.svelte'
import TimerPage, { config as timerConfig } from '../pages/TimerPage.svelte'
import { loadPageEntry } from '../controllers/pageRegistry'
import {
  audioMixerActiveTabStore,
  type AudioMixerTab
} from '../stores/audioMixer'
import { devHubActiveTabStore } from '../stores/devIntegrationsStore'
import {
  activeSettingsTabStore,
  appsOverlayTabStore,
  notificationsOverlayTabStore,
  setActiveTimerTab,
  type AppsOverlayTab,
  type IslandConfig,
  type NotificationsOverlayTab,
  type OverlayPageId
} from '../store'

export type DeepLinkTarget =
  | `settings:${string}`
  | `timer:${'focus' | 'timer' | 'stopwatch' | 'alarms'}`
  | `devhub:${'github' | 'ai'}`
  | `audiomixer:${AudioMixerTab}`
  | `notifications:${NotificationsOverlayTab}`
  | `apps:${AppsOverlayTab}`
  | 'media:mixer'

export interface DeepLinkContext {
  openWorkspace: (page: unknown, pageConfig: IslandConfig) => void
  openOverlay: (
    overlay: OverlayPageId,
    options?: {
      tab?: NotificationsOverlayTab
      appsTab?: AppsOverlayTab
    }
  ) => void
}

export interface SettingsDeepLinkEntry {
  id: string
  tab: string
  titleKey: string
  keywords: string
}

export const SETTINGS_DEEP_LINKS: SettingsDeepLinkEntry[] = [
  {
    id: 'settings-appearance',
    tab: 'appearance',
    titleKey: 'settings.tabs.appearance',
    keywords: 'theme dark light glass opacity glow colors'
  },
  {
    id: 'settings-accessibility',
    tab: 'accessibility',
    titleKey: 'settings.tabs.accessibility',
    keywords: 'scale zoom size animation motion colorblind contrast'
  },
  {
    id: 'settings-modules',
    tab: 'modules',
    titleKey: 'settings.tabs.modules',
    keywords: 'modules dock widgets home visibility enable'
  },
  {
    id: 'settings-behavior',
    tab: 'behavior',
    titleKey: 'settings.tabs.behavior',
    keywords: 'autohide fullscreen display drag position'
  },
  {
    id: 'settings-shortcuts',
    tab: 'shortcuts',
    titleKey: 'settings.tabs.shortcuts',
    keywords: 'hotkey shortcut keybind'
  },
  {
    id: 'settings-notifications',
    tab: 'notifications',
    titleKey: 'settings.tabs.notifications',
    keywords: 'notifications dnd sound chime satellite'
  },
  {
    id: 'settings-alarms',
    tab: 'alarms',
    titleKey: 'settings.tabs.alarms',
    keywords: 'alarm snooze volume ringtone auto stop'
  },
  {
    id: 'settings-clock',
    tab: 'clock',
    titleKey: 'settings.tabs.clock',
    keywords: 'clock time 12h 24h timezone'
  },
  {
    id: 'settings-weather',
    tab: 'weather',
    titleKey: 'settings.tabs.weather',
    keywords: 'weather location celsius fahrenheit'
  },
  {
    id: 'settings-media',
    tab: 'media',
    titleKey: 'settings.tabs.media',
    keywords: 'media music player lyrics offset'
  },
  {
    id: 'settings-gaming',
    tab: 'gaming',
    titleKey: 'settings.tabs.gaming',
    keywords: 'game mode fps low spec fullscreen borderless dnd'
  },
  {
    id: 'settings-capture',
    tab: 'capture',
    titleKey: 'settings.tabs.capture',
    keywords: 'capture screenshot recording screen region'
  },
  {
    id: 'settings-language',
    tab: 'language',
    titleKey: 'settings.tabs.language',
    keywords: 'language locale translation'
  },
  {
    id: 'settings-account',
    tab: 'account',
    titleKey: 'settings.tabs.account',
    keywords: 'account google github cloud sync'
  },
  {
    id: 'settings-developer',
    tab: 'developer',
    titleKey: 'settings.tabs.developer',
    keywords: 'developer github ai agent hooks claude codex cursor'
  },
  {
    id: 'settings-system',
    tab: 'system',
    titleKey: 'settings.tabs.system',
    keywords: 'startup cache backup export import reset'
  },
  {
    id: 'settings-updates',
    tab: 'updates',
    titleKey: 'settings.tabs.updates',
    keywords: 'updates release version check'
  },
  {
    id: 'settings-about',
    tab: 'about',
    titleKey: 'settings.tabs.about',
    keywords: 'about version license credits'
  }
]

/**
 * Navigates directly to a workspace sub-tab, overlay tab, or modal action.
 */
export function navigateToTarget(
  target: DeepLinkTarget,
  ctx: DeepLinkContext
): void {
  const [scope, rawSub] = target.split(':') as [string, string]

  if (scope === 'settings') {
    if (rawSub) {
      activeSettingsTabStore.set(rawSub)
    }
    ctx.openWorkspace(SettingsPage, settingsConfig)
    return
  }

  if (scope === 'timer') {
    setActiveTimerTab(rawSub as 'focus' | 'timer' | 'stopwatch' | 'alarms')
    ctx.openWorkspace(TimerPage, timerConfig)
    return
  }

  if (scope === 'devhub') {
    devHubActiveTabStore.set(rawSub as 'github' | 'ai')
    ctx.openWorkspace(DevHubPage, devhubConfig)
    return
  }

  if (scope === 'audiomixer') {
    const validTabs: AudioMixerTab[] = ['devices', 'apps', 'camera']
    const nextTab = validTabs.includes(rawSub as AudioMixerTab)
      ? (rawSub as AudioMixerTab)
      : 'devices'
    audioMixerActiveTabStore.set(nextTab)
    void loadPageEntry('audiomixer').then((entry) => {
      if (entry) ctx.openWorkspace(entry.page, entry.config)
    })
    return
  }

  if (scope === 'notifications') {
    const tab = (rawSub || 'notifications') as NotificationsOverlayTab
    notificationsOverlayTabStore.set(tab)
    ctx.openOverlay('notifications', { tab })
    return
  }

  if (scope === 'apps') {
    const appsTab = (rawSub || 'island') as AppsOverlayTab
    appsOverlayTabStore.set(appsTab)
    ctx.openOverlay('apps', { appsTab })
    return
  }

  if (target === 'media:mixer') {
    ctx.openWorkspace(MediaPage, mediaConfig)
    setTimeout(() => Events.Emit('vinta:open-audio-mixer'), 60)
  }
}
