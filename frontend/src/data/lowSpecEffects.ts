/**
 * @fileoverview Single source of truth for features disabled by Low Spec Mode.
 * Keep in sync with `html[data-low-spec='true']` rules in App.css and page stylesheets.
 */

export interface LowSpecEffectItem {
  id: string
  labelKey: string
}

export const LOW_SPEC_EFFECTS: readonly LowSpecEffectItem[] = [
  { id: 'glass-blur', labelKey: 'gamemode.low_spec_effect_blur' },
  { id: 'ambient-anims', labelKey: 'gamemode.low_spec_effect_ambient' },
  { id: 'transitions', labelKey: 'gamemode.low_spec_effect_transitions' },
  { id: 'weather-anim', labelKey: 'gamemode.low_spec_effect_weather' },
  { id: 'capture-clipboard', labelKey: 'gamemode.low_spec_effect_controls' }
]
