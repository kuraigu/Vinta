/**
 * @fileoverview Sparse schema migration engine and deep-equality helper for Vinta settings.
 */

export const CURRENT_SETTINGS_SCHEMA_VERSION = 2

export interface MigrationResult {
  migrated: Record<string, unknown>
  changed: boolean
  fromVersion: number
  toVersion: number
}

/**
 * Performs a deep equality comparison between two arbitrary values.
 *
 * @param a - First value to compare.
 * @param b - Second value to compare.
 * @returns True if both structures are deeply identical.
 */
export function isDeepEqual(a: unknown, b: unknown): boolean {
  if (a === b) return true
  if (
    typeof a !== 'object' ||
    a === null ||
    typeof b !== 'object' ||
    b === null
  ) {
    return false
  }
  const keysA = Object.keys(a as Record<string, unknown>)
  const keysB = Object.keys(b as Record<string, unknown>)
  if (keysA.length !== keysB.length) return false
  for (const k of keysA) {
    if (!Object.prototype.hasOwnProperty.call(b, k)) return false
    if (
      !isDeepEqual(
        (a as Record<string, unknown>)[k],
        (b as Record<string, unknown>)[k]
      )
    ) {
      return false
    }
  }
  return true
}

// Known legacy defaults to prune during one-time sparse migration
const legacyV1Defaults: Record<string, unknown> = {
  vinta_autohide_display: 'dash',
  vinta_theme: 'dark-gold',
  vinta_user_name: 'User',
  vinta_glow_intensity: 'subtle',
  vinta_opacity_minimal: 1.0,
  vinta_opacity_expanded: 1.0,
  vinta_opacity_hidden: 1.0,
  vinta_autohide: true,
  vinta_home_autohide: true,
  vinta_media_autohide: true,
  vinta_autohide_delay: 10,
  vinta_hidden_pill_position: 'center',
  vinta_wakemethod: 'click',
  vinta_allow_drag_position: true,
  vinta_autohide_borderless: false,
  vinta_dnd: false,
  vinta_notif_autowake: true,
  vinta_notif_satellite_enabled: true,
  vinta_media_autowake: true,
  vinta_notif_sound: true,
  vinta_notif_volume: 0.8,
  vinta_notif_minimal_style: 'banner',
  vinta_privacy_mode: false,
  vinta_auto_privacy_mode: true,
  vinta_muted_notif_apps: [] as string[],
  vinta_launcher_usage: {} as Record<string, { count: number; lastUsedAt: number }>,
  vinta_launcher_pinned: [] as string[],
  vinta_time_format: '12h',
  vinta_date_format: 'default',
  vinta_weather_unit: 'celsius',
  vinta_weather_animations: true,
  vinta_autostart: true,
  vinta_hardware_accel: true,
  vinta_low_spec_mode: false,
  vinta_game_mode_enabled: false,
  vinta_game_mode_low_spec: true,
  vinta_game_mode_dnd: false,
  vinta_gamemode_show_fps_minimal: false,
  autoCheckUpdates: true,
  vinta_anonymous_stats: true,
  vinta_update_channel: 'stable',
  vinta_custom_update_repo: '',
  vinta_ui_scale: 1.0,
  vinta_auto_discard_past_events: false,
  vinta_locale: 'en'
}

type MigrationFn = (settings: Record<string, unknown>) => Record<string, unknown>

const migrations: Record<number, MigrationFn> = {
  1: (settings) => {
    const updated = { ...settings }
    if (!updated['_sparse_migrated']) {
      for (const [k, legacyVal] of Object.entries(legacyV1Defaults)) {
        if (k in updated && isDeepEqual(updated[k], legacyVal)) {
          delete updated[k]
        }
      }
      updated['_sparse_migrated'] = true
    }
    updated['_schema_version'] = 1
    return updated
  },
  2: (settings) => {
    const updated = { ...settings }
    if (updated['vinta_home_widget_menu_enabled'] === false) {
      delete updated['vinta_home_widget_menu_enabled']
    }
    updated['_schema_version'] = 2
    return updated
  }
}

/**
 * Executes pending schema migrations on a raw settings object up to CURRENT_SETTINGS_SCHEMA_VERSION.
 *
 * @param raw - Raw parsed settings configuration.
 * @param fallbackVersion - Optional version from an export envelope ($schemaVersion).
 * @returns Migration result containing the updated settings object and migration status.
 */
export function migrateSettings(
  raw: Record<string, unknown>,
  fallbackVersion?: number
): MigrationResult {
  let current = { ...raw }
  let fromVersion = 0

  if (typeof current['_schema_version'] === 'number') {
    fromVersion = current['_schema_version']
  } else if (typeof fallbackVersion === 'number') {
    fromVersion = fallbackVersion
  } else if (current['_sparse_migrated']) {
    fromVersion = 0
  }

  let changed = false
  for (let v = fromVersion + 1; v <= CURRENT_SETTINGS_SCHEMA_VERSION; v++) {
    if (migrations[v]) {
      current = migrations[v](current)
      changed = true
    }
  }

  if (current['_schema_version'] !== CURRENT_SETTINGS_SCHEMA_VERSION) {
    current['_schema_version'] = CURRENT_SETTINGS_SCHEMA_VERSION
    changed = true
  }
  if (!current['_sparse_migrated']) {
    current['_sparse_migrated'] = true
    changed = true
  }

  return {
    migrated: current,
    changed,
    fromVersion,
    toVersion: CURRENT_SETTINGS_SCHEMA_VERSION
  }
}
