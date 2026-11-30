<!--
  @component UndoToast
  @description Compact, non-blocking undo pill rendered inside the expanded island after destructive actions.
-->
<script lang="ts">
  import { fly } from 'svelte/transition'
  import { cubicOut } from 'svelte/easing'
  import { RotateCcw, X } from 'lucide-svelte'
  import {
    undoToastStore,
    triggerUndoToast,
    dismissUndoToast
  } from '../stores/undoToastStore'
  import { animScaleStore, tStore } from '../store'
</script>

{#if $undoToastStore}
  <div
    class="undo-toast"
    role="status"
    aria-live="polite"
    transition:fly={{
      y: 12,
      duration: Math.round(180 * $animScaleStore),
      easing: cubicOut
    }}
  >
    <span class="undo-toast-msg">{$undoToastStore.message}</span>
    <button
      type="button"
      class="undo-toast-action"
      onclick={() => void triggerUndoToast()}
    >
      <RotateCcw size={12} />
      <span>{$tStore('common.undo')}</span>
    </button>
    <button
      type="button"
      class="undo-toast-close"
      aria-label={$tStore('common.close')}
      onclick={dismissUndoToast}
    >
      <X size={12} />
    </button>
  </div>
{/if}

<style src="./styles/UndoToast.css"></style>
