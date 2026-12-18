<!--
  @component AppearanceTab
  @description Theme customization panel. Lets users select color presets (Dark, Light,
  Tokyo Night, Sunset, OLED), toggle acrylic backdrop blur, and adjust capsule opacity.
-->
<script lang="ts">
  import { onMount } from 'svelte'
  import {
    Moon,
    SunMedium,
    Eye,
    Maximize2,
    User,
    FolderOpen,
    Upload,
    RefreshCw,
    Info,
    ChevronDown,
    AlertTriangle
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import CustomSelect from '../../CustomSelect.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingActionButton from '../SettingActionButton.svelte'
  import SettingSlider from '../SettingSlider.svelte'
  import {
    themeStore,
    userNameStore,
    glowIntensityStore,
    opacityMinimalStore,
    opacityExpandedStore,
    tStore
  } from '../../../store'
  import {
    listThemes,
    importTheme,
    openThemesFolder,
    getThemeCompatibilityReport,
    BUILTIN_THEMES
  } from '../../../themes/engine'
  import type {
    ThemeCompatibilityReport,
    ThemeInfo
  } from '../../../themes/types'

  let availableThemes = $state<ThemeInfo[]>(BUILTIN_THEMES)
  let isLoadingThemes = $state(false)
  let isDetailsOpen = $state(false)
  let themeReport = $state<ThemeCompatibilityReport | null>(null)

  function toggleDetails() {
    isDetailsOpen = !isDetailsOpen
  }

  const currentTheme = $derived(
    availableThemes.find((t) => t.manifest.id === $themeStore)
  )

  function syncThemeReport() {
    const active = currentTheme
    if (!active) {
      themeReport = null
      return
    }
    let cancelled = false
    void getThemeCompatibilityReport(
      active.manifest.id,
      active.manifest.tokenRevision
    ).then((report) => {
      if (!cancelled) themeReport = report
    })
    return () => {
      cancelled = true
    }
  }
  $effect(syncThemeReport)

  async function refreshThemes() {
    isLoadingThemes = true
    try {
      availableThemes = await listThemes()
    } finally {
      isLoadingThemes = false
    }
  }

  async function handleImport() {
    try {
      const imported = await importTheme()
      if (imported) {
        await refreshThemes()
        $themeStore = imported.manifest.id
      }
    } catch (err) {
      if (import.meta.env.DEV) console.error('Failed to import theme:', err)
    }
  }

  async function handleOpenFolder() {
    try {
      await openThemesFolder()
    } catch (err) {
      if (import.meta.env.DEV)
        console.error('Failed to open themes folder:', err)
    }
  }

  onMount(() => {
    refreshThemes()
  })

  const themeOptions = $derived(
    availableThemes.length > 0
      ? availableThemes.map((t) => ({
          label:
            t.manifest.name +
            (t.isBuiltIn ? '' : $tStore('appearance.custom_suffix')),
          value: t.manifest.id
        }))
      : [
          { label: 'Dark Gold', value: 'dark-gold' },
          { label: 'Nord Frost', value: 'nord-frost' },
          { label: 'Colorblind Accessible', value: 'colorblind-safe' },
          { label: 'Paper Dark', value: 'paper-dark' }
        ]
  )

  const glowIntensityOptions = $derived([
    { label: $tStore('appearance.glow_disabled'), value: 'disabled' },
    { label: $tStore('appearance.glow_subtle'), value: 'subtle' },
    { label: $tStore('appearance.glow_vibrant'), value: 'vibrant' }
  ])
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('appearance.user_label')}
      description={$tStore('appearance.user_desc')}
      icon={User}
      flexCol={true}
      isDefault={$userNameStore === userNameStore.defaultValue}
      onReset={() => userNameStore.reset()}
    >
      <div class="input-wrapper">
        <input
          type="text"
          class="text-input"
          placeholder={$tStore('appearance.user_placeholder')}
          bind:value={$userNameStore}
          maxlength="20"
          onblur={() => {
            if (!$userNameStore || !$userNameStore.trim()) {
              $userNameStore = 'User'
            } else {
              $userNameStore = $userNameStore.trim()
            }
          }}
        />
      </div>
    </SettingItem>

    <SettingItem
      label={$tStore('appearance.theme_label')}
      description={$tStore('appearance.theme_desc')}
      icon={Moon}
      flexCol={true}
      isDefault={$themeStore === themeStore.defaultValue}
      onReset={() => themeStore.reset()}
    >
      <div class="theme-setting-content">
        <CustomSelect
          options={themeOptions}
          bind:value={$themeStore}
          defaultValue={themeStore.defaultValue}
          fullWidth={true}
          direction="auto"
        />
        <div class="theme-actions">
          <SettingActionButton variant="default" onclick={handleImport}>
            <Upload size={14} strokeWidth={2.2} />
            <span>{$tStore('appearance.import_theme')}</span>
          </SettingActionButton>
          <SettingActionButton variant="default" onclick={handleOpenFolder}>
            <FolderOpen size={14} strokeWidth={2.2} />
            <span>{$tStore('appearance.open_folder')}</span>
          </SettingActionButton>
          <SettingActionButton
            variant="default"
            status={isLoadingThemes ? 'loading' : 'idle'}
            disabled={isLoadingThemes}
            onclick={refreshThemes}
          >
            <RefreshCw
              size={14}
              strokeWidth={2.2}
              class={isLoadingThemes ? 'spinning' : ''}
            />
            <span>{$tStore('appearance.refresh_themes')}</span>
          </SettingActionButton>
        </div>

        {#if themeReport && (themeReport.missingTokens.length > 0 || themeReport.isRevisionBehind)}
          <BentoCard
            variant="announcement"
            color="amber"
            class="theme-warning-card"
          >
            <div class="theme-warning-row">
              <AlertTriangle size={14} />
              <span>
                {#if themeReport.missingTokens.length > 0}
                  {$tStore('appearance.theme_behind_warning', {
                    count: themeReport.missingTokens.length
                  })}
                {:else}
                  {$tStore('appearance.theme_revision_behind', {
                    rev: themeReport.tokenRevision ?? 0,
                    expected: themeReport.expectedTokenRevision
                  })}
                {/if}
              </span>
            </div>
          </BentoCard>
        {/if}

        {#if currentTheme}
          <div class="theme-details-wrapper">
            <button
              type="button"
              class="theme-details-toggle"
              onclick={toggleDetails}
              aria-expanded={isDetailsOpen}
            >
              <div class="toggle-left">
                <Info size={12} strokeWidth={2} />
                <span>{$tStore('appearance.theme_details')}</span>
              </div>
              <ChevronDown
                size={12}
                strokeWidth={2}
                class="toggle-chevron {isDetailsOpen ? 'open' : ''}"
              />
            </button>

            {#if isDetailsOpen}
              <div class="theme-details-card">
                <div class="details-header">
                  <span class="details-author">
                    {$tStore('appearance.created_by', {
                      author: currentTheme.manifest.author
                    })}
                  </span>
                  <div class="details-badges">
                    <span class="badge">v{currentTheme.manifest.version}</span>
                    <span class="badge mode">
                      {currentTheme.manifest.mode || 'dark'}
                    </span>
                    {#if !currentTheme.isBuiltIn}
                      <span class="badge custom">
                        {$tStore('appearance.custom_badge')}
                      </span>
                    {/if}
                  </div>
                </div>

                {#if currentTheme.manifest.description}
                  <p class="details-desc">
                    {currentTheme.manifest.description}
                  </p>
                {/if}

                {#if currentTheme.manifest.accentColor}
                  <div class="details-accent">
                    <span class="accent-label">
                      {$tStore('appearance.accent_label')}
                    </span>
                    <span
                      class="accent-preview-pill"
                      style="background-color: {currentTheme.manifest
                        .accentColor}"
                    ></span>
                    <span class="accent-value">
                      {currentTheme.manifest.accentColor}
                    </span>
                  </div>
                {/if}
              </div>
            {/if}
          </div>
        {/if}
      </div>
    </SettingItem>
  </BentoCard>

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('appearance.glow_label')}
      description={$tStore('appearance.glow_desc')}
      icon={SunMedium}
      flexCol={true}
      isDefault={$glowIntensityStore === glowIntensityStore.defaultValue}
      onReset={() => glowIntensityStore.reset()}
    >
      <CustomSelect
        options={glowIntensityOptions}
        bind:value={$glowIntensityStore}
        defaultValue={glowIntensityStore.defaultValue}
        fullWidth={true}
        direction="auto"
      />
    </SettingItem>
  </BentoCard>

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('appearance.opacity_minimal_label')}
      description={$tStore('appearance.opacity_minimal_desc')}
      icon={Eye}
      flexCol={true}
      isDefault={$opacityMinimalStore === opacityMinimalStore.defaultValue}
      onReset={() => opacityMinimalStore.reset()}
    >
      <SettingSlider
        min={0.2}
        max={1.0}
        step={0.05}
        defaultValue={opacityMinimalStore.defaultValue}
        bind:value={$opacityMinimalStore}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('appearance.opacity_expanded_label')}
      description={$tStore('appearance.opacity_expanded_desc')}
      icon={Maximize2}
      flexCol={true}
      isDefault={$opacityExpandedStore === opacityExpandedStore.defaultValue}
      onReset={() => opacityExpandedStore.reset()}
    >
      <SettingSlider
        min={0.2}
        max={1.0}
        step={0.05}
        defaultValue={opacityExpandedStore.defaultValue}
        bind:value={$opacityExpandedStore}
      />
    </SettingItem>
  </BentoCard>
</div>

<style src="../../styles/settings/AppearanceTab.css"></style>
