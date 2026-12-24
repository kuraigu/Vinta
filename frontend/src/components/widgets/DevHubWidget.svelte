<!--
  @component DevHubWidget
  @description GitHub-style Home Bento widget displaying streak, mini contribution heatmap, open PRs, and unread notifications.
-->
<script lang="ts">
  import { getContext, onMount } from 'svelte'
  import {
    Bell,
    ChevronRight,
    Flame,
    GitPullRequest,
    Terminal,
    WifiOff
  } from 'lucide-svelte'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import BrandLogo from '../icons/BrandLogo.svelte'
  import DevHubPage, {
    config as devHubConfig
  } from '../../pages/DevHubPage.svelte'
  import {
    githubStatusStore,
    githubDashboardStore,
    initDevIntegrations
  } from '../../stores/devIntegrationsStore'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface Props {
    size?: WidgetSizePreset
    showMenuButton?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
  }

  let {
    size = '2x1',
    showMenuButton = false,
    onreorder = undefined,
    oncontextmenu = undefined
  }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  onMount(() => {
    void initDevIntegrations()
  })

  const canOpen = $derived($pageVisibilityStore.devhub !== false)
  const isCompact = $derived(size === '1x1')
  const openPRCount = $derived(
    $githubDashboardStore?.openPRCount ??
      $githubDashboardStore?.pullRequests.length ??
      0
  )
  const heatmapDays = $derived.by(() => {
    const days = $githubDashboardStore?.contributions ?? []
    return days.length > 56 ? days.slice(days.length - 56) : days
  })
  const staleTooltip = $derived.by(() => {
    const reason = $githubDashboardStore?.staleReason
    if (reason === 'rate_limited') return $tStore('devhub.stale_rate_limited')
    if (reason === 'offline') return $tStore('devhub.stale_offline')
    return $tStore('devhub.stale_cached')
  })
</script>

<WidgetFrame id="devhub" {size} {showMenuButton} {onreorder} {oncontextmenu}>
  <BentoCard
    variant="bento"
    class="devhub-glance-card"
    disabled={!canOpen}
    onclick={() => {
      if (canOpen) navigate(DevHubPage, devHubConfig, true)
    }}
  >
    <div class="devhub-w-header">
      <div class="devhub-w-brand">
        <BrandLogo name="github" size={14} />
        <span class="devhub-w-title">
          {#if $githubStatusStore?.connected && $githubDashboardStore?.username}
            @{$githubDashboardStore.username}
          {:else}
            {$tStore('devhub.title')}
          {/if}
        </span>
      </div>
      <div class="devhub-w-right">
        {#if $githubDashboardStore?.isStale}
          <span
            class="devhub-w-stale"
            use:islandTooltip={staleTooltip}
            aria-label={staleTooltip}
          >
            <WifiOff size={12} />
          </span>
        {/if}
        {#if $githubStatusStore?.connected && $githubDashboardStore}
          <span class="devhub-w-streak">
            <Flame size={12} />
            {$githubDashboardStore.currentStreak}d
          </span>
        {:else if canOpen}
          <ChevronRight size={14} class="glance-nav-chevron" />
        {/if}
      </div>
    </div>

    {#if !$githubStatusStore?.connected}
      <div class="devhub-w-disconnected">
        <Terminal size={14} />
        <span>{$tStore('devhub.widget_connect')}</span>
      </div>
    {:else if $githubDashboardStore}
      {#if !isCompact && heatmapDays.length > 0}
        <div
          class="devhub-w-heatmap"
          aria-label={$tStore('devhub.heatmap_label')}
        >
          {#each heatmapDays as day (day.date)}
            <span class="devhub-w-cell level-{day.level}"></span>
          {/each}
        </div>
      {/if}

      <div class="devhub-w-metrics">
        <span class="devhub-w-metric">
          <GitPullRequest size={12} />
          <span class="devhub-w-val">{openPRCount}</span>
          {#if !isCompact}
            <span class="devhub-w-lbl">{$tStore('devhub.widget_prs')}</span>
          {/if}
        </span>
        <span class="devhub-w-metric">
          <Bell size={12} />
          <span class="devhub-w-val">{$githubDashboardStore.unreadCount}</span>
          {#if !isCompact}
            <span class="devhub-w-lbl">{$tStore('devhub.widget_unread')}</span>
          {/if}
        </span>
      </div>
    {:else}
      <div class="devhub-w-disconnected">
        <span>{$tStore('devhub.loading')}</span>
      </div>
    {/if}
  </BentoCard>
</WidgetFrame>

<style src="../styles/DevHubWidget.css"></style>
