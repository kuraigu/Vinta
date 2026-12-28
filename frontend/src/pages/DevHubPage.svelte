<!--
  @fileoverview Developer Hub page surfacing GitHub contributions, PRs, issues,
  notifications, and AI provider telemetry (Claude, OpenAI, Gemini, Antigravity).
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 330, h: 38, r: 16 },
    expanded: { w: ISLAND_WIDTH_TIERS.wide, h: 495, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  import { onMount, getContext } from 'svelte'
  import {
    AlertCircle,
    Bell,
    Check,
    ChevronRight,
    Copy,
    Cpu,
    Flame,
    FolderOpen,
    GitPullRequest,
    CircleDot,
    RefreshCw,
    Settings,
    Terminal,
    WifiOff,
    X
  } from 'lucide-svelte'
  import IslandPage from '../components/IslandPage.svelte'
  import SettingsPage, {
    config as settingsConfig
  } from './SettingsPage.svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import BentoGrid from '../components/BentoGrid.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import SettingSectionHeader from '../components/settings/SettingSectionHeader.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import HorizontalTabSelection, {
    type TabItem
  } from '../components/HorizontalTabSelection.svelte'
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../components/CustomContextMenu.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import { swipe } from '../utils/useSwipe'
  import BrandLogo, {
    type BrandLogoName
  } from '../components/icons/BrandLogo.svelte'
  import { activeSettingsTabStore, tStore } from '../store'
  import {
    githubStatusStore,
    githubDashboardStore,
    aiAgentHooksStore,
    aiAgentIntegrationsStore,
    devHubActiveTabStore,
    initDevIntegrations,
    startGitHubDeviceAuth,
    completeGitHubDeviceAuth,
    cancelGitHubDeviceAuth,
    refreshGitHubDashboard,
    refreshAIAgentHooks,
    clearAIAgentHooks,
    dismissAIAgentSession,
    triggerTestAIAgentHook,
    connectAIAgent,
    disconnectAIAgent
  } from '../stores/devIntegrationsStore'
  import {
    GetHooksSetupSnippet,
    OpenURL,
    RevealShelfFileInExplorer
  } from '../../bindings/Vinta/backend/app.js'

  let { expanded = false }: { expanded?: boolean } = $props()

  const navigate = getContext<
    | ((page: unknown, pageConfig: IslandConfig, expand?: boolean) => void)
    | undefined
  >('navigate')

  let ghSubTab = $state<'prs' | 'issues' | 'notifications'>('prs')
  let isRefreshing = $state(false)
  let isSigningIn = $state(false)
  let deviceUserCode = $state('')
  let copiedCode = $state(false)
  let copiedHooksConfig = $state(false)
  let copiedEndpoint = $state(false)
  let expandedSessionId = $state<string | null>(null)
  let testMenuCoords = $state<{ x: number; y: number } | null>(null)
  let hookMenuCoords = $state<{ x: number; y: number } | null>(null)

  const testMenuItems = $derived<ContextMenuItem[]>([
    {
      label: 'Claude Code · Editing',
      icon: Terminal,
      action: () => void triggerTestAIAgentHook('PreToolUse', 'Claude Code')
    },
    {
      label: 'Cursor · Needs Input',
      icon: AlertCircle,
      action: () => void triggerTestAIAgentHook('Notification', 'Cursor')
    },
    {
      label: 'Antigravity · Done',
      icon: Check,
      action: () => void triggerTestAIAgentHook('Stop', 'Antigravity')
    },
    {
      label: 'Freebuff · Running tool',
      icon: Terminal,
      action: () => void triggerTestAIAgentHook('PreToolUse', 'Freebuff')
    }
  ])

  const hookMenuItems = $derived<ContextMenuItem[]>([
    {
      label: 'Claude Code',
      icon: Terminal,
      action: () => void copyHooksConfig('claude')
    },
    {
      label: 'Freebuff',
      icon: Terminal,
      action: () => void copyHooksConfig('freebuff')
    }
  ])

  function openTestPingMenu(e: MouseEvent) {
    e.stopPropagation()
    const rect = (e.currentTarget as HTMLElement)?.getBoundingClientRect()
    testMenuCoords = rect
      ? { x: Math.round(rect.left), y: Math.round(rect.bottom + 6) }
      : { x: e.clientX, y: e.clientY }
  }

  function openHookConfigMenu(e: MouseEvent) {
    e.stopPropagation()
    const rect = (e.currentTarget as HTMLElement)?.getBoundingClientRect()
    hookMenuCoords = rect
      ? { x: Math.round(rect.left), y: Math.round(rect.bottom + 6) }
      : { x: e.clientX, y: e.clientY }
  }

  function toggleSessionExpanded(sessionId: string) {
    expandedSessionId = expandedSessionId === sessionId ? null : sessionId
  }

  type HookSessionDisplay = {
    projectName?: string
    workspace?: string
    title?: string
    agent?: string
    sessionId: string
  }

  function getSessionProjectTitle(sess: HookSessionDisplay): string {
    if (sess.projectName?.trim()) return sess.projectName.trim()
    const raw = (sess.workspace || '').replace(/[/\\]+$/, '')
    if (raw) {
      const base = raw.split(/[/\\]/).pop()
      if (base) return base
    }
    return sess.agent?.trim() || sess.sessionId
  }

  function getSessionConversationTitle(sess: HookSessionDisplay): string {
    return (sess.title || '').trim()
  }

  async function copyText(text: string, onDone: () => void) {
    if (!text) return
    try {
      await navigator.clipboard.writeText(text)
      onDone()
    } catch {
      // Ignore clipboard failure
    }
  }
  let signInError = $state('')
  let signInAttempt = 0
  let ghGraphScrollEl = $state<HTMLDivElement | null>(null)
  let includeNotifications = $state(true)
  let includePrivateRepos = $state(false)

  const mainTabs: TabItem<'github' | 'ai'>[] = $derived([
    {
      id: 'github',
      label: $tStore('common.github'),
      icon: Terminal,
      tooltip: ''
    },
    { id: 'ai', label: $tStore('devhub.tab_ai'), icon: Cpu, tooltip: '' }
  ])

  const ghSubTabs: TabItem<'prs' | 'issues' | 'notifications'>[] = $derived([
    {
      id: 'prs',
      label: $tStore('devhub.sub_prs'),
      badge:
        $githubDashboardStore?.openPRCount ||
        $githubDashboardStore?.pullRequests.length ||
        undefined,
      tooltip: ''
    },
    {
      id: 'issues',
      label: $tStore('devhub.sub_issues'),
      badge:
        $githubDashboardStore?.assignedIssueCount ||
        $githubDashboardStore?.assignedIssues.length ||
        undefined,
      tooltip: ''
    },
    {
      id: 'notifications',
      label: $tStore('devhub.sub_notifications'),
      badge: $githubDashboardStore?.unreadCount || undefined,
      tooltip: ''
    }
  ])

  const activeItems = $derived.by(() => {
    const dash = $githubDashboardStore
    if (!dash) return []
    if (ghSubTab === 'prs') return dash.pullRequests
    if (ghSubTab === 'issues') return dash.assignedIssues
    return dash.notifications
  })

  const todayContributions = $derived.by(() => {
    const dash = $githubDashboardStore
    if (!dash) return 0
    if (typeof dash.todayCount === 'number' && dash.todayCount > 0) {
      return dash.todayCount
    }
    const days = dash.contributions
    if (!days || days.length === 0) return 0
    return days[days.length - 1]?.count ?? 0
  })

  const heatmapWeekCount = $derived(
    Math.max(
      12,
      Math.ceil(($githubDashboardStore?.contributions.length ?? 0) / 7)
    )
  )

  $effect(function scrollHeatmapToLatest() {
    const count = $githubDashboardStore?.contributions.length ?? 0
    if (count > 0 && ghGraphScrollEl) {
      requestAnimationFrame(() => {
        if (ghGraphScrollEl) {
          ghGraphScrollEl.scrollLeft = ghGraphScrollEl.scrollWidth
        }
      })
    }
  })

  async function copyDeviceCode() {
    if (!deviceUserCode) return
    try {
      await navigator.clipboard.writeText(deviceUserCode)
      copiedCode = true
      setTimeout(() => {
        copiedCode = false
      }, 1500)
    } catch {
      // Ignore clipboard permission errors
    }
  }

  const heatmapMonthLabels = $derived.by(() => {
    const days = $githubDashboardStore?.contributions ?? []
    const labels: { col: number; label: string }[] = []
    let lastMonth = -1
    for (let i = 0; i < days.length; i += 7) {
      const parsed = new Date(`${days[i].date}T00:00:00`)
      if (isNaN(parsed.getTime())) continue
      const m = parsed.getMonth()
      if (m !== lastMonth) {
        lastMonth = m
        labels.push({
          col: Math.floor(i / 7),
          label: parsed.toLocaleDateString(undefined, { month: 'short' })
        })
      }
    }
    return labels
  })

  const staleTooltip = $derived.by(() => {
    const reason = $githubDashboardStore?.staleReason
    if (reason === 'rate_limited') return $tStore('devhub.stale_rate_limited')
    if (reason === 'offline') return $tStore('devhub.stale_offline')
    return $tStore('devhub.stale_cached')
  })

  function formatContributionTooltip(dateStr: string, count: number): string {
    const parsed = new Date(`${dateStr}T00:00:00`)
    const label = isNaN(parsed.getTime())
      ? dateStr
      : parsed.toLocaleDateString(undefined, {
          month: 'short',
          day: 'numeric',
          year: 'numeric'
        })
    if (count === 0) return `${label}: ${$tStore('devhub.no_contributions')}`
    return `${label}: ${count} ${count === 1 ? $tStore('devhub.contribution_one') : $tStore('devhub.contribution_many')}`
  }

  onMount(() => {
    void initDevIntegrations()
  })

  async function openAccountSettings() {
    $activeSettingsTabStore = 'developer'
    if (navigate) {
      navigate(SettingsPage, settingsConfig, true)
    }
  }

  let busyAgentId = $state<string | null>(null)

  function openExternal(url: string) {
    if (!url) return
    if (typeof OpenURL === 'function') {
      void OpenURL(url)
    } else {
      window.open(url, '_blank', 'noopener,noreferrer')
    }
  }

  async function handleToggleAgent(agentId: string, connected: boolean) {
    busyAgentId = agentId
    if (connected) {
      await disconnectAIAgent(agentId)
    } else {
      await connectAIAgent(agentId)
    }
    busyAgentId = null
  }

  async function handleRefresh() {
    isRefreshing = true
    await Promise.all([refreshGitHubDashboard(true), refreshAIAgentHooks()])
    isRefreshing = false
  }

  async function copyHooksConfig(agent: 'claude' | 'freebuff') {
    if (typeof GetHooksSetupSnippet !== 'function') return
    try {
      const snippet = await GetHooksSetupSnippet(agent)
      if (snippet) {
        await navigator.clipboard.writeText(snippet)
        copiedHooksConfig = true
        setTimeout(() => {
          copiedHooksConfig = false
        }, 1500)
      }
    } catch {
      // Ignore clipboard permission errors
    }
  }

  const activeAgentSession = $derived.by(() => {
    const sessions = $aiAgentHooksStore?.sessions ?? []
    return sessions.find((s) => s.status !== 'completed') ?? null
  })

  let recentlyCompletedSession = $state<typeof activeAgentSession>(null)
  let hadActiveAgent = false

  $effect(function handleDevHubCompletionHold() {
    if (activeAgentSession) {
      hadActiveAgent = true
      recentlyCompletedSession = null
      return
    }
    const sessions = $aiAgentHooksStore?.sessions ?? []
    if (hadActiveAgent && sessions.length > 0) {
      hadActiveAgent = false
      const latestCompleted =
        sessions.find((s) => s.status === 'completed') ?? null
      if (latestCompleted) {
        recentlyCompletedSession = latestCompleted
        const timer = setTimeout(() => {
          recentlyCompletedSession = null
        }, 12000)
        return () => clearTimeout(timer)
      }
    }
    if (sessions.length === 0) {
      hadActiveAgent = false
      recentlyCompletedSession = null
    }
  })

  const pillSession = $derived(activeAgentSession ?? recentlyCompletedSession)

  function getAgentLogoName(nameOrId: string): BrandLogoName {
    const key = nameOrId.toLowerCase()
    if (key.includes('claude')) return 'claude'
    if (key.includes('codex') || key.includes('openai')) return 'codex'
    if (key.includes('antigravity')) return 'antigravity'
    if (key.includes('cursor')) return 'cursor'
    if (key.includes('freebuff')) return 'freebuff'
    if (key.includes('gemini') || key.includes('google')) return 'google'
    return 'github'
  }

  function getSessionToolCount(sess: unknown): number {
    return (sess as { toolCount?: number }).toolCount ?? 0
  }

  function formatHookAge(updatedAt: number): string {
    const diff = Math.max(0, Math.floor(Date.now() / 1000) - updatedAt)
    if (diff < 5) return $tStore('devhub.hooks_just_now')
    if (diff < 60) {
      return $tStore('devhub.hooks_secs_ago').replace('{count}', String(diff))
    }
    const mins = Math.floor(diff / 60)
    if (mins < 60) {
      return $tStore('common.mins_ago').replace('{count}', String(mins))
    }
    const hrs = Math.floor(mins / 60)
    return $tStore('common.hours_ago').replace('{count}', String(hrs))
  }

  function formatToolActivity(toolName?: string): string {
    const raw = (toolName || '').trim()
    if (!raw) return $tStore('devhub.hooks_status_running_tool')
    const lower = raw.toLowerCase()
    if (lower.includes('read') || lower.includes('view')) return 'Reading'
    if (lower.includes('edit') || lower.includes('write') || lower.includes('replace')) {
      return 'Editing'
    }
    if (lower.includes('bash') || lower.includes('cmd') || lower.includes('command') || lower.includes('shell')) {
      return 'Running command'
    }
    if (lower.includes('grep') || lower.includes('search') || lower.includes('find') || lower.includes('glob')) {
      return 'Searching'
    }
    return raw
  }

  function formatHookStatus(status: string, toolName?: string): string {
    if (status === 'running_tool') return formatToolActivity(toolName)
    if (status === 'waiting') return $tStore('devhub.hooks_status_waiting')
    if (status === 'completed') return $tStore('common.done')
    return $tStore('devhub.hooks_status_active')
  }

  async function handleQuickGitHubSignIn() {
    const attempt = ++signInAttempt
    isSigningIn = true
    signInError = ''
    deviceUserCode = ''
    const start = await startGitHubDeviceAuth({
      includeNotifications,
      includePrivateRepos
    })
    if (attempt !== signInAttempt) return
    if (!start.ok || !start.info) {
      isSigningIn = false
      signInError = start.error || $tStore('account.github_failed')
      return
    }
    deviceUserCode = start.info.userCode
    const done = await completeGitHubDeviceAuth(
      start.info.deviceCode,
      start.info.interval
    )
    if (attempt !== signInAttempt) return
    isSigningIn = false
    deviceUserCode = ''
    if (!done.ok && done.error) {
      signInError = done.error
    }
  }

  async function handleCancelGitHubSignIn() {
    signInAttempt++
    isSigningIn = false
    deviceUserCode = ''
    signInError = ''
    await cancelGitHubDeviceAuth()
  }
</script>

<IslandPage {expanded}>
  {#snippet minimal()}
    <div
      class="devhub-minimal-pill"
      class:has-agent={$devHubActiveTabStore === 'ai' && Boolean(pillSession)}
    >
      {#if $devHubActiveTabStore === 'ai'}
        {#if pillSession}
          {@const minProject = getSessionProjectTitle(pillSession)}
          {@const minTitle = getSessionConversationTitle(pillSession)}
          {@const minSubtitle =
            minTitle ||
            (pillSession.agent && pillSession.agent !== minProject
              ? pillSession.agent
              : '')}
          <span class="devhub-min-left">
            <BrandLogo name={getAgentLogoName(pillSession.agent)} size={16} />
            <span class="devhub-min-text">
              <span class="devhub-min-agent">{minProject}</span>
              {#if minSubtitle}
                <span class="devhub-min-sub">{minSubtitle}</span>
              {/if}
            </span>
          </span>
          <span
            class="devhub-min-state"
            class:waiting={pillSession.status === 'waiting'}
            class:completed={pillSession.status === 'completed'}
          >
            {#if pillSession.status === 'waiting'}
              <AlertCircle size={14} strokeWidth={2.2} />
              <span>{formatHookStatus(pillSession.status)}</span>
            {:else if pillSession.status === 'completed'}
              <Check size={14} strokeWidth={2.2} />
              <span>{formatHookStatus(pillSession.status)}</span>
            {:else}
              <span class="devhub-spinner" aria-hidden="true"></span>
              <span class="devhub-min-tool">
                {formatHookStatus(pillSession.status, pillSession.toolName)}
              </span>
            {/if}
          </span>
        {:else}
          <Cpu size={14} />
          <span class="devhub-min-label">{$tStore('devhub.tab_ai')}</span>
        {/if}
      {:else if $githubStatusStore.connected && $githubDashboardStore}
        <BrandLogo name="github" size={16} />
        <span class="devhub-min-metric">
          <Flame size={12} />
          <span>{$githubDashboardStore.currentStreak}d</span>
        </span>
        <span class="devhub-min-sep">·</span>
        <span class="devhub-min-metric">
          <GitPullRequest size={12} />
          <span>
            {$githubDashboardStore.openPRCount ||
              $githubDashboardStore.pullRequests.length}
          </span>
        </span>
        {#if $githubDashboardStore.unreadCount > 0}
          <span class="devhub-min-badge">
            {$githubDashboardStore.unreadCount}
          </span>
        {/if}
      {:else}
        <BrandLogo name="github" size={16} />
        <span class="devhub-min-label">{$tStore('devhub.title')}</span>
      {/if}
    </div>
  {/snippet}

  {#snippet expandedContent()}
    <div class="devhub-page" data-vinta="devhub-page">
      <PageHeader title={$tStore('devhub.title')}>
        {#snippet center()}
          <HorizontalTabSelection
            tabs={mainTabs}
            bind:value={$devHubActiveTabStore}
            ariaLabel={$tStore('devhub.title')}
          />
        {/snippet}
        {#snippet actions()}
          <HeaderActionButton
            variant="ghost"
            disabled={isRefreshing}
            ariaLabel={$tStore('common.refresh')}
            tooltip={{ text: $tStore('common.refresh'), position: 'bottom' }}
            onclick={handleRefresh}
          >
            <RefreshCw size={16} />
          </HeaderActionButton>
          <HeaderActionButton
            variant="ghost"
            ariaLabel={$tStore('settings.tabs.account')}
            tooltip={{
              text: $tStore('settings.tabs.account'),
              position: 'bottom'
            }}
            onclick={openAccountSettings}
          >
            <Settings size={16} />
          </HeaderActionButton>
        {/snippet}
      </PageHeader>

      <ScrollView class="devhub-scroll">
        {#if $devHubActiveTabStore === 'github'}
          {#if !$githubStatusStore.connected}
            <BentoCard variant="bento" class="devhub-empty-card">
              <article class="devhub-empty-article">
                <header class="devhub-empty-header">
                  <BrandLogo name="github" size={24} />
                  <h3 class="devhub-empty-title">
                    {$tStore('devhub.connect_title')}
                  </h3>
                </header>
                <p class="devhub-empty-desc">
                  {$tStore('devhub.connect_desc')}
                </p>
                <div class="devhub-scope-opts">
                  <div class="devhub-scope-row">
                    <div class="devhub-scope-text">
                      <span class="devhub-scope-label">
                        {$tStore('account.github_opt_notifications_label')}
                      </span>
                      <span class="devhub-scope-desc">
                        {$tStore('account.github_opt_notifications_desc')}
                      </span>
                    </div>
                    <ToggleSwitch
                      bind:checked={includeNotifications}
                      ariaLabel={$tStore(
                        'account.github_opt_notifications_label'
                      )}
                    />
                  </div>
                  <div class="devhub-scope-row">
                    <div class="devhub-scope-text">
                      <span class="devhub-scope-label">
                        {$tStore('account.github_opt_private_label')}
                      </span>
                      <span class="devhub-scope-desc">
                        {$tStore('account.github_opt_private_desc')}
                      </span>
                    </div>
                    <ToggleSwitch
                      bind:checked={includePrivateRepos}
                      ariaLabel={$tStore('account.github_opt_private_label')}
                    />
                  </div>
                </div>
                <footer class="devhub-empty-actions">
                  <button
                    type="button"
                    class="devhub-gh-btn"
                    disabled={isSigningIn}
                    onclick={handleQuickGitHubSignIn}
                  >
                    <BrandLogo name="github" size={16} />
                    <span>
                      {isSigningIn
                        ? $tStore('account.waiting_github')
                        : $tStore('account.sign_in_github')}
                    </span>
                  </button>
                  {#if isSigningIn}
                    <button
                      type="button"
                      class="devhub-cancel-btn"
                      onclick={handleCancelGitHubSignIn}
                    >
                      {$tStore('common.cancel')}
                    </button>
                  {/if}
                </footer>
                {#if deviceUserCode}
                  <div class="devhub-code-hint">
                    <span>{$tStore('account.device_code_label')}:</span>
                    <button
                      type="button"
                      class="devhub-code-copy-btn"
                      onclick={copyDeviceCode}
                      use:islandTooltip={$tStore('devhub.copy_code')}
                    >
                      <code>{deviceUserCode}</code>
                      {#if copiedCode}
                        <Check size={12} />
                      {:else}
                        <Copy size={12} />
                      {/if}
                    </button>
                  </div>
                {/if}
                {#if signInError}
                  <p class="devhub-error" role="alert">{signInError}</p>
                {/if}
              </article>
            </BentoCard>
          {:else if $githubDashboardStore}
            <div class="devhub-stack">
              <BentoCard variant="bento" class="devhub-stats-card">
                <div class="devhub-stats-header">
                  <div class="devhub-user-row">
                    {#if $githubDashboardStore.avatarUrl}
                      <button
                        type="button"
                        class="devhub-profile-link"
                        onclick={() =>
                          openExternal(
                            `https://github.com/${$githubDashboardStore?.username}`
                          )}
                        aria-label={$githubDashboardStore.username}
                      >
                        <img
                          src={$githubDashboardStore.avatarUrl}
                          alt={$githubDashboardStore.username}
                          class="devhub-avatar"
                        />
                      </button>
                    {/if}
                    <div class="devhub-user-group">
                      <button
                        type="button"
                        class="devhub-profile-link devhub-user"
                        onclick={() =>
                          openExternal(
                            `https://github.com/${$githubDashboardStore?.username}`
                          )}
                      >
                        @{$githubDashboardStore.username}
                      </button>
                      <span class="devhub-user-sub">
                        {$githubDashboardStore.totalRecent.toLocaleString()}
                        {$tStore('devhub.contributions_year')} ·
                        {todayContributions}
                        {$tStore('devhub.today_short')}
                      </span>
                    </div>
                  </div>
                  <div class="devhub-kpis">
                    {#if $githubDashboardStore.isStale}
                      <span
                        class="devhub-stale-pill"
                        use:islandTooltip={staleTooltip}
                        aria-label={staleTooltip}
                      >
                        <WifiOff size={12} />
                      </span>
                    {/if}
                    <span class="devhub-kpi">
                      <Flame size={12} />
                      {$githubDashboardStore.currentStreak}d
                    </span>
                    <span class="devhub-kpi">
                      <Bell size={12} />
                      {$githubDashboardStore.unreadCount}
                    </span>
                  </div>
                </div>
                {#if $githubDashboardStore.contributions.length > 0}
                  <div
                    class="devhub-gh-graph"
                    style="--gh-weeks: {heatmapWeekCount}"
                  >
                    <div class="devhub-gh-weekdays" aria-hidden="true">
                      <span></span>
                      <span></span>
                      <span>Mon</span>
                      <span></span>
                      <span>Wed</span>
                      <span></span>
                      <span>Fri</span>
                      <span></span>
                    </div>
                    <div
                      class="devhub-gh-scroll"
                      bind:this={ghGraphScrollEl}
                      use:swipe={{ axis: 'x', enableSwipe: true }}
                      onwheel={(e) => {
                        if (e.deltaY !== 0 && ghGraphScrollEl) {
                          const step =
                            Math.sign(e.deltaY) *
                            Math.min(
                              44,
                              Math.max(12, Math.abs(e.deltaY) * 0.35)
                            )
                          ghGraphScrollEl.scrollLeft += step
                          e.preventDefault()
                        }
                      }}
                    >
                      <div class="devhub-gh-months" aria-hidden="true">
                        {#each heatmapMonthLabels as m (m.col)}
                          <span
                            class="devhub-gh-month"
                            style="grid-column-start: {m.col + 1}"
                          >
                            {m.label}
                          </span>
                        {/each}
                      </div>
                      <div
                        class="devhub-heatmap"
                        aria-label={$tStore('devhub.heatmap_label')}
                      >
                        {#each $githubDashboardStore.contributions as day (day.date)}
                          <span
                            class="heatmap-cell level-{day.level}"
                            use:islandTooltip={formatContributionTooltip(
                              day.date,
                              day.count
                            )}
                            aria-label={formatContributionTooltip(
                              day.date,
                              day.count
                            )}
                          ></span>
                        {/each}
                      </div>
                    </div>
                  </div>
                  <div class="devhub-heatmap-footer">
                    <span>{$tStore('devhub.last_12_weeks')}</span>
                    <div class="devhub-legend" aria-hidden="true">
                      <span>{$tStore('devhub.legend_less')}</span>
                      <span class="heatmap-cell level-0 legend-dot"></span>
                      <span class="heatmap-cell level-1 legend-dot"></span>
                      <span class="heatmap-cell level-2 legend-dot"></span>
                      <span class="heatmap-cell level-3 legend-dot"></span>
                      <span class="heatmap-cell level-4 legend-dot"></span>
                      <span>{$tStore('common.more')}</span>
                    </div>
                  </div>
                {/if}
              </BentoCard>

              <HorizontalTabSelection
                tabs={ghSubTabs}
                bind:value={ghSubTab}
                colorVariant="primary"
                ariaLabel={$tStore('common.github')}
              />

              {#if activeItems.length === 0}
                <BentoCard variant="bento" class="devhub-list-empty">
                  <span>{$tStore('devhub.empty_list')}</span>
                </BentoCard>
              {:else}
                <div class="devhub-item-list">
                  {#each activeItems as item (item.id)}
                    <button
                      type="button"
                      class="devhub-item-row"
                      onclick={() => openExternal(item.url)}
                    >
                      <span class="devhub-item-icon">
                        {#if ghSubTab === 'prs'}
                          <GitPullRequest size={14} />
                        {:else if ghSubTab === 'issues'}
                          <CircleDot size={14} />
                        {:else}
                          <Bell size={14} />
                        {/if}
                      </span>
                      <span class="devhub-item-body">
                        <span class="devhub-item-title">{item.title}</span>
                        <span class="devhub-item-repo">{item.repo}</span>
                      </span>
                      <ChevronRight size={14} class="devhub-ext-icon" />
                    </button>
                  {/each}
                </div>
              {/if}
            </div>
          {:else}
            <div
              class="devhub-stack"
              aria-busy="true"
              aria-label={$tStore('devhub.loading')}
            >
              <BentoCard variant="bento" class="devhub-stats-card">
                <div class="devhub-stats-header">
                  <span class="skeleton-bar sk-user"></span>
                  <span class="skeleton-bar sk-kpi"></span>
                </div>
                <div class="skeleton-heatmap"></div>
              </BentoCard>
              <div class="devhub-item-list">
                {#each [0, 1, 2] as idx (idx)}
                  <div class="devhub-skeleton-row">
                    <span class="skeleton-circle"></span>
                    <div class="skeleton-lines">
                      <span class="skeleton-bar sk-title"></span>
                      <span class="skeleton-bar sk-sub"></span>
                    </div>
                  </div>
                {/each}
              </div>
            </div>
          {/if}
        {:else}
          <div class="devhub-stack">
            <section class="devhub-ai-section">
              <div class="devhub-section-head">
                <SettingSectionHeader
                  title={$tStore('devhub.agents_section')}
                />
                <HeaderActionButton
                  variant="pill"
                  onclick={openAccountSettings}
                >
                  <span>{$tStore('settings.tabs.account')}</span>
                </HeaderActionButton>
              </div>

              <BentoGrid
                columns="repeat(2, minmax(0, 1fr))"
                gap="8px"
                height="auto"
              >
                {#each $aiAgentIntegrationsStore as agent (agent.id)}
                  <BentoCard variant="bento" class="devhub-agent-tile">
                    <div class="devhub-agent-tile-head">
                      <span class="devhub-ai-brand">
                        <BrandLogo
                          name={getAgentLogoName(agent.id)}
                          size={16}
                        />
                      </span>
                      <div class="devhub-ai-meta">
                        <span class="devhub-ai-name">{agent.name}</span>
                        <span
                          class="devhub-ai-host"
                          class:connected={agent.connected}
                        >
                          {agent.connected
                            ? $tStore('common.connected')
                            : agent.detected
                              ? $tStore('devhub.agents_not_connected')
                              : $tStore('devhub.agents_not_found')}
                        </span>
                      </div>
                    </div>
                    <HeaderActionButton
                      variant="pill"
                      state={agent.connected ? 'danger' : 'default'}
                      disabled={busyAgentId === agent.id ||
                        (!agent.detected && !agent.connected)}
                      class="devhub-agent-action"
                      onclick={() =>
                        void handleToggleAgent(agent.id, agent.connected)}
                    >
                      <span>
                        {#if agent.connected}
                          {$tStore('common.disconnect')}
                        {:else if !agent.detected}
                          {$tStore('devhub.agents_not_found_short')}
                        {:else}
                          {$tStore('devhub.agents_connect')}
                        {/if}
                      </span>
                    </HeaderActionButton>
                  </BentoCard>
                {/each}
              </BentoGrid>
              {#if $aiAgentIntegrationsStore.some((a) => a.id === 'freebuff')}
                <p class="devhub-agent-note">
                  {$tStore('devhub.agents_freebuff_note')}
                </p>
              {/if}
            </section>

            <section class="devhub-ai-section">
              <div class="devhub-section-head">
                <SettingSectionHeader title={$tStore('devhub.hooks_title')} />
                <div class="devhub-hooks-actions">
                  <HeaderActionButton
                    variant="pill"
                    onclick={openTestPingMenu}
                  >
                    <span>{$tStore('devhub.hooks_test_ping')}</span>
                  </HeaderActionButton>
                  {#if ($aiAgentHooksStore?.sessions.length ?? 0) > 0}
                    <HeaderActionButton
                      variant="pill"
                      state="danger"
                      onclick={() => void clearAIAgentHooks()}
                    >
                      <span>{$tStore('common.clear')}</span>
                    </HeaderActionButton>
                  {/if}
                  <HeaderActionButton variant="pill" onclick={openHookConfigMenu}>
                    {#if copiedHooksConfig}
                      <Check size={12} />
                      <span>{$tStore('common.copied')}</span>
                    {:else}
                      <Copy size={12} />
                      <span>{$tStore('devhub.hooks_copy_config')}</span>
                    {/if}
                  </HeaderActionButton>
                </div>
              </div>

              {#if ($aiAgentHooksStore?.sessions.length ?? 0) === 0}
                <BentoCard variant="bento" class="devhub-hooks-empty-card">
                  <p>{$tStore('devhub.hooks_empty')}</p>
                  {#if $aiAgentHooksStore?.endpoint}
                    <button
                      type="button"
                      class="devhub-endpoint-pill"
                      onclick={() =>
                        void copyText($aiAgentHooksStore!.endpoint, () => {
                          copiedEndpoint = true
                          setTimeout(() => (copiedEndpoint = false), 1500)
                        })}
                    >
                      <code class="devhub-hooks-endpoint">
                        {$aiAgentHooksStore.endpoint}
                      </code>
                      {#if copiedEndpoint}
                        <Check size={12} />
                      {:else}
                        <Copy size={12} />
                      {/if}
                    </button>
                  {/if}
                </BentoCard>
              {:else}
                <div class="devhub-hooks-list">
                  {#each $aiAgentHooksStore?.sessions ?? [] as sess (sess.sessionId)}
                    {@const projectTitle = getSessionProjectTitle(sess)}
                    {@const conversationTitle =
                      getSessionConversationTitle(sess)}
                    {@const isExpanded = expandedSessionId === sess.sessionId}
                    <BentoCard
                      variant="bento"
                      class="devhub-hook-row {sess.status !== 'completed'
                        ? 'is-live-card'
                        : 'is-done-card'}"
                    >
                      <!-- svelte-ignore a11y_click_events_have_key_events -->
                      <!-- svelte-ignore a11y_no_static_element_interactions -->
                      <div
                        class="devhub-hook-top is-clickable"
                        onclick={() => toggleSessionExpanded(sess.sessionId)}
                      >
                        <div class="devhub-ai-left">
                          <span class="devhub-ai-brand">
                            <BrandLogo
                              name={getAgentLogoName(sess.agent)}
                              size={16}
                            />
                          </span>
                          <span
                            class="devhub-hook-project"
                            use:islandTooltip={sess.workspace || undefined}
                          >
                            {projectTitle}
                          </span>
                          <span class="devhub-hook-agent-badge">
                            {sess.agent}
                          </span>
                        </div>
                        <div
                          class="devhub-hook-right"
                          onclick={(e) => e.stopPropagation()}
                        >
                          <span
                            class="devhub-hook-status"
                            class:waiting={sess.status === 'waiting'}
                            class:completed={sess.status === 'completed'}
                            class:working={sess.status === 'active' ||
                              sess.status === 'running_tool'}
                          >
                            {#if sess.status === 'waiting'}
                              <AlertCircle size={14} strokeWidth={2.2} />
                            {:else if sess.status === 'completed'}
                              <Check size={14} strokeWidth={2.2} />
                            {:else}
                              <span class="devhub-spinner" aria-hidden="true"
                              ></span>
                            {/if}
                            <span>
                              {formatHookStatus(sess.status, sess.toolName)}
                            </span>
                          </span>
                          <button
                            type="button"
                            class="devhub-hook-dismiss"
                            aria-label={$tStore('devhub.hooks_dismiss')}
                            use:islandTooltip={{
                              text: $tStore('devhub.hooks_dismiss'),
                              position: 'top'
                            }}
                            onclick={() =>
                              void dismissAIAgentSession(sess.sessionId)}
                          >
                            <X size={12} />
                          </button>
                        </div>
                      </div>
                      {#if conversationTitle}
                        <p class="devhub-hook-title">{conversationTitle}</p>
                      {/if}
                      {#if sess.toolName || getSessionToolCount(sess) > 0 || sess.updatedAt}
                        <div class="devhub-hook-sub">
                          {#if sess.toolName}
                            <code class="devhub-hook-tool-chip">
                              {sess.toolName}
                            </code>
                          {/if}
                          {#if getSessionToolCount(sess) > 0}
                            <span class="devhub-ai-host">
                              {sess.toolName ? '· ' : ''}{getSessionToolCount(
                                sess
                              ) === 1
                                ? $tStore('devhub.hooks_tool_count_one')
                                : $tStore('devhub.hooks_tools_count').replace(
                                    '{count}',
                                    String(getSessionToolCount(sess))
                                  )}
                            </span>
                          {/if}
                          {#if sess.updatedAt}
                            <span class="devhub-ai-host">
                              {sess.toolName || getSessionToolCount(sess) > 0
                                ? '· '
                                : ''}{formatHookAge(sess.updatedAt)}
                            </span>
                          {/if}
                        </div>
                      {/if}
                      {#if sess.message}
                        <p class="devhub-hook-message">{sess.message}</p>
                      {/if}
                      {#if isExpanded}
                        <div class="devhub-hook-details">
                          {#if sess.workspace}
                            <div class="devhub-hook-detail-row">
                              <span class="devhub-hook-detail-label">Path</span>
                              <code class="devhub-hook-detail-val">
                                {sess.workspace}
                              </code>
                              <button
                                type="button"
                                class="devhub-hook-dismiss"
                                aria-label={$tStore('devhub.hooks_open_folder')}
                                use:islandTooltip={{
                                  text: $tStore('devhub.hooks_open_folder'),
                                  position: 'top'
                                }}
                                onclick={() =>
                                  void RevealShelfFileInExplorer(
                                    sess.workspace
                                  )}
                              >
                                <FolderOpen size={12} />
                              </button>
                              <button
                                type="button"
                                class="devhub-hook-dismiss"
                                aria-label={$tStore('fileshelf.copy_path')}
                                onclick={() =>
                                  void copyText(sess.workspace, () => {})}
                              >
                                <Copy size={12} />
                              </button>
                            </div>
                          {/if}
                          <div class="devhub-hook-detail-row">
                            <span class="devhub-hook-detail-label">
                              {$tStore('devhub.hooks_session')}
                            </span>
                            <code class="devhub-hook-detail-val">
                              {sess.sessionId}
                            </code>
                          </div>
                        </div>
                      {/if}
                    </BentoCard>
                  {/each}
                </div>
              {/if}
            </section>
          </div>
        {/if}
      </ScrollView>
    </div>
  {/snippet}
</IslandPage>

<style src="./styles/DevHubPage.css"></style>

{#if testMenuCoords}
  <CustomContextMenu
    x={testMenuCoords.x}
    y={testMenuCoords.y}
    items={testMenuItems}
    onclose={() => {
      testMenuCoords = null
    }}
  />
{/if}

{#if hookMenuCoords}
  <CustomContextMenu
    x={hookMenuCoords.x}
    y={hookMenuCoords.y}
    items={hookMenuItems}
    onclose={() => {
      hookMenuCoords = null
    }}
  />
{/if}
