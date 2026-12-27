<!--
  @component FileShelfDropzoneWidget
  @description Opt-in Home widget displaying staged File Shelf items with 1-click path copy and quick open.
-->
<script lang="ts">
  import { getContext, onDestroy } from 'svelte'
  import {
    Check,
    ChevronRight,
    Copy,
    File,
    Folder
  } from 'lucide-svelte'
  import FolderDown from '~icons/fluent/folder-20-filled'
  import WidgetFrame from './WidgetFrame.svelte'
  import BentoCard from '../BentoCard.svelte'
  import IconBadge from '../IconBadge.svelte'
  import EmptyState from '../EmptyState.svelte'
  import FileShelfPage, {
    config as fileShelfConfig
  } from '../../pages/FileShelfPage.svelte'
  import {
    copyShelfPaths,
    fileShelfStore,
    formatFileSize,
    type ShelfFileItem
  } from '../../stores/fileShelf'
  import { islandTooltip } from '../../services/islandTooltip'
  import {
    pageVisibilityStore,
    tStore,
    type IslandConfig,
    type WidgetSizePreset
  } from '../../store'

  interface Props {
    size?: WidgetSizePreset
    active?: boolean
    showMenuButton?: boolean
    onreorder?: (sourceId: string, targetId: string) => void
    oncontextmenu?: (e: MouseEvent) => void
  }

  let {
    size = '2x1',
    active = true,
    showMenuButton = false,
    onreorder = undefined,
    oncontextmenu = undefined
  }: Props = $props()

  const navigate =
    getContext<
      (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
    >('navigate')

  let copiedPath = $state<string | null>(null)
  let copiedTimer: ReturnType<typeof setTimeout> | null = null

  let items = $derived($fileShelfStore.items)
  let maxItems = $derived(
    size === '1x1' ? 2 : size === '1x2' || size === '2x2' ? 5 : 3
  )
  let visibleItems = $derived(items.slice(0, maxItems))
  let canOpenPage = $derived($pageVisibilityStore.fileshelf !== false)

  let countLabel = $derived.by(() => {
    const countStr = String(items.length)
    const raw = $tStore('widgets.file_shelf_items_count', {
      count: items.length
    })
    return raw.includes(countStr) ? raw : `${countStr} ${raw}`
  })

  onDestroy(() => {
    if (copiedTimer) {
      clearTimeout(copiedTimer)
      copiedTimer = null
    }
  })

  async function handleCopyPath(item: ShelfFileItem) {
    const ok = await copyShelfPaths([item.path])
    if (!ok) return
    copiedPath = item.path
    if (copiedTimer) clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => {
      copiedPath = null
      copiedTimer = null
    }, 1500)
  }

  function handleOpenShelf() {
    if (!canOpenPage || typeof navigate !== 'function') return
    navigate(FileShelfPage, fileShelfConfig, true)
  }
</script>

<WidgetFrame
  id="fileShelfDropzone"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  {#if active}
    <BentoCard variant="bento" class="optin-widget">
      <div class="optin-header">
        <button
          type="button"
          class="optin-title-btn"
          disabled={!canOpenPage}
          onclick={handleOpenShelf}
        >
          <IconBadge icon={FolderDown} color="surface" size="sm" />
          <span class="optin-title">
            {$tStore('widgets.file_shelf_title')}
          </span>
          {#if canOpenPage}
            <ChevronRight size={14} class="optin-nav-chevron" />
          {/if}
        </button>

        {#if items.length > 0}
          <span class="optin-badge accent">{countLabel}</span>
        {/if}
      </div>

      <div class="optin-body">
        {#if visibleItems.length === 0}
          <div class="optin-empty-wrap">
            <EmptyState
              seamless={true}
              icon={FolderDown}
              title={$tStore('widgets.file_shelf_empty')}
            />
          </div>
        {:else}
          <div class="optin-list no-swipe no-drag">
            {#each visibleItems as item (item.path)}
              <button
                type="button"
                class="optin-list-row"
                class:is-copied={copiedPath === item.path}
                use:islandTooltip={{ text: $tStore('common.copy') }}
                onclick={() => handleCopyPath(item)}
              >
                <span class="optin-row-icon">
                  {#if item.isDir}
                    <Folder size={12} />
                  {:else}
                    <File size={12} />
                  {/if}
                </span>
                <span class="optin-row-text">{item.name}</span>
                {#if copiedPath === item.path}
                  <span class="optin-row-copied-label">
                    <Check size={12} />
                    <span>{$tStore('common.copied')}</span>
                  </span>
                {:else}
                  <span class="optin-row-meta">
                    {formatFileSize(item.size, item.isDir)}
                  </span>
                  <span class="optin-row-icon">
                    <Copy size={12} />
                  </span>
                {/if}
              </button>
            {/each}
          </div>
        {/if}
      </div>
    </BentoCard>
  {/if}
</WidgetFrame>

<style src="./styles/OptInWidgets.css"></style>
