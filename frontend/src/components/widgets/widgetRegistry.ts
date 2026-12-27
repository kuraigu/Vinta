/**
 * @fileoverview Decoupled Home multi-widget registry.
 *
 * Maps independent widget IDs to their display surface, gallery category,
 * visibility storage keys, size capabilities, and optional owning page.
 * Widgets stay toggleable and visible on Home even when their owning page
 * is hidden from the Dock or Apps launcher.
 */

import Clock from '~icons/fluent/clock-20-filled'
import BatteryCharging from '~icons/fluent/battery-charge-20-filled'
import Wifi from '~icons/fluent/wifi-1-20-filled'
import CloudSun from '~icons/fluent/weather-partly-cloudy-day-20-filled'
import Compass from '~icons/fluent/compass-northwest-20-filled'
import Calendar from '~icons/fluent/calendar-20-filled'
import ToggleRight from '~icons/fluent/toggle-right-20-filled'
import GraduationCap from '~icons/fluent/hat-graduation-20-filled'
import ListChecks from '~icons/fluent/task-list-square-ltr-20-filled'
import FileText from '~icons/fluent/document-text-20-filled'
import ClipboardList from '~icons/fluent/clipboard-20-filled'
import Timer from '~icons/fluent/timer-20-filled'
import FolderInput from '~icons/fluent/folder-20-filled'
import NotebookPen from '~icons/fluent/note-edit-20-filled'
import Music from '~icons/fluent/music-note-1-20-filled'
import Sliders from '~icons/fluent/options-20-filled'
import Activity from '~icons/fluent/pulse-20-filled'
import Gauge from '~icons/fluent/top-speed-20-filled'
import Terminal from '~icons/fluent/code-20-filled'
import type {
  HomeLayoutPreset,
  HomeWidgetsVisibility,
  PageVisibility,
  WidgetSizePreset
} from '../../stores/settings/types'

export type WidgetSurface = 'minimal' | 'header' | 'grid'

export type WidgetCategory =
  | 'minimal'
  | 'essentials'
  | 'productivity'
  | 'media'
  | 'gaming_dev'

export interface WidgetDefinition {
  id: string
  surface: WidgetSurface
  category: WidgetCategory
  visibilityKey: keyof HomeWidgetsVisibility | 'brief'
  defaultVisible: boolean
  supportedSizes: WidgetSizePreset[]
  supportsFullWidthInDense?: boolean
  defaultSize: WidgetSizePreset
  labelKey: string
  descKey: string
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  icon: any
  ownerPage?: keyof PageVisibility
}

export const WIDGET_CATEGORIES: ReadonlyArray<{
  id: WidgetCategory
  labelKey: string
}> = [
  { id: 'minimal', labelKey: 'home.gallery_cat_minimal' },
  { id: 'essentials', labelKey: 'home.gallery_cat_essentials' },
  { id: 'productivity', labelKey: 'home.gallery_cat_productivity' },
  { id: 'media', labelKey: 'home.gallery_cat_media' },
  { id: 'gaming_dev', labelKey: 'home.gallery_cat_gaming_dev' }
]

export const HOME_WIDGET_REGISTRY: ReadonlyArray<WidgetDefinition> = [
  // Minimal Bar
  {
    id: 'clock',
    surface: 'minimal',
    category: 'minimal',
    visibilityKey: 'clock',
    defaultVisible: true,
    supportedSizes: [],
    defaultSize: '1x1',
    labelKey: 'settings.modules_clock_time',
    descKey: 'widgets.clock_desc',
    icon: Clock
  },
  {
    id: 'battery',
    surface: 'minimal',
    category: 'minimal',
    visibilityKey: 'battery',
    defaultVisible: true,
    supportedSizes: [],
    defaultSize: '1x1',
    labelKey: 'settings.modules_battery_power',
    descKey: 'widgets.battery_desc',
    icon: BatteryCharging
  },
  {
    id: 'wireless',
    surface: 'minimal',
    category: 'minimal',
    visibilityKey: 'wireless',
    defaultVisible: true,
    supportedSizes: [],
    defaultSize: '1x1',
    labelKey: 'settings.modules_wireless',
    descKey: 'widgets.wireless_desc',
    icon: Wifi
  },

  // Essentials
  {
    id: 'weather',
    surface: 'header',
    category: 'essentials',
    visibilityKey: 'weather',
    defaultVisible: true,
    supportedSizes: [],
    defaultSize: '2x1',
    labelKey: 'settings.modules_weather_forecast',
    descKey: 'apps.weather_desc',
    icon: CloudSun,
    ownerPage: 'weather'
  },
  {
    id: 'spotlight',
    surface: 'header',
    category: 'essentials',
    visibilityKey: 'spotlight',
    defaultVisible: true,
    supportedSizes: [],
    defaultSize: '2x1',
    labelKey: 'settings.modules_spotlight',
    descKey: 'common.spotlight_carousel',
    icon: Compass
  },
  {
    id: 'brief',
    surface: 'grid',
    category: 'essentials',
    visibilityKey: 'brief',
    defaultVisible: true,
    supportedSizes: ['2x1', '2x2'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'home.widget_brief_label',
    descKey: 'home.widget_brief_desc',
    icon: Calendar,
    ownerPage: 'calendar'
  },
  {
    id: 'actionCenter',
    surface: 'grid',
    category: 'essentials',
    visibilityKey: 'actionCenter',
    defaultVisible: true,
    supportedSizes: ['1x1', '1x2', '2x1'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'settings.modules_action_glance',
    descKey: 'apps.actioncenter_desc',
    icon: ToggleRight,
    ownerPage: 'actioncenter'
  },

  // Productivity
  {
    id: 'flashcards',
    surface: 'grid',
    category: 'productivity',
    visibilityKey: 'flashcards',
    defaultVisible: true,
    supportedSizes: ['1x1', '1x2', '2x1'],
    supportsFullWidthInDense: false,
    defaultSize: '1x1',
    labelKey: 'flashcards.title',
    descKey: 'flashcards.desc',
    icon: GraduationCap,
    ownerPage: 'flashcards'
  },
  {
    id: 'habits',
    surface: 'grid',
    category: 'productivity',
    visibilityKey: 'habits',
    defaultVisible: true,
    supportedSizes: ['1x1', '1x2', '2x1'],
    supportsFullWidthInDense: false,
    defaultSize: '1x1',
    labelKey: 'habits.title',
    descKey: 'habits.desc',
    icon: ListChecks,
    ownerPage: 'habits'
  },
  {
    id: 'pinnedNote',
    surface: 'grid',
    category: 'productivity',
    visibilityKey: 'pinnedNote',
    defaultVisible: true,
    supportedSizes: ['1x1', '1x2', '2x1'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'apps.notes_name',
    descKey: 'apps.notes_desc',
    icon: FileText,
    ownerPage: 'notes'
  },
  {
    id: 'quickClipboard',
    surface: 'grid',
    category: 'productivity',
    visibilityKey: 'quickClipboard',
    defaultVisible: false,
    supportedSizes: ['1x1', '1x2', '2x1', '2x2'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'widgets.quick_clipboard_title',
    descKey: 'widgets.quick_clipboard_desc',
    icon: ClipboardList,
    ownerPage: 'clipboard'
  },
  {
    id: 'activeTimer',
    surface: 'grid',
    category: 'productivity',
    visibilityKey: 'activeTimer',
    defaultVisible: false,
    supportedSizes: ['1x1', '1x2', '2x1'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'widgets.active_timer_title',
    descKey: 'widgets.active_timer_desc',
    icon: Timer,
    ownerPage: 'timer'
  },
  {
    id: 'fileShelfDropzone',
    surface: 'grid',
    category: 'productivity',
    visibilityKey: 'fileShelfDropzone',
    defaultVisible: false,
    supportedSizes: ['1x1', '1x2', '2x1', '2x2'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'widgets.file_shelf_title',
    descKey: 'widgets.file_shelf_desc',
    icon: FolderInput,
    ownerPage: 'fileshelf'
  },
  {
    id: 'quickScratchpad',
    surface: 'grid',
    category: 'productivity',
    visibilityKey: 'quickScratchpad',
    defaultVisible: false,
    supportedSizes: ['1x1', '1x2', '2x1', '2x2'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'widgets.scratchpad_title',
    descKey: 'widgets.scratchpad_desc',
    icon: NotebookPen,
    ownerPage: 'notes'
  },

  // Media & Audio
  {
    id: 'media',
    surface: 'grid',
    category: 'media',
    visibilityKey: 'media',
    defaultVisible: true,
    supportedSizes: ['1x1', '1x2', '2x1', '2x2'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'settings.modules_now_playing',
    descKey: 'settings.widgets_media_desc',
    icon: Music,
    ownerPage: 'media'
  },
  {
    id: 'audioMiniMixer',
    surface: 'grid',
    category: 'media',
    visibilityKey: 'audioMiniMixer',
    defaultVisible: false,
    supportedSizes: ['1x1', '1x2', '2x1', '2x2'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'widgets.audio_mixer_title',
    descKey: 'widgets.audio_mixer_desc',
    icon: Sliders,
    ownerPage: 'audiomixer'
  },

  // Gaming & Dev
  {
    id: 'gaming',
    surface: 'grid',
    category: 'gaming_dev',
    visibilityKey: 'gaming',
    defaultVisible: false,
    supportedSizes: ['1x1', '1x2', '2x1', '2x2'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'widgets.system_stats_title',
    descKey: 'widgets.system_stats_desc',
    icon: Activity,
    ownerPage: 'gamemode'
  },
  {
    id: 'gamingFps',
    surface: 'grid',
    category: 'gaming_dev',
    visibilityKey: 'gamingFps',
    defaultVisible: false,
    supportedSizes: ['1x1', '1x2', '2x1'],
    supportsFullWidthInDense: false,
    defaultSize: '1x1',
    labelKey: 'widgets.gaming_fps_title',
    descKey: 'widgets.gaming_fps_desc',
    icon: Gauge,
    ownerPage: 'gamemode'
  },
  {
    id: 'devhub',
    surface: 'grid',
    category: 'gaming_dev',
    visibilityKey: 'devhub',
    defaultVisible: false,
    supportedSizes: ['1x1', '1x2', '2x1'],
    supportsFullWidthInDense: true,
    defaultSize: '2x1',
    labelKey: 'devhub.title',
    descKey: 'devhub.desc',
    icon: Terminal,
    ownerPage: 'devhub'
  }
]

const WIDGET_MAP = new Map<string, WidgetDefinition>(
  HOME_WIDGET_REGISTRY.map((w) => [w.id, w])
)

/**
 * Looks up a widget definition by its registry ID.
 */
export function getWidgetDefinition(id: string): WidgetDefinition | undefined {
  return WIDGET_MAP.get(id)
}

/**
 * Returns the allowed size presets for a widget under the active Home layout preset.
 * Wide-capable widgets unlock full-width `3x1` sizing in `dense` (3-column) mode.
 */
export function getSupportedSizes(
  id: string,
  layoutPreset: HomeLayoutPreset = 'balanced'
): WidgetSizePreset[] {
  const def = WIDGET_MAP.get(id)
  if (!def || def.supportedSizes.length === 0) {
    return ['2x1']
  }
  if (layoutPreset === 'dense' && def.supportsFullWidthInDense) {
    return [...def.supportedSizes, '3x1']
  }
  return [...def.supportedSizes]
}

/**
 * Evaluates whether a widget is currently enabled in HomeWidgetsVisibility,
 * independent of its owning page's visibility in the Dock or launcher.
 */
export function isWidgetVisible(
  id: string,
  vis: HomeWidgetsVisibility
): boolean {
  if (id === 'brief') {
    return Boolean(
      vis.announcements !== false || vis.calendar || vis.notifications !== false
    )
  }
  if (id === 'gaming') {
    return Boolean(vis.gaming || vis.systemStats)
  }
  const def = WIDGET_MAP.get(id)
  const key = (def?.visibilityKey ?? id) as keyof HomeWidgetsVisibility
  const raw = vis[key]
  if (raw === undefined) {
    return def?.defaultVisible ?? false
  }
  return Boolean(raw)
}

/**
 * Returns a new HomeWidgetsVisibility object with the target widget toggled.
 */
export function setWidgetVisibility(
  vis: HomeWidgetsVisibility,
  id: string,
  visible: boolean
): HomeWidgetsVisibility {
  if (id === 'brief') {
    return {
      ...vis,
      announcements: visible,
      notifications: visible,
      calendar: visible
    }
  }
  if (id === 'gaming') {
    return {
      ...vis,
      gaming: visible,
      ...(visible ? {} : { systemStats: false })
    }
  }
  const def = WIDGET_MAP.get(id)
  const key = (def?.visibilityKey ?? id) as keyof HomeWidgetsVisibility
  return {
    ...vis,
    [key]: visible
  }
}
