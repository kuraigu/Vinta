/**
 * @fileoverview Built-in island app and quick-command registry for AppsOverlayPage.
 */

import House from '~icons/fluent/home-24-filled'
import Bell from '~icons/fluent/alert-24-filled'
import Camera from '~icons/fluent/camera-24-filled'
import Music from '~icons/fluent/music-note-1-24-filled'
import Settings from '~icons/fluent/settings-24-filled'
import Info from '~icons/fluent/info-24-filled'
import FileText from '~icons/fluent/document-text-24-filled'
import SlidersHorizontal from '~icons/fluent/options-24-filled'
import ToggleRight from '~icons/fluent/toggle-right-24-filled'
import Download from '~icons/fluent/arrow-download-24-filled'
import Calculator from '~icons/fluent/calculator-24-filled'
import Eyedropper from '~icons/fluent/eyedropper-24-filled'
import Timer from '~icons/fluent/timer-24-filled'
import CalendarIcon from '~icons/fluent/calendar-24-filled'
import Clipboard from '~icons/fluent/clipboard-24-filled'
import CloudSun from '~icons/fluent/weather-partly-cloudy-day-24-filled'
import FolderDown from '~icons/fluent/folder-24-filled'
import Megaphone from '~icons/fluent/megaphone-24-filled'
import ScrollText from '~icons/fluent/news-24-filled'
import Terminal from '~icons/fluent/code-24-filled'
import Cpu from '~icons/fluent/developer-board-24-filled'
import Shield from '~icons/fluent/shield-24-filled'
import BellOff from '~icons/fluent/alert-off-24-filled'
import Database from '~icons/fluent/database-24-filled'
import EyeOff from '~icons/fluent/eye-off-24-filled'
import GraduationCap from '~icons/fluent/hat-graduation-24-filled'
import ListChecks from '~icons/fluent/task-list-square-ltr-24-filled'
import Globe from '~icons/fluent/globe-24-filled'
import Gamepad2 from '~icons/fluent/games-24-filled'
import KeyboardIcon from '~icons/fluent/keyboard-24-filled'
import Flame from '~icons/fluent/fire-24-filled'
import AppWindow from '~icons/fluent/window-apps-24-filled'
import Gauge from '~icons/fluent/top-speed-24-filled'
import AlarmClock from '~icons/fluent/clock-alarm-24-filled'
import { Events } from '$lib/events'
import HomePage, { config as homeConfig } from '../../HomePage.svelte'
import MediaPage, { config as mediaConfig } from '../../MediaPage.svelte'
import SettingsPage, {
  config as settingsConfig
} from '../../SettingsPage.svelte'
import NotesPage, { config as notesConfig } from '../../NotesPage.svelte'
import CalculatorPage, {
  config as calculatorConfig
} from '../../CalculatorPage.svelte'
import ColorPickerPage, {
  config as colorPickerConfig
} from '../../ColorPickerPage.svelte'
import WeatherPage, { config as weatherConfig } from '../../WeatherPage.svelte'
import FileShelfPage, {
  config as fileShelfConfig
} from '../../FileShelfPage.svelte'
import WebAppPage, { config as webAppConfig } from '../../WebAppPage.svelte'
import ActionCenterPage, {
  config as actionCenterConfig
} from '../../ActionCenterPage.svelte'
import HabitsPage, { config as habitsConfig } from '../../HabitsPage.svelte'
import GameModePage, {
  config as gameModeConfig
} from '../../GameModePage.svelte'
import ClipboardPage, {
  config as clipboardConfig
} from '../../ClipboardPage.svelte'
import CapturePage, {
  config as captureConfig
} from '../../CapturePage.svelte'
import KeyboardSoundsPage, {
  config as keyboardSoundsConfig
} from '../../KeyboardSoundsPage.svelte'
import {
  appsOverlayTabStore,
  dndStore,
  privacyModeStore,
  type AppsOverlayTab,
  type IslandConfig,
  type PageVisibility,
  type OverlayPageId,
  type NotificationsOverlayTab
} from '../../../store'
import { navigateToPageById } from '../../../controllers/pageLoader'
import { navigateToTarget } from '../../../utils/deepLink'

export interface DesktopAppItem {
  id: string
  name: string
  target: string
  appId: string
  sourceApp: string
  kind: string
}

export interface QuickCommandDef {
  id: string
  keywords: string
  titleKey: string
  descKey: string
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  icon: any
  action: () => void
}

export type AppCategory = 'productivity' | 'media' | 'developer' | 'system'

export interface AppItemDef {
  id: string
  nameKey: string
  descKey: string
  category: AppCategory
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  icon: any
  badge?: boolean
  visibilityKey?: keyof PageVisibility
  action: () => void
}

export interface RegistryCallbacks {
  openWorkspace: (page: unknown, pageConfig: IslandConfig) => void
  openOverlay: (
    overlay: OverlayPageId,
    options?: {
      tab?: NotificationsOverlayTab
      appsTab?: AppsOverlayTab
    }
  ) => void
  onClose: () => void
}

export function createBuiltInApps({
  openWorkspace,
  openOverlay
}: RegistryCallbacks): AppItemDef[] {
  const ctx = { openWorkspace, openOverlay }
  return [
    {
      id: 'about',
      nameKey: 'apps.about_name',
      descKey: 'apps.about_desc',
      category: 'system',
      icon: Info,
      action: () => navigateToTarget('settings:about', ctx)
    },
    {
      id: 'announcements',
      nameKey: 'apps.announcements_name',
      descKey: 'apps.announcements_desc',
      category: 'system',
      icon: Megaphone,
      action: () => navigateToTarget('notifications:announcements', ctx)
    },
    {
      id: 'releasenotes',
      nameKey: 'apps.releasenotes_name',
      descKey: 'apps.releasenotes_desc',
      category: 'system',
      icon: ScrollText,
      action: () => navigateToTarget('notifications:releases', ctx)
    },
    {
      id: 'actioncenter',
      nameKey: 'apps.actioncenter_name',
      descKey: 'apps.actioncenter_desc',
      category: 'system',
      icon: ToggleRight,
      visibilityKey: 'actioncenter',
      action: () => openWorkspace(ActionCenterPage, actionCenterConfig)
    },
    {
      id: 'ai-usage',
      nameKey: 'apps.ai_usage_name',
      descKey: 'apps.ai_usage_desc',
      category: 'developer',
      icon: Cpu,
      visibilityKey: 'devhub',
      action: () => navigateToTarget('devhub:ai', ctx)
    },
    {
      id: 'calculator',
      nameKey: 'apps.calculator_name',
      descKey: 'apps.calculator_desc',
      category: 'productivity',
      icon: Calculator,
      visibilityKey: 'calculator',
      action: () => openWorkspace(CalculatorPage, calculatorConfig)
    },
    {
      id: 'colorpicker',
      nameKey: 'apps.colorpicker_name',
      descKey: 'apps.colorpicker_desc',
      category: 'productivity',
      icon: Eyedropper,
      action: () => openWorkspace(ColorPickerPage, colorPickerConfig)
    },
    {
      id: 'desktop-apps',
      nameKey: 'apps.tab_desktop',
      descKey: 'apps.desktop_apps_desc',
      category: 'system',
      icon: AppWindow,
      action: () => appsOverlayTabStore.set('desktop')
    },
    {
      id: 'calendar',
      nameKey: 'apps.calendar_name',
      descKey: 'apps.calendar_desc',
      category: 'productivity',
      icon: CalendarIcon,
      visibilityKey: 'calendar',
      action: () =>
        navigateToPageById('calendar', (page, config) =>
          openWorkspace(page, config)
        )
    },
    {
      id: 'fileshelf',
      nameKey: 'apps.fileshelf_name',
      descKey: 'apps.fileshelf_desc',
      category: 'productivity',
      icon: FolderDown,
      visibilityKey: 'fileshelf',
      action: () => openWorkspace(FileShelfPage, fileShelfConfig)
    },
    {
      id: 'clipboard',
      nameKey: 'apps.clipboard_name',
      descKey: 'apps.clipboard_desc',
      category: 'productivity',
      icon: Clipboard,
      visibilityKey: 'clipboard',
      action: () => openWorkspace(ClipboardPage, clipboardConfig)
    },
    {
      id: 'capture',
      nameKey: 'apps.capture_name',
      descKey: 'apps.capture_desc',
      category: 'productivity',
      icon: Camera,
      visibilityKey: 'capture',
      action: () => openWorkspace(CapturePage, captureConfig)
    },
    {
      id: 'gamemode',
      nameKey: 'apps.gamemode_name',
      descKey: 'apps.gamemode_desc',
      category: 'system',
      icon: Gamepad2,
      visibilityKey: 'gamemode',
      action: () => openWorkspace(GameModePage, gameModeConfig)
    },
    {
      id: 'webapps',
      nameKey: 'apps.webapps_name',
      descKey: 'apps.webapps_desc',
      category: 'productivity',
      icon: Globe,
      visibilityKey: 'webapps',
      action: () => openWorkspace(WebAppPage, webAppConfig)
    },
    {
      id: 'home',
      nameKey: 'apps.home_name',
      descKey: 'apps.home_desc',
      category: 'system',
      icon: House,
      action: () => openWorkspace(HomePage, homeConfig)
    },
    {
      id: 'media',
      nameKey: 'apps.media_name',
      descKey: 'apps.media_desc',
      category: 'media',
      icon: Music,
      visibilityKey: 'media',
      action: () => openWorkspace(MediaPage, mediaConfig)
    },
    {
      id: 'audio-mixer',
      nameKey: 'apps.audio_mixer_name',
      descKey: 'apps.audio_mixer_desc',
      category: 'media',
      icon: SlidersHorizontal,
      visibilityKey: 'audiomixer',
      action: () => navigateToTarget('audiomixer:devices', ctx)
    },
    {
      id: 'camera-check',
      nameKey: 'apps.camera_check_name',
      descKey: 'apps.camera_check_desc',
      category: 'media',
      icon: Camera,
      visibilityKey: 'audiomixer',
      action: () => navigateToTarget('audiomixer:camera', ctx)
    },
    {
      id: 'keyboardsounds',
      nameKey: 'apps.keyboardsounds_name',
      descKey: 'apps.keyboardsounds_desc',
      category: 'media',
      icon: KeyboardIcon,
      visibilityKey: 'keyboardsounds',
      action: () => openWorkspace(KeyboardSoundsPage, keyboardSoundsConfig)
    },
    {
      id: 'notes',
      nameKey: 'apps.notes_name',
      descKey: 'apps.notes_desc',
      category: 'productivity',
      icon: FileText,
      visibilityKey: 'notes',
      action: () => openWorkspace(NotesPage, notesConfig)
    },
    {
      id: 'notifications',
      nameKey: 'apps.notifs_name',
      descKey: 'apps.notifs_desc',
      category: 'system',
      icon: Bell,
      badge: true,
      visibilityKey: 'notifications',
      action: () => navigateToTarget('notifications:notifications', ctx)
    },
    {
      id: 'settings',
      nameKey: 'apps.settings_name',
      descKey: 'apps.settings_desc',
      category: 'system',
      icon: Settings,
      action: () => openWorkspace(SettingsPage, settingsConfig)
    },
    {
      id: 'timer',
      nameKey: 'apps.timer_name',
      descKey: 'apps.timer_desc',
      category: 'productivity',
      icon: Timer,
      visibilityKey: 'timer',
      action: () => navigateToTarget('timer:timer', ctx)
    },
    {
      id: 'pomodoro',
      nameKey: 'apps.pomodoro_name',
      descKey: 'apps.pomodoro_desc',
      category: 'productivity',
      icon: Flame,
      visibilityKey: 'timer',
      action: () => navigateToTarget('timer:focus', ctx)
    },
    {
      id: 'stopwatch',
      nameKey: 'apps.stopwatch_name',
      descKey: 'apps.stopwatch_desc',
      category: 'productivity',
      icon: Gauge,
      visibilityKey: 'timer',
      action: () => navigateToTarget('timer:stopwatch', ctx)
    },
    {
      id: 'alarms',
      nameKey: 'apps.alarms_name',
      descKey: 'apps.alarms_desc',
      category: 'productivity',
      icon: AlarmClock,
      visibilityKey: 'timer',
      action: () => navigateToTarget('timer:alarms', ctx)
    },
    {
      id: 'updates',
      nameKey: 'apps.updates_name',
      descKey: 'apps.updates_desc',
      category: 'system',
      icon: Download,
      action: () => navigateToTarget('settings:updates', ctx)
    },
    {
      id: 'weather',
      nameKey: 'apps.weather_name',
      descKey: 'apps.weather_desc',
      category: 'media',
      icon: CloudSun,
      visibilityKey: 'weather',
      action: () => openWorkspace(WeatherPage, weatherConfig)
    },
    {
      id: 'flashcards',
      nameKey: 'flashcards.title',
      descKey: 'flashcards.desc',
      category: 'productivity',
      icon: GraduationCap,
      visibilityKey: 'flashcards',
      action: () =>
        navigateToPageById('flashcards', (page, config) =>
          openWorkspace(page, config)
        )
    },
    {
      id: 'habits',
      nameKey: 'habits.title',
      descKey: 'habits.desc',
      category: 'productivity',
      icon: ListChecks,
      visibilityKey: 'habits',
      action: () => openWorkspace(HabitsPage, habitsConfig)
    },
    {
      id: 'devhub',
      nameKey: 'devhub.title',
      descKey: 'devhub.desc',
      category: 'developer',
      icon: Terminal,
      visibilityKey: 'devhub',
      action: () => navigateToTarget('devhub:github', ctx)
    }
  ]
}

export function createQuickCommands({
  openWorkspace,
  openOverlay,
  onClose
}: RegistryCallbacks): QuickCommandDef[] {
  const ctx = { openWorkspace, openOverlay }
  return [
    {
      id: 'dnd',
      keywords: 'dnd do not disturb mute notifications',
      titleKey: 'apps.cmd_dnd',
      descKey: 'apps.cmd_dnd_desc',
      icon: BellOff,
      action: () => {
        dndStore.update((v) => !v)
        onClose()
      }
    },
    {
      id: 'privacy',
      keywords: 'privacy mode screen share hide',
      titleKey: 'apps.cmd_privacy',
      descKey: 'apps.cmd_privacy_desc',
      icon: Shield,
      action: () => {
        privacyModeStore.update((v) => !v)
        onClose()
      }
    },
    {
      id: 'mixer',
      keywords: 'mixer audio volume soundscapes',
      titleKey: 'apps.audio_mixer_name',
      descKey: 'apps.audio_mixer_desc',
      icon: SlidersHorizontal,
      action: () => navigateToTarget('media:mixer', ctx)
    },
    {
      id: 'backup',
      keywords: 'backup restore settings system',
      titleKey: 'apps.cmd_backup',
      descKey: 'apps.cmd_backup_desc',
      icon: Database,
      action: () => navigateToTarget('settings:system', ctx)
    },
    {
      id: 'hide',
      keywords: 'hide collapse minimize island',
      titleKey: 'common.hide_island',
      descKey: 'apps.cmd_hide_desc',
      icon: EyeOff,
      action: () => {
        onClose()
        Events.Emit('vinta:hide-island')
      }
    }
  ]
}
