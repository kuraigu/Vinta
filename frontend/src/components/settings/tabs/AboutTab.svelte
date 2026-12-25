<!--
  @component AboutTab
  @description About Vinta information page. Displays current app version, links to the
  GitHub repository and issue tracker, and exports system diagnostics for bug reports.
-->
<script lang="ts">
  import { onMount, getContext } from 'svelte'
  import {
    ArrowUpRight,
    BarChart3,
    ChevronDown,
    Scale,
    ShieldCheck,
    GitBranch,
    Bug,
    Lightbulb,
    Mail
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import SettingActionButton from '../SettingActionButton.svelte'
  import SettingItem from '../SettingItem.svelte'
  import appIcon from '@appicon-svg'
  import {
    tStore,
    type OverlayPageId,
    type FeedbackOverlayKind
  } from '../../../store'
  import { anonymousStatsStore } from '../../../stores/settings'
  import {
    GetAppInfo,
    GetContributors
  } from '../../../../bindings/Vinta/backend/app.js'
  import { hasFeedbackRelay } from '../../../services/feedbackService'

  interface AppInfoData {
    name: string
    version: string
    gitCommit: string
    buildType: string
    buildTime: string
    isOfficialBuild: boolean
    goVersion: string
    arch: string
    os: string
    wailsVersion: string
    repoUrl: string
  }

  interface ContributorItem {
    name: string
    handle: string
    role: string
    avatar: string
    url: string
  }

  let appInfo = $state<AppInfoData>({
    name: 'Vinta',
    version: '0.1.0',
    gitCommit: 'dev',
    buildType: 'Development',
    buildTime: '',
    isOfficialBuild: false,
    goVersion: 'go1.23',
    arch: 'amd64',
    os: 'windows',
    wailsVersion: 'v2.13.0',
    repoUrl: 'https://github.com/kuraigu/Vinta'
  })

  let contributors = $state<ContributorItem[]>([])
  let relayAvailable = $state(false)
  let maintainersOpen = $state(true)
  let contributorsOpen = $state(false)
  let testersOpen = $state(false)

  /**
   * Formats the application version for display.
   *
   * @param ver - Raw version string from app info
   * @returns Cleaned version number
   */
  function getDisplayVersion(ver: string | undefined): string {
    if (!ver) return '0.1.0'
    const trimmed = ver.replace(/^v/, '').replace(/-dev$/i, '')
    return trimmed || '0.1.0'
  }
  let displayVersion = $derived(getDisplayVersion(appInfo.version))

  /**
   * Formats the build identifier for display.
   *
   * @param buildTime - Raw build time stamp
   * @param commit - Git commit hash or branch
   * @returns Formatted build string
   */
  function getDisplayBuild(
    buildTime: string | undefined,
    commit: string | undefined
  ): string {
    if (buildTime && buildTime !== 'Development' && buildTime !== 'Unknown') {
      return buildTime
    }
    if (commit && commit !== 'dev' && commit !== 'Unknown') {
      return commit.slice(0, 7)
    }
    return buildTime || 'local'
  }
  let displayBuild = $derived(
    getDisplayBuild(appInfo.buildTime, appInfo.gitCommit)
  )

  let maintainers = $derived(
    contributors.filter((c) => c.role === 'Founder' || c.role === 'Maintainer')
  )

  let generalContributors = $derived(
    contributors.filter(
      (c) =>
        c.role !== 'Founder' && c.role !== 'Maintainer' && c.role !== 'Tester'
    )
  )

  let testers = $derived(contributors.filter((c) => c.role === 'Tester'))

  function isWideTester(c: ContributorItem): boolean {
    const handleLen = c.handle ? c.handle.length + 2 : 0
    return c.name.length > 16 || c.name.length + handleLen > 20
  }

  let testerRows = $derived.by(() => {
    const rows: ContributorItem[][] = []
    let pending: ContributorItem | null = null

    for (const item of testers) {
      if (isWideTester(item)) {
        if (pending) {
          rows.push([pending])
          pending = null
        }
        rows.push([item])
      } else if (pending) {
        rows.push([pending, item])
        pending = null
      } else {
        pending = item
      }
    }

    if (pending) {
      rows.push([pending])
    }

    return rows
  })

  const openOverlay =
    getContext<
      (
        overlay: OverlayPageId,
        options?: { feedbackKind?: FeedbackOverlayKind }
      ) => void
    >('openOverlay')

  function openFeedbackModal(kind: FeedbackOverlayKind) {
    openOverlay?.('feedback', { feedbackKind: kind })
  }

  onMount(() => {
    GetAppInfo()
      .then((info) => {
        if (info) appInfo = info as AppInfoData
      })
      .catch(() => {})
    GetContributors()
      .then((list) => {
        if (list && Array.isArray(list) && list.length > 0) {
          contributors = list as ContributorItem[]
        }
      })
      .catch(() => {})
    hasFeedbackRelay()
      .then((available) => {
        relayAvailable = available
      })
      .catch(() => {})
  })
</script>

<div class="setting-group about-page">
  <!-- Brand Hero Bento Card -->
  <BentoCard variant="bento" class="about-hero-card">
    <div class="about-logo-wrapper">
      <img src={appIcon} alt="Vinta" class="about-logo-img" draggable="false" />
    </div>
    <div class="about-hero-details">
      <div class="about-brand-header-row">
        <span class="about-brand-title">{appInfo.name}</span>
        <span class="about-brand-studio">{$tStore('about.by_freematrix')}</span>
      </div>

      <div class="about-release-badges">
        <span class="about-pill-badge version">v{displayVersion}</span>
        <span
          class="about-pill-badge channel"
          class:official={appInfo.isOfficialBuild}
          class:dev={!appInfo.isOfficialBuild}
        >
          {#if appInfo.isOfficialBuild}
            <ShieldCheck size={12} strokeWidth={2.3} />
            <span>{$tStore('about.official')}</span>
          {:else}
            <GitBranch size={12} strokeWidth={2.3} />
            <span>{$tStore('about.dev')}</span>
          {/if}
        </span>
        <span class="about-pill-badge build">
          {$tStore('about.build', { build: displayBuild })}
        </span>
      </div>
    </div>
  </BentoCard>

  <!-- Project Links Bento -->
  <SettingSectionHeader title={$tStore('about.project_resources')} />
  <BentoCard variant="bento" class="about-links-card">
    <div class="about-links-stack">
      {#if relayAvailable}
        <div class="about-links-row">
          <SettingActionButton
            href={appInfo.repoUrl}
            target="_blank"
            rel="noreferrer"
            fullWidth={true}
          >
            <ArrowUpRight size={14} strokeWidth={2} />
            <span>{$tStore('about.repository')}</span>
          </SettingActionButton>
          <SettingActionButton
            onclick={() => openFeedbackModal('contact')}
            fullWidth={true}
          >
            <Mail size={14} strokeWidth={2} />
            <span>{$tStore('about.feedback_type_contact')}</span>
          </SettingActionButton>
        </div>
      {:else}
        <SettingActionButton
          href={appInfo.repoUrl}
          target="_blank"
          rel="noreferrer"
          fullWidth={true}
        >
          <ArrowUpRight size={14} strokeWidth={2} />
          <span>{$tStore('about.repository')}</span>
        </SettingActionButton>
      {/if}
      <div class="about-links-row">
        <SettingActionButton
          onclick={() => openFeedbackModal('bug')}
          fullWidth={true}
        >
          <Bug size={14} strokeWidth={2} />
          <span>{$tStore('about.report_issue')}</span>
        </SettingActionButton>
        <SettingActionButton
          onclick={() => openFeedbackModal('feature')}
          fullWidth={true}
        >
          <Lightbulb size={14} strokeWidth={2} />
          <span>{$tStore('about.request_feature')}</span>
        </SettingActionButton>
      </div>
    </div>
  </BentoCard>

  <!-- Legal & Privacy -->
  <SettingSectionHeader title={$tStore('about.legal_privacy')} />
  <BentoCard variant="bento" class="about-links-card">
    <div class="about-links-stack">
      <SettingActionButton
        href={`${appInfo.repoUrl}/blob/main/LICENSE`}
        target="_blank"
        rel="noreferrer"
        fullWidth={true}
      >
        <Scale size={14} strokeWidth={2} />
        <span>{$tStore('about.license_mit')}</span>
      </SettingActionButton>
    </div>
  </BentoCard>

  <SettingItem
    label={$tStore('about.telemetry_title')}
    description={$tStore('about.telemetry_desc')}
    icon={BarChart3}
    badgeColor="surface"
  >
    <ToggleSwitch
      bind:checked={$anonymousStatsStore}
      ariaLabel={$tStore('about.telemetry_title')}
    />
  </SettingItem>

  <!-- Maintainers, Contributors, and Testers -->
  {#snippet creditList(items: ContributorItem[])}
    <BentoCard variant="group" class="contributors-card">
      {#each items as c (`${c.name}-${c.handle}`)}
        {#if c.url}
          <a
            href={c.url}
            target="_blank"
            rel="noreferrer"
            class="contributor-row"
          >
            <div class="contributor-info">
              <span class="contributor-name">{c.name}</span>
              {#if c.handle}
                <span class="contributor-handle">@{c.handle}</span>
              {/if}
            </div>
            <ArrowUpRight size={14} class="contributor-ext-icon" />
          </a>
        {:else}
          <div class="contributor-row is-static">
            <div class="contributor-info">
              <span class="contributor-name">{c.name}</span>
            </div>
          </div>
        {/if}
      {/each}
    </BentoCard>
  {/snippet}

  {#snippet testerGrid(rows: ContributorItem[][])}
    <BentoCard variant="group" class="contributors-card testers-card">
      {#each rows as row, rowIdx (rowIdx)}
        <div class="testers-row" class:is-two-col={row.length === 2}>
          {#each row as c (`${c.name}-${c.handle}`)}
            {#if c.url}
              <a
                href={c.url}
                target="_blank"
                rel="noreferrer"
                class="contributor-row tester-cell"
              >
                <div class="contributor-info">
                  <span class="contributor-name">{c.name}</span>
                  {#if c.handle}
                    <span class="contributor-handle">@{c.handle}</span>
                  {/if}
                </div>
                <ArrowUpRight size={14} class="contributor-ext-icon" />
              </a>
            {:else}
              <div class="contributor-row tester-cell is-static">
                <div class="contributor-info">
                  <span class="contributor-name">{c.name}</span>
                </div>
              </div>
            {/if}
          {/each}
        </div>
      {/each}
    </BentoCard>
  {/snippet}

  {#if maintainers.length > 0}
    <div class="about-collapsible-header">
      <button
        type="button"
        class="about-collapsible-toggle"
        aria-expanded={maintainersOpen}
        onclick={() => (maintainersOpen = !maintainersOpen)}
      >
        <span class="about-collapsible-title">{$tStore('about.maintainers')}</span>
        <span class="about-collapsible-count">{maintainers.length}</span>
        <ChevronDown
          size={14}
          class="about-collapsible-chevron {maintainersOpen ? 'is-open' : ''}"
        />
      </button>
      <a
        href={`${appInfo.repoUrl}/blob/main/docs/CONTRIBUTORS.md`}
        target="_blank"
        rel="noreferrer"
        class="contributor-full-link"
      >
        <span>{$tStore('about.view_full_roster')}</span>
        <ArrowUpRight size={12} />
      </a>
    </div>
    <div class="vinta-collapse" class:is-open={maintainersOpen}>
      <div class="vinta-collapse-inner">
        <div class="about-collapsible-panel">
          {@render creditList(maintainers)}
        </div>
      </div>
    </div>
  {/if}

  {#if generalContributors.length > 0}
    <div class="about-collapsible-header">
      <button
        type="button"
        class="about-collapsible-toggle"
        aria-expanded={contributorsOpen}
        onclick={() => (contributorsOpen = !contributorsOpen)}
      >
        <span class="about-collapsible-title">{$tStore('about.contributors')}</span>
        <span class="about-collapsible-count">{generalContributors.length}</span>
        <ChevronDown
          size={14}
          class="about-collapsible-chevron {contributorsOpen ? 'is-open' : ''}"
        />
      </button>
      {#if maintainers.length === 0}
        <a
          href={`${appInfo.repoUrl}/blob/main/docs/CONTRIBUTORS.md`}
          target="_blank"
          rel="noreferrer"
          class="contributor-full-link"
        >
          <span>{$tStore('about.view_full_roster')}</span>
          <ArrowUpRight size={12} />
        </a>
      {/if}
    </div>
    <div class="vinta-collapse" class:is-open={contributorsOpen}>
      <div class="vinta-collapse-inner">
        <div class="about-collapsible-panel">
          {@render creditList(generalContributors)}
        </div>
      </div>
    </div>
  {/if}

  {#if testers.length > 0}
    <div class="about-collapsible-header">
      <button
        type="button"
        class="about-collapsible-toggle"
        aria-expanded={testersOpen}
        onclick={() => (testersOpen = !testersOpen)}
      >
        <span class="about-collapsible-title">{$tStore('about.testers')}</span>
        <span class="about-collapsible-count">{testers.length}</span>
        <ChevronDown
          size={14}
          class="about-collapsible-chevron {testersOpen ? 'is-open' : ''}"
        />
      </button>
      {#if maintainers.length === 0 && generalContributors.length === 0}
        <a
          href={`${appInfo.repoUrl}/blob/main/docs/CONTRIBUTORS.md`}
          target="_blank"
          rel="noreferrer"
          class="contributor-full-link"
        >
          <span>{$tStore('about.view_full_roster')}</span>
          <ArrowUpRight size={12} />
        </a>
      {/if}
    </div>
    <div class="vinta-collapse" class:is-open={testersOpen}>
      <div class="vinta-collapse-inner">
        <div class="about-collapsible-panel">
          {@render testerGrid(testerRows)}
        </div>
      </div>
    </div>
  {/if}
</div>

<style src="../../styles/settings/AboutTab.css"></style>
