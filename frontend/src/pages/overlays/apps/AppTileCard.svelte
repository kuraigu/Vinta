<script lang="ts">
  import AppWindow from '~icons/fluent/window-apps-24-filled'
  import Globe from '~icons/fluent/globe-24-filled'
  import { islandTooltip } from '../../../services/islandTooltip'

  interface Props {
    variant: 'island' | 'desktop' | 'web'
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
    desktopIconId?: string
    onClick: (e: MouseEvent) => void
    onContextMenu: (e: MouseEvent) => void
    onPointerEnter?: () => void
    onFocus?: () => void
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
    desktopIconId,
    onClick,
    onContextMenu,
    onPointerEnter,
    onFocus
  }: Props = $props()
</script>

<button
  type="button"
  class={variant === 'island'
    ? `app-tile app-${id}`
    : 'app-tile is-desktop-app'}
  class:is-disabled={variant === 'island' && !isEnabled}
  class:is-selected={isSelected}
  data-omni-item={isOmniItem ? '' : undefined}
  data-desktop-icon-id={desktopIconId}
  onpointerenter={onPointerEnter}
  onfocus={onFocus}
  use:islandTooltip={{ text: tooltipText, position: 'bottom' }}
  oncontextmenu={onContextMenu}
  onclick={onClick}
>
  <div
    class={variant === 'island' ? `tile-icon-box app-brand app-${id}` : 'tile-icon-box'}
    class:desktop-icon-box={variant === 'desktop' || variant === 'web'}
  >
    {#if variant === 'island' && IconComp}
      <IconComp size={24} width={24} height={24} class="tile-icon" />
      {#if isEnabled && badgeCount > 0}
        <span class="tile-badge">{badgeCount > 9 ? '9+' : badgeCount}</span>
      {/if}
    {:else if iconUri}
      <img
        src={iconUri}
        alt=""
        class="desktop-app-img"
        width="28"
        height="28"
        loading="lazy"
        decoding="async"
      />
    {:else if variant === 'web'}
      <Globe width={24} height={24} class="desktop-app-fallback" />
    {:else}
      <AppWindow width={24} height={24} class="desktop-app-fallback" />
    {/if}
    {#if isEnabled && hasUpdateDot && badgeCount === 0}
      <span class="tile-badge-dot"></span>
    {/if}
  </div>
  <span class="tile-title">{name}</span>
</button>

<style src="../../styles/overlays/apps/AppTileCard.css"></style>
