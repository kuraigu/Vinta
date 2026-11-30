<script lang="ts">
  import { EyeOff, MousePointerClick, SlidersHorizontal } from 'lucide-svelte'
  import {
    autoHideDisplayStore,
    clickOutsideMinimizeStore,
    tStore,
    wakeMethodStore
  } from '../../store'
  import BentoCard from '../../components/BentoCard.svelte'
  import OnboardingDiagrams from '../../illustrations/onboarding/OnboardingDiagrams.svelte'
  import SegmentedControl from '../../components/SegmentedControl.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'
  import ToggleSwitch from '../../components/ToggleSwitch.svelte'
</script>

<OnboardingDiagrams
  mode="states"
  hiddenDisplay={$autoHideDisplayStore}
  wakeMethod={$wakeMethodStore}
/>

<BentoCard variant="group">
  <SettingItem
    icon={EyeOff}
    badgeColor="cyan"
    label={$tStore('onboarding.states_hidden_style')}
    description={$tStore('onboarding.states_hidden_style_desc')}
    flexCol={true}
  >
    <SegmentedControl
      size="sm"
      fullWidth={true}
      options={[
        {
          value: 'dash',
          label: $tStore('onboarding.hidden_style_dash')
        },
        {
          value: 'clock',
          label: $tStore('onboarding.hidden_style_clock')
        }
      ]}
      bind:value={$autoHideDisplayStore}
    />
  </SettingItem>

  <SettingItem
    icon={MousePointerClick}
    badgeColor="emerald"
    label={$tStore('onboarding.states_wake_method')}
    description={$tStore('onboarding.states_wake_method_desc')}
    flexCol={true}
  >
    <SegmentedControl
      size="sm"
      fullWidth={true}
      options={[
        {
          value: 'click',
          label: $tStore('settings.wake_method_click')
        },
        {
          value: 'hover',
          label: $tStore('settings.wake_method_hover')
        }
      ]}
      bind:value={$wakeMethodStore}
    />
  </SettingItem>

  <SettingItem
    icon={MousePointerClick}
    badgeColor="indigo"
    label={$tStore('settings.click_outside_minimize_label')}
    description={$tStore('settings.click_outside_minimize_desc')}
  >
    <ToggleSwitch
      bind:checked={$clickOutsideMinimizeStore}
      ariaLabel={$tStore('settings.click_outside_minimize_label')}
    />
  </SettingItem>
</BentoCard>

<BentoCard variant="group">
  <SettingItem
    icon={SlidersHorizontal}
    badgeColor="purple"
    label={$tStore('onboarding.states_satellite_title')}
    description={$tStore('onboarding.states_satellite_desc')}
  />
  <SettingItem
    icon={MousePointerClick}
    badgeColor="blue"
    label={$tStore('onboarding.states_gestures_title')}
    description={$tStore('onboarding.states_gestures_desc')}
  />
</BentoCard>
