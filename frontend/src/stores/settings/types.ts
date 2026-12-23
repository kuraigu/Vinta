/**
 * @fileoverview Shared types, layout tiers, and default visibility constants for Vinta settings.
 */

export type AppTheme = string
export type GlowIntensity = 'disabled' | 'subtle' | 'vibrant'
export type AutoHideDisplayWidget = 'dash' | 'clock'
export type HiddenPillPosition = 'center' | 'top-left' | 'top-right'
export type TimeFormatOption = '12h' | '24h'
export type { DateFormatOption } from '../../utils/dateFormatter'

/** Standardized expanded island width tiers (px) to prevent horizontal jitter across navigation. */
export const ISLAND_WIDTH_TIERS = {
  compact: 340,
  media: 400,
  standard: 440,
  wide: 600
} as const

export type WebAppSizePreset = 'wide' | 'compact' | 'portrait' | 'cinema'

const WEBAPP_CHROME_W = 22
const WEBAPP_CHROME_H = 132

export const WEBAPP_SIZE_PRESETS: Record<
  WebAppSizePreset,
  { w: number; h: number }
> = {
  wide: { w: 760 + WEBAPP_CHROME_W, h: 475 + WEBAPP_CHROME_H },
  compact: { w: 440 + WEBAPP_CHROME_W, h: 440 + WEBAPP_CHROME_H },
  portrait: { w: 380 + WEBAPP_CHROME_W, h: 608 + WEBAPP_CHROME_H },
  cinema: { w: 924 + WEBAPP_CHROME_W, h: 396 + WEBAPP_CHROME_H }
} as const

export const OVERLAY_DIMENSIONS = {
  w: ISLAND_WIDTH_TIERS.standard,
  h: 480,
  r: 28
} as const

export type IslandConfig = {
  minimal: { w: number; h: number; r: number }
  expanded: {
    w: number
    h: number
    r: number
    minH?: number
    maxH?: number
    minW?: number
    maxW?: number
  }
  borderColor?: string
  glowColor?: string
}

export type WeatherLocation = {
  name: string
  lat: number
  lon: number
}

export type TemperatureUnit = 'celsius' | 'fahrenheit' | 'kelvin'

export interface HomeWidgetsVisibility {
  clock: boolean
  calendar: boolean
  weather: boolean
  battery: boolean
  wireless: boolean
  actionCenter: boolean
  media?: boolean
  gaming?: boolean
  systemStats?: boolean
  spotlight?: boolean
  announcements?: boolean
  notifications?: boolean
  flashcards?: boolean
  habits?: boolean
  pinnedNote?: boolean
  devhub?: boolean
}

export const defaultHomeWidgetsVisibility: HomeWidgetsVisibility = {
  clock: true,
  calendar: true,
  weather: true,
  battery: true,
  wireless: true,
  actionCenter: true,
  media: true,
  gaming: false,
  systemStats: false,
  spotlight: true,
  announcements: true,
  notifications: true,
  flashcards: true,
  habits: true,
  pinnedNote: true,
  devhub: false
}

export type WidgetSizePreset = '1x1' | '1x2' | '2x1' | '2x2'
export type HomeLayoutPreset = 'balanced' | 'dense'

export const defaultHomeWidgetsOrder: string[] = [
  'media',
  'brief',
  'actionCenter',
  'flashcards',
  'habits',
  'pinnedNote',
  'gaming',
  'devhub'
]

export const defaultHomeWidgetSizes: Record<string, WidgetSizePreset> = {
  weather: '2x1',
  media: '2x1',
  announcements: '2x1',
  notifications: '2x1',
  calendar: '2x1',
  actionCenter: '2x1',
  flashcards: '1x1',
  habits: '1x1',
  pinnedNote: '2x1',
  gaming: '2x1',
  devhub: '2x1'
}

export interface PageVisibility {
  notes: boolean
  media: boolean
  notifications: boolean
  actioncenter: boolean
  calculator: boolean
  focus?: boolean
  timer: boolean
  calendar: boolean
  weather: boolean
  fileshelf: boolean
  clipboard?: boolean
  capture?: boolean
  performance?: boolean
  flashcards?: boolean
  habits?: boolean
  devhub?: boolean
  webapps?: boolean
  gamemode?: boolean
  audiomixer?: boolean
}

export const defaultPageVisibility: PageVisibility = {
  notes: true,
  media: true,
  notifications: true,
  actioncenter: true,
  calculator: true,
  focus: true,
  timer: true,
  calendar: true,
  weather: true,
  fileshelf: true,
  clipboard: true,
  capture: true,
  performance: true,
  flashcards: true,
  habits: true,
  devhub: true,
  webapps: true,
  gamemode: true,
  audiomixer: true
}

export interface DockPinnedApps {
  calendar: boolean
  notes: boolean
  calculator: boolean
  timer: boolean
  weather: boolean
  fileshelf: boolean
  clipboard?: boolean
  capture?: boolean
  webapps?: boolean
  actioncenter?: boolean
  performance?: boolean
  flashcards?: boolean
  habits?: boolean
  devhub?: boolean
  gamemode?: boolean
  audiomixer?: boolean
  media?: boolean
}

export const defaultDockPinnedApps: DockPinnedApps = {
  calendar: true,
  notes: true,
  calculator: true,
  timer: false,
  weather: false,
  fileshelf: false,
  clipboard: false,
  capture: false,
  webapps: true,
  actioncenter: false,
  performance: false,
  flashcards: false,
  habits: false,
  devhub: false,
  gamemode: false,
  audiomixer: false,
  media: false
}
