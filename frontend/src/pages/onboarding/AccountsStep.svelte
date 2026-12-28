<script lang="ts">
  import { onMount } from 'svelte'
  import { AlertTriangle, Cpu, LogOut } from 'lucide-svelte'
  import { tStore } from '../../store'
  import {
    aiAgentIntegrationsStore,
    completeGitHubDeviceAuth,
    connectAIAgent,
    disconnectAIAgent,
    disconnectGitHubAccount,
    githubStatusStore,
    googleAccountStore,
    signInGoogleAccount,
    signOutGoogleAccount,
    startGitHubDeviceAuth
  } from '../../stores/devIntegrationsStore'
  import {
    googleCalendarStatusStore,
    refreshGoogleCalendarStatus,
    connectGoogleCalendar,
    disconnectGoogleCalendar
  } from '../../stores/calendarStore'
  import BentoCard from '../../components/BentoCard.svelte'
  import BrandLogo, {
    type BrandLogoName
  } from '../../components/icons/BrandLogo.svelte'
  import SettingItem from '../../components/settings/SettingItem.svelte'

  let isGoogleBusy = $state(false)
  let googleError = $state('')
  let isGcalBusy = $state(false)
  let gcalError = $state('')
  let isGitHubBusy = $state(false)

  onMount(() => {
    void refreshGoogleCalendarStatus()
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
  let githubUserCode = $state('')
  let githubCodeCopied = $state(false)
  let githubError = $state('')

  function handleCopyGitHubCode() {
    if (!githubUserCode) return
    navigator.clipboard?.writeText(githubUserCode).catch(() => {})
    githubCodeCopied = true
    setTimeout(() => {
      githubCodeCopied = false
    }, 1500)
  }
  let busyAgentId = $state<string | null>(null)
  let agentError = $state('')

  function getAgentLogoName(id: string): BrandLogoName {
    const key = id.toLowerCase()
    if (key.includes('claude')) return 'claude'
    if (key.includes('codex') || key.includes('openai')) return 'codex'
    if (key.includes('antigravity')) return 'antigravity'
    if (key.includes('freebuff')) return 'freebuff'
    return 'cursor'
  }

  async function handleToggleAgentHook(agentId: string, connected: boolean) {
    busyAgentId = agentId
    agentError = ''
    const res = connected
      ? await disconnectAIAgent(agentId)
      : await connectAIAgent(agentId)
    busyAgentId = null
    if (!res.ok && res.error) {
      agentError = res.error
    }
  }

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

<BentoCard variant="group">
  {#if $googleAccountStore.connected}
    <SettingItem
      badgeColor="surface"
      label={$googleAccountStore.name || $googleAccountStore.email}
      description={$googleAccountStore.email}
    >
      {#snippet iconSlot()}
        <BrandLogo name="google" size={16} />
      {/snippet}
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
      badgeColor="surface"
      label={$tStore('account.google_title')}
      description={$tStore('onboarding.accounts_google_desc')}
      flexCol={true}
    >
      {#snippet iconSlot()}
        <BrandLogo name="google" size={16} />
      {/snippet}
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
  {#if $googleCalendarStatusStore.connected}
    <SettingItem
      badgeColor="surface"
      label={$tStore('account.gcal_title')}
      description={$googleCalendarStatusStore.email ||
        $tStore('account.gcal_desc')}
    >
      {#snippet iconSlot()}
        <BrandLogo name="google-calendar" size={16} />
      {/snippet}
      <button
        type="button"
        class="onboarding-account-ghost-btn danger"
        disabled={isGcalBusy}
        onclick={handleGcalDisconnect}
      >
        <LogOut size={14} />
        <span>{$tStore('account.gcal_disconnect')}</span>
      </button>
    </SettingItem>
  {:else}
    <SettingItem
      badgeColor="surface"
      label={$tStore('account.gcal_title')}
      description={$tStore('account.gcal_desc')}
      flexCol={true}
    >
      {#snippet iconSlot()}
        <BrandLogo name="google-calendar" size={16} />
      {/snippet}
      <button
        type="button"
        class="onboarding-oauth-btn google"
        disabled={isGcalBusy}
        onclick={handleGcalConnect}
      >
        <BrandLogo name="google-calendar" size={16} />
        <span>
          {isGcalBusy
            ? $tStore('account.gcal_connecting')
            : $tStore('account.gcal_connect')}
        </span>
      </button>
    </SettingItem>
    <p class="onboarding-account-warning" role="note">
      <AlertTriangle size={14} class="onboarding-account-warning-icon" />
      <span>{$tStore('account.google_testing_warning')}</span>
    </p>
  {/if}
  {#if gcalError}
    <p class="onboarding-account-error" role="alert">
      {gcalError}
    </p>
  {/if}
</BentoCard>

<BentoCard variant="group">
  {#if $githubStatusStore.connected}
    <SettingItem
      badgeColor="surface"
      label={`@${$githubStatusStore.username}`}
      description={$tStore('common.connected')}
    >
      {#snippet iconSlot()}
        <BrandLogo name="github" size={16} />
      {/snippet}
      <button
        type="button"
        class="onboarding-account-ghost-btn danger"
        onclick={() => void disconnectGitHubAccount()}
      >
        <LogOut size={14} />
        <span>{$tStore('common.disconnect')}</span>
      </button>
    </SettingItem>
  {:else}
    <SettingItem
      badgeColor="surface"
      label={$tStore('account.github_title')}
      description={$tStore('onboarding.accounts_github_desc')}
      flexCol={true}
    >
      {#snippet iconSlot()}
        <BrandLogo name="github" size={16} />
      {/snippet}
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
          <button
            type="button"
            class="onboarding-account-ghost-btn"
            onclick={handleCopyGitHubCode}
          >
            {githubCodeCopied ? $tStore('common.copied') : $tStore('common.copy')}
          </button>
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

{#if $aiAgentIntegrationsStore.length > 0}
  <BentoCard variant="group">
    <SettingItem
      icon={Cpu}
      badgeColor="amber"
      label={$tStore('devhub.agents_section')}
      description={$tStore('onboarding.accounts_agents_desc')}
    />
    {#each $aiAgentIntegrationsStore as agent (agent.id)}
      <SettingItem
        label={agent.name}
        description={agent.connected
          ? $tStore('common.connected')
          : agent.detected
            ? $tStore('devhub.agents_not_connected')
            : $tStore('devhub.agents_not_found')}
      >
        {#snippet iconSlot()}
          <BrandLogo name={getAgentLogoName(agent.id)} size={16} />
        {/snippet}
        <button
          type="button"
          class="onboarding-account-ghost-btn"
          class:danger={agent.connected}
          disabled={busyAgentId === agent.id ||
            (!agent.detected && !agent.connected)}
          onclick={() => void handleToggleAgentHook(agent.id, agent.connected)}
        >
          {#if agent.connected}
            {$tStore('common.disconnect')}
          {:else if !agent.detected}
            {$tStore('devhub.agents_not_found_short')}
          {:else}
            {$tStore('devhub.agents_connect')}
          {/if}
        </button>
      </SettingItem>
    {/each}
    {#if $aiAgentIntegrationsStore.some((a) => a.id === 'freebuff')}
      <p class="onboarding-account-note">
        {$tStore('devhub.agents_freebuff_note')}
      </p>
    {/if}
    {#if agentError}
      <p class="onboarding-account-error" role="alert">
        {agentError}
      </p>
    {/if}
  </BentoCard>
{/if}

<style src="../styles/onboarding/AccountsStep.css"></style>
