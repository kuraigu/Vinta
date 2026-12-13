<!--
  @component AppsModulesTab
  @description Application and widget visibility toggles. Configures which apps appear
  in the dock, which glance cards show on the collapsed island, and what page opens on wake.
-->
<script lang="ts">
  import {
    FileText,
    Music,
    Bell,
    ToggleRight,
    Calculator,
    Timer,
    Calendar,
    CloudSun,
    FolderDown,
    Activity,
    Compass,
    Megaphone,
    Clock,
    Battery,
    Wifi,
    MoreHorizontal,
    RotateCcw,
    GraduationCap,
    ListChecks,
    Pin,
    Terminal,
    Globe,
    Gamepad2,
    SlidersHorizontal,
    ChevronDown
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import {
    pageVisibilityStore,
    defaultPageVisibility,
    homeWidgetsVisibilityStore,
    defaultHomeWidgetsVisibility,
    homeWidgetsOrderStore,
    defaultHomeWidgetsOrder,
    normalizeHomeWidgetsOrder,
    homeWidgetSizesStore,
    defaultHomeWidgetSizes,
    homeWidgetMenuEnabledStore,
    dockPinnedAppsStore,
    defaultDockPinnedApps,
    batteryDataStore,
    tStore,
    type HomeWidgetsVisibility,
    type PageVisibility,
    type DockPinnedApps
  } from '../../../store'
  import { ALL_PINNABLE_DOCK_PAGES } from '../../../controllers/pageRegistry'

  let dockPinnedExpanded = $state(false)
  let pinnedDockCount = $derived(
    ALL_PINNABLE_DOCK_PAGES.filter((def) => {
      if (!def.pinKey) return false
      return def.pinKey === 'webapps'
        ? $dockPinnedAppsStore.webapps !== false
        : Boolean($dockPinnedAppsStore[def.pinKey])
    }).length
  )

  let hasBattery = $derived($batteryDataStore.hasBattery)

  function isRecordEqual<T extends object>(a: T, b: T): boolean {
    const keys = new Set([...Object.keys(a), ...Object.keys(b)]) as Set<keyof T>
    for (const k of keys) {
      if (a[k] !== b[k]) return false
    }
    return true
  }

  let isPagesDefault = $derived(
    isRecordEqual($pageVisibilityStore, defaultPageVisibility)
  )

  let orderedHomeWidgets = $derived(
    normalizeHomeWidgetsOrder($homeWidgetsOrderStore)
  )

  let isWidgetOrderDefault = $derived(
    orderedHomeWidgets.length === defaultHomeWidgetsOrder.length &&
      orderedHomeWidgets.every((id, i) => id === defaultHomeWidgetsOrder[i])
  )

  let isHomeWidgetsDefault = $derived(
    isRecordEqual($homeWidgetsVisibilityStore, defaultHomeWidgetsVisibility) &&
      isRecordEqual($homeWidgetSizesStore, defaultHomeWidgetSizes) &&
      $homeWidgetMenuEnabledStore === homeWidgetMenuEnabledStore.defaultValue &&
      isWidgetOrderDefault
  )

  let isDockPinnedDefault = $derived(
    isRecordEqual($dockPinnedAppsStore, defaultDockPinnedApps)
  )

  let isAllDefault = $derived(
    isPagesDefault && isHomeWidgetsDefault && isDockPinnedDefault
  )

  function resetPages() {
    pageVisibilityStore.reset()
  }

  function resetHomeWidgets() {
    homeWidgetsVisibilityStore.reset()
    homeWidgetSizesStore.reset()
    homeWidgetMenuEnabledStore.reset()
    homeWidgetsOrderStore.reset()
  }

  function resetDockPinned() {
    dockPinnedAppsStore.reset()
  }

  function resetAllAppsAndWidgets() {
    resetPages()
    resetHomeWidgets()
    resetDockPinned()
  }

  function toggleHomeWidget(key: keyof HomeWidgetsVisibility) {
    const raw = $homeWidgetsVisibilityStore[key]
    const isCurrentlyActive =
      key === 'spotlight' ||
      key === 'announcements' ||
      key === 'media' ||
      key === 'notifications'
        ? raw !== false
        : Boolean(raw)
    $homeWidgetsVisibilityStore = {
      ...$homeWidgetsVisibilityStore,
      [key]: !isCurrentlyActive
    }
  }

  function togglePage(key: keyof PageVisibility) {
    const raw = $pageVisibilityStore[key]
    const isCurrentlyActive =
      key === 'calendar' || key === 'performance' ? raw !== false : Boolean(raw)
    $pageVisibilityStore = {
      ...$pageVisibilityStore,
      [key]: !isCurrentlyActive
    }
  }

  function toggleDockPinned(key: keyof DockPinnedApps) {
    $dockPinnedAppsStore = {
      ...$dockPinnedAppsStore,
      [key]: !$dockPinnedAppsStore[key]
    }
  }

  function isBriefFeedChecked(): boolean {
    return (
      Boolean($homeWidgetsVisibilityStore.calendar) ||
      $homeWidgetsVisibilityStore.announcements !== false ||
      $homeWidgetsVisibilityStore.notifications !== false
    )
  }

  function toggleBriefFeed(): void {
    const next = !isBriefFeedChecked()
    $homeWidgetsVisibilityStore = {
      ...$homeWidgetsVisibilityStore,
      calendar: next,
      announcements: next,
      notifications: next
    }
  }
</script>

<div class="apps-modules-tab setting-group">
  <BentoCard variant="group">
    <SettingItem label={$tStore('settings.modules_reset_all')} icon={RotateCcw}>
      <button
        type="button"
        class="reset-all-btn"
        disabled={isAllDefault}
        onclick={resetAllAppsAndWidgets}
      >
        <RotateCcw size={12} strokeWidth={2.2} />
        <span>{$tStore('common.reset')}</span>
      </button>
    </SettingItem>
  </BentoCard>

  <SettingSectionHeader title={$tStore('settings.modules_home_widgets')}>
    {#snippet actions()}
      {#if !isHomeWidgetsDefault}
        <button
          type="button"
          class="section-reset-link"
          onclick={resetHomeWidgets}
        >
          <RotateCcw size={12} strokeWidth={2.2} />
          <span>{$tStore('common.reset')}</span>
        </button>
      {/if}
    {/snippet}
  </SettingSectionHeader>

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.widgets_menu_label')}
      description={$tStore('settings.widgets_menu_desc')}
      icon={MoreHorizontal}
      isDefault={$homeWidgetMenuEnabledStore ===
        homeWidgetMenuEnabledStore.defaultValue}
      onReset={() => homeWidgetMenuEnabledStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$homeWidgetMenuEnabledStore}
        ariaLabel={$tStore('settings.widgets_menu_label')}
      />
    </SettingItem>

    <SettingItem label={$tStore('settings.modules_clock_time')} icon={Clock}>
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.clock}
        onchange={() => toggleHomeWidget('clock')}
        ariaLabel={$tStore('settings.modules_clock_time')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.modules_weather_forecast')}
      icon={CloudSun}
    >
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.weather}
        onchange={() => toggleHomeWidget('weather')}
        ariaLabel={$tStore('settings.modules_weather_forecast')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.modules_battery_power')}
      icon={Battery}
      disabled={!hasBattery}
    >
      <ToggleSwitch
        checked={hasBattery && $homeWidgetsVisibilityStore.battery}
        disabled={!hasBattery}
        onchange={() => toggleHomeWidget('battery')}
        ariaLabel={$tStore('settings.modules_battery_power')}
      />
    </SettingItem>

    <SettingItem label={$tStore('settings.modules_wireless')} icon={Wifi}>
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.wireless}
        onchange={() => toggleHomeWidget('wireless')}
        ariaLabel={$tStore('settings.modules_wireless')}
      />
    </SettingItem>

    <SettingItem label={$tStore('settings.modules_spotlight')} icon={Compass}>
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.spotlight !== false}
        onchange={() => toggleHomeWidget('spotlight')}
        ariaLabel={$tStore('settings.modules_spotlight')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.widgets_media_label')}
      description={$tStore('settings.widgets_media_desc')}
      icon={Music}
      isDefault={$homeWidgetsVisibilityStore.media !== false}
      onReset={() =>
        homeWidgetsVisibilityStore.update((v) => ({ ...v, media: true }))}
    >
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.media !== false}
        onchange={() => toggleHomeWidget('media')}
        ariaLabel={$tStore('settings.widgets_media_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('home.widget_brief_label')}
      description={$tStore('home.widget_brief_desc')}
      icon={Calendar}
    >
      <ToggleSwitch
        checked={isBriefFeedChecked()}
        onchange={toggleBriefFeed}
        ariaLabel={$tStore('home.widget_brief_label')}
      />
      {#snippet nested()}
        <div class="setting-nested-row">
          <span class="setting-nested-label">
            <Calendar size={14} />
            <span>{$tStore('settings.modules_calendar_date')}</span>
          </span>
          <ToggleSwitch
            checked={$homeWidgetsVisibilityStore.calendar}
            onchange={() => toggleHomeWidget('calendar')}
            ariaLabel={$tStore('settings.modules_calendar_date')}
          />
        </div>
        <div class="setting-nested-row">
          <span class="setting-nested-label">
            <Megaphone size={14} />
            <span>{$tStore('settings.modules_announcements')}</span>
          </span>
          <ToggleSwitch
            checked={$homeWidgetsVisibilityStore.announcements !== false}
            onchange={() => toggleHomeWidget('announcements')}
            ariaLabel={$tStore('settings.modules_announcements')}
          />
        </div>
        <div class="setting-nested-row">
          <span class="setting-nested-label">
            <Bell size={14} />
            <span>{$tStore('settings.modules_notifications_glance')}</span>
          </span>
          <ToggleSwitch
            checked={$homeWidgetsVisibilityStore.notifications !== false}
            onchange={() => toggleHomeWidget('notifications')}
            ariaLabel={$tStore('settings.modules_notifications_glance')}
          />
        </div>
      {/snippet}
    </SettingItem>

    <SettingItem
      label={$tStore('settings.modules_action_glance')}
      icon={ToggleRight}
    >
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.actionCenter}
        onchange={() => toggleHomeWidget('actionCenter')}
        ariaLabel={$tStore('settings.modules_action_glance')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.modules_stats_glance')}
      icon={Activity}
    >
      <ToggleSwitch
        checked={Boolean($homeWidgetsVisibilityStore.systemStats)}
        onchange={() => toggleHomeWidget('systemStats')}
        ariaLabel={$tStore('settings.modules_stats_glance')}
      />
    </SettingItem>

    <SettingItem label={$tStore('flashcards.title')} icon={GraduationCap}>
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.flashcards !== false}
        onchange={() => toggleHomeWidget('flashcards')}
        ariaLabel={$tStore('flashcards.title')}
      />
    </SettingItem>

    <SettingItem label={$tStore('habits.title')} icon={ListChecks}>
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.habits !== false}
        onchange={() => toggleHomeWidget('habits')}
        ariaLabel={$tStore('habits.title')}
      />
    </SettingItem>

    <SettingItem label={$tStore('notes.pinned_home_title')} icon={Pin}>
      <ToggleSwitch
        checked={$homeWidgetsVisibilityStore.pinnedNote !== false}
        onchange={() => toggleHomeWidget('pinnedNote')}
        ariaLabel={$tStore('notes.pinned_home_title')}
      />
    </SettingItem>

    <SettingItem label={$tStore('devhub.title')} icon={Terminal}>
      <ToggleSwitch
        checked={Boolean($homeWidgetsVisibilityStore.devhub)}
        onchange={() => toggleHomeWidget('devhub')}
        ariaLabel={$tStore('devhub.title')}
      />
    </SettingItem>
  </BentoCard>

  <SettingSectionHeader title={$tStore('settings.modules_pages_features')}>
    {#snippet actions()}
      {#if !isPagesDefault}
        <button type="button" class="section-reset-link" onclick={resetPages}>
          <RotateCcw size={12} strokeWidth={2.2} />
          <span>{$tStore('common.reset')}</span>
        </button>
      {/if}
    {/snippet}
  </SettingSectionHeader>

  <BentoCard variant="group">
    <SettingItem label={$tStore('apps.actioncenter_name')} icon={ToggleRight}>
      <ToggleSwitch
        checked={$pageVisibilityStore.actioncenter}
        onchange={() => togglePage('actioncenter')}
        ariaLabel={$tStore('apps.actioncenter_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('apps.calendar_name')} icon={Calendar}>
      <ToggleSwitch
        checked={$pageVisibilityStore.calendar !== false}
        onchange={() => togglePage('calendar')}
        ariaLabel={$tStore('apps.calendar_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('apps.calculator_name')} icon={Calculator}>
      <ToggleSwitch
        checked={$pageVisibilityStore.calculator}
        onchange={() => togglePage('calculator')}
        ariaLabel={$tStore('apps.calculator_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('apps.fileshelf_name')} icon={FolderDown}>
      <ToggleSwitch
        checked={$pageVisibilityStore.fileshelf !== false}
        onchange={() => togglePage('fileshelf')}
        ariaLabel={$tStore('apps.fileshelf_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('apps.weather_name')} icon={CloudSun}>
      <ToggleSwitch
        checked={$pageVisibilityStore.weather !== false}
        onchange={() => togglePage('weather')}
        ariaLabel={$tStore('apps.weather_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('settings.modules_timer_focus')} icon={Timer}>
      <ToggleSwitch
        checked={$pageVisibilityStore.timer !== false}
        onchange={() => {
          const next = !($pageVisibilityStore.timer !== false)
          $pageVisibilityStore = {
            ...$pageVisibilityStore,
            timer: next,
            focus: next
          }
        }}
        ariaLabel={$tStore('settings.modules_timer_focus')}
      />
    </SettingItem>

    <SettingItem label={$tStore('settings.modules_now_playing')} icon={Music}>
      <ToggleSwitch
        checked={$pageVisibilityStore.media}
        onchange={() => togglePage('media')}
        ariaLabel={$tStore('settings.modules_now_playing')}
      />
    </SettingItem>

    <SettingItem label={$tStore('apps.notes_name')} icon={FileText}>
      <ToggleSwitch
        checked={$pageVisibilityStore.notes}
        onchange={() => togglePage('notes')}
        ariaLabel={$tStore('apps.notes_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('apps.notifs_name')} icon={Bell}>
      <ToggleSwitch
        checked={$pageVisibilityStore.notifications}
        onchange={() => togglePage('notifications')}
        ariaLabel={$tStore('apps.notifs_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('apps.performance_name')} icon={Activity}>
      <ToggleSwitch
        checked={$pageVisibilityStore.performance !== false}
        onchange={() => togglePage('performance')}
        ariaLabel={$tStore('apps.performance_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('flashcards.title')} icon={GraduationCap}>
      <ToggleSwitch
        checked={$pageVisibilityStore.flashcards !== false}
        onchange={() => togglePage('flashcards')}
        ariaLabel={$tStore('flashcards.title')}
      />
    </SettingItem>

    <SettingItem label={$tStore('habits.title')} icon={ListChecks}>
      <ToggleSwitch
        checked={$pageVisibilityStore.habits !== false}
        onchange={() => togglePage('habits')}
        ariaLabel={$tStore('habits.title')}
      />
    </SettingItem>

    <SettingItem label={$tStore('dock.webapps')} icon={Globe}>
      <ToggleSwitch
        checked={$pageVisibilityStore.webapps !== false}
        onchange={() => togglePage('webapps')}
        ariaLabel={$tStore('dock.webapps')}
      />
    </SettingItem>

    <SettingItem label={$tStore('devhub.title')} icon={Terminal}>
      <ToggleSwitch
        checked={$pageVisibilityStore.devhub !== false}
        onchange={() => togglePage('devhub')}
        ariaLabel={$tStore('devhub.title')}
      />
    </SettingItem>

    <SettingItem label={$tStore('gamemode.title')} icon={Gamepad2}>
      <ToggleSwitch
        checked={$pageVisibilityStore.gamemode !== false}
        onchange={() => togglePage('gamemode')}
        ariaLabel={$tStore('gamemode.title')}
      />
    </SettingItem>

    <SettingItem label={$tStore('mixer.title')} icon={SlidersHorizontal}>
      <ToggleSwitch
        checked={$pageVisibilityStore.audiomixer !== false}
        onchange={() => togglePage('audiomixer')}
        ariaLabel={$tStore('mixer.title')}
      />
    </SettingItem>
  </BentoCard>

  <SettingSectionHeader title={$tStore('settings.modules_dock_pinned')}>
    {#snippet actions()}
      {#if !isDockPinnedDefault}
        <button
          type="button"
          class="section-reset-link"
          onclick={resetDockPinned}
        >
          <RotateCcw size={12} strokeWidth={2.2} />
          <span>{$tStore('common.reset')}</span>
        </button>
      {/if}
    {/snippet}
  </SettingSectionHeader>

  <BentoCard variant="group">
    <button
      type="button"
      class="dock-pins-collapse-trigger"
      aria-expanded={dockPinnedExpanded}
      onclick={() => (dockPinnedExpanded = !dockPinnedExpanded)}
    >
      <span class="dock-pins-collapse-label">
        <Pin size={14} aria-hidden="true" />
        <span>
          {$tStore('settings.modules_dock_pinned_desc', {
            count: pinnedDockCount
          })}
        </span>
      </span>
      <ChevronDown
        size={14}
        class={`dock-pins-chevron ${dockPinnedExpanded ? 'is-open' : ''}`}
      />
    </button>

    {#if dockPinnedExpanded}
      <div class="dock-pin-chips-grid">
        {#each ALL_PINNABLE_DOCK_PAGES as def (def.id)}
          {#if def.pinKey}
            {@const pinKey = def.pinKey}
            {@const IconComp = def.icon}
            {@const isChecked =
              pinKey === 'webapps'
                ? $dockPinnedAppsStore.webapps !== false
                : Boolean($dockPinnedAppsStore[pinKey])}
            <button
              type="button"
              class="dock-pin-chip"
              class:is-pinned={isChecked}
              aria-pressed={isChecked}
              onclick={() => toggleDockPinned(pinKey)}
            >
              <IconComp size={14} aria-hidden="true" />
              <span class="dock-pin-chip-label">{$tStore(def.labelKey)}</span>
            </button>
          {/if}
        {/each}
      </div>
    {/if}
  </BentoCard>
</div>

<style src="../../styles/settings/AppsModulesTab.css"></style>
