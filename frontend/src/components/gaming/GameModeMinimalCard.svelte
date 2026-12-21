<!--
  @component GameModeMinimalCard
  @description Shared settings card for the dedicated Game Mode minimal pill (auto-switch,
  auto-hide override, and selectable live stat readouts).
-->
<script lang="ts">
  import { Activity, EyeOff, Gamepad2, Gauge } from 'lucide-svelte'
  import BentoCard from '../BentoCard.svelte'
  import ToggleSwitch from '../ToggleSwitch.svelte'
  import SettingItem from '../settings/SettingItem.svelte'
  import {
    gameModeAutoHideMinimalStore,
    gameModeAutoSwitchPageStore,
    gameModeEnabledStore,
    gameModeMinimalStatsStore,
    gameModeShowFpsMinimalStore,
    tStore
  } from '../../store'

  function toggleStat(key: 'fps' | 'cpu' | 'gpu' | 'ram') {
    $gameModeMinimalStatsStore = {
      ...$gameModeMinimalStatsStore,
      [key]: !$gameModeMinimalStatsStore[key]
    }
    if (key === 'fps' && $gameModeMinimalStatsStore.fps) {
      $gameModeShowFpsMinimalStore = true
    }
  }
</script>

<BentoCard variant="group">
  <SettingItem
    label={$tStore('gamemode.auto_switch_page_label')}
    description={$tStore('gamemode.auto_switch_page_desc')}
    icon={Gamepad2}
    disabled={!$gameModeEnabledStore}
    isDefault={$gameModeAutoSwitchPageStore ===
      gameModeAutoSwitchPageStore.defaultValue}
    onReset={() => gameModeAutoSwitchPageStore.reset()}
  >
    <ToggleSwitch
      bind:checked={$gameModeAutoSwitchPageStore}
      disabled={!$gameModeEnabledStore}
      ariaLabel={$tStore('gamemode.auto_switch_page_label')}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.auto_hide_minimal_label')}
    description={$tStore('gamemode.auto_hide_minimal_desc')}
    icon={EyeOff}
    disabled={!$gameModeEnabledStore}
    isDefault={$gameModeAutoHideMinimalStore ===
      gameModeAutoHideMinimalStore.defaultValue}
    onReset={() => gameModeAutoHideMinimalStore.reset()}
  >
    <ToggleSwitch
      bind:checked={$gameModeAutoHideMinimalStore}
      disabled={!$gameModeEnabledStore}
      ariaLabel={$tStore('gamemode.auto_hide_minimal_label')}
    />
  </SettingItem>

  <SettingItem
    label={$tStore('gamemode.minimal_stats_label')}
    description={$tStore('gamemode.minimal_stats_desc')}
    icon={Activity}
    flexCol={true}
    disabled={!$gameModeEnabledStore}
  >
    <div class="gaming-stack">
      <div class="gaming-preset-chips">
        <button
          type="button"
          class="gaming-preset-chip"
          class:is-active={$gameModeMinimalStatsStore.fps}
          onclick={() => toggleStat('fps')}
        >
          <Gauge size={12} /> FPS
        </button>
        <button
          type="button"
          class="gaming-preset-chip"
          class:is-active={$gameModeMinimalStatsStore.cpu}
          onclick={() => toggleStat('cpu')}
        >
          CPU %
        </button>
        <button
          type="button"
          class="gaming-preset-chip"
          class:is-active={$gameModeMinimalStatsStore.gpu}
          onclick={() => toggleStat('gpu')}
        >
          GPU %
        </button>
        <button
          type="button"
          class="gaming-preset-chip"
          class:is-active={$gameModeMinimalStatsStore.ram}
          onclick={() => toggleStat('ram')}
        >
          RAM %
        </button>
      </div>
    </div>
  </SettingItem>
</BentoCard>

<style src="../styles/gaming/GamingControls.css"></style>
