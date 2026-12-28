<!--
  @component AppsModulesTab
  @description Application and widget visibility toggles. Configures which apps appear
  in the dock, which glance cards show on the collapsed island, and what page opens on wake.
-->
<script lang="ts">
  import { getContext } from 'svelte'
  import { ChevronDown, RotateCcw, Trash2 } from 'lucide-svelte'
  import FileText from '~icons/fluent/document-text-16-filled'
  import Music from '~icons/fluent/music-note-2-16-filled'
  import Bell from '~icons/fluent/alert-16-filled'
  import ToggleRight from '~icons/fluent/toggle-right-16-filled'
  import Calculator from '~icons/fluent/calculator-16-filled'
  import Timer from '~icons/fluent/timer-16-filled'
  import Calendar from '~icons/fluent/calendar-16-filled'
  import CloudSun from '~icons/fluent/weather-partly-cloudy-day-16-filled'
  import FolderDown from '~icons/fluent/folder-16-filled'
  import Home from '~icons/fluent/home-16-filled'
  import GraduationCap from '~icons/fluent/hat-graduation-16-filled'
  import ListChecks from '~icons/fluent/task-list-square-ltr-16-filled'
  import Pin from '~icons/fluent/pin-16-filled'
  import Terminal from '~icons/fluent/code-16-filled'
  import Globe from '~icons/fluent/globe-16-filled'
  import Gamepad2 from '~icons/fluent/games-16-filled'
  import Keyboard from '~icons/fluent/keyboard-16-filled'
  import SlidersHorizontal from '~icons/fluent/options-16-filled'
  import Clipboard from '~icons/fluent/clipboard-16-filled'
  import Camera from '~icons/fluent/camera-16-filled'
  import type { IslandConfig } from '../../../store'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import HomePage, {
    config as homeConfig
  } from '../../../pages/HomePage.svelte'
  import {
    clipboardStackStore,
    clipboardAutoCaptureStore,
    setClipboardAutoCapture,
    clearClipboardSnippets
  } from '../../../stores/clipboardStackStore'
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
    tStore,
    type PageVisibility,
    type DockPinnedApps
  } from '../../../store'
  let dockPinnedExpanded = $state(false)
  const PINNABLE_DOCK_CHIPS: {
    id: keyof DockPinnedApps
    labelKey: string
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon: any
  }[] = [
    { id: 'calendar', labelKey: 'apps.calendar_name', icon: Calendar },
    { id: 'notes', labelKey: 'apps.notes_name', icon: FileText },
    { id: 'calculator', labelKey: 'apps.calculator_name', icon: Calculator },
    { id: 'timer', labelKey: 'settings.modules_timer_focus', icon: Timer },
    { id: 'weather', labelKey: 'apps.weather_name', icon: CloudSun },
    { id: 'fileshelf', labelKey: 'apps.fileshelf_name', icon: FolderDown },
    { id: 'clipboard', labelKey: 'apps.clipboard_name', icon: Clipboard },
    { id: 'capture', labelKey: 'apps.capture_name', icon: Camera },
    { id: 'webapps', labelKey: 'dock.webapps', icon: Globe },
    { id: 'actioncenter', labelKey: 'apps.actioncenter_name', icon: ToggleRight },
    { id: 'flashcards', labelKey: 'flashcards.title', icon: GraduationCap },
    { id: 'habits', labelKey: 'habits.title', icon: ListChecks },
    { id: 'devhub', labelKey: 'devhub.title', icon: Terminal },
    { id: 'gamemode', labelKey: 'gamemode.title', icon: Gamepad2 },
    { id: 'audiomixer', labelKey: 'mixer.title', icon: SlidersHorizontal },
    { id: 'keyboardsounds', labelKey: 'apps.keyboardsounds_name', icon: Keyboard },
    { id: 'media', labelKey: 'settings.modules_now_playing', icon: Music }
  ]
  let pinnedDockCount = $derived(
    PINNABLE_DOCK_CHIPS.filter((def) =>
      def.id === 'webapps'
        ? $dockPinnedAppsStore.webapps !== false
        : Boolean($dockPinnedAppsStore[def.id])
    ).length
  )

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

  function togglePage(key: keyof PageVisibility) {
    const raw = $pageVisibilityStore[key]
    const isCurrentlyActive =
      key === 'calendar' ? raw !== false : Boolean(raw)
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

  type NavFn = (page: unknown, config: IslandConfig, expand?: boolean) => void
  const navigate = getContext<NavFn | undefined>('navigate')

  async function handleOpenHome(e: MouseEvent) {
    e.stopPropagation()
    if (!navigate) return
    navigate(HomePage, homeConfig, true)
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

  <SettingSectionHeader title={$tStore('settings.modules_home_widgets')} />

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.modules_home_widgets')}
      description={$tStore('settings.modules_home_widgets_link_desc')}
      icon={Home}
    >
      <button
        type="button"
        class="reset-all-btn"
        onclick={(e) => void handleOpenHome(e)}
      >
        <Home width={16} height={16} aria-hidden="true" />
        <span>{$tStore('settings.modules_open_home')}</span>
      </button>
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

    <SettingItem label={$tStore('apps.clipboard_name')} icon={Clipboard}>
      <ToggleSwitch
        checked={$pageVisibilityStore.clipboard !== false}
        onchange={() => togglePage('clipboard')}
        ariaLabel={$tStore('apps.clipboard_name')}
      />
    </SettingItem>

    <SettingItem label={$tStore('apps.capture_name')} icon={Camera}>
      <ToggleSwitch
        checked={$pageVisibilityStore.capture !== false}
        onchange={() => togglePage('capture')}
        ariaLabel={$tStore('apps.capture_name')}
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

    <SettingItem label={$tStore('apps.keyboardsounds_name')} icon={Keyboard}>
      <ToggleSwitch
        checked={$pageVisibilityStore.keyboardsounds !== false}
        onchange={() => togglePage('keyboardsounds')}
        ariaLabel={$tStore('apps.keyboardsounds_name')}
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
        <Pin width={16} height={16} aria-hidden="true" />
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

    <div class="vinta-collapse" class:is-open={dockPinnedExpanded}>
      <div class="vinta-collapse-inner">
        <div class="dock-pin-chips-grid">
          {#each PINNABLE_DOCK_CHIPS as def (def.id)}
            {@const pinKey = def.id}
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
              <IconComp width={16} height={16} aria-hidden="true" />
              <span class="dock-pin-chip-label">{$tStore(def.labelKey)}</span>
            </button>
          {/each}
        </div>
      </div>
    </div>
  </BentoCard>

  <SettingSectionHeader title={$tStore('settings.modules_clipboard')} />

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.modules_clipboard_auto_label')}
      description={$tStore('settings.modules_clipboard_auto_desc')}
      icon={Clipboard}
      disabled={$pageVisibilityStore.clipboard === false}
    >
      <ToggleSwitch
        checked={$clipboardAutoCaptureStore}
        disabled={$pageVisibilityStore.clipboard === false}
        onchange={(checked) => setClipboardAutoCapture(checked)}
        ariaLabel={$tStore('settings.modules_clipboard_auto_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.modules_clipboard_clear_label')}
      description={$tStore('settings.modules_clipboard_clear_desc', {
        count: $clipboardStackStore.length
      })}
      icon={Trash2}
      disabled={$clipboardStackStore.length === 0}
    >
      <button
        type="button"
        class="reset-all-btn"
        disabled={$clipboardStackStore.length === 0}
        onclick={clearClipboardSnippets}
      >
        <Trash2 size={12} strokeWidth={2.2} />
        <span>{$tStore('common.clear')}</span>
      </button>
    </SettingItem>
  </BentoCard>
</div>

<style src="../../styles/settings/AppsModulesTab.css"></style>
