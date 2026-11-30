<script lang="ts">
  import { Cloud, LogOut, Terminal } from 'lucide-svelte'
  import { tStore } from '../../store'
  import {
    completeGitHubDeviceAuth,
    disconnectGitHubAccount,
    githubStatusStore,
    googleAccountStore,
    signInGoogleAccount,
    signOutGoogleAccount,
    startGitHubDeviceAuth
  } from '../../stores/devIntegrationsStore'
  import BentoCard from '../../components/BentoCard.svelte'
  import BrandLogo from '../../components/BrandLogo.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'

  let isGoogleBusy = $state(false)
  let googleError = $state('')
  let isGitHubBusy = $state(false)
  let githubUserCode = $state('')
  let githubError = $state('')

  async function handleGoogleSignIn() {
    isGoogleBusy = true
    googleError = ''
    const res = await signInGoogleAccount()
    isGoogleBusy = false
    if (!res.ok && res.error) {
      googleError = res.error
    }
  }

  async function handleGitHubDeviceSignIn() {
    isGitHubBusy = true
    githubError = ''
    githubUserCode = ''
    const start = await startGitHubDeviceAuth()
    if (!start.ok || !start.info) {
      isGitHubBusy = false
      githubError = start.error || $tStore('account.github_failed')
      return
    }
    githubUserCode = start.info.userCode
    const done = await completeGitHubDeviceAuth(
      start.info.deviceCode,
      start.info.interval
    )
    isGitHubBusy = false
    githubUserCode = ''
    if (!done.ok && done.error) {
      githubError = done.error
    }
  }
</script>

<p class="onboarding-accounts-note">
  {$tStore('onboarding.accounts_optional_note')}
</p>

<BentoCard variant="group">
  {#if $googleAccountStore.connected}
    <SettingItem
      icon={Cloud}
      badgeColor="blue"
      label={$googleAccountStore.name || $googleAccountStore.email}
      description={$googleAccountStore.email}
    >
      <button
        type="button"
        class="onboarding-account-ghost-btn danger"
        onclick={() => void signOutGoogleAccount()}
      >
        <LogOut size={14} />
        <span>{$tStore('account.sign_out')}</span>
      </button>
    </SettingItem>
  {:else}
    <SettingItem
      icon={Cloud}
      badgeColor="blue"
      label={$tStore('account.google_title')}
      description={$tStore('onboarding.accounts_google_desc')}
      flexCol={true}
    >
      <button
        type="button"
        class="onboarding-oauth-btn google"
        disabled={isGoogleBusy}
        onclick={handleGoogleSignIn}
      >
        <BrandLogo name="google" size={16} />
        <span>
          {isGoogleBusy
            ? $tStore('account.signing_in')
            : $tStore('account.sign_in_google')}
        </span>
      </button>
    </SettingItem>
  {/if}
  {#if googleError}
    <p class="onboarding-account-error" role="alert">
      {googleError}
    </p>
  {/if}
</BentoCard>

<BentoCard variant="group">
  {#if $githubStatusStore.connected}
    <SettingItem
      icon={Terminal}
      badgeColor="purple"
      label={`@${$githubStatusStore.username}`}
      description={$tStore('account.github_connected_sub')}
    >
      <button
        type="button"
        class="onboarding-account-ghost-btn danger"
        onclick={() => void disconnectGitHubAccount()}
      >
        <LogOut size={14} />
        <span>{$tStore('account.disconnect')}</span>
      </button>
    </SettingItem>
  {:else}
    <SettingItem
      icon={Terminal}
      badgeColor="purple"
      label={$tStore('account.github_title')}
      description={$tStore('onboarding.accounts_github_desc')}
      flexCol={true}
    >
      <button
        type="button"
        class="onboarding-oauth-btn github"
        disabled={isGitHubBusy}
        onclick={handleGitHubDeviceSignIn}
      >
        <BrandLogo name="github" size={16} />
        <span>
          {isGitHubBusy
            ? $tStore('account.waiting_github')
            : $tStore('account.sign_in_github')}
        </span>
      </button>

      {#if githubUserCode}
        <div class="onboarding-device-code-box">
          <span class="onboarding-device-code-label">
            {$tStore('account.device_code_label')}
          </span>
          <code class="onboarding-device-code-value">
            {githubUserCode}
          </code>
        </div>
      {/if}
    </SettingItem>
  {/if}
  {#if githubError}
    <p class="onboarding-account-error" role="alert">
      {githubError}
    </p>
  {/if}
</BentoCard>

<style src="../styles/onboarding/AccountsStep.css"></style>
