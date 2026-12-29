<!--
  @fileoverview Overlay page unifying Notifications, Developer Announcements, and Release Notes
  on top of the active workspace page without destroying workspace state.
-->
<script lang="ts">
  import { onMount, getContext, tick } from 'svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import {
    Archive,
    Bell,
    ChevronDown,
    Megaphone,
    ScrollText,
    CheckCheck,
    ArrowUpRight,
    Settings,
    User,
    Trash2,
    RefreshCw,
    AlertTriangle
  } from 'lucide-svelte'
  import OverlayPage from '../../components/OverlayPage.svelte'
  import BentoCard from '../../components/BentoCard.svelte'
  import EmptyState from '../../components/EmptyState.svelte'
  import Notification from '../../components/Notification.svelte'
  import HorizontalTabSelection, {
    type TabItem
  } from '../../components/HorizontalTabSelection.svelte'
  import ScrollView from '../../components/ScrollView.svelte'
  import MarkdownViewer from '../../components/MarkdownViewer.svelte'
  import { islandTooltip } from '../../services/islandTooltip'
  import appIcon from '@appicon'
  import {
    getCachedAnnouncements,
    getCachedRecentReleases,
    getDeveloperAnnouncements,
    getReleaseNotes,
    getReleaseNotesSeries,
    markAnnouncementsRead,
    announcementsFetchErrorStore,
    targetAnnouncementIdStore,
    extractFirstAnnouncementImage,
    formatRelativeAnnouncementDate,
    type AnnouncementItem,
    type ReleaseNotesEntry
  } from '../../services/announcementsService'
  import {
    notifData,
    archivedNotifData,
    clearArchivedNotifications,
    dndStore,
    appInfoStore,
    updateInfoStore,
    notificationsOverlayTabStore,
    activeSettingsTabStore,
    tStore,
    type IslandConfig,
    type NotificationsOverlayTab
  } from '../../store'
  import { nativeIconsStore, parseAumid } from '../../services/iconService'
  import SettingsPage, {
    config as settingsConfig
  } from '../SettingsPage.svelte'

  interface Props {
    onClose: () => void
  }

  let { onClose }: Props = $props()

  const navigate = getContext<
    | ((page: unknown, pageConfig: IslandConfig, expand?: boolean) => void)
    | undefined
  >('navigate')

  function openNotificationSettings() {
    $activeSettingsTabStore = 'notifications'
    onClose()
    navigate?.(SettingsPage, settingsConfig, true)
  }

  const MAX_ANNOUNCEMENTS = 10
  const SEEN_RELEASE_VERSION_KEY = 'vinta_seen_release_notes_version'

  const cached = getCachedAnnouncements()
  const cachedReleases = getCachedRecentReleases()
  let announcements = $state<AnnouncementItem[]>(cached?.items || [])
  let visibleAnnouncements = $derived(announcements.slice(0, MAX_ANNOUNCEMENTS))
  let hasUnread = $state<boolean>(cached?.hasUnread || false)
  let isLoadingAnnouncements = $state<boolean>(!cached)
  let releaseNotesSeries = $state<ReleaseNotesEntry[]>(cachedReleases)
  let fallbackCurrentRelease = $state<ReleaseNotesEntry | null>(null)
  let isLoadingNotes = $state<boolean>(cachedReleases.length === 0)
  let loadedAnnouncements = false
  let loadedReleases = false
  let failedAvatars = new SvelteSet<string>()
  let isConfirmingClear = $state(false)
  let clearConfirmTimeout: number | undefined
  let selectedAppFilter = $state<string | null>(null)
  let failedFilterIcons = new SvelteSet<string>()
  let filterBarEl = $state<HTMLDivElement | null>(null)

  let seenReleaseVersion = $state<string>(readSeenReleaseVersion())

  function readSeenReleaseVersion(): string {
    try {
      return localStorage.getItem(SEEN_RELEASE_VERSION_KEY) || ''
    } catch {
      return ''
    }
  }

  function markLatestReleaseSeen(version: string) {
    if (!version) return
    seenReleaseVersion = version
    try {
      localStorage.setItem(SEEN_RELEASE_VERSION_KEY, version)
    } catch {
      // Ignore storage write failure
    }
  }

  const isImageSrc = (src: string | undefined): src is string =>
    Boolean(
      src &&
      (src.startsWith('data:image/') ||
        src.startsWith('http://') ||
        src.startsWith('https://') ||
        src.startsWith('/') ||
        src.startsWith('blob:'))
    )

  const getNotifAppKey = (n: { aumid?: string; appName?: string }) =>
    (n.aumid || n.appName || 'other').trim().toLowerCase()

  let showArchived = $state(false)
  const sourceNotifications = $derived(
    showArchived ? $archivedNotifData : $notifData
  )

  const appFilterEntries = $derived.by(() => {
    const map: Record<string, { key: string; label: string; icon: string }> = {}
    for (const n of sourceNotifications) {
      const key = getNotifAppKey(n)
      if (!map[key]) {
        const parsed = n.aumid ? parseAumid(n.aumid) : null
        const label =
          n.appName || parsed?.displayName || $tStore('notification.title')
        const isVinta =
          (n.aumid || '').toLowerCase().includes('freematrixstudios.vinta') ||
          (n.appName || '').toLowerCase().startsWith('vinta')
        const rawIcon = isVinta
          ? appIcon
          : [
              n.appLogo,
              n.icon,
              n.aumid ? $nativeIconsStore[n.aumid] : '',
              n.appName ? $nativeIconsStore[n.appName] : ''
            ].find((c) => isImageSrc(c)) || ''
        map[key] = { key, label, icon: rawIcon }
      }
    }
    return Object.values(map)
  })

  const expandedAnnouncements = new SvelteSet<string>()
  const failedPreviewImages = new SvelteSet<string>()

  function isAnnouncementExpanded(item: AnnouncementItem): boolean {
    return expandedAnnouncements.has(item.id)
  }

  function toggleAnnouncement(item: AnnouncementItem) {
    if (expandedAnnouncements.has(item.id)) {
      expandedAnnouncements.delete(item.id)
    } else {
      expandedAnnouncements.add(item.id)
    }
  }

  function syncDeepLinkedAnnouncement() {
    if ($notificationsOverlayTabStore !== 'announcements') return
    const targetId = $targetAnnouncementIdStore
    if (!targetId || announcements.length === 0) return

    const exists = announcements.some((a) => a.id === targetId)
    if (!exists) {
      targetAnnouncementIdStore.set(null)
      return
    }

    expandedAnnouncements.add(targetId)
    targetAnnouncementIdStore.set(null)

    void tick().then(() => {
      const el = document.querySelector<HTMLElement>(
        `[data-announcement-id="${CSS.escape(targetId)}"]`
      )
      if (!el) return
      const isLowSpec =
        document.documentElement.getAttribute('data-low-spec') === 'true'
      el.scrollIntoView({
        behavior: isLowSpec ? 'auto' : 'smooth',
        block: 'nearest'
      })
    })
  }
  $effect(syncDeepLinkedAnnouncement)

  const expandedReleases = new SvelteSet<string>()

  function isReleaseExpanded(version: string): boolean {
    return expandedReleases.has(version)
  }

  function toggleRelease(version: string) {
    if (expandedReleases.has(version)) {
      expandedReleases.delete(version)
    } else {
      expandedReleases.add(version)
    }
  }

  function handleFilterBarWheel(e: WheelEvent) {
    if (!filterBarEl || filterBarEl.scrollWidth <= filterBarEl.clientWidth) {
      return
    }
    if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) {
      e.preventDefault()
      filterBarEl.scrollLeft += e.deltaY
    }
  }

  const filteredNotifications = $derived(
    selectedAppFilter
      ? sourceNotifications.filter(
          (n) => getNotifAppKey(n) === selectedAppFilter
        )
      : sourceNotifications
  )

  $effect(function resetEmptyAppFilter() {
    if (
      selectedAppFilter &&
      !appFilterEntries.some((entry) => entry.key === selectedAppFilter)
    ) {
      selectedAppFilter = null
    }
  })

  function handleClearAll() {
    if (sourceNotifications.length <= 2 || isConfirmingClear) {
      if (clearConfirmTimeout) clearTimeout(clearConfirmTimeout)
      isConfirmingClear = false
      if (showArchived) {
        clearArchivedNotifications()
      } else {
        notifData.set([])
      }
    } else {
      isConfirmingClear = true
      if (clearConfirmTimeout) clearTimeout(clearConfirmTimeout)
      clearConfirmTimeout = window.setTimeout(() => {
        isConfirmingClear = false
      }, 2500)
    }
  }

  function syncClearConfirmState() {
    if (
      $notificationsOverlayTabStore !== 'notifications' ||
      sourceNotifications.length === 0
    ) {
      if (clearConfirmTimeout) clearTimeout(clearConfirmTimeout)
      isConfirmingClear = false
    }
  }
  $effect(syncClearConfirmState)

  const unreadAnnouncementCount = $derived.by(() => {
    const explicit = announcements.filter((a) => a.isUnread).length
    if (explicit > 0) return explicit
    return hasUnread ? 1 : 0
  })

  const latestReleaseVersion = $derived(
    releaseNotesSeries[0]?.version || $appInfoStore?.version || ''
  )

  const hasUnseenRelease = $derived(
    Boolean(
      latestReleaseVersion && latestReleaseVersion !== seenReleaseVersion
    )
  )

  const headerTabs = $derived<TabItem<NotificationsOverlayTab>[]>([
    {
      id: 'notifications',
      label: $tStore('dock.notifications'),
      icon: Bell,
      badge: $notifData.length > 0 ? $notifData.length : undefined
    },
    {
      id: 'announcements',
      label: $tStore('apps.announcements_name'),
      icon: Megaphone,
      badge: unreadAnnouncementCount > 0 ? unreadAnnouncementCount : undefined
    },
    {
      id: 'releases',
      label: $tStore('release_notes.title'),
      icon: ScrollText,
      badge: hasUnseenRelease ? 1 : undefined
    }
  ])

  function normalizeVersion(ver: string | undefined): string {
    return (ver || '').trim().replace(/^v+/i, '').toLowerCase()
  }

  function formatVersion(ver: string | undefined): string {
    const clean = (ver || '').trim().replace(/^v+/i, '')
    return clean ? `v${clean}` : 'v0.1.0'
  }

  async function loadAnnouncements(forceRefresh = false) {
    isLoadingAnnouncements = !getCachedAnnouncements()
    const payload = await getDeveloperAnnouncements(forceRefresh)
    if (payload && Array.isArray(payload.items)) {
      announcements = payload.items
      hasUnread = payload.hasUnread
    }
    isLoadingAnnouncements = false
  }

  function openUpdateSettings() {
    $activeSettingsTabStore = 'updates'
    onClose()
    navigate?.(SettingsPage, settingsConfig, true)
  }

  function parseSemver(ver: string | undefined): {
    major: number
    minor: number
    patch: number
    pre: string
  } | null {
    const clean = normalizeVersion(ver)
    const match = clean.match(/^(\d+)\.(\d+)\.(\d+)(?:-(.+))?$/)
    if (!match) return null
    return {
      major: Number(match[1]),
      minor: Number(match[2]),
      patch: Number(match[3]),
      pre: match[4] || ''
    }
  }

  function compareVersions(a: string | undefined, b: string | undefined): number {
    const pa = parseSemver(a)
    const pb = parseSemver(b)
    if (!pa || !pb) return 0
    if (pa.major !== pb.major) return pa.major - pb.major
    if (pa.minor !== pb.minor) return pa.minor - pb.minor
    if (pa.patch !== pb.patch) return pa.patch - pb.patch
    if (!pa.pre && pb.pre) return 1
    if (pa.pre && !pb.pre) return -1
    return pa.pre.localeCompare(pb.pre)
  }

  const installedVersionKey = $derived(normalizeVersion($appInfoStore?.version))

  const newerReleaseVersion = $derived.by(() => {
    if ($updateInfoStore?.updateAvailable && $updateInfoStore.latestVersion) {
      return $updateInfoStore.latestVersion
    }
    const latestFromList = releaseNotesSeries[0]?.version
    if (
      latestFromList &&
      installedVersionKey &&
      compareVersions(latestFromList, installedVersionKey) > 0
    ) {
      return latestFromList
    }
    return ''
  })

  const currentReleaseEntry = $derived.by(() => {
    if (!installedVersionKey) return releaseNotesSeries[0] || null
    const match = releaseNotesSeries.find(
      (entry) => normalizeVersion(entry.version) === installedVersionKey
    )
    return match || fallbackCurrentRelease
  })

  const otherReleases = $derived.by(() => {
    if (!currentReleaseEntry) return releaseNotesSeries
    const currentKey = normalizeVersion(currentReleaseEntry.version)
    return releaseNotesSeries.filter(
      (entry) => normalizeVersion(entry.version) !== currentKey
    )
  })

  async function loadReleaseNotes() {
    isLoadingNotes = releaseNotesSeries.length === 0
    try {
      const version = $appInfoStore?.version || '0.1.0'
      const normalized = normalizeVersion(version)
      releaseNotesSeries = await getReleaseNotesSeries(version)
      const hasInstalled = releaseNotesSeries.some(
        (entry) => normalizeVersion(entry.version) === normalized
      )
      if (!hasInstalled && normalized) {
        const currentBody = await getReleaseNotes(version)
        fallbackCurrentRelease = currentBody
          ? { version: normalized, body: currentBody }
          : null
      } else {
        fallbackCurrentRelease = null
      }
      if (
        $notificationsOverlayTabStore === 'releases' &&
        releaseNotesSeries[0]?.version
      ) {
        markLatestReleaseSeen(releaseNotesSeries[0].version)
      }
    } finally {
      isLoadingNotes = false
    }
  }

  async function handleMarkRead() {
    hasUnread = false
    announcements = announcements.map((it) => ({ ...it, isUnread: false }))
    await markAnnouncementsRead()
  }

  function ensureFeedLoaded() {
    if (
      $notificationsOverlayTabStore === 'releases' &&
      releaseNotesSeries[0]?.version
    ) {
      markLatestReleaseSeen(releaseNotesSeries[0].version)
    }
    if (
      $notificationsOverlayTabStore === 'announcements' &&
      !loadedAnnouncements
    ) {
      loadedAnnouncements = true
      void loadAnnouncements()
    } else if (
      $notificationsOverlayTabStore === 'releases' &&
      !loadedReleases
    ) {
      loadedReleases = true
      void loadReleaseNotes()
    }
  }

  $effect(ensureFeedLoaded)

  onMount(() => {
    ensureFeedLoaded()
  })
</script>

<OverlayPage
  dataVinta="notifications-overlay-page"
  title={$tStore('dock.notifications')}
  {onClose}
>
  {#snippet headerLeft()}
    <HorizontalTabSelection
      tabs={headerTabs}
      bind:value={$notificationsOverlayTabStore}
      colorVariant="subtle"
      ariaLabel={$tStore('dock.notifications')}
    />
  {/snippet}

  {#snippet headerActions()}
    {#if $notificationsOverlayTabStore === 'notifications'}
      <button
        type="button"
        class="overlay-action-btn overlay-dnd-btn"
        class:dnd-active={showArchived}
        aria-pressed={showArchived}
        onclick={() => {
          showArchived = !showArchived
          selectedAppFilter = null
          isConfirmingClear = false
        }}
        use:islandTooltip={{
          text: showArchived
            ? $tStore('notification.view_active')
            : $tStore('notification.view_archived'),
          position: 'bottom'
        }}
        aria-label={showArchived
          ? $tStore('notification.view_active')
          : $tStore('notification.view_archived')}
      >
        <Archive size={16} />
      </button>
      <button
        type="button"
        class="overlay-action-btn overlay-dnd-btn"
        class:dnd-active={$dndStore}
        onclick={() => dndStore.update((v) => !v)}
        use:islandTooltip={{
          text: $dndStore
            ? $tStore('notification.dnd_on')
            : $tStore('notification.dnd_off'),
          position: 'bottom'
        }}
        aria-label={$tStore('notification.dnd_aria')}
      >
        {#if $dndStore}
          <div class="dnd-zzz-icon">
            <Bell size={16} />
            <span class="zzz-badge">z<sup>Z</sup></span>
          </div>
        {:else}
          <Bell size={16} />
        {/if}
      </button>
      {#if sourceNotifications.length > 0}
        <button
          type="button"
          class="overlay-action-btn overlay-clear-btn"
          class:is-confirming={isConfirmingClear}
          onclick={handleClearAll}
          use:islandTooltip={{
            text: isConfirmingClear
              ? $tStore('notification.clear_confirm_tooltip')
              : $tStore('notification.clear_all'),
            position: 'bottom'
          }}
          aria-label={$tStore('notification.clear_aria')}
        >
          <Trash2 size={16} />
          {#if isConfirmingClear}
            <span>{$tStore('common.confirm')}</span>
          {/if}
        </button>
      {/if}
      {#if navigate}
        <button
          type="button"
          class="overlay-action-btn"
          onclick={openNotificationSettings}
          use:islandTooltip={{
            text: $tStore('settings.tabs.notifications'),
            position: 'bottom'
          }}
          aria-label={$tStore('settings.tabs.notifications')}
        >
          <Settings size={16} />
        </button>
      {/if}
    {:else if $notificationsOverlayTabStore === 'announcements' && hasUnread}
      <button
        type="button"
        class="overlay-action-btn overlay-read-btn"
        onclick={handleMarkRead}
        use:islandTooltip={{
          text: $tStore('announcements.mark_all_read'),
          position: 'bottom'
        }}
        aria-label={$tStore('announcements.mark_all_read')}
      >
        <CheckCheck size={16} />
      </button>
    {/if}
  {/snippet}

  <div class="notif-overlay-body">
    {#key $notificationsOverlayTabStore}
      <div class="notif-overlay-tab-pane">
        {#if $notificationsOverlayTabStore === 'notifications'}
          {#if appFilterEntries.length > 0}
            <div
              bind:this={filterBarEl}
              class="app-filter-bar"
              role="tablist"
              aria-label={$tStore('common.all')}
              onwheel={handleFilterBarWheel}
            >
              <button
                type="button"
                class="app-filter-pill app-filter-all"
                class:is-active={selectedAppFilter === null}
                onclick={() => (selectedAppFilter = null)}
              >
                <span>{$tStore('common.all')}</span>
              </button>
              {#each appFilterEntries as entry (entry.key)}
                <button
                  type="button"
                  class="app-filter-pill app-filter-circle"
                  class:is-active={selectedAppFilter === entry.key}
                  use:islandTooltip={{ text: entry.label, position: 'bottom' }}
                  aria-label={entry.label}
                  onclick={() =>
                    (selectedAppFilter =
                      selectedAppFilter === entry.key ? null : entry.key)}
                >
                  {#if isImageSrc(entry.icon) && !failedFilterIcons.has(entry.icon)}
                    <img
                      src={entry.icon}
                      alt=""
                      class="app-filter-icon"
                      onerror={() => {
                        if (entry.icon) failedFilterIcons.add(entry.icon)
                      }}
                    />
                  {:else}
                    <Bell size={16} />
                  {/if}
                </button>
              {/each}
            </div>
          {/if}
          <Notification
            expanded={true}
            inOverlay={true}
            isArchived={showArchived}
            notifications={filteredNotifications}
          />
        {:else if $notificationsOverlayTabStore === 'announcements'}
          <ScrollView class="notif-overlay-scroll">
            {#if isLoadingAnnouncements}
              <div class="notif-overlay-empty">
                <span>{$tStore('common.loading')}</span>
              </div>
            {:else if announcements.length === 0}
              <EmptyState
                icon={Megaphone}
                title={$tStore('announcements.empty_title')}
                description={$announcementsFetchErrorStore
                  ? $tStore('announcements.offline_hint')
                  : $tStore('announcements.empty_desc')}
              />
              {#if $announcementsFetchErrorStore}
                <div class="announcements-retry-wrap">
                  <button
                    type="button"
                    class="announcements-retry-btn"
                    onclick={() => loadAnnouncements(true)}
                  >
                    <RefreshCw size={12} />
                    <span>{$tStore('common.retry')}</span>
                  </button>
                </div>
              {/if}
            {:else}
              <div class="overlay-feed-list">
                {#each visibleAnnouncements as item (item.id)}
                  {@const isExpanded = isAnnouncementExpanded(item)}
                  {@const previewImage = extractFirstAnnouncementImage(item.body)}
                  {@const relDate = formatRelativeAnnouncementDate(item.publishedAt)}
                  <div data-announcement-id={item.id}>
                    <BentoCard
                      variant="bento"
                      class="overlay-feed-card {item.isUnread ? 'is-unread' : ''}"
                    >
                      <button
                        type="button"
                        class="feed-card-toggle"
                        aria-expanded={isExpanded}
                        onclick={() => toggleAnnouncement(item)}
                      >
                        <div class="announcement-toggle-meta">
                          <span class="announcement-toggle-title">
                            {item.title}
                          </span>
                          <div class="post-meta-right">
                            {#if item.isUnread}
                              <span class="card-unread-pill">
                                {$tStore('announcements.new_badge')}
                              </span>
                            {/if}
                            {#if relDate || item.publishedAt}
                              <span class="card-item-date">
                                {relDate || item.publishedAt}
                              </span>
                            {/if}
                          </div>
                        </div>
                        <ChevronDown
                          size={14}
                          class="feed-card-chevron {isExpanded ? 'is-open' : ''}"
                        />
                      </button>

                      {#if previewImage && !failedPreviewImages.has(previewImage)}
                        <button
                          type="button"
                          class="announcement-collapsed-preview"
                          class:is-expanded={isExpanded}
                          onclick={() => toggleAnnouncement(item)}
                          aria-label={item.title}
                        >
                          <img
                            src={previewImage}
                            alt=""
                            class="announcement-collapsed-preview-img"
                            loading="lazy"
                            decoding="async"
                            onerror={() => failedPreviewImages.add(previewImage)}
                          />
                        </button>
                      {/if}

                    {#if isExpanded}
                      {@const expandedBody = previewImage
                        ? item.body.replace(
                            new RegExp(
                              `!\\[[^\\]]*\\]\\(${previewImage.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\)\\s*`
                            ),
                            ''
                          )
                        : item.body}
                      <div class="feed-card-expand-body">
                        <div class="author-meta-row">
                          <div class="author-info-box">
                            <div class="author-avatar-box">
                              {#if item.authorAvatar && !failedAvatars.has(item.authorAvatar)}
                                <img
                                  src={item.authorAvatar}
                                  alt=""
                                  class="author-avatar-img"
                                  onerror={() => {
                                    if (item.authorAvatar)
                                      failedAvatars.add(item.authorAvatar)
                                  }}
                                />
                              {:else}
                                <div class="author-avatar-fallback">
                                  <User size={12} />
                                </div>
                              {/if}
                            </div>
                            <span class="author-name">
                              {item.authorName || 'Vinta Team'}
                            </span>
                          </div>
                        </div>

                        {#if expandedBody.trim()}
                          <div class="feed-card-markdown">
                            <MarkdownViewer content={expandedBody} />
                          </div>
                        {/if}

                        {#if item.url && /^https?:\/\//i.test(item.url)}
                          <a
                            href={item.url}
                            target="_blank"
                            rel="noreferrer"
                            class="card-item-link"
                          >
                            <span>{$tStore('announcements.view_github')}</span>
                            <ArrowUpRight size={12} />
                          </a>
                        {/if}
                      </div>
                    {/if}
                  </BentoCard>
                  </div>
                {/each}
              </div>
            {/if}
          </ScrollView>
        {:else}
          <ScrollView class="notif-overlay-scroll">
            {#if isLoadingNotes}
              <div class="notif-overlay-empty">
                <span>{$tStore('common.loading')}</span>
              </div>
            {:else}
              <div class="overlay-feed-list">
                {#if newerReleaseVersion}
                  <div class="overlay-outdated-banner" role="status">
                    <div class="overlay-outdated-text">
                      <AlertTriangle size={14} />
                      <span>
                        {$tStore('release_notes.outdated_warning', {
                          version: formatVersion(newerReleaseVersion)
                        })}
                      </span>
                    </div>
                    <button
                      type="button"
                      class="overlay-outdated-action"
                      onclick={openUpdateSettings}
                    >
                      {$tStore('release_notes.open_updates')}
                    </button>
                  </div>
                {/if}

                {#if currentReleaseEntry}
                  {@const isCurrentExpanded = isReleaseExpanded(
                    currentReleaseEntry.version
                  )}
                  <div class="overlay-section-label">
                    {$tStore('release_notes.current_section')}
                  </div>
                  <BentoCard variant="bento" class="overlay-feed-card">
                    <button
                      type="button"
                      class="feed-card-toggle"
                      aria-expanded={isCurrentExpanded}
                      onclick={() => toggleRelease(currentReleaseEntry.version)}
                    >
                      <div class="overlay-release-heading">
                        <div class="overlay-version-pill">
                          <ScrollText size={12} />
                          <span>{formatVersion(currentReleaseEntry.version)}</span>
                        </div>
                        <span class="overlay-current-badge">
                          {$tStore('release_notes.current_badge')}
                        </span>
                      </div>
                      <ChevronDown
                        size={14}
                        class="feed-card-chevron {isCurrentExpanded ? 'is-open' : ''}"
                      />
                    </button>
                    {#if isCurrentExpanded}
                      <div class="feed-card-markdown">
                        <MarkdownViewer content={currentReleaseEntry.body} />
                      </div>
                    {/if}
                  </BentoCard>
                {/if}

                {#if otherReleases.length > 0}
                  <div class="overlay-section-label">
                    {$tStore('release_notes.other_section')}
                  </div>
                  {#each otherReleases as entry (entry.version)}
                    {@const isExpanded = isReleaseExpanded(entry.version)}
                    <BentoCard variant="bento" class="overlay-feed-card">
                      <button
                        type="button"
                        class="feed-card-toggle"
                        aria-expanded={isExpanded}
                        onclick={() => toggleRelease(entry.version)}
                      >
                        <div class="overlay-release-heading">
                          <div class="overlay-version-pill">
                            <ScrollText size={12} />
                            <span>{formatVersion(entry.version)}</span>
                          </div>
                        </div>
                        <ChevronDown
                          size={14}
                          class="feed-card-chevron {isExpanded ? 'is-open' : ''}"
                        />
                      </button>
                      {#if isExpanded}
                        <div class="feed-card-markdown">
                          <MarkdownViewer content={entry.body} />
                        </div>
                      {/if}
                    </BentoCard>
                  {/each}
                {/if}
                {#if $appInfoStore?.repoUrl}
                  <a
                    href="{$appInfoStore.repoUrl}/releases"
                    target="_blank"
                    rel="noreferrer"
                    class="card-item-link releases-github-link"
                  >
                    <span>{$tStore('release_notes.view_all_github')}</span>
                    <ArrowUpRight size={12} />
                  </a>
                {/if}
              </div>
            {/if}
          </ScrollView>
        {/if}
      </div>
    {/key}
  </div>
</OverlayPage>

<style src="../styles/NotificationsOverlayPage.css"></style>
