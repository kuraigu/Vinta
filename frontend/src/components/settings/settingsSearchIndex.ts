/**
 * Static search index for Settings categories and individual settings.
 * Allows SettingsPage to search instantaneously without mounting every tab in the DOM.
 */

export interface SettingsSearchEntry {
  tabId: string
  labelKey: string
  keywords: string
}

export const SETTINGS_SEARCH_INDEX: SettingsSearchEntry[] = [
  // Appearance
  { tabId: 'appearance', labelKey: 'appearance.user_label', keywords: 'name profile user greeting' },
  { tabId: 'appearance', labelKey: 'appearance.theme_label', keywords: 'theme dark light color preset' },
  { tabId: 'appearance', labelKey: 'appearance.glow_label', keywords: 'glow border intensity' },
  { tabId: 'appearance', labelKey: 'appearance.opacity_minimal_label', keywords: 'opacity transparency minimal pill' },
  { tabId: 'appearance', labelKey: 'appearance.opacity_expanded_label', keywords: 'opacity transparency expanded' },

  // Accessibility
  { tabId: 'accessibility', labelKey: 'appearance.scale_label', keywords: 'scale zoom size dpi monitor' },
  { tabId: 'accessibility', labelKey: 'appearance.anim_scale_label', keywords: 'animation speed motion reduce' },
  { tabId: 'accessibility', labelKey: 'settings.a11y_colorblind_label', keywords: 'colorblind contrast accessibility' },
  { tabId: 'accessibility', labelKey: 'settings.a11y_reduce_transparency_label', keywords: 'reduce transparency blur solid opaque readability accessibility' },
  { tabId: 'accessibility', labelKey: 'settings.a11y_strong_focus_label', keywords: 'focus ring outline keyboard highlight contrast accessibility' },

  // Apps & Modules
  { tabId: 'modules', labelKey: 'settings.modules_home_widgets', keywords: 'widgets home dashboard cards' },
  { tabId: 'modules', labelKey: 'settings.modules_pages_features', keywords: 'pages modules enable disable' },
  { tabId: 'modules', labelKey: 'settings.modules_dock_pinned', keywords: 'dock pin favorites bar' },

  // Language
  { tabId: 'language', labelKey: 'settings.language_label', keywords: 'language locale translation i18n' },

  // Behavior
  { tabId: 'behavior', labelKey: 'settings.autohide_home_label', keywords: 'auto hide home collapse' },
  { tabId: 'behavior', labelKey: 'settings.autohide_general_label', keywords: 'auto hide general collapse' },
  { tabId: 'behavior', labelKey: 'settings.click_outside_minimize_label', keywords: 'click outside minimize close' },
  { tabId: 'behavior', labelKey: 'settings.expand_on_last_page_label', keywords: 'expand last page resume' },
  { tabId: 'behavior', labelKey: 'settings.resume_banner_label', keywords: 'resume return banner pill' },
  { tabId: 'behavior', labelKey: 'settings.auto_pin_banner_label', keywords: 'auto pin banner remind file shelf web app' },
  { tabId: 'behavior', labelKey: 'settings.pinned_hint_banner_label', keywords: 'pinned hint outside click banner remind' },
  { tabId: 'behavior', labelKey: 'settings.autohide_delay_label', keywords: 'delay timeout seconds hide' },
  { tabId: 'behavior', labelKey: 'settings.collapsed_pill_label', keywords: 'collapsed pill dash clock' },
  { tabId: 'behavior', labelKey: 'settings.wake_method_label', keywords: 'wake hover click expand' },
  { tabId: 'behavior', labelKey: 'settings.pill_position_label', keywords: 'position left center right' },
  { tabId: 'behavior', labelKey: 'settings.allow_drag_label', keywords: 'drag move island' },
  { tabId: 'behavior', labelKey: 'settings.active_display_label', keywords: 'monitor display screen' },

  // Shortcuts
  { tabId: 'shortcuts', labelKey: 'settings.shortcut_global_section', keywords: 'hotkey shortcut keybind keyboard' },

  // Notifications
  { tabId: 'notifications', labelKey: 'settings.notif_dnd_label', keywords: 'do not disturb dnd mute notifications' },
  { tabId: 'notifications', labelKey: 'settings.notif_follow_windows_dnd_label', keywords: 'windows dnd focus assist' },
  { tabId: 'notifications', labelKey: 'settings.notif_sound_label', keywords: 'notification sound chime audio' },
  { tabId: 'notifications', labelKey: 'settings.notif_volume_label', keywords: 'notification volume' },
  { tabId: 'notifications', labelKey: 'settings.notif_satellite_label', keywords: 'satellite floating notification' },
  { tabId: 'notifications', labelKey: 'settings.notif_privacy_mode_label', keywords: 'privacy hide blur notification' },
  { tabId: 'notifications', labelKey: 'settings.notif_clear_label', keywords: 'clear delete notifications' },
  { tabId: 'notifications', labelKey: 'settings.notif_muted_section', keywords: 'muted apps blocked notifications' },

  // Alarms
  { tabId: 'alarms', labelKey: 'settings.notif_alarm_sound_label', keywords: 'alarm sound ringtone chime radar' },
  { tabId: 'alarms', labelKey: 'settings.notif_alarm_volume_label', keywords: 'alarm volume loud' },
  { tabId: 'alarms', labelKey: 'settings.notif_snooze_label', keywords: 'alarm snooze minutes' },
  { tabId: 'alarms', labelKey: 'settings.notif_autostop_label', keywords: 'alarm auto stop duration' },

  // Clock
  { tabId: 'clock', labelKey: 'settings.clock_time_format_label', keywords: 'clock 12h 24h time format' },
  { tabId: 'clock', labelKey: 'settings.clock_timezone_label', keywords: 'timezone clock region' },
  { tabId: 'clock', labelKey: 'settings.clock_date_format_label', keywords: 'date format calendar' },
  { tabId: 'clock', labelKey: 'settings.clock_auto_discard_label', keywords: 'calendar past events discard' },

  // Weather
  { tabId: 'weather', labelKey: 'settings.weather_location_label', keywords: 'weather city location' },
  { tabId: 'weather', labelKey: 'settings.weather_unit_label', keywords: 'weather celsius fahrenheit unit' },
  { tabId: 'weather', labelKey: 'settings.weather_animations_label', keywords: 'weather animation effects' },

  // Media
  { tabId: 'media', labelKey: 'settings.autohide_media_label', keywords: 'media auto hide player music' },
  { tabId: 'media', labelKey: 'settings.lyrics_enabled_label', keywords: 'lyrics music song sync' },
  { tabId: 'media', labelKey: 'settings.lyrics_offset_label', keywords: 'lyrics offset delay timing sync track' },

  // Gaming
  { tabId: 'gaming', labelKey: 'gamemode.low_spec_label', keywords: 'low spec performance battery blur' },
  { tabId: 'gaming', labelKey: 'gamemode.enable_label', keywords: 'game mode gaming detect' },
  { tabId: 'gaming', labelKey: 'gamemode.auto_low_spec_label', keywords: 'game mode auto low spec' },
  { tabId: 'gaming', labelKey: 'gamemode.auto_dnd_label', keywords: 'game mode auto dnd disturb' },
  { tabId: 'gaming', labelKey: 'settings.autohide_borderless_label', keywords: 'fullscreen borderless hide' },
  { tabId: 'gaming', labelKey: 'settings.fullscreen_behavior_label', keywords: 'fullscreen relocate hide monitor' },

  // Capture
  { tabId: 'capture', labelKey: 'settings.tabs.capture', keywords: 'capture screenshot screen recording region video' },

  // Clipboard
  { tabId: 'clipboard', labelKey: 'settings.tabs.clipboard', keywords: 'clipboard history snippets paste copy auto capture' },
  { tabId: 'clipboard', labelKey: 'settings.modules_clipboard_auto_label', keywords: 'clipboard auto capture history' },
  { tabId: 'clipboard', labelKey: 'settings.modules_capture_autocopy_label', keywords: 'clipboard screenshot auto copy capture' },
  { tabId: 'clipboard', labelKey: 'settings.modules_clipboard_clear_label', keywords: 'clipboard clear history delete' },

  // Keyboard Sounds
  {
    tabId: 'keyboardsounds',
    labelKey: 'settings.kbd_sound_enable_label',
    keywords:
      'mechanical keyboard sound thock tactile clicky typewriter mechvibes switch typing'
  },
  {
    tabId: 'keyboardsounds',
    labelKey: 'settings.kbd_sound_pack_label',
    keywords:
      'mechanical keyboard sound thock tactile clicky typewriter mechvibes switch typing pack import'
  },
  {
    tabId: 'keyboardsounds',
    labelKey: 'settings.kbd_sound_volume_label',
    keywords: 'mechanical keyboard sound volume pitch typing loudness'
  },

  // Account
  { tabId: 'account', labelKey: 'account.google_title', keywords: 'google account signin cloud' },
  { tabId: 'account', labelKey: 'account.cloud_backup_label', keywords: 'backup sync cloud google' },

  // Developer & AI
  { tabId: 'developer', labelKey: 'account.github_title', keywords: 'github oauth devhub repos' },
  { tabId: 'developer', labelKey: 'devhub.agents_section', keywords: 'ai agent claude codex cursor antigravity hooks' },

  // System
  { tabId: 'system', labelKey: 'settings.startup_label', keywords: 'startup launch boot windows' },
  { tabId: 'system', labelKey: 'settings.explorer_shelf_menu_label', keywords: 'explorer context menu right click file shelf' },
  { tabId: 'system', labelKey: 'settings.hardware_accel_label', keywords: 'hardware acceleration gpu' },
  { tabId: 'system', labelKey: 'settings.cache_label', keywords: 'cache clear storage' },
  { tabId: 'system', labelKey: 'settings.webapp_data_label', keywords: 'webapp data clear cookies' },
  { tabId: 'system', labelKey: 'settings.webapp_keep_awake_label', keywords: 'webapp background awake memory' },
  { tabId: 'system', labelKey: 'settings.export_label', keywords: 'export backup json' },
  { tabId: 'system', labelKey: 'settings.import_label', keywords: 'import restore backup' },
  { tabId: 'system', labelKey: 'settings.reset_label', keywords: 'factory reset default' },

  // Updates
  { tabId: 'updates', labelKey: 'settings.updates_check_label', keywords: 'update version check download' },
  { tabId: 'updates', labelKey: 'settings.updates_channel_label', keywords: 'update channel stable preview beta' },
  { tabId: 'updates', labelKey: 'settings.updates_stats_label', keywords: 'anonymous usage stats telemetry privacy ping' },

  // Legal & Privacy
  { tabId: 'legal', labelKey: 'legal.tab_privacy', keywords: 'legal privacy policy data google oauth telemetry' },
  { tabId: 'legal', labelKey: 'legal.tab_terms', keywords: 'legal terms of service tos agreement' },
  { tabId: 'legal', labelKey: 'legal.tab_license', keywords: 'legal license mit open source copyright' },

  // About
  { tabId: 'about', labelKey: 'about.maintainers', keywords: 'about version credits maintainers contributors testers' }
]
