<!--
  @component SettingsSidebar
  @description Left-hand navigation list of settings categories. Uses shared IconBadge
  primitives and SidebarLayout navigation classes for zero CSS duplication.
-->
<script lang="ts">
  import Palette from '~icons/fluent/color-16-filled'
  import Accessibility from '~icons/fluent/accessibility-16-filled'
  import Layers from '~icons/fluent/layer-diagonal-16-filled'
  import Sliders from '~icons/fluent/options-16-filled'
  import Keyboard from '~icons/fluent/keyboard-16-filled'
  import Bell from '~icons/fluent/alert-16-filled'
  import AlarmClock from '~icons/fluent/clock-alarm-16-filled'
  import Clock from '~icons/fluent/clock-16-filled'
  import CloudSun from '~icons/fluent/weather-partly-cloudy-day-16-filled'
  import Music from '~icons/fluent/music-note-1-20-filled'
  import Gamepad2 from '~icons/fluent/games-16-filled'
  import Camera from '~icons/fluent/camera-16-filled'
  import Clipboard from '~icons/fluent/clipboard-16-filled'
  import Languages from '~icons/fluent/translate-16-filled'
  import Cpu from '~icons/fluent/developer-board-16-filled'
  import Cloud from '~icons/fluent/cloud-16-filled'
  import Terminal from '~icons/fluent/code-16-filled'
  import Download from '~icons/fluent/arrow-download-16-filled'
  import ShieldCheck from '~icons/fluent/shield-checkmark-16-filled'
  import Info from '~icons/fluent/info-16-filled'
  import IconBadge, { type IconBadgeColor } from '../IconBadge.svelte'
  import { activeSettingsTabStore, tStore } from '../../store'

  interface SidebarCategory {
    id: string
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon: any
    badge: IconBadgeColor
  }

  interface SidebarGroup {
    id: string
    items: SidebarCategory[]
  }

  const groups: SidebarGroup[] = [
    {
      id: 'personalization',
      items: [
        { id: 'appearance', icon: Palette, badge: 'rose' },
        { id: 'accessibility', icon: Accessibility, badge: 'blue' },
        { id: 'modules', icon: Layers, badge: 'emerald' },
        { id: 'language', icon: Languages, badge: 'purple' }
      ]
    },
    {
      id: 'controls',
      items: [
        { id: 'behavior', icon: Sliders, badge: 'cyan' },
        { id: 'shortcuts', icon: Keyboard, badge: 'purple' },
        { id: 'notifications', icon: Bell, badge: 'blue' },
        { id: 'alarms', icon: AlarmClock, badge: 'amber' }
      ]
    },
    {
      id: 'features',
      items: [
        { id: 'clock', icon: Clock, badge: 'amber' },
        { id: 'weather', icon: CloudSun, badge: 'cyan' },
        { id: 'media', icon: Music, badge: 'rose' },
        { id: 'gaming', icon: Gamepad2, badge: 'emerald' },
        { id: 'capture', icon: Camera, badge: 'blue' },
        { id: 'clipboard', icon: Clipboard, badge: 'cyan' },
        { id: 'keyboardsounds', icon: Keyboard, badge: 'purple' }
      ]
    },
    {
      id: 'system',
      items: [
        { id: 'account', icon: Cloud, badge: 'blue' },
        { id: 'developer', icon: Terminal, badge: 'purple' },
        { id: 'system', icon: Cpu, badge: 'emerald' },
        { id: 'updates', icon: Download, badge: 'amber' },
        { id: 'legal', icon: ShieldCheck, badge: 'emerald' },
        { id: 'about', icon: Info, badge: 'blue' }
      ]
    }
  ]
</script>

<div class="sidebar-nav-list" role="tablist">
  {#each groups as group, groupIdx (group.id)}
    <div class="sidebar-group-header" class:is-first={groupIdx === 0}>
      {$tStore('settings.groups.' + group.id)}
    </div>
    {#each group.items as cat (cat.id)}
      {@const isActive = $activeSettingsTabStore === cat.id}
      <button
        type="button"
        role="tab"
        aria-selected={isActive}
        class="sidebar-nav-btn"
        class:active={isActive}
        onclick={() => ($activeSettingsTabStore = cat.id)}
      >
        <IconBadge icon={cat.icon} color={cat.badge} size="sm" iconSize={16} />
        <span class="sidebar-nav-label">
          {$tStore('settings.tabs.' + cat.id)}
        </span>
      </button>
    {/each}
  {/each}
</div>

<style src="../styles/SidebarLayout.css"></style>
