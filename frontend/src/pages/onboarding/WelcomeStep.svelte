<script lang="ts">
  import { Globe, Layers, LayoutGrid, User } from 'lucide-svelte'
  import {
    availableLocalesStore,
    localeStore,
    tStore,
    userNameStore
  } from '../../store'
  import BentoCard from '../../components/BentoCard.svelte'
  import CustomSelect from '../../components/CustomSelect.svelte'
  import OnboardingDiagrams from '../../illustrations/onboarding/OnboardingDiagrams.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'

  let localeOptions = $derived(
    $availableLocalesStore.map((l) => ({
      value: l.id,
      label: l.name,
      flag: l.flag || l.id
    }))
  )
</script>

<div class="onboarding-inputs-grid">
  <BentoCard variant="bento" class="onboarding-field-card">
    <label for="onboarding-locale-select" class="field-card-label">
      {$tStore('settings.language_label')}
    </label>
    <div id="onboarding-locale-select">
      <CustomSelect
        options={localeOptions}
        bind:value={$localeStore}
        fullWidth={true}
      />
    </div>
  </BentoCard>

  <BentoCard variant="bento" class="onboarding-field-card">
    <label for="onboarding-name-input" class="field-card-label">
      {$tStore('onboarding.name_prompt')}
    </label>
    <div class="onboarding-input-wrapper">
      <User size={14} class="input-leading-icon" />
      <input
        id="onboarding-name-input"
        type="text"
        class="onboarding-name-field"
        autocomplete="name"
        placeholder={$tStore('onboarding.name_placeholder')}
        maxlength="20"
        bind:value={$userNameStore}
        onblur={() => {
          if (!$userNameStore || !$userNameStore.trim()) {
            $userNameStore = $tStore('appearance.user_placeholder')
          } else {
            $userNameStore = $userNameStore.trim()
          }
        }}
      />
    </div>
  </BentoCard>
</div>

<OnboardingDiagrams mode="welcome" />

<BentoCard variant="group">
  <SettingItem
    icon={Layers}
    badgeColor="cyan"
    label={$tStore('onboarding.welcome_overlay_title')}
    description={$tStore('onboarding.welcome_overlay_desc')}
  />
  <SettingItem
    icon={LayoutGrid}
    badgeColor="emerald"
    label={$tStore('onboarding.welcome_dock_title')}
    description={$tStore('onboarding.welcome_dock_desc')}
  />
  <SettingItem
    icon={Globe}
    badgeColor="blue"
    label={$tStore('onboarding.welcome_webapps_title')}
    description={$tStore('onboarding.welcome_webapps_desc')}
  />
</BentoCard>

<style src="../styles/onboarding/WelcomeStep.css"></style>
