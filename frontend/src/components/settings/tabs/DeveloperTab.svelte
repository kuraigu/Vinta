<!--
  @component DeveloperTab
  @description GitHub OAuth connection and AI agent hook integrations.
-->
<script lang="ts">
  import { onMount } from 'svelte'
  import { Check, Copy, Cpu, LogOut } from 'lucide-svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import SettingItem from '../SettingItem.svelte'
  import BentoCard from '../../BentoCard.svelte'
  import BrandLogo, { type BrandLogoName } from '../../icons/BrandLogo.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import { tStore } from '../../../store'
  import {
    githubStatusStore,
    aiAgentHooksStore,
    aiAgentIntegrationsStore,
    initDevIntegrations,
    startGitHubDeviceAuth,
    completeGitHubDeviceAuth,
    cancelGitHubDeviceAuth,
    disconnectGitHubAccount,
    clearAIAgentHooks,
    connectAIAgent,
    disconnectAIAgent
  } from '../../../stores/devIntegrationsStore'

  let isGitHubBusy = $state(false)
  let githubUserCode = $state('')
  let copiedGitHubCode = $state(false)
  let githubError = $state('')
  let githubSignInAttempt = 0
  let includeGitHubNotifications = $state(true)
  let includeGitHubPrivateRepos = $state(false)

  let agentActionError = $state('')
  let busyAgentId = $state<string | null>(null)

  onMount(() => {
    void initDevIntegrations()
  })

  async function handleToggleAgentHook(agentId: string, connected: boolean) {
    busyAgentId = agentId
    agentActionError = ''
    const res = connected
      ? await disconnectAIAgent(agentId)
      : await connectAIAgent(agentId)
    busyAgentId = null
    if (!res.ok && res.error) {
      agentActionError = res.error
    }
  }

  function getAgentDescription(id: string, configPath: string): string {
    const descKey =
      id === 'claude'
        ? 'devhub.agents_claude_desc'
        : id === 'codex'
          ? 'devhub.agents_codex_desc'
          : id === 'antigravity'
            ? 'devhub.agents_antigravity_desc'
            : id === 'freebuff'
              ? 'devhub.agents_freebuff_desc'
              : 'devhub.agents_cursor_desc'
    return `${$tStore(descKey)} ${configPath}`
  }

  async function handleGitHubDeviceSignIn() {
    const attempt = ++githubSignInAttempt
    isGitHubBusy = true
    githubError = ''
    githubUserCode = ''
    const start = await startGitHubDeviceAuth({
      includeNotifications: includeGitHubNotifications,
      includePrivateRepos: includeGitHubPrivateRepos
    })
    if (attempt !== githubSignInAttempt) return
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
    if (attempt !== githubSignInAttempt) return
    isGitHubBusy = false
    githubUserCode = ''
    if (!done.ok && done.error) {
      githubError = done.error
    }
  }

  async function handleCancelGitHubSignIn() {
    githubSignInAttempt++
    isGitHubBusy = false
    githubUserCode = ''
    githubError = ''
    await cancelGitHubDeviceAuth()
  }

  async function copyGitHubDeviceCode() {
    if (!githubUserCode) return
    try {
      await navigator.clipboard.writeText(githubUserCode)
      copiedGitHubCode = true
      setTimeout(() => {
        copiedGitHubCode = false
      }, 1500)
    } catch {
      // Ignore clipboard permission errors
    }
  }

  function getAgentLogoName(id: string): BrandLogoName {
    const key = id.toLowerCase()
    if (key.includes('claude')) return 'claude'
    if (key.includes('codex') || key.includes('openai')) return 'codex'
    if (key.includes('antigravity')) return 'antigravity'
    if (key.includes('cursor')) return 'cursor'
    if (key.includes('freebuff')) return 'freebuff'
    return 'github'
  }
</script>

<div class="setting-group">
  <SettingSectionHeader title={$tStore('common.github')} />

  <BentoCard variant="group">
    {#if $githubStatusStore.connected}
      <SettingItem
        label="@{$githubStatusStore.username}"
        description={$tStore('common.connected')}
      >
        {#snippet iconSlot()}
          <BrandLogo name="github" size={16} />
        {/snippet}
        <button
          type="button"
          class="account-ghost-btn danger"
          onclick={() => void disconnectGitHubAccount()}
        >
          <LogOut size={14} />
          <span>{$tStore('common.disconnect')}</span>
        </button>
      </SettingItem>
    {:else}
      <SettingItem
        label={$tStore('account.github_title')}
        description={$tStore('account.github_desc')}
        flexCol={true}
      >
        {#snippet iconSlot()}
          <BrandLogo name="github" size={16} />
        {/snippet}
        <div class="account-gh-stack">
          <div class="account-gh-actions">
            <button
              type="button"
              class="oauth-brand-btn github"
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

            {#if isGitHubBusy}
              <button
                type="button"
                class="account-ghost-btn account-gh-cancel"
                onclick={handleCancelGitHubSignIn}
              >
                <span>{$tStore('common.cancel')}</span>
              </button>
            {/if}
          </div>

          {#if githubUserCode}
            <div class="device-code-box">
              <span class="device-code-label">
                {$tStore('account.device_code_label')}
              </span>
              <button
                type="button"
                class="account-ghost-btn"
                onclick={copyGitHubDeviceCode}
                aria-label={$tStore('devhub.copy_code')}
              >
                <code class="device-code-value">{githubUserCode}</code>
                {#if copiedGitHubCode}
                  <Check size={12} />
                {:else}
                  <Copy size={12} />
                {/if}
              </button>
            </div>
          {/if}
        </div>
      </SettingItem>

      <SettingItem
        label={$tStore('account.github_opt_notifications_label')}
        description={$tStore('account.github_opt_notifications_desc')}
      >
        <ToggleSwitch
          bind:checked={includeGitHubNotifications}
          ariaLabel={$tStore('account.github_opt_notifications_label')}
        />
      </SettingItem>

      <SettingItem
        label={$tStore('account.github_opt_private_label')}
        description={$tStore('account.github_opt_private_desc')}
      >
        <ToggleSwitch
          bind:checked={includeGitHubPrivateRepos}
          ariaLabel={$tStore('account.github_opt_private_label')}
        />
      </SettingItem>
    {/if}

    {#if githubError}
      <p class="account-error" role="alert">{githubError}</p>
    {/if}
  </BentoCard>

  <SettingSectionHeader title={$tStore('devhub.agents_section')} />
  <p class="account-section-note">{$tStore('devhub.agents_desc')}</p>

  <BentoCard variant="group">
    {#each $aiAgentIntegrationsStore as agent (agent.id)}
      <SettingItem
        label={agent.name}
        description={getAgentDescription(agent.id, agent.configPath)}
      >
        {#snippet iconSlot()}
          <BrandLogo name={getAgentLogoName(agent.id)} size={16} />
        {/snippet}
        <div class="account-agent-controls">
          <button
            type="button"
            class="account-ghost-btn"
            class:danger={agent.connected}
            disabled={busyAgentId === agent.id ||
              (!agent.detected && !agent.connected)}
            onclick={() =>
              void handleToggleAgentHook(agent.id, agent.connected)}
          >
            {#if agent.connected}
              {$tStore('common.disconnect')}
            {:else if !agent.detected}
              {$tStore('devhub.agents_not_found_short')}
            {:else}
              {$tStore('devhub.agents_connect')}
            {/if}
          </button>
        </div>
      </SettingItem>
    {/each}

    {#if ($aiAgentHooksStore?.sessions.length ?? 0) > 0}
      <SettingItem label={$tStore('devhub.hooks_title')} icon={Cpu}>
        <div class="account-agent-controls">
          <button
            type="button"
            class="account-ghost-btn danger"
            onclick={() => void clearAIAgentHooks()}
          >
            {$tStore('common.clear')}
          </button>
        </div>
      </SettingItem>
    {/if}

    {#if agentActionError}
      <p class="account-error" role="alert">{agentActionError}</p>
    {/if}
  </BentoCard>
  <p class="account-section-note">{$tStore('devhub.agents_footer_note')}</p>
  <p class="account-section-note">{$tStore('devhub.agents_logo_disclaimer')}</p>
</div>

<style src="../../styles/settings/AccountTab.css"></style>
