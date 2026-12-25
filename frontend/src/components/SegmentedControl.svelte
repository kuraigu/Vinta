<script lang="ts">
  import { onMount, tick } from 'svelte'

  /**
   * Reusable segmented pill selector primitive with sliding active indicator.
   */
  export interface SegmentOption {
    value: string
    label: string
    disabled?: boolean
  }

  interface Props {
    options: SegmentOption[]
    value?: string
    size?: 'sm' | 'md'
    fullWidth?: boolean
    onchange?: (value: string) => void
    class?: string
  }

  let {
    options = [],
    value = $bindable(''),
    size = 'md',
    fullWidth = false,
    onchange,
    class: className = ''
  }: Props = $props()

  let containerEl = $state<HTMLDivElement | null>(null)
  let indicatorX = $state(0)
  let indicatorW = $state(0)
  let indicatorVisible = $state(false)

  function updateIndicator() {
    if (!containerEl) return
    const activeBtn = containerEl.querySelector<HTMLButtonElement>(
      '.vinta-segment-btn.active'
    )
    if (!activeBtn) {
      indicatorVisible = false
      return
    }
    indicatorX = activeBtn.offsetLeft
    indicatorW = activeBtn.offsetWidth
    indicatorVisible = indicatorW > 0
  }

  $effect(function syncSegmentIndicator() {
    void value
    void options.length
    void tick().then(updateIndicator)
  })

  onMount(() => {
    updateIndicator()
    if (!containerEl || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(() => updateIndicator())
    observer.observe(containerEl)
    return () => observer.disconnect()
  })

  function selectOption(optValue: string) {
    if (value === optValue) return
    value = optValue
    onchange?.(optValue)
  }
</script>

<div
  bind:this={containerEl}
  class="vinta-segmented-control size-{size} {className}"
  class:full-width={fullWidth}
  role="radiogroup"
>
  <span
    class="vinta-segment-indicator"
    class:visible={indicatorVisible}
    style="transform: translateX({indicatorX}px) scaleX({indicatorW});"
    aria-hidden="true"
  ></span>
  {#each options as option (option.value)}
    <button
      type="button"
      role="radio"
      aria-checked={value === option.value}
      disabled={option.disabled}
      class="vinta-segment-btn"
      class:active={value === option.value}
      onclick={() => selectOption(option.value)}
    >
      <span class="vinta-segment-label">{option.label}</span>
    </button>
  {/each}
</div>

<style src="./styles/SegmentedControl.css"></style>
