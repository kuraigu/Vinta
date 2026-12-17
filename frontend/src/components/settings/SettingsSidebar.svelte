<!--
  @component SettingsSidebar
  @description Left-hand navigation list of settings categories. Uses shared IconBadge
  primitives and SidebarLayout navigation classes for zero CSS duplication.
-->
<script lang="ts">
  import {
    Palette,
    Accessibility,
    Layers,
    Sliders,
    Keyboard,
    Bell,
    AlarmClock,
    Clock,
    CloudSun,
    Music,
    Gamepad2,
    Camera,
    Languages,
    Cpu,
    Cloud,
    Terminal,
    Download,
    Info
  } from 'lucide-svelte'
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
        { id: 'capture', icon: Camera, badge: 'blue' }
      ]
    },
    {
      id: 'system',
      items: [
        { id: 'account', icon: Cloud, badge: 'blue' },
        { id: 'developer', icon: Terminal, badge: 'purple' },
        { id: 'system', icon: Cpu, badge: 'emerald' },
        { id: 'updates', icon: Download, badge: 'amber' },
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
        <IconBadge icon={cat.icon} color={cat.badge} size="sm" />
        <span class="sidebar-nav-label">
          {$tStore('settings.tabs.' + cat.id)}
        </span>
      </button>
    {/each}
  {/each}
</div>

<style src="../styles/SidebarLayout.css"></style>
