<script lang="ts">
  import { Gamepad2, Monitor, ShieldAlert } from 'lucide-svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'
  import ShortcutsTab from '../../components/settings/tabs/ShortcutsTab.svelte'
  import { tStore } from '../../store'
</script>

<ShortcutsTab />

<BentoCard variant="group">
  <SettingItem
    icon={Gamepad2}
    badgeColor="purple"
    label={$tStore('onboarding.limit_fullscreen_title')}
    description={$tStore('onboarding.limit_fullscreen_short')}
  />
  <SettingItem
    icon={ShieldAlert}
    badgeColor="rose"
    label={$tStore('onboarding.limit_admin_drm_title')}
    description={$tStore('onboarding.limit_admin_drm_desc')}
  />
  <SettingItem
    icon={Monitor}
    badgeColor="blue"
    label={$tStore('onboarding.limit_gpu_title')}
    description={$tStore('onboarding.limit_gpu_desc')}
  />
</BentoCard>
