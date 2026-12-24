<!--
  @component AccountTab
  @description Settings tab hosting Google Sign-In + Cloud Sync,
  GitHub Sign-In, and Windows DPAPI-encrypted AI provider keys.
-->
<script lang="ts">
  import { onMount } from 'svelte'
  import {
    AlertTriangle,
    CloudDownload,
    CloudUpload,
    LogOut
  } from 'lucide-svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import SettingItem from '../SettingItem.svelte'
  import BentoCard from '../../BentoCard.svelte'
  import BrandLogo from '../../icons/BrandLogo.svelte'
  import { tStore } from '../../../store'
  import {
    googleAccountStore,
    initDevIntegrations,
    signInGoogleAccount,
    signOutGoogleAccount,
    pushCloudBackup,
    pullCloudBackup
  } from '../../../stores/devIntegrationsStore'

  let isGoogleBusy = $state(false)
  let isSyncBusy = $state(false)
  let googleFeedback = $state('')
  let googleError = $state('')

  onMount(() => {
    void initDevIntegrations()
  })

  function formatSyncTime(unixSec: number): string {
    if (!unixSec) return $tStore('account.never_synced')
    return new Date(unixSec * 1000).toLocaleString()
  }

  async function handleGoogleSignIn() {
    isGoogleBusy = true
    googleError = ''
    googleFeedback = ''
    const res = await signInGoogleAccount()
    isGoogleBusy = false
    if (!res.ok && res.error) {
      googleError = res.error
    }
  }

  async function handlePushSync() {
    isSyncBusy = true
    googleError = ''
    googleFeedback = ''
    const res = await pushCloudBackup()
    isSyncBusy = false
    if (res.ok) {
      googleFeedback = $tStore('account.sync_pushed')
    } else if (res.error) {
      googleError = res.error
    }
  }

  async function handlePullSync() {
    isSyncBusy = true
    googleError = ''
    googleFeedback = ''
    const res = await pullCloudBackup()
    isSyncBusy = false
    if (res.ok) {
      googleFeedback = $tStore('account.sync_pulled')
    } else if (res.error) {
      googleError = res.error
    }
  }
</script>

<div class="setting-group" data-vinta="account-tab">
  <SettingSectionHeader title={$tStore('account.google_section')} />

  <BentoCard variant="group">
    {#if $googleAccountStore.connected}
      <SettingItem
        label={$googleAccountStore.name || $googleAccountStore.email}
        description="{$googleAccountStore.email} · {formatSyncTime(
          $googleAccountStore.lastCloudSyncAt
        )}"
      >
        {#snippet iconSlot()}
          <BrandLogo name="google" size={16} />
        {/snippet}
        <button
          type="button"
          class="account-ghost-btn danger"
          onclick={() => void signOutGoogleAccount()}
        >
          <LogOut size={14} />
          <span>{$tStore('account.sign_out')}</span>
        </button>
      </SettingItem>

      {#if $googleAccountStore.cloudSyncReady}
        <SettingItem
          label={$tStore('account.cloud_backup_label')}
          description={$tStore('account.cloud_backup_desc')}
          flexCol={true}
        >
          <div class="account-actions-row">
            <button
              type="button"
              class="account-action-btn primary"
              disabled={isSyncBusy}
              onclick={handlePushSync}
            >
              <CloudUpload size={14} />
              <span>{$tStore('account.sync_now')}</span>
            </button>
            <button
              type="button"
              class="account-action-btn"
              disabled={isSyncBusy}
              onclick={handlePullSync}
            >
              <CloudDownload size={14} />
              <span>{$tStore('account.restore_cloud')}</span>
            </button>
          </div>
        </SettingItem>
      {/if}
    {:else}
      <SettingItem
        label={$tStore('account.google_title')}
        description={$tStore('account.google_desc')}
        flexCol={true}
      >
        {#snippet iconSlot()}
          <BrandLogo name="google" size={16} />
        {/snippet}
        <button
          type="button"
          class="oauth-brand-btn google"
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
      <p class="account-warning" role="note">
        <AlertTriangle size={14} class="account-warning-icon" />
        <span>{$tStore('account.google_testing_warning')}</span>
      </p>
    {/if}

    {#if googleFeedback}
      <p class="account-feedback">{googleFeedback}</p>
    {/if}
    {#if googleError}
      <p class="account-error" role="alert">{googleError}</p>
    {/if}
  </BentoCard>
</div>

<style src="../../styles/settings/AccountTab.css"></style>
