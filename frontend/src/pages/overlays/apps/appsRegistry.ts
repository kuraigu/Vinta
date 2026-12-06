/**
 * @fileoverview Built-in island app and quick-command registry for AppsOverlayPage.
 */

import {
  House,
  Bell,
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
import TimerPage, { config as timerConfig } from '../../TimerPage.svelte'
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
import DevHubPage, { config as devhubConfig } from '../../DevHubPage.svelte'
import GameModePage, {
  config as gameModeConfig
} from '../../GameModePage.svelte'
import { devHubActiveTabStore } from '../../../stores/devIntegrationsStore'
import {
  activeSettingsTabStore,
  appsOverlayTabStore,
  notificationsOverlayTabStore,
  dndStore,
  privacyModeStore,
  setActiveTimerTab,
  type IslandConfig,
  type PageVisibility,
  type OverlayPageId,
  type NotificationsOverlayTab
} from '../../../store'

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

export interface AppItemDef {
  id: string
  nameKey: string
  descKey: string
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
    options?: { tab?: NotificationsOverlayTab }
  ) => void
  onClose: () => void
}

export function createBuiltInApps({
  openWorkspace,
  openOverlay
}: RegistryCallbacks): AppItemDef[] {
  return [
    {
      id: 'about',
      nameKey: 'apps.about_name',
      descKey: 'apps.about_desc',
      icon: Info,
      action: () => {
        activeSettingsTabStore.set('about')
        openWorkspace(SettingsPage, settingsConfig)
      }
    },
    {
      id: 'announcements',
      nameKey: 'apps.announcements_name',
      descKey: 'apps.announcements_desc',
      icon: Megaphone,
      action: () => openOverlay('notifications', { tab: 'announcements' })
    },
    {
      id: 'releasenotes',
      nameKey: 'apps.releasenotes_name',
      descKey: 'apps.releasenotes_desc',
      icon: ScrollText,
      action: () => openOverlay('notifications', { tab: 'releases' })
    },
    {
      id: 'actioncenter',
      nameKey: 'apps.actioncenter_name',
      descKey: 'apps.actioncenter_desc',
      icon: ToggleRight,
      visibilityKey: 'actioncenter',
      action: () => openWorkspace(ActionCenterPage, actionCenterConfig)
    },
    {
      id: 'ai-usage',
      nameKey: 'apps.ai_usage_name',
      descKey: 'apps.ai_usage_desc',
      icon: Cpu,
      visibilityKey: 'devhub',
      action: () => {
        devHubActiveTabStore.set('ai')
        openWorkspace(DevHubPage, devhubConfig)
      }
    },
    {
      id: 'calculator',
      nameKey: 'apps.calculator_name',
      descKey: 'apps.calculator_desc',
      icon: Calculator,
      visibilityKey: 'calculator',
      action: () => openWorkspace(CalculatorPage, calculatorConfig)
    },
    {
      id: 'desktop-apps',
      nameKey: 'apps.tab_desktop',
      descKey: 'apps.desktop_apps_desc',
      icon: AppWindow,
      action: () => appsOverlayTabStore.set('desktop')
    },
    {
      id: 'calendar',
      nameKey: 'apps.calendar_name',
      descKey: 'apps.calendar_desc',
      icon: CalendarIcon,
      visibilityKey: 'calendar',
      action: () => openWorkspace(CalendarPage, calendarConfig)
    },
    {
      id: 'fileshelf',
      nameKey: 'apps.fileshelf_name',
      descKey: 'apps.fileshelf_desc',
      icon: FolderDown,
      visibilityKey: 'fileshelf',
      action: () => openWorkspace(FileShelfPage, fileShelfConfig)
    },
    {
      id: 'gamemode',
      nameKey: 'apps.gamemode_name',
      descKey: 'apps.gamemode_desc',
      icon: Gamepad2,
      visibilityKey: 'gamemode',
      action: () => openWorkspace(GameModePage, gameModeConfig)
    },
    {
      id: 'webapps',
      nameKey: 'apps.webapps_name',
      descKey: 'apps.webapps_desc',
      icon: Globe,
      visibilityKey: 'webapps',
      action: () => openWorkspace(WebAppPage, webAppConfig)
    },
    {
      id: 'home',
      nameKey: 'apps.home_name',
      descKey: 'apps.home_desc',
      icon: House,
      action: () => openWorkspace(HomePage, homeConfig)
    },
    {
      id: 'media',
      nameKey: 'apps.media_name',
      descKey: 'apps.media_desc',
      icon: Music,
      visibilityKey: 'media',
      action: () => openWorkspace(MediaPage, mediaConfig)
    },
    {
      id: 'audio-mixer',
      nameKey: 'apps.audio_mixer_name',
      descKey: 'apps.audio_mixer_desc',
      icon: SlidersHorizontal,
      visibilityKey: 'media',
      action: () => {
        openWorkspace(MediaPage, mediaConfig)
        setTimeout(() => Events.Emit('vinta:open-audio-mixer'), 60)
      }
    },
    {
      id: 'notes',
      nameKey: 'apps.notes_name',
      descKey: 'apps.notes_desc',
      icon: FileText,
      visibilityKey: 'notes',
      action: () => openWorkspace(NotesPage, notesConfig)
    },
    {
      id: 'notifications',
      nameKey: 'apps.notifs_name',
      descKey: 'apps.notifs_desc',
      icon: Bell,
      badge: true,
      visibilityKey: 'notifications',
      action: () => {
        notificationsOverlayTabStore.set('notifications')
        openOverlay('notifications', { tab: 'notifications' })
      }
    },
    {
      id: 'performance',
      nameKey: 'apps.performance_name',
      descKey: 'apps.performance_desc',
      icon: Activity,
      visibilityKey: 'performance',
      action: () => openWorkspace(PerformancePage, performanceConfig)
    },
    {
      id: 'settings',
      nameKey: 'apps.settings_name',
      descKey: 'apps.settings_desc',
      icon: Settings,
      action: () => openWorkspace(SettingsPage, settingsConfig)
    },
    {
      id: 'timer',
      nameKey: 'apps.timer_name',
      descKey: 'apps.timer_desc',
      icon: Timer,
      visibilityKey: 'timer',
      action: () => {
        setActiveTimerTab('timer')
        openWorkspace(TimerPage, timerConfig)
      }
    },
    {
      id: 'pomodoro',
      nameKey: 'apps.pomodoro_name',
      descKey: 'apps.pomodoro_desc',
      icon: Flame,
      visibilityKey: 'timer',
      action: () => {
        setActiveTimerTab('focus')
        openWorkspace(TimerPage, timerConfig)
      }
    },
    {
      id: 'stopwatch',
      nameKey: 'apps.stopwatch_name',
      descKey: 'apps.stopwatch_desc',
      icon: Gauge,
      visibilityKey: 'timer',
      action: () => {
        setActiveTimerTab('stopwatch')
        openWorkspace(TimerPage, timerConfig)
      }
    },
    {
      id: 'alarms',
      nameKey: 'apps.alarms_name',
      descKey: 'apps.alarms_desc',
      icon: AlarmClock,
      visibilityKey: 'timer',
      action: () => {
        setActiveTimerTab('alarms')
        openWorkspace(TimerPage, timerConfig)
      }
    },
    {
      id: 'updates',
      nameKey: 'apps.updates_name',
      descKey: 'apps.updates_desc',
      icon: Download,
      action: () => {
        activeSettingsTabStore.set('updates')
        openWorkspace(SettingsPage, settingsConfig)
      }
    },
    {
      id: 'weather',
      nameKey: 'apps.weather_name',
      descKey: 'apps.weather_desc',
      icon: CloudSun,
      visibilityKey: 'weather',
      action: () => openWorkspace(WeatherPage, weatherConfig)
    },
    {
      id: 'flashcards',
      nameKey: 'flashcards.title',
      descKey: 'flashcards.desc',
      icon: GraduationCap,
      visibilityKey: 'flashcards',
      action: () => openWorkspace(FlashcardsPage, flashcardsConfig)
    },
    {
      id: 'habits',
      nameKey: 'habits.title',
      descKey: 'habits.desc',
      icon: ListChecks,
      visibilityKey: 'habits',
      action: () => openWorkspace(HabitsPage, habitsConfig)
    },
    {
      id: 'devhub',
      nameKey: 'devhub.title',
      descKey: 'devhub.desc',
      icon: Terminal,
      visibilityKey: 'devhub',
      action: () => {
        devHubActiveTabStore.set('github')
        openWorkspace(DevHubPage, devhubConfig)
      }
    }
  ]
}

export function createQuickCommands({
  openWorkspace,
  onClose
}: RegistryCallbacks): QuickCommandDef[] {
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
      action: () => {
        openWorkspace(MediaPage, mediaConfig)
        setTimeout(() => Events.Emit('vinta:open-audio-mixer'), 60)
      }
    },
    {
      id: 'backup',
      keywords: 'backup restore settings system',
      titleKey: 'apps.cmd_backup',
      descKey: 'apps.cmd_backup_desc',
      icon: Database,
      action: () => {
        activeSettingsTabStore.set('system')
        openWorkspace(SettingsPage, settingsConfig)
      }
    },
    {
      id: 'settings',
      keywords: 'settings preferences config',
      titleKey: 'apps.settings_name',
      descKey: 'apps.settings_desc',
      icon: Settings,
      action: () => openWorkspace(SettingsPage, settingsConfig)
    },
    {
      id: 'hide',
      keywords: 'hide collapse minimize island',
      titleKey: 'apps.cmd_hide',
      descKey: 'apps.cmd_hide_desc',
      icon: EyeOff,
      action: () => {
        onClose()
        Events.Emit('vinta:collapse-island')
      }
    }
  ]
}
