export interface ShowcaseScene {
  id: string
  order: number
  title: string
  caption: string
  targetPage: string
  expand: boolean
  estimatedMs: number
  selectors?: string[]
  isNewFeature?: boolean
}

/**
 * Declarative storyboard manifest for Vinta promo videos and selector health checks.
 * Covers the classic 12 showcase acts plus newer feature highlights.
 */
export const SHOWCASE_STORYBOARD: ShowcaseScene[] = [
  {
    id: 'notification',
    order: 1,
    title: 'Smart Notifications',
    caption: 'Live toast pills with rich previews and quick replies.',
    targetPage: 'notifications',
    expand: false,
    estimatedMs: 5500,
    selectors: ['.main-island']
  },
  {
    id: 'media',
    order: 2,
    title: 'Media Player',
    caption: 'Album art, live audio visualizer, and seek controls.',
    targetPage: 'media',
    expand: true,
    estimatedMs: 6000,
    selectors: ['.main-island']
  },
  {
    id: 'apps',
    order: 3,
    title: 'Apps Launcher',
    caption: 'Fluent UI app grid and instant workspace switching.',
    targetPage: 'apps',
    expand: true,
    estimatedMs: 5000,
    selectors: ['.app-tile']
  },
  {
    id: 'omni-search',
    order: 4,
    title: 'Omni-Search',
    caption: 'Jump directly to apps, commands, or individual settings.',
    targetPage: 'home',
    expand: true,
    estimatedMs: 5000,
    isNewFeature: true
  },
  {
    id: 'notes',
    order: 5,
    title: 'Scratchpad Notes',
    caption: 'Instant markdown notes pinned right at the top of your screen.',
    targetPage: 'notes',
    expand: true,
    estimatedMs: 6000
  },
  {
    id: 'flashcards',
    order: 6,
    title: 'Flashcards',
    caption: 'Daily goals, cloze cards, typing mode, and inline review.',
    targetPage: 'flashcards',
    expand: true,
    estimatedMs: 6500,
    isNewFeature: true
  },
  {
    id: 'routines',
    order: 7,
    title: 'Routines & Habits',
    caption: 'Checklists, counters, value logs, and streak history.',
    targetPage: 'habits',
    expand: true,
    estimatedMs: 6000,
    isNewFeature: true
  },
  {
    id: 'fileshelf',
    order: 8,
    title: 'File Shelf',
    caption: 'Drag, stage, open in Explorer, and drop files anywhere.',
    targetPage: 'fileshelf',
    expand: true,
    estimatedMs: 7500
  },
  {
    id: 'calculator',
    order: 9,
    title: 'Calculator',
    caption: 'Fast keyboard-friendly math without leaving your flow.',
    targetPage: 'calculator',
    expand: true,
    estimatedMs: 4500
  },
  {
    id: 'home-weather',
    order: 10,
    title: 'Home & Weather',
    caption: 'Glanceable widgets with live weather atmosphere.',
    targetPage: 'home',
    expand: true,
    estimatedMs: 6500
  },
  {
    id: 'calendar',
    order: 11,
    title: 'Calendar',
    caption: 'Google Calendar sync, agenda cards, and smart reminders.',
    targetPage: 'calendar',
    expand: true,
    estimatedMs: 6500
  },
  {
    id: 'timer',
    order: 12,
    title: 'Timer & Alarm',
    caption: 'Focus sessions, countdowns, stopwatch, and alarms.',
    targetPage: 'timer',
    expand: true,
    estimatedMs: 5500
  },
  {
    id: 'audiomixer',
    order: 13,
    title: 'Audio Mixer',
    caption: 'Per-app volume control and mic level monitoring.',
    targetPage: 'audiomixer',
    expand: true,
    estimatedMs: 5000,
    isNewFeature: true
  },
  {
    id: 'gamemode',
    order: 14,
    title: 'Game Mode',
    caption: 'Low-spec mode, memory cleaner, stabilizer, and FPS glance.',
    targetPage: 'gamemode',
    expand: true,
    estimatedMs: 6000,
    isNewFeature: true
  },
  {
    id: 'capture',
    order: 15,
    title: 'Capture & Record',
    caption: 'Quick screenshots and screen recordings from the island.',
    targetPage: 'capture',
    expand: true,
    estimatedMs: 5000,
    isNewFeature: true
  },
  {
    id: 'settings-themes',
    order: 16,
    title: 'Settings & Themes',
    caption: 'Dark Gold, Nord Frost, and custom .vintatheme packs.',
    targetPage: 'settings',
    expand: true,
    estimatedMs: 6500
  },
  {
    id: 'alarm-ring',
    order: 17,
    title: 'Alarm Ringing',
    caption: 'Unmissable live alert overlay with one-click dismiss.',
    targetPage: 'timer',
    expand: false,
    estimatedMs: 4000
  },
  {
    id: 'outro',
    order: 18,
    title: 'Outro',
    caption: 'Vinta Adaptive Island for Windows.',
    targetPage: 'home',
    expand: false,
    estimatedMs: 4000
  }
]
