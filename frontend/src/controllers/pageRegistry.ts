/**
 * @fileoverview Centralized page component mappings, IDs, and visibility keys for App.svelte.
 */

import type { Component } from 'svelte'
import type { IslandConfig, PageVisibility } from '../store'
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
import ActionCenterPage from '../pages/ActionCenterPage.svelte'
import PerformancePage from '../pages/PerformancePage.svelte'
import OnboardingPage from '../pages/OnboardingPage.svelte'
import FlashcardsPage, {
  config as flashcardsConfig
} from '../pages/FlashcardsPage.svelte'
import HabitsPage, { config as habitsConfig } from '../pages/HabitsPage.svelte'
import WebAppPage, { config as webAppConfig } from '../pages/WebAppPage.svelte'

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
  timer: { page: TimerPage, config: timerConfig },
  calendar: { page: CalendarPage, config: calendarConfig },
  weather: { page: WeatherPage, config: weatherConfig },
  fileshelf: { page: FileShelfPage, config: fileShelfConfig },
  flashcards: { page: FlashcardsPage, config: flashcardsConfig },
  habits: { page: HabitsPage, config: habitsConfig },
  webapps: { page: WebAppPage, config: webAppConfig }
}

export const PAGE_ID_BY_COMPONENT = new Map<Component, string>([
  [HomePage, 'home'],
  [MediaPage, 'media'],
  [Notification, 'notifications'],
  [NotesPage, 'notes'],
  [SettingsPage, 'settings'],
  [CalculatorPage, 'calculator'],
  [TimerPage, 'timer'],
  [CalendarPage, 'calendar'],
  [WeatherPage, 'weather'],
  [FileShelfPage, 'fileshelf'],
  [FlashcardsPage, 'flashcards'],
  [HabitsPage, 'habits'],
  [WebAppPage, 'webapps'],
  [ActionCenterPage, 'actioncenter'],
  [PerformancePage, 'performance'],
  [OnboardingPage, 'onboarding']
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
  [FlashcardsPage, 'flashcards'],
  [HabitsPage, 'habits'],
  [WebAppPage, 'webapps'],
  [ActionCenterPage, 'actioncenter'],
  [PerformancePage, 'performance']
])
