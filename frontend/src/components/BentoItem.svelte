<!--
  @component BentoItem
  @description Compact item tile used inside bento cards for list entries, action rows,
  or detail toggles.
-->
<script lang="ts">
  interface Props {
    children?: import('svelte').Snippet
  }

  let { children }: Props = $props()
</script>

<div class="bento-item">
  {@render children?.()}
</div>

<style>
  .bento-item {
    display: flex;
    align-items: stretch;
    justify-content: stretch;
    width: 100%;
    height: 100%;
    box-sizing: border-box;

    background: var(--vinta-surface-card);
    border-radius: var(--vinta-radius-card);
    border: 1px solid var(--vinta-border);
    box-sizing: border-box;
    box-shadow: var(--vinta-island-shadow);
    position: relative;
    overflow: hidden;
    transition: transform var(--vinta-duration-normal) var(--vinta-ease-out);
  }

  .bento-item:hover {
    transform: translateY(-1px);
    border-color: var(--vinta-border-accent);
    box-shadow: var(--vinta-island-hover-shadow);
  }

  /* Svelte scopes CSS, but we can target the direct child to ensure it fills the item */
  .bento-item > :global(*) {
    flex: 1;
    min-width: 0;
    min-height: 0;
  }
</style>
