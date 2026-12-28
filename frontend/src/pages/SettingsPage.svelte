<!--
  @fileoverview Primary settings hub hosting specialized preference tabs.

  Renders the responsive settings sidebar navigation, top search bar (Ctrl+F / /),
  and mounts active tab views for appearance, apps & widgets, clock, weather,
  language, and system.
-->
<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 10, h: 10, r: 5 },
    expanded: { w: ISLAND_WIDTH_TIERS.wide, h: 495, r: 30 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  import { setContext } from 'svelte'
  import { ChevronRight } from 'lucide-svelte'
  import SidebarLayout from '../components/SidebarLayout.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import SearchInput from '../components/SearchInput.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import SettingsSidebar from '../components/settings/SettingsSidebar.svelte'
  import { SETTINGS_SEARCH_INDEX } from '../components/settings/settingsSearchIndex'
  import AppearanceTab from '../components/settings/tabs/AppearanceTab.svelte'
  import AccessibilityTab from '../components/settings/tabs/AccessibilityTab.svelte'
  import AppsModulesTab from '../components/settings/tabs/AppsModulesTab.svelte'
  import BehaviorTab from '../components/settings/tabs/BehaviorTab.svelte'
  import ShortcutsTab from '../components/settings/tabs/ShortcutsTab.svelte'
  import NotificationsTab from '../components/settings/tabs/NotificationsTab.svelte'
  import AlarmsTab from '../components/settings/tabs/AlarmsTab.svelte'
  import ClockTab from '../components/settings/tabs/ClockTab.svelte'
  import WeatherTab from '../components/settings/tabs/WeatherTab.svelte'
  import MediaTab from '../components/settings/tabs/MediaTab.svelte'
  import GamingTab from '../components/settings/tabs/GamingTab.svelte'
  import CaptureTab from '../components/settings/tabs/CaptureTab.svelte'
  import ClipboardTab from '../components/settings/tabs/ClipboardTab.svelte'
  import KeyboardSoundsTab from '../components/settings/tabs/KeyboardSoundsTab.svelte'
  import LanguageTab from '../components/settings/tabs/LanguageTab.svelte'
  import AccountTab from '../components/settings/tabs/AccountTab.svelte'
  import DeveloperTab from '../components/settings/tabs/DeveloperTab.svelte'
  import SystemTab from '../components/settings/tabs/SystemTab.svelte'
  import UpdatesTab from '../components/settings/tabs/UpdatesTab.svelte'
  import LegalTab from '../components/settings/tabs/LegalTab.svelte'
  import AboutTab from '../components/settings/tabs/AboutTab.svelte'
  import { activeSettingsTabStore, tStore } from '../store'

  let { expanded: _expanded = true }: { expanded?: boolean } = $props()
  let activeTab = $derived($activeSettingsTabStore)

  let searchQuery = $state('')
  let isSearching = $derived(searchQuery.trim().length > 0)
  let highlightedSetting = $state<{ label: string; nonce: number } | null>(null)
  let highlightNonce = 0

  setContext('settingsSearchQuery', () => '')
  setContext('settingsHighlightTarget', () => highlightedSetting)

  const searchMatches = $derived.by(() => {
    const q = searchQuery.trim().toLowerCase()
    if (!q) return []
    const t = $tStore
    return SETTINGS_SEARCH_INDEX.filter((entry) => {
      const label = t(entry.labelKey).toLowerCase()
      const tabLabel = t('settings.tabs.' + entry.tabId).toLowerCase()
      return (
        label.includes(q) ||
        tabLabel.includes(q) ||
        entry.keywords.includes(q)
      )
    })
  })

  function jumpToTab(tabId: string, labelKey: string) {
    $activeSettingsTabStore = tabId
    highlightedSetting = {
      label: $tStore(labelKey),
      nonce: ++highlightNonce
    }
    searchQuery = ''
  }
</script>

<SidebarLayout dataVinta="settings-page">
  {#snippet sidebar()}
    <SettingsSidebar />
  {/snippet}

  {#snippet content()}
    <div class="settings-search-bar">
      <SearchInput
        bind:value={searchQuery}
        placeholder={$tStore('settings.search_placeholder')}
        shortcutHint="Ctrl+F"
      />
    </div>

    <ScrollView class="settings-content-scroll">
      <div class="tab-content" class:is-searching={isSearching}>
        {#if isSearching}
          {#if searchMatches.length > 0}
            <BentoCard variant="group" class="settings-search-card">
              {#each searchMatches as match (match.tabId + ':' + match.labelKey)}
                <button
                  type="button"
                  class="settings-search-row"
                  onclick={() => jumpToTab(match.tabId, match.labelKey)}
                >
                  <div class="settings-search-row-text">
                    <span class="settings-search-label">
                      {$tStore(match.labelKey)}
                    </span>
                    <span class="settings-search-tab">
                      {$tStore('settings.tabs.' + match.tabId)}
                    </span>
                  </div>
                  <ChevronRight size={14} class="settings-search-arrow" />
                </button>
              {/each}
            </BentoCard>
          {:else}
            <div class="settings-search-empty">
              {$tStore('settings.no_matching_settings', { query: searchQuery })}
            </div>
          {/if}
        {:else}
          {#key activeTab}
            <div class="tab-pane-transition">
              {#if activeTab === 'appearance'}
                <AppearanceTab />
              {:else if activeTab === 'accessibility'}
                <AccessibilityTab />
              {:else if activeTab === 'modules'}
                <AppsModulesTab />
              {:else if activeTab === 'behavior'}
                <BehaviorTab />
              {:else if activeTab === 'shortcuts'}
                <ShortcutsTab />
              {:else if activeTab === 'notifications'}
                <NotificationsTab />
              {:else if activeTab === 'alarms'}
                <AlarmsTab />
              {:else if activeTab === 'clock'}
                <ClockTab />
              {:else if activeTab === 'weather'}
                <WeatherTab />
              {:else if activeTab === 'media'}
                <MediaTab />
              {:else if activeTab === 'gaming'}
                <GamingTab />
              {:else if activeTab === 'capture'}
                <CaptureTab />
              {:else if activeTab === 'clipboard'}
                <ClipboardTab />
              {:else if activeTab === 'keyboardsounds'}
                <KeyboardSoundsTab />
              {:else if activeTab === 'language'}
                <LanguageTab />
              {:else if activeTab === 'account'}
                <AccountTab />
              {:else if activeTab === 'developer'}
                <DeveloperTab />
              {:else if activeTab === 'system'}
                <SystemTab />
              {:else if activeTab === 'updates'}
                <UpdatesTab />
              {:else if activeTab === 'legal'}
                <LegalTab />
              {:else if activeTab === 'about'}
                <AboutTab />
              {/if}
            </div>
          {/key}
        {/if}
      </div>
    </ScrollView>
  {/snippet}
</SidebarLayout>

<style src="./styles/SettingsPage.css"></style>
