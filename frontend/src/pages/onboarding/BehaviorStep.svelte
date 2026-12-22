<script lang="ts">
  import {
    Bell,
    Clock as ClockIcon,
    EyeOff,
    FolderInput,
    Gamepad2,
    Shield,
    Timer,
    Zap
  } from 'lucide-svelte'
  import { autoHideDelayStore, homeAutoHideStore, tStore } from '../../store'
  import BentoCard from '../../components/BentoCard.svelte'
  import SegmentedControl from '../../components/SegmentedControl.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'
  import ToggleSwitch from '../../components/ToggleSwitch.svelte'

  const delayOptions = [
    { value: '5', label: '5s' },
    { value: '10', label: '10s' },
    { value: '15', label: '15s' },
    { value: '30', label: '30s' }
  ]

  let activeDelayPreset = $derived(
    ['5', '10', '15', '30'].includes(String($autoHideDelayStore))
      ? String($autoHideDelayStore)
      : ''
  )
</script>

<BentoCard variant="group">
  <SettingItem
    icon={EyeOff}
    badgeColor="blue"
    label={$tStore('onboarding.behavior_autohide_title')}
    description={$tStore('onboarding.behavior_autohide_desc')}
  >
    <ToggleSwitch
      bind:checked={$homeAutoHideStore}
      ariaLabel={$tStore('onboarding.behavior_autohide_title')}
    />
  </SettingItem>

  <SettingItem
    icon={ClockIcon}
    badgeColor="cyan"
    label={$tStore('onboarding.behavior_delay_title')}
    description={$tStore('onboarding.behavior_delay_desc')}
    flexCol={true}
    disabled={!$homeAutoHideStore}
  >
    <SegmentedControl
      size="sm"
      fullWidth={true}
      options={delayOptions}
      value={activeDelayPreset}
      onchange={(val) => {
        const sec = parseInt(val, 10)
        if (!isNaN(sec)) $autoHideDelayStore = sec
      }}
    />
  </SettingItem>
</BentoCard>

<BentoCard variant="group">
  <SettingItem
    icon={Timer}
    badgeColor="amber"
    label={$tStore('onboarding.behavior_lock_title')}
    description={$tStore('onboarding.behavior_lock_desc')}
  />
  <SettingItem
    icon={FolderInput}
    badgeColor="emerald"
    label={$tStore('onboarding.behavior_shelf_title')}
    description={$tStore('onboarding.behavior_shelf_desc')}
  />
  <SettingItem
    icon={Bell}
    badgeColor="rose"
    label={$tStore('onboarding.behavior_notif_title')}
    description={$tStore('onboarding.behavior_notif_desc')}
  />
  <SettingItem
    icon={Gamepad2}
    badgeColor="purple"
    label={$tStore('onboarding.behavior_gamemode_title')}
    description={$tStore('onboarding.behavior_gamemode_desc')}
  />
  <SettingItem
    icon={Zap}
    badgeColor="amber"
    label={$tStore('onboarding.behavior_lowspec_title')}
    description={$tStore('onboarding.behavior_lowspec_desc')}
  />
  <SettingItem
    icon={Shield}
    badgeColor="blue"
    label={$tStore('onboarding.behavior_privacy_title')}
    description={$tStore('onboarding.behavior_privacy_desc')}
  />
</BentoCard>
