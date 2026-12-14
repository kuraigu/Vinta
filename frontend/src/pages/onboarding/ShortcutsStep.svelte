<script lang="ts">
  import { Gamepad2, Monitor, ShieldAlert } from 'lucide-svelte'
  import {
    appsLauncherHotkeyStore,
    desktopAppsHotkeyStore,
    globalHotkeyStore,
    modeSwitchHotkeyStore,
    omniSearchHotkeyStore,
    quickNotesHotkeyStore,
    tStore
  } from '../../store'
  import BentoCard from '../../components/BentoCard.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'
</script>

<div class="onboarding-hotkey-grid">
  <BentoCard variant="bento" class="hotkey-chip-card">
    <span class="hotkey-chip-label">{$tStore('onboarding.hotkey_toggle')}</span>
    <kbd class="kbd-pill">{$globalHotkeyStore || 'Alt+Shift+V'}</kbd>
  </BentoCard>

  <BentoCard variant="bento" class="hotkey-chip-card">
    <span class="hotkey-chip-label">{$tStore('onboarding.hotkey_mode')}</span>
    <kbd class="kbd-pill">{$modeSwitchHotkeyStore || 'Alt+Shift+D'}</kbd>
  </BentoCard>

  <BentoCard variant="bento" class="hotkey-chip-card">
    <span class="hotkey-chip-label">{$tStore('onboarding.hotkey_notes')}</span>
    <kbd class="kbd-pill">{$quickNotesHotkeyStore || 'Alt+Shift+N'}</kbd>
  </BentoCard>

  <BentoCard variant="bento" class="hotkey-chip-card">
    <span class="hotkey-chip-label">{$tStore('onboarding.hotkey_apps')}</span>
    <kbd class="kbd-pill">{$appsLauncherHotkeyStore || 'Alt+Shift+K'}</kbd>
  </BentoCard>

  <BentoCard variant="bento" class="hotkey-chip-card">
    <span class="hotkey-chip-label">{$tStore('onboarding.hotkey_desktop')}</span>
    <kbd class="kbd-pill">{$desktopAppsHotkeyStore || 'Alt+Shift+A'}</kbd>
  </BentoCard>

  <BentoCard variant="bento" class="hotkey-chip-card">
    <span class="hotkey-chip-label">{$tStore('onboarding.hotkey_search')}</span>
    <kbd class="kbd-pill">{$omniSearchHotkeyStore || 'Alt+Shift+P'}</kbd>
  </BentoCard>

  <BentoCard variant="bento" class="hotkey-chip-card">
    <span class="hotkey-chip-label">
      {$tStore('onboarding.hotkey_collapse')}
    </span>
    <kbd class="kbd-pill">Esc</kbd>
  </BentoCard>
</div>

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

<style src="../styles/onboarding/ShortcutsStep.css"></style>
