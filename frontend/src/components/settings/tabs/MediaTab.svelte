<!--
  @component MediaTab
  @description Media player auto-hide and synchronized lyrics preferences.
-->
<script lang="ts">
  import { AlignLeft, Music } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import { mediaAutoHideStore, lyricsEnabledStore, tStore } from '../../../store'
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.autohide_media_label')}
      icon={Music}
      isDefault={$mediaAutoHideStore === mediaAutoHideStore.defaultValue}
      onReset={() => mediaAutoHideStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$mediaAutoHideStore}
        ariaLabel={$tStore('settings.autohide_media_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.lyrics_enabled_label')}
      description={$tStore('settings.lyrics_enabled_desc')}
      icon={AlignLeft}
      isDefault={$lyricsEnabledStore === lyricsEnabledStore.defaultValue}
      onReset={() => lyricsEnabledStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$lyricsEnabledStore}
        ariaLabel={$tStore('settings.lyrics_enabled_label')}
      />
    </SettingItem>
  </BentoCard>
</div>
