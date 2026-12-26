<!--
  @component CustomSelect
  @description Custom dropdown picker that replaces native HTML <select>. Uses Vinta's
  token styling, keyboard navigation (Arrow Up/Down, Enter, Esc), click-outside dismissal,
  and notifies the native backend when opened so the dropdown menu isn't clipped by the window frame.
-->
<script lang="ts">
  import { Events } from '$lib/events'
  import { ChevronDown, Search } from 'lucide-svelte'
  import FlagIcon from './icons/FlagIcon.svelte'
  import ScrollView from './ScrollView.svelte'
  import { portal, getUiScale } from '../utils/portal'
  import { tStore } from '../store'

  export interface SelectOption {
    value: string
    label: string
    flag?: string
    payload?: unknown
    isDefault?: boolean
  }

  interface Props {
    options: SelectOption[]
    value: string
    defaultValue?: string
    placeholder?: string
    fullWidth?: boolean
    direction?: 'auto' | 'down' | 'up'
    searchable?: boolean
    searchPlaceholder?: string
    onSearch?: (query: string) => Promise<void> | void
    onSelectPayload?: (payload: unknown) => void
    onChange?: (value: string) => void
  }

  let {
    options,
    value = $bindable(),
    defaultValue,
    placeholder = undefined,
    fullWidth = false,
    direction = 'auto',
    searchable = false,
    searchPlaceholder = undefined,
    onSearch,
    onSelectPayload,
    onChange
  }: Props = $props()

  const selectId = `vinta-select-${Math.random().toString(36).slice(2, 9)}`
  const listboxId = `${selectId}-listbox`

  let isOpen = $state(false)
  let searchTerm = $state('')
  let activeIndex = $state(-1)
  let wrapperNode = $state<HTMLElement>()
  let triggerNode = $state<HTMLButtonElement>()
  let listboxNode = $state<HTMLElement>()
  let dropdownRect = $state({
    top: 0,
    left: 0,
    width: 0,
    dropUp: false,
    maxHeight: 220
  })
  let searchInputNode = $state<HTMLInputElement>()

  let filteredOptions = $derived.by(() => {
    if (!searchable || onSearch || !searchTerm.trim()) return options
    const query = searchTerm.toLowerCase().trim()
    return options.filter((o) => o.label.toLowerCase().includes(query))
  })

  function syncActiveIndex() {
    if (!isOpen) return
    if (filteredOptions.length === 0) {
      activeIndex = -1
    } else if (activeIndex < 0 || activeIndex >= filteredOptions.length) {
      activeIndex = 0
    }
  }
  $effect(syncActiveIndex)

  function scrollActiveOptionIntoView() {
    if (!listboxNode || activeIndex < 0) return
    const activeEl = listboxNode.querySelector<HTMLElement>(
      `[data-option-index="${activeIndex}"]`
    )
    activeEl?.scrollIntoView({ block: 'nearest' })
  }

  function handleSearchInput() {
    if (onSearch) {
      onSearch(searchTerm)
    }
  }

  function updateRect() {
    if (!wrapperNode) return
    const rect = wrapperNode.getBoundingClientRect()
    const island =
      wrapperNode.closest('.island') ||
      wrapperNode.closest('.island-wrapper') ||
      wrapperNode.closest('.island-container')
    const containerRect = island
      ? island.getBoundingClientRect()
      : {
          top: 0,
          bottom: window.innerHeight,
          left: 0,
          right: window.innerWidth
        }

    const spaceBelow = containerRect.bottom - rect.bottom
    const spaceAbove = rect.top - containerRect.top
    const isUp =
      direction === 'up' ||
      (direction === 'auto' && spaceBelow < 220 && spaceAbove > spaceBelow)

    const availableSpace = isUp ? spaceAbove : spaceBelow
    const calculatedMaxHeight = Math.max(
      120,
      Math.min(220, availableSpace - 12)
    )

    dropdownRect = {
      top: isUp ? rect.top - 4 : rect.bottom + 4,
      left: rect.left,
      width: rect.width,
      dropUp: isUp,
      maxHeight: calculatedMaxHeight
    }
  }

  function openDropdown(initialIndex?: number) {
    updateRect()
    searchTerm = ''
    onSearch?.('')
    const selectedIdx = filteredOptions.findIndex((o) => o.value === value)
    activeIndex =
      initialIndex !== undefined
        ? Math.max(0, Math.min(filteredOptions.length - 1, initialIndex))
        : selectedIdx >= 0
          ? selectedIdx
          : filteredOptions.length > 0
            ? 0
            : -1
    isOpen = true
    requestAnimationFrame(() => {
      if (searchable && searchInputNode) {
        searchInputNode.focus()
      } else {
        listboxNode?.focus()
      }
      scrollActiveOptionIntoView()
    })
  }

  function closeDropdown(restoreFocus = false) {
    if (!isOpen) return
    isOpen = false
    activeIndex = -1
    notifyOverlay(false)
    if (restoreFocus) {
      requestAnimationFrame(() => {
        triggerNode?.focus()
      })
    }
  }

  function toggle(e: MouseEvent) {
    e.preventDefault()
    e.stopPropagation()
    if (!isOpen) {
      openDropdown()
    } else {
      closeDropdown(true)
    }
  }

  function selectOption(
    opt: { value: string; label: string; payload?: unknown },
    restoreFocus = true
  ) {
    value = opt.value
    if (onSelectPayload && opt.payload) {
      onSelectPayload(opt.payload)
    }
    if (onChange) {
      onChange(opt.value)
    }
    closeDropdown(restoreFocus)
  }

  function select(
    opt: { value: string; label: string; payload?: unknown },
    e: MouseEvent
  ) {
    e.preventDefault()
    e.stopPropagation()
    selectOption(opt, true)
  }

  function handleListKeydown(e: KeyboardEvent, fromSearchInput = false) {
    if (e.key === 'Escape') {
      e.preventDefault()
      e.stopPropagation()
      closeDropdown(true)
      return
    }

    if (e.key === 'Tab') {
      closeDropdown(false)
      return
    }

    const len = filteredOptions.length
    if (len === 0) return

    if (e.key === 'ArrowDown') {
      e.preventDefault()
      e.stopPropagation()
      activeIndex = (activeIndex + 1) % len
      scrollActiveOptionIntoView()
      return
    }

    if (e.key === 'ArrowUp') {
      e.preventDefault()
      e.stopPropagation()
      activeIndex = (activeIndex - 1 + len) % len
      scrollActiveOptionIntoView()
      return
    }

    if (e.key === 'Home' && !fromSearchInput) {
      e.preventDefault()
      e.stopPropagation()
      activeIndex = 0
      scrollActiveOptionIntoView()
      return
    }

    if (e.key === 'End' && !fromSearchInput) {
      e.preventDefault()
      e.stopPropagation()
      activeIndex = len - 1
      scrollActiveOptionIntoView()
      return
    }

    if (e.key === 'Enter' || (e.key === ' ' && !fromSearchInput)) {
      const target = filteredOptions[activeIndex]
      if (target) {
        e.preventDefault()
        e.stopPropagation()
        selectOption(target, true)
      }
    }
  }

  function handleTriggerKeydown(e: KeyboardEvent) {
    if (isOpen) {
      handleListKeydown(e, false)
      return
    }

    if (e.key === 'ArrowDown' || e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      e.stopPropagation()
      openDropdown()
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      e.stopPropagation()
      openDropdown(Math.max(0, filteredOptions.length - 1))
    } else if (e.key === 'Home') {
      e.preventDefault()
      e.stopPropagation()
      openDropdown(0)
    } else if (e.key === 'End') {
      e.preventDefault()
      e.stopPropagation()
      openDropdown(Math.max(0, filteredOptions.length - 1))
    }
  }

  function notifyOverlay(
    open: boolean,
    rect?: { x: number; y: number; w: number; h: number }
  ) {
    Events.Emit('vinta:overlay', open ? { open, ...rect } : { open })
  }

  let resolvedPlaceholder = $derived(placeholder || $tStore('common.select'))
  let resolvedSearchPlaceholder = $derived(
    searchPlaceholder || $tStore('common.search_placeholder')
  )

  let selectedOption = $derived(options.find((o) => o.value === value))
  let selectedLabel = $derived(
    selectedOption?.label || value || resolvedPlaceholder
  )

  function mountSelectPortal(node: HTMLElement) {
    return portal(node, {
      onMount: () => {
        updateRect()
        const r = node.getBoundingClientRect()
        notifyOverlay(true, { x: r.left, y: r.top, w: r.width, h: r.height })
      },
      onDestroy: () => notifyOverlay(false)
    })
  }

  function clickOutside(node: HTMLElement) {
    let listenerBound = false

    const handleClick = (e: MouseEvent) => {
      const target = e.target as Node
      const dropdownEl = document.querySelector('.select-dropdown.portaled')
      if (
        node.contains(target) ||
        (wrapperNode && wrapperNode.contains(target)) ||
        (dropdownEl && dropdownEl.contains(target))
      ) {
        return
      }
      if (isOpen) {
        closeDropdown(false)
      }
    }

    const handleResize = () => {
      if (isOpen) {
        closeDropdown(false)
      }
    }

    // Bind event listeners on next tick after opening so the opening click event doesn't immediately close it
    const timer = setTimeout(() => {
      document.addEventListener('pointerdown', handleClick, true)
      window.addEventListener('resize', handleResize, true)
      listenerBound = true
    }, 50)

    return {
      destroy() {
        clearTimeout(timer)
        if (listenerBound) {
          document.removeEventListener('pointerdown', handleClick, true)
          window.removeEventListener('resize', handleResize, true)
        }
      }
    }
  }

  function stopPropagation(e: Event) {
    e.stopPropagation()
  }
</script>

<div
  bind:this={wrapperNode}
  class="custom-select-wrapper"
  class:full-width={fullWidth}
>
  <button
    bind:this={triggerNode}
    class="select-trigger"
    onclick={toggle}
    onkeydown={handleTriggerKeydown}
    type="button"
    aria-haspopup="listbox"
    aria-expanded={isOpen}
    aria-controls={isOpen ? listboxId : undefined}
  >
    <div class="trigger-content">
      {#if selectedOption?.flag}
        <FlagIcon code={selectedOption.flag} size={14} />
      {/if}
      <span class="label">{selectedLabel}</span>
    </div>
    <ChevronDown size={14} class="chevron {isOpen ? 'open' : ''}" />
  </button>

  {#if isOpen}
    {@const uiScale = getUiScale()}
    <div
      use:mountSelectPortal
      use:clickOutside
      class="select-dropdown portaled no-swipe"
      class:is-drop-up={dropdownRect.dropUp}
      style="
        position: fixed;
        zoom: {uiScale};
        left: {dropdownRect.left / uiScale}px;
        width: {dropdownRect.width / uiScale}px;
        {dropdownRect.dropUp
        ? `bottom: ${(window.innerHeight - dropdownRect.top) / uiScale}px;`
        : `top: ${dropdownRect.top / uiScale}px;`}
        max-height: {dropdownRect.maxHeight / uiScale}px;
        z-index: 999999;
      "
      onwheel={stopPropagation}
    >
      {#if searchable}
        <div class="search-input-box">
          <Search size={14} class="search-icon" />
          <input
            bind:this={searchInputNode}
            type="text"
            class="search-field"
            placeholder={resolvedSearchPlaceholder}
            bind:value={searchTerm}
            oninput={handleSearchInput}
            onclick={stopPropagation}
            onpointerdown={stopPropagation}
            onkeydown={(e) => {
              e.stopPropagation()
              handleListKeydown(e, true)
            }}
          />
        </div>
      {/if}

      <div
        bind:this={listboxNode}
        id={listboxId}
        role="listbox"
        tabindex="-1"
        aria-activedescendant={activeIndex >= 0
          ? `${selectId}-opt-${activeIndex}`
          : undefined}
        onkeydown={(e) => handleListKeydown(e, false)}
        style="display: flex; flex-direction: column; flex: 1; min-height: 0; outline: none;"
      >
        <ScrollView class="options-scroll-container">
          {#each filteredOptions as opt, idx (opt.value)}
            <button
              id="{selectId}-opt-{idx}"
              data-option-index={idx}
              role="option"
              aria-selected={opt.value === value}
              class="option-item"
              class:selected={opt.value === value || idx === activeIndex}
              onclick={(e) => select(opt, e)}
              onmouseenter={() => (activeIndex = idx)}
              onpointerdown={stopPropagation}
              tabindex="-1"
              type="button"
            >
              {#if opt.flag}
                <FlagIcon code={opt.flag} size={14} />
              {/if}
              <span class="option-label">{opt.label}</span>
              {#if opt.isDefault || (defaultValue !== undefined && opt.value === defaultValue)}
                <span class="option-default-tag">
                  {$tStore('common.default')}
                </span>
              {/if}
            </button>
          {:else}
            <div class="no-options">{$tStore('common.no_results')}</div>
          {/each}
        </ScrollView>
      </div>
    </div>
  {/if}
</div>

<style src="./styles/CustomSelect.css"></style>
