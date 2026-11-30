<script lang="ts">
  import { AppWindow } from 'lucide-svelte'
  import { islandTooltip } from '../../../services/islandTooltip'

  interface Props {
    variant: 'island' | 'desktop'
    id: string
    name: string
    icon?: any
    iconUri?: string | null
    isEnabled?: boolean
    isSelected?: boolean
    isOmniItem?: boolean
    badgeCount?: number
    hasUpdateDot?: boolean
    tooltipText?: string
    onClick: (e: MouseEvent) => void
    onContextMenu: (e: MouseEvent) => void
    onPointerEnter?: () => void
  }

  let {
    variant,
    id,
    name,
    icon: IconComp,
    iconUri = null,
    isEnabled = true,
    isSelected = false,
    isOmniItem = false,
    badgeCount = 0,
    hasUpdateDot = false,
    tooltipText = '',
    onClick,
    onContextMenu,
    onPointerEnter
  }: Props = $props()
</script>

<button
  class={variant === 'island'
    ? `app-tile app-${id}`
    : 'app-tile is-desktop-app'}
  class:is-disabled={variant === 'island' && !isEnabled}
  class:is-selected={isSelected}
  data-omni-item={isOmniItem ? '' : undefined}
  onpointerenter={onPointerEnter}
  use:islandTooltip={{ text: tooltipText, position: 'bottom' }}
  oncontextmenu={onContextMenu}
  onclick={onClick}
>
  <div class="tile-icon-box" class:desktop-icon-box={variant === 'desktop'}>
    {#if variant === 'island' && IconComp}
      <IconComp size={24} strokeWidth={2} class="tile-icon" />
      {#if isEnabled && badgeCount > 0}
        <span class="tile-badge">{badgeCount > 9 ? '9+' : badgeCount}</span>
      {:else if isEnabled && hasUpdateDot}
        <span class="tile-badge-dot"></span>
      {/if}
    {:else if iconUri}
      <img src={iconUri} alt="" class="desktop-app-img" />
    {:else}
      <AppWindow size={22} class="desktop-app-fallback" />
    {/if}
  </div>
  <span class="tile-title">{name}</span>
</button>

<style src="../../styles/overlays/apps/AppTileCard.css"></style>
