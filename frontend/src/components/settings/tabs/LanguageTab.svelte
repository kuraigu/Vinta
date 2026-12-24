<!--
  @component LanguageTab
  @description Internationalization settings. Lets users switch languages with flag
  icons, infer regional defaults, and open the custom translations folder in Explorer.
-->
<script lang="ts">
  import {
    Languages,
    FolderOpen,
    RefreshCw,
    Info,
    ChevronDown,
    AlertTriangle,
    Users
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingActionButton, {
    type SettingButtonStatus
  } from '../SettingActionButton.svelte'
  import CustomSelect from '../../CustomSelect.svelte'
  import { loadedLocaleVersionStore } from '../../../services/i18n'
  import {
    localeStore,
    availableLocalesStore,
    customCatalogsStore,
    getLocaleMetadata,
    openTranslationsFolder,
    loadCustomLocales,
    tStore
  } from '../../../store'

  let reloadStatus = $state<SettingButtonStatus>('idle')
  let reloadTimer: ReturnType<typeof setTimeout> | null = null
  let isDetailsOpen = $state(false)

  function toggleDetails() {
    isDetailsOpen = !isDetailsOpen
  }

  let localeOptions = $derived(
    $availableLocalesStore.map((l) => ({
      value: l.id,
      label: l.name,
      flag: l.flag || l.id
    }))
  )

  let activeLocaleMeta = $derived.by(() => {
    void $loadedLocaleVersionStore
    return getLocaleMetadata($localeStore, $customCatalogsStore)
  })

  async function handleOpenLocalesFolder() {
    await openTranslationsFolder()
  }

  async function handleReloadLocales() {
    reloadStatus = 'loading'
    try {
      await loadCustomLocales()
      reloadStatus = 'success'
      if (reloadTimer) clearTimeout(reloadTimer)
      reloadTimer = setTimeout(() => {
        reloadStatus = 'idle'
      }, 2500)
    } catch {
      reloadStatus = 'error'
    }
  }
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.language_label')}
      description={$tStore('settings.language_desc')}
      icon={Languages}
      flexCol={true}
      isDefault={$localeStore === localeStore.defaultValue}
      onReset={() => localeStore.reset()}
    >
      <div class="locale-setting-content">
        <CustomSelect
          options={localeOptions}
          bind:value={$localeStore}
          fullWidth={true}
        />

        {#if activeLocaleMeta?.isVersionBehind}
          <BentoCard
            variant="announcement"
            color="amber"
            class="locale-warning-card"
          >
            <div class="locale-warning-row">
              <AlertTriangle size={14} />
              <span>
                {$tStore('settings.language_behind_warning', {
                  version: activeLocaleMeta.version,
                  base: activeLocaleMeta.baseVersion
                })}
              </span>
            </div>
          </BentoCard>
        {/if}

        {#if activeLocaleMeta}
          <div class="locale-details-wrapper">
            <button
              type="button"
              class="locale-details-toggle"
              onclick={toggleDetails}
              aria-expanded={isDetailsOpen}
            >
              <span class="toggle-left">
                <Info size={12} strokeWidth={2} />
                <span>{$tStore('settings.language_details')}</span>
              </span>
              <ChevronDown
                size={12}
                strokeWidth={2}
                class="toggle-chevron {isDetailsOpen ? 'open' : ''}"
              />
            </button>

            {#if isDetailsOpen}
              <div class="locale-details-card">
                <div class="locale-details-header">
                  <span class="locale-coverage">
                    {$tStore('settings.language_coverage', {
                      pct: activeLocaleMeta.coveragePct,
                      translated: activeLocaleMeta.translatedCount,
                      total: activeLocaleMeta.totalCount
                    })}
                  </span>
                  <div class="locale-badges">
                    <span class="locale-badge">
                      {$tStore('settings.language_version', {
                        version: activeLocaleMeta.version
                      })}
                    </span>
                    {#if activeLocaleMeta.lastUpdated}
                      <span class="locale-badge">
                        {$tStore('settings.language_updated', {
                          date: activeLocaleMeta.lastUpdated
                        })}
                      </span>
                    {/if}
                  </div>
                </div>

                <div class="locale-progress-track" aria-hidden="true">
                  <div
                    class="locale-progress-fill"
                    class:is-complete={activeLocaleMeta.coveragePct === 100}
                    style="width: {activeLocaleMeta.coveragePct}%"
                  ></div>
                </div>

                {#if activeLocaleMeta.untranslatedCount > 0}
                  <p class="locale-incomplete-note">
                    {$tStore('settings.language_incomplete_note', {
                      count: activeLocaleMeta.untranslatedCount
                    })}
                  </p>
                {/if}

                <div class="locale-authors-section">
                  <span class="locale-authors-label">
                    <Users size={12} strokeWidth={2} />
                    <span>{$tStore('settings.language_authors')}</span>
                  </span>
                  {#if activeLocaleMeta.authors.length > 0}
                    <div class="locale-authors-list">
                      {#each activeLocaleMeta.authors as author (author)}
                        <span class="locale-author-pill">{author}</span>
                      {/each}
                    </div>
                  {:else}
                    <span class="locale-authors-empty">
                      {$tStore('settings.language_no_authors')}
                    </span>
                  {/if}
                </div>
              </div>
            {/if}
          </div>
        {/if}
      </div>
    </SettingItem>

    <SettingItem
      label={$tStore('settings.language_section')}
      description={$tStore('settings.locales_help', { locale: 'fr' })}
      icon={FolderOpen}
      flexCol={true}
    >
      <div class="actions-stack">
        <SettingActionButton
          variant="default"
          fullWidth={true}
          onclick={handleOpenLocalesFolder}
        >
          <FolderOpen size={14} />
          {$tStore('settings.open_locales_folder')}
        </SettingActionButton>

        <SettingActionButton
          variant="default"
          status={reloadStatus}
          successLabel={$tStore('settings.reloaded')}
          fullWidth={true}
          onclick={handleReloadLocales}
        >
          <RefreshCw size={14} />
          {$tStore('settings.reload_locales')}
        </SettingActionButton>
      </div>
    </SettingItem>
  </BentoCard>
</div>

<style src="../../styles/settings/LanguageTab.css"></style>
