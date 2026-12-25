<!--
  @component Keycaps
  @description Renders a keyboard shortcut string (e.g. "Ctrl+F", "Alt+Shift+P")
  as styled tactile keycap pills using theme tokens.
-->
<script lang="ts">
  interface Props {
    shortcut: string
    class?: string
  }

  let { shortcut, class: className = '' }: Props = $props()

  let label = $derived(
    shortcut
      .split('+')
      .map((part) => part.trim())
      .filter(Boolean)
      .join(' + ')
  )
</script>

{#if label}
  <span class="vinta-keycaps {className}" aria-hidden="true">
    <kbd class="vinta-kbd">{label}</kbd>
  </span>
{/if}

<style src="./styles/Keycaps.css"></style>
