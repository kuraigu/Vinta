/**
 * @fileoverview Centralized page component mappings, IDs, lazy loaders, and visibility keys for App.svelte.
 */

import type { Component } from 'svelte'
import Bell from '~icons/fluent/alert-24-filled'
import Calculator from '~icons/fluent/calculator-24-filled'
import Eyedropper from '~icons/fluent/eyedropper-24-filled'
import Calendar from '~icons/fluent/calendar-24-filled'
import Camera from '~icons/fluent/camera-24-filled'
import Clipboard from '~icons/fluent/clipboard-24-filled'
import CloudSun from '~icons/fluent/weather-partly-cloudy-day-24-filled'
import FileText from '~icons/fluent/document-text-24-filled'
import FolderDown from '~icons/fluent/folder-24-filled'
import Gamepad2 from '~icons/fluent/games-24-filled'
import Globe from '~icons/fluent/globe-24-filled'
import GraduationCap from '~icons/fluent/hat-graduation-24-filled'
import KeyboardIcon from '~icons/fluent/keyboard-24-filled'
import ListChecks from '~icons/fluent/task-list-square-ltr-24-filled'
import Music from '~icons/fluent/music-note-1-24-filled'
import Settings from '~icons/fluent/settings-24-filled'
import SlidersHorizontal from '~icons/fluent/options-24-filled'
import Terminal from '~icons/fluent/code-24-filled'
import Timer from '~icons/fluent/timer-24-filled'
import ToggleRight from '~icons/fluent/toggle-right-24-filled'
import type { DockPinnedApps, IslandConfig, PageVisibility } from '../store'
import Notification, {
  config as notifConfig
} from '../components/Notification.svelte'
import HomePage, { config as homeConfig } from '../pages/HomePage.svelte'
import MediaPage, { config as mediaConfig } from '../pages/MediaPage.svelte'
import SettingsPage, {
  config as settingsConfig
} from '../pages/SettingsPage.svelte'
import TimerPage, { config as timerConfig } from '../pages/TimerPage.svelte'
import FileShelfPage, {
  config as fileShelfConfig
} from '../pages/FileShelfPage.svelte'
import WebAppPage, { config as webAppConfig } from '../pages/WebAppPage.svelte'
import DevHubPage, { config as devHubConfig } from '../pages/DevHubPage.svelte'
import GameModePage, {
  config as gameModeConfig
} from '../pages/GameModePage.svelte'
import {
  PAGE_ID_BY_COMPONENT,
  PAGE_MAPPINGS,
  PAGE_VISIBILITY_KEY_BY_COMPONENT,
  loadPageEntry,
  navigateToPageById,
  pageRegistryRevision,
  registerEagerPage,
  type PageEntry
} from './pageLoader'

export {
  PAGE_ID_BY_COMPONENT,
  PAGE_MAPPINGS,
  PAGE_VISIBILITY_KEY_BY_COMPONENT,
  loadPageEntry,
  navigateToPageById,
  pageRegistryRevision,
  type PageEntry
}

registerEagerPage('home', HomePage, homeConfig)
registerEagerPage('media', MediaPage, mediaConfig)
registerEagerPage('notifications', Notification, notifConfig)
registerEagerPage('settings', SettingsPage, settingsConfig)
registerEagerPage('timer', TimerPage, timerConfig)
registerEagerPage('fileshelf', FileShelfPage, fileShelfConfig)
registerEagerPage('webapps', WebAppPage, webAppConfig)
registerEagerPage('devhub', DevHubPage, devHubConfig)
registerEagerPage('gamemode', GameModePage, gameModeConfig)

export interface PageMeta {
  id: string
  page?: Component
  config?: IslandConfig
  labelKey: string
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  icon: any
  pinKey?: keyof DockPinnedApps
  visibilityKey?: keyof PageVisibility
  dockDynamic?: boolean
}

export const DYNAMIC_DOCK_PAGE_LIST: PageMeta[] = [
  {
    id: 'calendar',
    labelKey: 'dock.calendar',
    icon: Calendar,
    pinKey: 'calendar',
    visibilityKey: 'calendar',
    dockDynamic: true
  },
  {
    id: 'notes',
    labelKey: 'dock.notes',
    icon: FileText,
    pinKey: 'notes',
    visibilityKey: 'notes',
    dockDynamic: true
  },
  {
    id: 'calculator',
    labelKey: 'dock.calculator',
    icon: Calculator,
    pinKey: 'calculator',
    visibilityKey: 'calculator',
    dockDynamic: true
  },
  {
    id: 'colorpicker',
    labelKey: 'dock.colorpicker',
    icon: Eyedropper,
    dockDynamic: true
  },
  {
    id: 'timer',
    page: TimerPage,
    config: timerConfig,
    labelKey: 'dock.timer',
    icon: Timer,
    pinKey: 'timer',
    visibilityKey: 'timer',
    dockDynamic: true
  },
  {
    id: 'fileshelf',
    page: FileShelfPage,
    config: fileShelfConfig,
    labelKey: 'dock.file_shelf',
    icon: FolderDown,
    pinKey: 'fileshelf',
    visibilityKey: 'fileshelf',
    dockDynamic: true
  },
  {
    id: 'clipboard',
    labelKey: 'apps.clipboard_name',
    icon: Clipboard,
    pinKey: 'clipboard',
    visibilityKey: 'clipboard',
    dockDynamic: true
  },
  {
    id: 'capture',
    labelKey: 'apps.capture_name',
    icon: Camera,
    pinKey: 'capture',
    visibilityKey: 'capture',
    dockDynamic: true
  },
  {
    id: 'webapps',
    page: WebAppPage,
    config: webAppConfig,
    labelKey: 'dock.webapps',
    icon: Globe,
    pinKey: 'webapps',
    visibilityKey: 'webapps',
    dockDynamic: true
  },
  {
    id: 'weather',
    labelKey: 'apps.weather_name',
    icon: CloudSun,
    pinKey: 'weather',
    visibilityKey: 'weather',
    dockDynamic: true
  },
  {
    id: 'actioncenter',
    labelKey: 'apps.actioncenter_name',
    icon: ToggleRight,
    pinKey: 'actioncenter',
    visibilityKey: 'actioncenter',
    dockDynamic: true
  },
  {
    id: 'flashcards',
    labelKey: 'flashcards.title',
    icon: GraduationCap,
    pinKey: 'flashcards',
    visibilityKey: 'flashcards',
    dockDynamic: true
  },
  {
    id: 'habits',
    labelKey: 'habits.title',
    icon: ListChecks,
    pinKey: 'habits',
    visibilityKey: 'habits',
    dockDynamic: true
  },
  {
    id: 'devhub',
    page: DevHubPage,
    config: devHubConfig,
    labelKey: 'devhub.title',
    icon: Terminal,
    pinKey: 'devhub',
    visibilityKey: 'devhub',
    dockDynamic: true
  },
  {
    id: 'gamemode',
    page: GameModePage,
    config: gameModeConfig,
    labelKey: 'gamemode.title',
    icon: Gamepad2,
    pinKey: 'gamemode',
    visibilityKey: 'gamemode',
    dockDynamic: true
  },
  {
    id: 'audiomixer',
    labelKey: 'mixer.title',
    icon: SlidersHorizontal,
    pinKey: 'audiomixer',
    visibilityKey: 'audiomixer',
    dockDynamic: true
  },
  {
    id: 'keyboardsounds',
    labelKey: 'apps.keyboardsounds_name',
    icon: KeyboardIcon,
    pinKey: 'keyboardsounds',
    visibilityKey: 'keyboardsounds',
    dockDynamic: true
  }
]

const EXTRA_RESUME_PAGES: PageMeta[] = [
  {
    id: 'media',
    page: MediaPage,
    config: mediaConfig,
    labelKey: 'dock.now_playing',
    icon: Music,
    pinKey: 'media',
    visibilityKey: 'media'
  },
  {
    id: 'notifications',
    page: Notification,
    config: notifConfig,
    labelKey: 'dock.notifications',
    icon: Bell,
    visibilityKey: 'notifications'
  },
  {
    id: 'settings',
    page: SettingsPage,
    config: settingsConfig,
    labelKey: 'dock.settings',
    icon: Settings
  }
]

export const ALL_PINNABLE_DOCK_PAGES: PageMeta[] = [
  ...DYNAMIC_DOCK_PAGE_LIST,
  ...EXTRA_RESUME_PAGES.filter((p) => Boolean(p.pinKey))
]

export const PAGE_META_BY_ID = new Map<string, PageMeta>(
  [...DYNAMIC_DOCK_PAGE_LIST, ...EXTRA_RESUME_PAGES].map((meta) => [
    meta.id,
    meta
  ])
)
