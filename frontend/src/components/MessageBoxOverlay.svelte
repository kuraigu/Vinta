<!--
  @component MessageBoxOverlay
  @description Reusable centered modal dialog overlay for confirmations and actionable prompts.
-->
<script lang="ts">
  import type { ComponentType, Snippet } from 'svelte'
  import { X } from 'lucide-svelte'
  import { tStore } from '../store'

  interface Props {
    isOpen: boolean
    title: string
    message?: string
    confirmLabel?: string
    cancelLabel?: string
    confirmDisabled?: boolean
    dismissOnBackdropClick?: boolean
    variant?: 'default' | 'accent' | 'danger'
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    icon?: ComponentType<any>
    onConfirm: () => void
    onCancel: () => void
    children?: Snippet
  }

  let {
    isOpen,
    title,
    message = '',
    confirmLabel = '',
    cancelLabel = '',
    confirmDisabled = false,
    dismissOnBackdropClick = false,
    variant = 'accent',
    icon: Icon = undefined,
    onConfirm,
    onCancel,
    children = undefined
  }: Props = $props()

  function handleKeyDown(e: KeyboardEvent) {
    if (!isOpen) return
    if (e.key === 'Escape') {
      e.stopPropagation()
      onCancel()
    }
  }

  function portalToIsland(node: HTMLElement) {
    const target = node.closest('.island')
    if (target && node.parentElement !== target) {
      target.appendChild(node)
    }
    return {
      destroy() {
        node.remove()
      }
    }
  }
</script>

<svelte:window onkeydown={handleKeyDown} />

{#if isOpen}
  <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
  <div
    use:portalToIsland
    data-vinta="messagebox-overlay"
    class="messagebox-backdrop"
    role="dialog"
    aria-modal="true"
    aria-labelledby="messagebox-title"
    onclick={(e) => {
      if (dismissOnBackdropClick && e.target === e.currentTarget) {
        e.stopPropagation()
        onCancel()
      }
    }}
  >
    <div class="messagebox-card">
      <header class="messagebox-header">
        <div class="messagebox-title-row">
          {#if Icon}
            <span class="messagebox-icon variant-{variant}" aria-hidden="true">
              <Icon size={16} />
            </span>
          {/if}
          <h2 id="messagebox-title" class="messagebox-title">{title}</h2>
        </div>

        <button
          type="button"
          class="messagebox-close-btn"
          aria-label={$tStore('common.close')}
          onclick={(e) => {
            e.stopPropagation()
            onCancel()
          }}
        >
          <X size={14} />
        </button>
      </header>

      <div class="messagebox-body">
        {#if message}
          <p class="messagebox-message">{message}</p>
        {/if}
        {#if children}
          {@render children()}
        {/if}
      </div>

      <footer class="messagebox-actions">
        <button
          type="button"
          class="messagebox-btn secondary"
          onclick={onCancel}
        >
          {cancelLabel || $tStore('common.cancel')}
        </button>
        <button
          type="button"
          class="messagebox-btn primary variant-{variant}"
          disabled={confirmDisabled}
          onclick={onConfirm}
        >
          {confirmLabel || $tStore('common.confirm')}
        </button>
      </footer>
    </div>
  </div>
{/if}

<style src="./styles/MessageBoxOverlay.css"></style>
