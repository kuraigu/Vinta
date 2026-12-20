<!--
  @component BehaviorTab
  @description Island interaction settings. Controls auto-hide timeout delays, cursor hover
  expand sensitivity, click-to-hide triggers, and drag runway options.
-->
<script lang="ts">
  import {
    Layout,
    Home,
    MousePointerClick,
    Timer,
    MousePointer,
    RotateCcw,
    Monitor,
    Pin,
    Info
  } from 'lucide-svelte'
  import BentoCard from '../../BentoCard.svelte'
  import ToggleSwitch from '../../ToggleSwitch.svelte'
  import SegmentedControl from '../../SegmentedControl.svelte'
  import SettingItem from '../SettingItem.svelte'
  import SettingSectionHeader from '../SettingSectionHeader.svelte'
  import SettingSlider from '../SettingSlider.svelte'
  import SettingActionButton, {
    type SettingButtonStatus
  } from '../SettingActionButton.svelte'
  import CustomSelect from '../../CustomSelect.svelte'
  import type { MonitorInfo } from '../../../../bindings/Vinta/backend/models.js'
  import {
    autoHideStore,
    homeAutoHideStore,
    clickOutsideMinimizeStore,
    expandOnLastPageStore,
    resumeBannerEnabledStore,
    autoPinBannerEnabledStore,
    pinnedHintBannerEnabledStore,
    autoHideDelayStore,
    feedbackTimeoutSecStore,
    autoHideDisplayStore,
    hiddenPillPositionStore,
    wakeMethodStore,
    hiddenPillOffsetXStore,
    allowDragPositionStore,
    minimalPillNavStore,
    displayLayoutStore,
    tStore
  } from '../../../store'

  let widgetContentOptions = $derived([
    { label: $tStore('settings.collapsed_pill_dash'), value: 'dash' },
    { label: $tStore('settings.collapsed_pill_clock'), value: 'clock' }
  ])

  let wakeMethodOptions = $derived([
    { value: 'hover', label: $tStore('settings.wake_method_hover') },
    { value: 'click', label: $tStore('settings.wake_method_click') }
  ])

  let pillPositionOptions = $derived([
    { label: $tStore('settings.pill_pos_left'), value: 'top-left' },
    { label: $tStore('settings.pill_pos_center'), value: 'center' },
    { label: $tStore('settings.pill_pos_right'), value: 'top-right' }
  ])

  let offsetResetStatus = $state<SettingButtonStatus>('idle')
  let bannerResetStatus = $state<SettingButtonStatus>('idle')

  let dismissedHintBannerNames = $derived.by(() => {
    const names: string[] = []
    if (!$autoPinBannerEnabledStore) {
      names.push($tStore('settings.hint_banners_name_auto_pin'))
    }
    if (!$pinnedHintBannerEnabledStore) {
      names.push($tStore('settings.hint_banners_name_pinned_hint'))
    }
    return names
  })

  function handleReenableHintBanners() {
    autoPinBannerEnabledStore.set(true)
    pinnedHintBannerEnabledStore.set(true)
    bannerResetStatus = 'success'
    setTimeout(() => {
      bannerResetStatus = 'idle'
    }, 1200)
  }

  /**
   * Switches the active display and centers the island on the selected monitor.
   */
  function handleSwitchMonitor(mon: MonitorInfo) {
    const baseCenter =
      $displayLayoutStore.virtualLeft + $displayLayoutStore.primaryCenter
    const monCenter = mon.left + mon.width / 2
    const targetOffset = Math.round(monCenter - baseCenter)
    $hiddenPillOffsetXStore = targetOffset
    $displayLayoutStore = {
      ...$displayLayoutStore,
      currentMonitor: mon
    }
  }

  /**
   * Resets the persistent horizontal position offset of the island back to monitor center.
   */
  function handleResetOffset() {
    $hiddenPillOffsetXStore = 0
    offsetResetStatus = 'success'
    setTimeout(() => {
      offsetResetStatus = 'idle'
    }, 1200)
  }
</script>

<div class="setting-group">
  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.autohide_home_label')}
      icon={Home}
      isDefault={$homeAutoHideStore === homeAutoHideStore.defaultValue}
      onReset={() => homeAutoHideStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$homeAutoHideStore}
        ariaLabel={$tStore('settings.autohide_home_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.autohide_general_label')}
      description={$tStore('settings.autohide_general_desc')}
      icon={Layout}
      isDefault={$autoHideStore === autoHideStore.defaultValue}
      onReset={() => autoHideStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$autoHideStore}
        ariaLabel={$tStore('settings.autohide_general_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.click_outside_minimize_label')}
      description={$tStore('settings.click_outside_minimize_desc')}
      icon={MousePointerClick}
      isDefault={$clickOutsideMinimizeStore ===
        clickOutsideMinimizeStore.defaultValue}
      onReset={() => clickOutsideMinimizeStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$clickOutsideMinimizeStore}
        ariaLabel={$tStore('settings.click_outside_minimize_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.expand_on_last_page_label')}
      description={$tStore('settings.expand_on_last_page_desc')}
      icon={RotateCcw}
      isDefault={$expandOnLastPageStore ===
        expandOnLastPageStore.defaultValue}
      onReset={() => expandOnLastPageStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$expandOnLastPageStore}
        ariaLabel={$tStore('settings.expand_on_last_page_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.resume_banner_label')}
      description={$tStore('settings.resume_banner_desc')}
      icon={RotateCcw}
      isDefault={$resumeBannerEnabledStore ===
        resumeBannerEnabledStore.defaultValue}
      onReset={() => resumeBannerEnabledStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$resumeBannerEnabledStore}
        disabled={$expandOnLastPageStore}
        ariaLabel={$tStore('settings.resume_banner_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.auto_pin_banner_label')}
      description={$tStore('settings.auto_pin_banner_desc')}
      icon={Pin}
      isDefault={$autoPinBannerEnabledStore ===
        autoPinBannerEnabledStore.defaultValue}
      onReset={() => autoPinBannerEnabledStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$autoPinBannerEnabledStore}
        ariaLabel={$tStore('settings.auto_pin_banner_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.pinned_hint_banner_label')}
      description={$tStore('settings.pinned_hint_banner_desc')}
      icon={Info}
      isDefault={$pinnedHintBannerEnabledStore ===
        pinnedHintBannerEnabledStore.defaultValue}
      onReset={() => pinnedHintBannerEnabledStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$pinnedHintBannerEnabledStore}
        ariaLabel={$tStore('settings.pinned_hint_banner_label')}
      />
    </SettingItem>

    {#if dismissedHintBannerNames.length > 0 || bannerResetStatus === 'success'}
      <SettingItem
        label={$tStore('settings.hint_banners_reset_label')}
        description={dismissedHintBannerNames.length > 0
          ? $tStore('settings.hint_banners_reset_desc_some', {
              items: dismissedHintBannerNames.join(', ')
            })
          : $tStore('settings.hint_banners_reset_desc_none')}
        icon={RotateCcw}
        flexCol={true}
      >
        <SettingActionButton
          variant="default"
          status={bannerResetStatus}
          successLabel={$tStore('settings.hint_banners_reset_done')}
          disabled={dismissedHintBannerNames.length === 0 &&
            bannerResetStatus !== 'success'}
          fullWidth={true}
          onclick={handleReenableHintBanners}
        >
          <RotateCcw size={14} />
          <span>{$tStore('settings.hint_banners_reset_btn')}</span>
        </SettingActionButton>
      </SettingItem>
    {/if}

    <SettingItem
      label={$tStore('settings.autohide_delay_label')}
      description={$tStore('settings.autohide_delay_desc')}
      icon={Timer}
      flexCol={true}
      isDefault={$autoHideDelayStore === autoHideDelayStore.defaultValue}
      onReset={() => autoHideDelayStore.reset()}
    >
      <SettingSlider
        min={1}
        max={30}
        step={1}
        unit="s"
        defaultValue={autoHideDelayStore.defaultValue}
        bind:value={$autoHideDelayStore}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.feedback_timeout_label')}
      description={$tStore('settings.feedback_timeout_desc')}
      icon={Timer}
      flexCol={true}
      isDefault={$feedbackTimeoutSecStore ===
        feedbackTimeoutSecStore.defaultValue}
      onReset={() => feedbackTimeoutSecStore.reset()}
    >
      <SettingSlider
        min={1}
        max={10}
        step={0.5}
        unit="s"
        defaultValue={feedbackTimeoutSecStore.defaultValue}
        bind:value={$feedbackTimeoutSecStore}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.collapsed_pill_label')}
      description={$tStore('settings.collapsed_pill_desc')}
      icon={Layout}
      flexCol={true}
      isDefault={$autoHideDisplayStore === autoHideDisplayStore.defaultValue}
      onReset={() => autoHideDisplayStore.reset()}
    >
      <CustomSelect
        options={widgetContentOptions}
        bind:value={$autoHideDisplayStore}
        defaultValue={autoHideDisplayStore.defaultValue}
        fullWidth={true}
        direction="auto"
      />
    </SettingItem>
    <SettingItem
      label={$tStore('settings.minimal_pill_nav_label')}
      description={$tStore('settings.minimal_pill_nav_desc')}
      icon={Layout}
      isDefault={$minimalPillNavStore === minimalPillNavStore.defaultValue}
      onReset={() => minimalPillNavStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$minimalPillNavStore}
        ariaLabel={$tStore('settings.minimal_pill_nav_label')}
      />
    </SettingItem>
  </BentoCard>

  <BentoCard variant="group">
    <SettingItem
      label={$tStore('settings.wake_method_label')}
      description={$tStore('settings.wake_method_desc')}
      icon={MousePointer}
      flexCol={true}
      isDefault={$wakeMethodStore === wakeMethodStore.defaultValue}
      onReset={() => wakeMethodStore.reset()}
    >
      <SegmentedControl
        fullWidth={true}
        options={wakeMethodOptions}
        bind:value={$wakeMethodStore}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.pill_position_label')}
      description={$tStore('settings.pill_position_desc')}
      icon={Layout}
      flexCol={true}
      isDefault={$hiddenPillPositionStore ===
        hiddenPillPositionStore.defaultValue}
      onReset={() => {
        hiddenPillPositionStore.reset()
        $hiddenPillOffsetXStore = 0
      }}
    >
      <SegmentedControl
        fullWidth={true}
        options={pillPositionOptions}
        bind:value={$hiddenPillPositionStore}
        onchange={() => {
          $hiddenPillOffsetXStore = 0
        }}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.allow_drag_label')}
      icon={MousePointer}
      isDefault={$allowDragPositionStore ===
        allowDragPositionStore.defaultValue}
      onReset={() => allowDragPositionStore.reset()}
    >
      <ToggleSwitch
        bind:checked={$allowDragPositionStore}
        ariaLabel={$tStore('settings.allow_drag_label')}
      />
    </SettingItem>

    <SettingItem
      label={$tStore('settings.center_island_label')}
      description={$tStore('settings.center_island_desc')}
      icon={RotateCcw}
      flexCol={true}
    >
      <SettingActionButton
        variant="default"
        status={offsetResetStatus}
        successLabel={$tStore('settings.center_island_done')}
        fullWidth={true}
        onclick={handleResetOffset}
      >
        <RotateCcw size={14} />
        <span>{$tStore('settings.center_island_btn')}</span>
      </SettingActionButton>
    </SettingItem>
  </BentoCard>

  {#if $displayLayoutStore.monitors && $displayLayoutStore.monitors.length > 1}
    <SettingSectionHeader title={$tStore('settings.section_display')} />

    <BentoCard variant="group">
      <SettingItem
        label={$tStore('settings.active_display_label')}
        description={$tStore('settings.active_display_desc')}
        icon={Monitor}
        flexCol={true}
      >
        <SegmentedControl
          fullWidth={true}
          options={$displayLayoutStore.monitors.map((mon) => ({
            value: String(mon.id),
            label:
              mon.name ||
              $tStore('settings.display_fallback_name', { id: mon.id })
          }))}
          value={String($displayLayoutStore.currentMonitor?.id ?? '')}
          onchange={(val) => {
            const found = $displayLayoutStore.monitors.find(
              (m) => String(m.id) === val
            )
            if (found) handleSwitchMonitor(found)
          }}
        />
      </SettingItem>
    </BentoCard>
  {/if}
</div>

<style src="../../styles/settings/BehaviorTab.css"></style>
