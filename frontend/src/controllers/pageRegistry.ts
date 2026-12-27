/**
 * @fileoverview Centralized page component mappings, IDs, and visibility keys for App.svelte.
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
import NotesPage, { config as notesConfig } from '../pages/NotesPage.svelte'
import SettingsPage, {
  config as settingsConfig
} from '../pages/SettingsPage.svelte'
import CalculatorPage, {
  config as calcConfig
} from '../pages/CalculatorPage.svelte'
import ColorPickerPage, {
  config as colorPickerConfig
} from '../pages/ColorPickerPage.svelte'
import TimerPage, { config as timerConfig } from '../pages/TimerPage.svelte'
import CalendarPage, {
  config as calendarConfig
} from '../pages/CalendarPage.svelte'
import WeatherPage, {
  config as weatherConfig
} from '../pages/WeatherPage.svelte'
import FileShelfPage, {
  config as fileShelfConfig
} from '../pages/FileShelfPage.svelte'
import ClipboardPage, {
  config as clipboardConfig
} from '../pages/ClipboardPage.svelte'
import CapturePage, {
  config as captureConfig
} from '../pages/CapturePage.svelte'
import ActionCenterPage, {
  config as actionCenterConfig
} from '../pages/ActionCenterPage.svelte'
import FlashcardsPage, {
  config as flashcardsConfig
} from '../pages/FlashcardsPage.svelte'
import HabitsPage, { config as habitsConfig } from '../pages/HabitsPage.svelte'
import WebAppPage, { config as webAppConfig } from '../pages/WebAppPage.svelte'
import DevHubPage, { config as devHubConfig } from '../pages/DevHubPage.svelte'
import GameModePage, {
  config as gameModeConfig
} from '../pages/GameModePage.svelte'
import AudioMixerPage, {
  config as audioMixerConfig
} from '../pages/AudioMixerPage.svelte'
import KeyboardSoundsPage, {
  config as keyboardSoundsConfig
} from '../pages/KeyboardSoundsPage.svelte'

export const PAGE_MAPPINGS: Record<
  string,
  { page: Component; config: IslandConfig }
> = {
  home: { page: HomePage, config: homeConfig },
  media: { page: MediaPage, config: mediaConfig },
  notifications: { page: Notification, config: notifConfig },
  notes: { page: NotesPage, config: notesConfig },
  settings: { page: SettingsPage, config: settingsConfig },
  calculator: { page: CalculatorPage, config: calcConfig },
  colorpicker: { page: ColorPickerPage, config: colorPickerConfig },
  timer: { page: TimerPage, config: timerConfig },
  calendar: { page: CalendarPage, config: calendarConfig },
  weather: { page: WeatherPage, config: weatherConfig },
  fileshelf: { page: FileShelfPage, config: fileShelfConfig },
  clipboard: { page: ClipboardPage, config: clipboardConfig },
  capture: { page: CapturePage, config: captureConfig },
  actioncenter: { page: ActionCenterPage, config: actionCenterConfig },
  flashcards: { page: FlashcardsPage, config: flashcardsConfig },
  habits: { page: HabitsPage, config: habitsConfig },
  webapps: { page: WebAppPage, config: webAppConfig },
  devhub: { page: DevHubPage, config: devHubConfig },
  gamemode: { page: GameModePage, config: gameModeConfig },
  audiomixer: { page: AudioMixerPage, config: audioMixerConfig },
  keyboardsounds: { page: KeyboardSoundsPage, config: keyboardSoundsConfig }
}

export const PAGE_ID_BY_COMPONENT = new Map<Component, string>([
  [HomePage, 'home'],
  [MediaPage, 'media'],
  [Notification, 'notifications'],
  [NotesPage, 'notes'],
  [SettingsPage, 'settings'],
  [CalculatorPage, 'calculator'],
  [ColorPickerPage, 'colorpicker'],
  [TimerPage, 'timer'],
  [CalendarPage, 'calendar'],
  [WeatherPage, 'weather'],
  [FileShelfPage, 'fileshelf'],
  [ClipboardPage, 'clipboard'],
  [CapturePage, 'capture'],
  [FlashcardsPage, 'flashcards'],
  [HabitsPage, 'habits'],
  [WebAppPage, 'webapps'],
  [ActionCenterPage, 'actioncenter'],
  [DevHubPage, 'devhub'],
  [GameModePage, 'gamemode'],
  [AudioMixerPage, 'audiomixer'],
  [KeyboardSoundsPage, 'keyboardsounds']
])

export const PAGE_VISIBILITY_KEY_BY_COMPONENT = new Map<
  Component,
  keyof PageVisibility
>([
  [MediaPage, 'media'],
  [Notification, 'notifications'],
  [NotesPage, 'notes'],
  [CalculatorPage, 'calculator'],
  [TimerPage, 'timer'],
  [CalendarPage, 'calendar'],
  [WeatherPage, 'weather'],
  [FileShelfPage, 'fileshelf'],
  [ClipboardPage, 'clipboard'],
  [CapturePage, 'capture'],
  [FlashcardsPage, 'flashcards'],
  [HabitsPage, 'habits'],
  [WebAppPage, 'webapps'],
  [ActionCenterPage, 'actioncenter'],
  [DevHubPage, 'devhub'],
  [GameModePage, 'gamemode'],
  [AudioMixerPage, 'audiomixer'],
  [KeyboardSoundsPage, 'keyboardsounds']
])

export interface PageMeta {
  id: string
  page: Component
  config: IslandConfig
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
    page: CalendarPage,
    config: calendarConfig,
    labelKey: 'dock.calendar',
    icon: Calendar,
    pinKey: 'calendar',
    visibilityKey: 'calendar',
    dockDynamic: true
  },
  {
    id: 'notes',
    page: NotesPage,
    config: notesConfig,
    labelKey: 'dock.notes',
    icon: FileText,
    pinKey: 'notes',
    visibilityKey: 'notes',
    dockDynamic: true
  },
  {
    id: 'calculator',
    page: CalculatorPage,
    config: calcConfig,
    labelKey: 'dock.calculator',
    icon: Calculator,
    pinKey: 'calculator',
    visibilityKey: 'calculator',
    dockDynamic: true
  },
  {
    id: 'colorpicker',
    page: ColorPickerPage,
    config: colorPickerConfig,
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
    page: ClipboardPage,
    config: clipboardConfig,
    labelKey: 'apps.clipboard_name',
    icon: Clipboard,
    pinKey: 'clipboard',
    visibilityKey: 'clipboard',
    dockDynamic: true
  },
  {
    id: 'capture',
    page: CapturePage,
    config: captureConfig,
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
    page: WeatherPage,
    config: weatherConfig,
    labelKey: 'apps.weather_name',
    icon: CloudSun,
    pinKey: 'weather',
    visibilityKey: 'weather',
    dockDynamic: true
  },
  {
    id: 'actioncenter',
    page: ActionCenterPage,
    config: actionCenterConfig,
    labelKey: 'apps.actioncenter_name',
    icon: ToggleRight,
    pinKey: 'actioncenter',
    visibilityKey: 'actioncenter',
    dockDynamic: true
  },
  {
    id: 'flashcards',
    page: FlashcardsPage,
    config: flashcardsConfig,
    labelKey: 'flashcards.title',
    icon: GraduationCap,
    pinKey: 'flashcards',
    visibilityKey: 'flashcards',
    dockDynamic: true
  },
  {
    id: 'habits',
    page: HabitsPage,
    config: habitsConfig,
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
    page: AudioMixerPage,
    config: audioMixerConfig,
    labelKey: 'mixer.title',
    icon: SlidersHorizontal,
    pinKey: 'audiomixer',
    visibilityKey: 'audiomixer',
    dockDynamic: true
  },
  {
    id: 'keyboardsounds',
    page: KeyboardSoundsPage,
    config: keyboardSoundsConfig,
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
