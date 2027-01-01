<!--
  @component SummaryStep
  @description Final onboarding step showing a quick summary of key preferences
  and where to find Apps, Omni Search, and Settings.
-->
<script lang="ts">
  import { Compass, LayoutGrid, Search, Settings, ShieldCheck } from 'lucide-svelte'
  import {
    autostartStore,
    omniSearchHotkeyStore,
    tStore,
    themeStore,
    timeFormatStore,
    weatherUnitStore
  } from '../../store'
  import BentoCard from '../../components/BentoCard.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'

  let unitLabel = $derived(
    $weatherUnitStore === 'fahrenheit'
      ? '°F'
      : $weatherUnitStore === 'kelvin'
        ? 'K'
        : '°C'
  )
</script>

<div class="onboarding-summary-grid">
  <BentoCard variant="bento" class="summary-stat-card">
    <span class="summary-stat-label">{$tStore('appearance.theme_label')}</span>
    <span class="summary-stat-value">{$themeStore}</span>
  </BentoCard>
  <BentoCard variant="bento" class="summary-stat-card">
    <span class="summary-stat-label">{$tStore('onboarding.clock_format_label')}</span>
    <span class="summary-stat-value">{$timeFormatStore.toUpperCase()}</span>
  </BentoCard>
  <BentoCard variant="bento" class="summary-stat-card">
    <span class="summary-stat-label">{$tStore('onboarding.weather_unit_label')}</span>
    <span class="summary-stat-value">{unitLabel}</span>
  </BentoCard>
  <BentoCard variant="bento" class="summary-stat-card">
    <span class="summary-stat-label">{$tStore('onboarding.start_with_windows')}</span>
    <span class="summary-stat-value">
      {$autostartStore ? $tStore('common.on') : $tStore('common.off')}
    </span>
  </BentoCard>
</div>

<BentoCard variant="group">
  <SettingItem
    icon={LayoutGrid}
    badgeColor="emerald"
    label={$tStore('onboarding.summary_apps_title')}
    description={$tStore('onboarding.summary_apps_desc')}
  />
  <SettingItem
    icon={Search}
    badgeColor="amber"
    label={$tStore('onboarding.summary_search_title')}
    description={$tStore('onboarding.summary_search_desc', {
      hotkey: $omniSearchHotkeyStore || 'Alt+Shift+P'
    })}
  />
  <SettingItem
    icon={Settings}
    badgeColor="blue"
    label={$tStore('onboarding.summary_settings_title')}
    description={$tStore('onboarding.summary_settings_desc')}
  />
  <SettingItem
    icon={Compass}
    badgeColor="purple"
    label={$tStore('onboarding.summary_tip_title')}
    description={$tStore('onboarding.summary_tip_desc')}
  />
  <SettingItem
    icon={ShieldCheck}
    badgeColor="cyan"
    label={$tStore('onboarding.summary_trust_title')}
    description={$tStore('onboarding.summary_trust_desc')}
  />
</BentoCard>

<style src="../styles/onboarding/SummaryStep.css"></style>
