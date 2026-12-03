/**
 * @fileoverview Builds the right-click context menu items for MainIsland.
 */

import {
  AlignCenter,
  Bell,
  BellOff,
  BookOpen,
  Eye,
  EyeOff,
  Grid,
  Maximize2,
  Pin,
  PinOff,
  Power,
  Settings,
  Shield,
  ShieldOff
} from 'lucide-svelte'
import { Events } from '$lib/events'
import type { ContextMenuItem } from '../CustomContextMenu.svelte'
import SettingsPage, {
  config as settingsConfig
} from '../../pages/SettingsPage.svelte'
import { AppControls, type NavFn } from '../../utils/navigation'
import type { OverlayPageId } from '../../store'

export interface IslandContextMenuParams {
  isHidden: boolean
  isUndocked: boolean
  isDnd: boolean
  isPrivacy: boolean
  currentLiveOffsetX: number
  t: (key: string) => string
  onShowWidget?: () => void
  onExpand?: () => void
  onHideWidget?: () => void
  onToggleDock?: () => void
  onToggleDnd: () => void
  onTogglePrivacy: () => void
  openOverlay?: (overlay: OverlayPageId) => void
  navigate?: NavFn
}

export function buildIslandContextMenuItems(
  params: IslandContextMenuParams
): ContextMenuItem[] {
  const {
    isHidden,
    isUndocked,
    isDnd,
    isPrivacy,
    currentLiveOffsetX,
    t,
    onShowWidget,
    onExpand,
    onHideWidget,
    onToggleDock,
    onToggleDnd,
    onTogglePrivacy,
    openOverlay,
    navigate
  } = params

  const items: ContextMenuItem[] = []
  if (isHidden) {
    items.push(
      {
        label: t('context_menu.show_island'),
        icon: Eye,
        action: () => onShowWidget?.()
      },
      {
        label: t('context_menu.expand_island'),
        icon: Maximize2,
        action: () => onExpand?.()
      }
    )
  } else {
    items.push({
      label: t('context_menu.expand_island'),
      icon: Maximize2,
      action: () => onExpand?.()
    })
    if (!isUndocked) {
      items.push({
        label: t('context_menu.hide_island'),
        icon: EyeOff,
        action: () => onHideWidget?.()
      })
    }
  }

  items.push(
    { label: '', action: () => {}, divider: true },
    {
      label: isDnd ? t('notification.dnd_on') : t('notification.dnd_off'),
      icon: isDnd ? BellOff : Bell,
      action: onToggleDnd
    },
    {
      label: isPrivacy
        ? t('context_menu.privacy_on')
        : t('context_menu.privacy_off'),
      icon: isPrivacy ? Shield : ShieldOff,
      action: onTogglePrivacy
    }
  )

  if (onToggleDock) {
    items.push({
      label: isUndocked
        ? t('context_menu.dock_island')
        : t('context_menu.undock_island'),
      icon: isUndocked ? Pin : PinOff,
      action: onToggleDock
    })
  }

  if (Math.abs(currentLiveOffsetX) >= 3) {
    items.push({
      label: t('context_menu.center_island'),
      icon: AlignCenter,
      action: () => {
        Events.Emit('vinta:apply-alignment', {
          alignment: 'center',
          animate: true
        })
      }
    })
  }

  items.push(
    { label: '', action: () => {}, divider: true },
    {
      label: t('dock.apps'),
      icon: Grid,
      action: () => openOverlay?.('apps')
    },
    {
      label: t('dock.settings'),
      icon: Settings,
      action: () => navigate?.(SettingsPage, settingsConfig, true)
    },
    {
      label: t('context_menu.show_tutorial'),
      icon: BookOpen,
      action: () => Events.Emit('open-onboarding')
    },
    { label: '', action: () => {}, divider: true },
    {
      label: t('context_menu.exit'),
      icon: Power,
      danger: true,
      action: () => AppControls.doQuit()
    }
  )

  return items
}
