<!--
  @component AccountTab
  @description Settings tab hosting Google Sign-In + Cloud Sync,
  GitHub Sign-In, and Windows DPAPI-encrypted AI provider keys.
-->
<script lang="ts">
  import { onMount } from 'svelte'
  import {
    AlertTriangle,
    Check,
    CloudDownload,
    CloudUpload,
    Copy,
    LogOut,
    Trash2
  } from 'lucide-svelte'
  import FluentSettings from '~icons/fluent/settings-16-filled'
  import FluentCalendar from '~icons/fluent/calendar-16-filled'
  import FluentFlashcards from '~icons/fluent/hat-graduation-16-filled'
  import FluentRoutines from '~icons/fluent/task-list-square-ltr-16-filled'
  import FluentTimer from '~icons/fluent/timer-16-filled'
  import FluentNotes from '~icons/fluent/document-text-16-filled'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import SettingItem from '../SettingItem.svelte'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import BrandLogo from '../../icons/BrandLogo.svelte'
  import {
    autoCloudBackupStore,
    cloudSyncCategoriesStore,
    tStore
  } from '../../../store'
  import {
    googleAccountStore,
    initDevIntegrations,
    signInGoogleAccount,
    signOutGoogleAccount,
    pushCloudBackup,
    pullCloudBackup,
    deleteCloudBackup,
    maybeRunAutoCloudBackup
  } from '../../../stores/devIntegrationsStore'
  import {
    googleCalendarStatusStore,
    refreshGoogleCalendarStatus,
    connectGoogleCalendar,
    disconnectGoogleCalendar
  } from '../../../stores/calendarStore'

  let isGoogleBusy = $state(false)
  let isSyncBusy = $state(false)
  let isGcalBusy = $state(false)
  let googleFeedback = $state('')
  let googleError = $state('')
  let gcalError = $state('')
  let uidCopied = $state(false)
  let uidCopyTimer: ReturnType<typeof setTimeout> | null = null

  let firebaseUid = $derived(
    (($googleAccountStore as { firebaseUid?: string }).firebaseUid ?? '').trim()
  )

  async function copyFirebaseUid() {
    if (!firebaseUid) return
    try {
      await navigator.clipboard.writeText(firebaseUid)
      uidCopied = true
      if (uidCopyTimer) clearTimeout(uidCopyTimer)
      uidCopyTimer = setTimeout(() => {
        uidCopied = false
      }, 1800)
    } catch {
      // Clipboard API unavailable
    }
  }

  onMount(() => {
    void initDevIntegrations().then(() => {
      void maybeRunAutoCloudBackup()
    })
    void refreshGoogleCalendarStatus()
    return () => {
      if (cooldownInterval) {
        clearInterval(cooldownInterval)
        cooldownInterval = null
      }
      if (uidCopyTimer) {
        clearTimeout(uidCopyTimer)
        uidCopyTimer = null
      }
    }
  })

  async function handleGcalConnect() {
    isGcalBusy = true
    gcalError = ''
    try {
      await connectGoogleCalendar()
    } catch (err) {
      gcalError = err instanceof Error ? err.message : String(err)
    } finally {
      isGcalBusy = false
    }
  }

  async function handleGcalDisconnect() {
    isGcalBusy = true
    gcalError = ''
    try {
      await disconnectGoogleCalendar()
    } catch (err) {
      gcalError = err instanceof Error ? err.message : String(err)
    } finally {
      isGcalBusy = false
    }
  }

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
    if (res.ok) {
      void maybeRunAutoCloudBackup(true)
    } else if (res.error) {
      googleError = res.error
    }
  }

  function handleAutoBackupToggle(checked: boolean) {
    autoCloudBackupStore.set(checked)
    if (checked) {
      void maybeRunAutoCloudBackup(true)
    }
  }

  const SYNC_CATEGORIES = [
    {
      id: 'settings',
      labelKey: 'account.sync_cat_settings',
      icon: FluentSettings
    },
    {
      id: 'calendar',
      labelKey: 'account.sync_cat_calendar',
      icon: FluentCalendar
    },
    {
      id: 'flashcards',
      labelKey: 'account.sync_cat_flashcards',
      icon: FluentFlashcards
    },
    {
      id: 'habits',
      labelKey: 'account.sync_cat_habits',
      icon: FluentRoutines
    },
    { id: 'timer', labelKey: 'account.sync_cat_timer', icon: FluentTimer },
    { id: 'notes', labelKey: 'account.sync_cat_notes', icon: FluentNotes }
  ] as const

  const SYNC_COOLDOWN_SEC = 5
  const RESTORE_COOLDOWN_SEC = 15

  let selectedSyncKeys = $derived($cloudSyncCategoriesStore ?? [])
  let syncCooldownSec = $state(0)
  let restoreCooldownSec = $state(0)
  let cooldownInterval: ReturnType<typeof setInterval> | null = null
  let versionMismatch = $state<{
    cloudVersion: string
    localVersion: string
  } | null>(null)
  let confirmDeleteBackup = $state(false)
  let isDeletingBackup = $state(false)

  function ensureCooldownTicker() {
    if (cooldownInterval) return
    cooldownInterval = setInterval(() => {
      if (syncCooldownSec > 0) syncCooldownSec -= 1
      if (restoreCooldownSec > 0) restoreCooldownSec -= 1
      if (syncCooldownSec <= 0 && restoreCooldownSec <= 0 && cooldownInterval) {
        clearInterval(cooldownInterval)
        cooldownInterval = null
      }
    }, 1000)
  }

  function startSyncCooldown(seconds = SYNC_COOLDOWN_SEC) {
    syncCooldownSec = Math.max(syncCooldownSec, seconds)
    ensureCooldownTicker()
  }

  function startRestoreCooldown(seconds = RESTORE_COOLDOWN_SEC) {
    restoreCooldownSec = Math.max(restoreCooldownSec, seconds)
    ensureCooldownTicker()
  }

  function toggleSyncCategory(id: string) {
    cloudSyncCategoriesStore.update((prev) => {
      const list = Array.isArray(prev) ? prev : []
      return list.includes(id)
        ? list.filter((k) => k !== id)
        : [...list, id]
    })
  }

  async function handlePushSync() {
    if (isSyncBusy || syncCooldownSec > 0 || selectedSyncKeys.length === 0) return
    isSyncBusy = true
    googleError = ''
    googleFeedback = ''
    versionMismatch = null
    const res = await pushCloudBackup(selectedSyncKeys)
    isSyncBusy = false
    if (res.ok) {
      googleFeedback =
        res.result?.message === 'ALREADY_UP_TO_DATE'
          ? $tStore('account.sync_up_to_date')
          : $tStore('account.sync_pushed')
      startSyncCooldown(SYNC_COOLDOWN_SEC)
    } else if (res.error) {
      googleError = res.error
    }
  }

  async function handlePullSync(force = false) {
    if (isSyncBusy || restoreCooldownSec > 0 || selectedSyncKeys.length === 0)
      return
    isSyncBusy = true
    googleError = ''
    googleFeedback = ''
    versionMismatch = null
    const res = await pullCloudBackup(selectedSyncKeys, force)
    isSyncBusy = false
    if (res.ok) {
      googleFeedback = $tStore('account.sync_pulled')
      startRestoreCooldown(RESTORE_COOLDOWN_SEC)
    } else if (res.versionMismatch) {
      versionMismatch = res.versionMismatch
    } else if (res.error) {
      googleError = res.error
    }
  }

  async function handleDeleteBackup() {
    if (isDeletingBackup) return
    isDeletingBackup = true
    googleError = ''
    googleFeedback = ''
    const res = await deleteCloudBackup()
    isDeletingBackup = false
    confirmDeleteBackup = false
    if (res.ok) {
      googleFeedback = $tStore('account.delete_backup_done')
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
          <div class="sync-stack">
            <div class="sync-categories-row" role="group" aria-label={$tStore('account.cloud_backup_label')}>
              {#each SYNC_CATEGORIES as cat (cat.id)}
                {@const isChecked = selectedSyncKeys.includes(cat.id)}
                {@const CatIcon = cat.icon}
                <button
                  type="button"
                  class="sync-category-pill"
                  class:is-active={isChecked}
                  aria-pressed={isChecked}
                  onclick={() => toggleSyncCategory(cat.id)}
                >
                  <CatIcon width={16} height={16} aria-hidden="true" />
                  <span class="sync-category-label">{$tStore(cat.labelKey)}</span>
                </button>
              {/each}
            </div>
            <div class="account-actions-row">
              <button
                type="button"
                class="account-action-btn primary"
                disabled={isSyncBusy ||
                  syncCooldownSec > 0 ||
                  selectedSyncKeys.length === 0}
                onclick={handlePushSync}
              >
                <CloudUpload size={14} />
                <span>
                  {$tStore('account.sync_now')}{syncCooldownSec > 0
                    ? ` (${syncCooldownSec}s)`
                    : ''}
                </span>
              </button>
              <button
                type="button"
                class="account-action-btn"
                disabled={isSyncBusy ||
                  restoreCooldownSec > 0 ||
                  selectedSyncKeys.length === 0}
                onclick={() => void handlePullSync(false)}
              >
                <CloudDownload size={14} />
                <span>
                  {$tStore('account.restore_cloud')}{restoreCooldownSec > 0
                    ? ` (${restoreCooldownSec}s)`
                    : ''}
                </span>
              </button>
            </div>
            {#if versionMismatch}
              <div class="account-warning inline" role="alert">
                <AlertTriangle size={14} class="account-warning-icon" />
                <div class="account-warning-body">
                  <span>
                    {$tStore('account.sync_version_warning', {
                      cloudVersion: versionMismatch.cloudVersion,
                      localVersion: versionMismatch.localVersion
                    })}
                  </span>
                  <div class="account-warning-actions">
                    <button
                      type="button"
                      class="account-ghost-btn account-uid-copy"
                      disabled={isSyncBusy}
                      onclick={() => void handlePullSync(true)}
                    >
                      {$tStore('account.sync_restore_anyway')}
                    </button>
                    <button
                      type="button"
                      class="account-ghost-btn account-uid-copy"
                      onclick={() => (versionMismatch = null)}
                    >
                      {$tStore('common.cancel')}
                    </button>
                  </div>
                </div>
              </div>
            {/if}
            {#if googleFeedback}
              <p class="account-feedback inline">{googleFeedback}</p>
            {/if}
            {#if googleError}
              <p class="account-error inline" role="alert">{googleError}</p>
            {/if}
          </div>
        </SettingItem>

        <SettingItem
          label={$tStore('account.auto_backup_label')}
          description={$tStore('account.auto_backup_desc')}
        >
          <ToggleSwitch
            checked={$autoCloudBackupStore}
            ariaLabel={$tStore('account.auto_backup_label')}
            onchange={handleAutoBackupToggle}
          />
        </SettingItem>

        <SettingItem
          label={$tStore('account.delete_backup_label')}
          description={confirmDeleteBackup
            ? $tStore('account.delete_backup_confirm')
            : $tStore('account.delete_backup_desc')}
        >
          {#if confirmDeleteBackup}
            <div class="account-warning-actions">
              <button
                type="button"
                class="account-ghost-btn danger account-uid-copy"
                disabled={isDeletingBackup}
                onclick={handleDeleteBackup}
              >
                <Trash2 size={14} />
                <span>{$tStore('account.delete_backup_btn')}</span>
              </button>
              <button
                type="button"
                class="account-ghost-btn account-uid-copy"
                disabled={isDeletingBackup}
                onclick={() => (confirmDeleteBackup = false)}
              >
                <span>{$tStore('common.cancel')}</span>
              </button>
            </div>
          {:else}
            <button
              type="button"
              class="account-ghost-btn danger account-uid-copy"
              onclick={() => (confirmDeleteBackup = true)}
            >
              <Trash2 size={14} />
              <span>{$tStore('account.delete_backup_btn')}</span>
            </button>
          {/if}
        </SettingItem>
      {/if}

      {#if firebaseUid}
        <SettingItem
          label={$tStore('account.support_id_label')}
          description={$tStore('account.support_id_desc')}
          flexCol={true}
        >
          <div class="account-uid-row">
            <code class="account-uid-value">{firebaseUid}</code>
            <button
              type="button"
              class="account-ghost-btn account-uid-copy"
              onclick={copyFirebaseUid}
            >
              {#if uidCopied}
                <Check size={14} />
                <span>{$tStore('common.copied')}</span>
              {:else}
                <Copy size={14} />
                <span>{$tStore('common.copy')}</span>
              {/if}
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
          <span>
            {isGoogleBusy
              ? $tStore('account.signing_in')
              : $tStore('account.sign_in_google')}
          </span>
        </button>
      </SettingItem>
    {/if}

    {#if !$googleAccountStore.cloudSyncReady && googleError}
      <p class="account-error" role="alert">{googleError}</p>
    {/if}
  </BentoCard>

  <SettingSectionHeader title={$tStore('account.gcal_section')} />

  <BentoCard variant="group">
    {#if $googleCalendarStatusStore.connected}
      <SettingItem
        label={$tStore('account.gcal_title')}
        description={$googleCalendarStatusStore.email ||
          $tStore('account.gcal_desc')}
      >
        {#snippet iconSlot()}
          <BrandLogo name="google-calendar" size={16} />
        {/snippet}
        <button
          type="button"
          class="account-ghost-btn danger"
          disabled={isGcalBusy}
          onclick={handleGcalDisconnect}
        >
          <LogOut size={14} />
          <span>{$tStore('account.gcal_disconnect')}</span>
        </button>
      </SettingItem>
    {:else}
      <SettingItem
        label={$tStore('account.gcal_title')}
        description={$tStore('account.gcal_desc')}
        flexCol={true}
      >
        {#snippet iconSlot()}
          <BrandLogo name="google-calendar" size={16} />
        {/snippet}
        <button
          type="button"
          class="oauth-brand-btn google"
          disabled={isGcalBusy}
          onclick={handleGcalConnect}
        >
          <span>
            {isGcalBusy
              ? $tStore('account.gcal_connecting')
              : $tStore('account.gcal_connect')}
          </span>
        </button>
      </SettingItem>
      <p class="account-warning" role="note">
        <AlertTriangle size={14} class="account-warning-icon" />
        <span>{$tStore('account.google_testing_warning')}</span>
      </p>
    {/if}

    {#if gcalError}
      <p class="account-error" role="alert">{gcalError}</p>
    {/if}
  </BentoCard>
</div>

<style src="../../styles/settings/AccountTab.css"></style>
