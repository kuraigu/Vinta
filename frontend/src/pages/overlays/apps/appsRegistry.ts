/**
 * @fileoverview Built-in island app and quick-command registry for AppsOverlayPage.
 */

import {
  House,
  Bell,
  Camera,
  Music,
  Settings,
  Info,
  FileText,
  SlidersHorizontal,
  ToggleRight,
  Download,
  Calculator,
  Timer,
  Calendar as CalendarIcon,
  Clipboard,
  CloudSun,
  FolderDown,
  Activity,
  Megaphone,
  ScrollText,
  Terminal,
  Cpu,
  Shield,
  BellOff,
  Database,
  EyeOff,
  GraduationCap,
  ListChecks,
  Globe,
  Gamepad2,
  Flame,
  AppWindow,
  Gauge,
  AlarmClock
} from 'lucide-svelte'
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
import CalendarPage, {
  config as calendarConfig
} from '../../CalendarPage.svelte'
import WeatherPage, { config as weatherConfig } from '../../WeatherPage.svelte'
import FileShelfPage, {
  config as fileShelfConfig
} from '../../FileShelfPage.svelte'
import WebAppPage, { config as webAppConfig } from '../../WebAppPage.svelte'
import ActionCenterPage, {
  config as actionCenterConfig
} from '../../ActionCenterPage.svelte'
import PerformancePage, {
  config as performanceConfig
} from '../../PerformancePage.svelte'
import FlashcardsPage, {
  config as flashcardsConfig
} from '../../FlashcardsPage.svelte'
import HabitsPage, { config as habitsConfig } from '../../HabitsPage.svelte'
import GameModePage, {
  config as gameModeConfig
} from '../../GameModePage.svelte'
import AudioMixerPage, {
  config as audioMixerConfig
} from '../../AudioMixerPage.svelte'
import ClipboardPage, {
  config as clipboardConfig
} from '../../ClipboardPage.svelte'
import CapturePage, {
  config as captureConfig
} from '../../CapturePage.svelte'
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
      action: () => openWorkspace(CalendarPage, calendarConfig)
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
      id: 'performance',
      nameKey: 'apps.performance_name',
      descKey: 'apps.performance_desc',
      category: 'developer',
      icon: Activity,
      visibilityKey: 'performance',
      action: () => openWorkspace(PerformancePage, performanceConfig)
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
      action: () => openWorkspace(FlashcardsPage, flashcardsConfig)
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
      titleKey: 'apps.cmd_hide',
      descKey: 'apps.cmd_hide_desc',
      icon: EyeOff,
      action: () => {
        onClose()
        Events.Emit('vinta:hide-island')
      }
    }
  ]
}
