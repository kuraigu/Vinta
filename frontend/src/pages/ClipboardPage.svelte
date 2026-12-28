<script lang="ts" module>
  import { ISLAND_WIDTH_TIERS, type IslandConfig } from '../store'

  export const config: IslandConfig = {
    minimal: { w: 10, h: 10, r: 5 },
    expanded: { w: ISLAND_WIDTH_TIERS.standard, h: 360, r: 28 },
    borderColor: 'var(--vinta-border)',
    glowColor: 'transparent'
  }
</script>

<script lang="ts">
  /**
   * @fileoverview Dedicated Clipboard history page for viewing, searching, pinning,
   * and copying saved clipboard text entries.
   */

  import { getContext, onDestroy } from 'svelte'
  import { get } from 'svelte/store'
  import { SvelteSet } from 'svelte/reactivity'
  import {
    CopyShelfTextToClipboard,
    CopyClipboardImage,
    CopyClipboardImageFile,
    DeleteClipboardImageFile,
    ReadClipboardEntry,
    ReadClipboardText,
    SaveClipboardHistory
  } from '../../bindings/Vinta/backend/app'
  import {
    Clipboard,
    ClipboardPaste,
    Copy,
    Check,
    Pin,
    PinOff,
    ChevronDown,
    Trash2,
    X,
    Radio,
    Settings
  } from 'lucide-svelte'
  import PageHeader from '../components/PageHeader.svelte'
  import HeaderActionButton from '../components/HeaderActionButton.svelte'
  import BentoCard from '../components/BentoCard.svelte'
  import DrawerPanel from '../components/DrawerPanel.svelte'
  import SettingItem from '../components/settings/SettingItem.svelte'
  import SettingActionButton from '../components/settings/SettingActionButton.svelte'
  import ToggleSwitch from '../components/ToggleSwitch.svelte'
  import SearchInput from '../components/SearchInput.svelte'
  import EmptyState from '../components/EmptyState.svelte'
  import ScrollView from '../components/ScrollView.svelte'
  import { islandTooltip } from '../services/islandTooltip'
  import {
    activeOverlayStore,
    activeSettingsTabStore,
    captureAutoCopyStore,
    t,
    tStore
  } from '../store'
  import SettingsPage, { config as settingsConfig } from './SettingsPage.svelte'
  import { showUndoToast } from '../stores/undoToastStore'
  import {
    clipboardStackStore,
    clipboardAutoCaptureStore,
    setClipboardAutoCapture,
    addClipboardSnippet,
    addClipboardImage,
    togglePinSnippet,
    formatSnippetRelativeTime,
    type ClipboardSnippet
  } from '../stores/clipboardStackStore'

  let { expanded = false }: { expanded?: boolean } = $props()

  const navigate = getContext<
    (page: unknown, pageConfig: IslandConfig, expand?: boolean) => void
  >('navigate')

  let settingsOpen = $state(false)

  function openClipboardSettings() {
    activeSettingsTabStore.set('clipboard')
    navigate(SettingsPage, settingsConfig, true)
  }

  let query = $state('')
  let selectedIndex = $state(-1)
  let listContainerEl = $state<HTMLElement | null>(null)
  const expandedIds = new SvelteSet<string>()
  let copiedId = $state<string | null>(null)
  let statusMsg = $state('')
  let statusTimer: ReturnType<typeof setTimeout> | null = null
  const pendingImageCleanupTimers = new SvelteSet<ReturnType<typeof setTimeout>>()

  let filteredItems = $derived.by(() => {
    const q = query.trim().toLowerCase()
    if (!q) return $clipboardStackStore
    return $clipboardStackStore.filter(
      (item) =>
        item.text.toLowerCase().includes(q) ||
        (item.label && item.label.toLowerCase().includes(q))
    )
  })

  function syncSelectedIndex() {
    if (filteredItems.length === 0) {
      selectedIndex = -1
    } else if (selectedIndex >= filteredItems.length) {
      selectedIndex = filteredItems.length - 1
    }
  }

  $effect(syncSelectedIndex)

  onDestroy(() => {
    if (statusTimer) {
      clearTimeout(statusTimer)
      statusTimer = null
    }
    for (const timer of pendingImageCleanupTimers) {
      clearTimeout(timer)
    }
    pendingImageCleanupTimers.clear()
  })

  function persistClipboardItems(items: ClipboardSnippet[]) {
    if (typeof SaveClipboardHistory === 'function') {
      void SaveClipboardHistory(JSON.stringify(items)).catch(() => {})
    }
  }

  function scheduleOrphanedImageCleanup(removed: ClipboardSnippet[]) {
    if (typeof DeleteClipboardImageFile !== 'function') return
    const imagePaths = removed
      .map((item) => item.imagePath)
      .filter((p): p is string => Boolean(p))
    if (imagePaths.length === 0) return

    const timer = setTimeout(() => {
      pendingImageCleanupTimers.delete(timer)
      const activePaths = new Set(
        get(clipboardStackStore)
          .map((item) => item.imagePath)
          .filter((p): p is string => Boolean(p))
      )
      for (const imgPath of imagePaths) {
        if (!activePaths.has(imgPath)) {
          void DeleteClipboardImageFile(imgPath).catch(() => {})
        }
      }
    }, 6200)
    pendingImageCleanupTimers.add(timer)
  }

  function restoreClipboardItems(
    entries: Array<{ item: ClipboardSnippet; index: number }>
  ) {
    clipboardStackStore.update((current) => {
      // eslint-disable-next-line svelte/prefer-svelte-reactivity
      const existingIds = new Set(current.map((c) => c.id))
      const next = [...current]
      const sorted = [...entries].sort((a, b) => a.index - b.index)
      for (const entry of sorted) {
        if (existingIds.has(entry.item.id)) continue
        const targetIdx = Math.min(entry.index, next.length)
        next.splice(targetIdx, 0, entry.item)
        existingIds.add(entry.item.id)
      }
      persistClipboardItems(next)
      return next
    })
  }

  function handleDeleteClip(item: ClipboardSnippet) {
    const current = get(clipboardStackStore)
    const idx = current.findIndex((entry) => entry.id === item.id)
    if (idx === -1) return
    const snapshot: ClipboardSnippet = { ...item }
    const next = current.filter((entry) => entry.id !== item.id)
    clipboardStackStore.set(next)
    persistClipboardItems(next)
    scheduleOrphanedImageCleanup([snapshot])
    showUndoToast(t('clipboard.deleted_undo'), () => {
      restoreClipboardItems([{ item: snapshot, index: idx }])
    })
  }

  function handleClearHistory() {
    const current = get(clipboardStackStore)
    if (current.length === 0) return
    const pinnedOnly = current.filter((item) => item.pinned)
    const next = pinnedOnly.length === current.length ? [] : pinnedOnly
    const keptIds = new Set(next.map((item) => item.id))
    const removedEntries = current
      .map((item, index) => ({ item: { ...item }, index }))
      .filter((entry) => !keptIds.has(entry.item.id))
    if (removedEntries.length === 0) return

    clipboardStackStore.set(next)
    persistClipboardItems(next)
    scheduleOrphanedImageCleanup(removedEntries.map((e) => e.item))
    showUndoToast(
      t('clipboard.cleared_undo', { count: removedEntries.length }),
      () => {
        restoreClipboardItems(removedEntries)
      }
    )
  }

  function scrollSelectedRowIntoView() {
    if (selectedIndex < 0 || !listContainerEl) return
    const row = listContainerEl.querySelector<HTMLElement>(
      `[data-clip-index="${selectedIndex}"]`
    )
    row?.scrollIntoView({ block: 'nearest' })
  }

  function handleWindowKeyDown(e: KeyboardEvent) {
    if (!expanded || $activeOverlayStore !== null) return
    if (filteredItems.length === 0) return

    if (e.key === 'ArrowDown') {
      e.preventDefault()
      selectedIndex =
        selectedIndex < filteredItems.length - 1 ? selectedIndex + 1 : 0
      scrollSelectedRowIntoView()
      return
    }

    if (e.key === 'ArrowUp') {
      e.preventDefault()
      selectedIndex =
        selectedIndex > 0 ? selectedIndex - 1 : filteredItems.length - 1
      scrollSelectedRowIntoView()
      return
    }

    if (e.key === 'Enter' && selectedIndex >= 0) {
      const target = e.target as HTMLElement | null
      if (target?.closest('button')) return
      const targetItem = filteredItems[selectedIndex]
      if (targetItem) {
        e.preventDefault()
        void handleCopyItem(targetItem)
      }
    }
  }

  function showStatus(message: string, itemId: string | null) {
    copiedId = itemId
    statusMsg = message
    if (statusTimer) clearTimeout(statusTimer)
    statusTimer = setTimeout(() => {
      copiedId = null
      statusMsg = ''
      statusTimer = null
    }, 1800)
  }

  function isExpandable(text: string): boolean {
    return text.includes('\n') || text.length > 64
  }

  function toggleExpand(id: string) {
    if (expandedIds.has(id)) {
      expandedIds.delete(id)
    } else {
      expandedIds.add(id)
    }
  }

  async function captureCurrentClipboard(): Promise<boolean> {
    try {
      const entry = await ReadClipboardEntry()
      if (entry?.kind === 'image' && entry.imageData) {
        addClipboardImage(entry.imageData, entry.width, entry.height)
        return true
      }
      if (entry?.kind === 'text' && entry.text?.trim()) {
        addClipboardSnippet(entry.text)
        return true
      }
    } catch {
      // Fallback to text-only clipboard APIs
    }

    let text = ''
    try {
      text = (await ReadClipboardText()) || ''
    } catch {
      // Fallback to browser clipboard API if native read is unavailable
    }
    if (!text.trim()) {
      try {
        text = (await navigator.clipboard?.readText()) || ''
      } catch {
        text = ''
      }
    }
    if (text && text.trim()) {
      addClipboardSnippet(text)
      return true
    }
    return false
  }

  async function handleSaveFromClipboard() {
    const saved = await captureCurrentClipboard()
    if (saved) {
      showStatus(t('common.saved'), null)
    } else {
      showStatus(t('clipboard.clipboard_empty_status'), null)
    }
  }

  async function handleToggleAutoCapture() {
    const next = !$clipboardAutoCaptureStore
    setClipboardAutoCapture(next)
    showStatus(
      t(
        next
          ? 'clipboard.auto_capture_on_status'
          : 'clipboard.auto_capture_off_status'
      ),
      null
    )
    if (next) {
      await captureCurrentClipboard()
    }
  }

  async function handleCopyItem(item: ClipboardSnippet) {
    if (item.kind === 'image' && (item.imagePath || item.imageData)) {
      try {
        if (item.imagePath && typeof CopyClipboardImageFile === 'function') {
          await CopyClipboardImageFile(item.imagePath)
        } else if (item.imageData) {
          await CopyClipboardImage(item.imageData)
        }
        showStatus(t('common.copied'), item.id)
      } catch {
        showStatus(t('clipboard.copy_failed_status'), null)
      }
      return
    }
    try {
      await CopyShelfTextToClipboard(item.text)
      showStatus(t('common.copied'), item.id)
    } catch {
      try {
        await navigator.clipboard.writeText(item.text)
        showStatus(t('common.copied'), item.id)
      } catch {
        showStatus(t('clipboard.copy_failed_status'), null)
      }
    }
  }
</script>

<svelte:window onkeydown={handleWindowKeyDown} />

<div
  class="clipboard-page"
  data-vinta="clipboard-page"
  role="region"
  aria-label={$tStore('clipboard.title')}
>
  <div class="clipboard-search-bar no-swipe no-drag">
    <SearchInput
      bind:value={query}
      placeholder={$tStore('clipboard.search_placeholder')}
      shortcutHint="Ctrl+F"
    />
  </div>

  <ScrollView class="clipboard-scroll-area" enableSwipe={false}>
    {#if $clipboardStackStore.length === 0}
      <EmptyState
        seamless={true}
        icon={Clipboard}
        title={$tStore('clipboard.empty_title')}
        description={$tStore('clipboard.empty_desc')}
        actionLabel={$tStore('clipboard.save_clipboard')}
        onAction={() => void handleSaveFromClipboard()}
      />
    {:else if filteredItems.length === 0}
      <EmptyState
        seamless={true}
        icon={Clipboard}
        title={$tStore('clipboard.no_match')}
      />
    {:else}
      <BentoCard variant="group" class="clipboard-group-card">
        <div
          bind:this={listContainerEl}
          class="clipboard-list no-swipe no-drag"
          role="list"
        >
          {#each filteredItems as item, idx (item.id)}
          {@const isCopied = copiedId === item.id}
          {@const isExpanded = expandedIds.has(item.id)}
          {@const isSelected = selectedIndex === idx}
          {@const imgSrc = item.thumbData || item.imageData}
          {@const isImage = item.kind === 'image' && Boolean(imgSrc)}
          {@const expandable = !isImage && isExpandable(item.text)}
          {@const relTime = formatSnippetRelativeTime(item.createdAt)}
          <div
            class="clipboard-row-card"
            class:is-pinned={item.pinned}
            class:is-expanded={isExpanded}
            class:is-selected={isSelected}
            data-clip-index={idx}
            aria-current={isSelected ? 'true' : undefined}
            style={isSelected
              ? 'background: var(--vinta-hover); outline: 1px solid var(--vinta-accent-primary); outline-offset: -1px;'
              : undefined}
            role="listitem"
          >
            <div class="clipboard-content-col">
              <div class="clipboard-meta-row">
                {#if item.pinned}
                  <span class="clipboard-pinned-tag">
                    {$tStore('clipboard.pinned_badge')}
                  </span>
                {/if}
                {#if relTime}
                  <span class="clipboard-time-label">{relTime}</span>
                {/if}
              </div>
              {#if isImage}
                <button
                  type="button"
                  class="clipboard-image-frame"
                  class:is-expanded={isExpanded}
                  onclick={() => toggleExpand(item.id)}
                  aria-label={item.text}
                >
                  {#if expanded}
                    <img
                      src={imgSrc}
                      alt={item.text}
                      class="clipboard-image-thumb"
                      loading="lazy"
                      decoding="async"
                    />
                  {/if}
                </button>
                <span class="clipboard-image-caption">{item.text}</span>
              {:else if expandable}
                <button
                  type="button"
                  class="clipboard-preview-btn"
                  class:is-expanded={isExpanded}
                  onclick={() => toggleExpand(item.id)}
                >
                  {item.text}
                </button>
              {:else}
                <span class="clipboard-preview-text">
                  {item.text}
                </span>
              {/if}
            </div>

            <div class="clipboard-row-actions">
              {#if expandable}
                <button
                  type="button"
                  class="clipboard-action-btn"
                  aria-expanded={isExpanded}
                  onclick={() => toggleExpand(item.id)}
                  aria-label={isExpanded
                    ? $tStore('clipboard.collapse_item')
                    : $tStore('clipboard.expand_item')}
                  use:islandTooltip={isExpanded
                    ? $tStore('clipboard.collapse_item')
                    : $tStore('clipboard.expand_item')}
                >
                  <ChevronDown
                    size={14}
                    class="clipboard-chevron {isExpanded ? 'is-open' : ''}"
                  />
                </button>
              {/if}
              <button
                type="button"
                class="clipboard-action-btn"
                class:is-pinned={item.pinned}
                onclick={() => togglePinSnippet(item.id)}
                aria-label={item.pinned
                  ? $tStore('clipboard.unpin_item')
                  : $tStore('clipboard.pin_item')}
                use:islandTooltip={item.pinned
                  ? $tStore('clipboard.unpin_item')
                  : $tStore('clipboard.pin_item')}
              >
                {#if item.pinned}
                  <PinOff size={14} />
                {:else}
                  <Pin size={14} />
                {/if}
              </button>
              <button
                type="button"
                class="clipboard-action-btn"
                class:is-copied={isCopied}
                onclick={() => void handleCopyItem(item)}
                aria-label={$tStore('clipboard.copy_item')}
                use:islandTooltip={isCopied
                  ? $tStore('common.copied')
                  : $tStore('clipboard.copy_item')}
              >
                {#if isCopied}
                  <Check size={14} />
                {:else}
                  <Copy size={14} />
                {/if}
              </button>
              <button
                type="button"
                class="clipboard-action-btn danger-btn"
                onclick={() => handleDeleteClip(item)}
                aria-label={$tStore('common.delete')}
                use:islandTooltip={$tStore('common.delete')}
              >
                <X size={14} />
              </button>
            </div>
          </div>
        {/each}
        </div>
      </BentoCard>
    {/if}
  </ScrollView>

  <PageHeader position="bottom" title={$tStore('clipboard.title')}>
    {#snippet center()}
      <span
        class="clipboard-status-pill"
        class:visible={Boolean(statusMsg)}
        role="status"
        aria-live="polite"
      >
        {statusMsg}
      </span>
    {/snippet}

    {#snippet actions()}
      <button
        type="button"
        class="clipboard-auto-pill no-swipe no-drag"
        class:is-active={$clipboardAutoCaptureStore}
        aria-pressed={$clipboardAutoCaptureStore}
        onclick={() => void handleToggleAutoCapture()}
        use:islandTooltip={$tStore('clipboard.auto_capture_tooltip')}
      >
        <Radio size={12} />
        <span>{$tStore('clipboard.auto_capture')}</span>
      </button>

      <HeaderActionButton
        variant="ghost"
        tooltip={$tStore('clipboard.save_clipboard')}
        onclick={() => void handleSaveFromClipboard()}
        ariaLabel={$tStore('clipboard.save_clipboard')}
      >
        <ClipboardPaste size={14} />
      </HeaderActionButton>

      <HeaderActionButton
        variant="ghost"
        tooltip={$tStore('settings.tabs.clipboard')}
        onclick={() => (settingsOpen = !settingsOpen)}
        ariaLabel={$tStore('settings.tabs.clipboard')}
      >
        <Settings size={14} />
      </HeaderActionButton>

      {#if $clipboardStackStore.length > 0}
        <HeaderActionButton
          variant="ghost"
          state="danger"
          tooltip={$tStore('clipboard.clear_history')}
          onclick={handleClearHistory}
          ariaLabel={$tStore('clipboard.clear_history')}
        >
          <Trash2 size={14} />
        </HeaderActionButton>
      {/if}
    {/snippet}
  </PageHeader>

  {#if settingsOpen}
    <DrawerPanel
      title={$tStore('settings.tabs.clipboard')}
      variant="overlay"
      onClose={() => (settingsOpen = false)}
    >
      <ScrollView class="drawer-content" enableSwipe={false}>
        <div class="setting-group">
          <BentoCard variant="group">
            <SettingItem
              label={$tStore('settings.modules_clipboard_auto_label')}
              description={$tStore('settings.modules_clipboard_auto_desc')}
              icon={Clipboard}
            >
              <ToggleSwitch
                checked={$clipboardAutoCaptureStore}
                onchange={(checked) => setClipboardAutoCapture(checked)}
                ariaLabel={$tStore('settings.modules_clipboard_auto_label')}
              />
            </SettingItem>

            <SettingItem
              label={$tStore('settings.modules_capture_autocopy_label')}
              description={$tStore('settings.modules_capture_autocopy_desc')}
              icon={Copy}
            >
              <ToggleSwitch
                bind:checked={$captureAutoCopyStore}
                ariaLabel={$tStore('settings.modules_capture_autocopy_label')}
              />
            </SettingItem>

            <SettingItem
              label={$tStore('settings.tabs.clipboard')}
              description={$tStore('settings.clipboard_open_page_desc')}
              icon={Settings}
            >
              <SettingActionButton onclick={openClipboardSettings}>
                <span>{$tStore('common.open')}</span>
              </SettingActionButton>
            </SettingItem>
          </BentoCard>
        </div>
      </ScrollView>
    </DrawerPanel>
  {/if}
</div>

<style src="./styles/ClipboardPage.css"></style>
