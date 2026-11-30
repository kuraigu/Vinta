<script lang="ts">
  import CustomContextMenu, {
    type ContextMenuItem
  } from '../CustomContextMenu.svelte'

  interface Props {
    open: boolean
    x: number
    y: number
    items: ContextMenuItem[]
    onClose: () => void
  }

  let { open, x, y, items, onClose }: Props = $props()
</script>

{#if open}
  <CustomContextMenu {x} {y} {items} onclose={onClose} />
{/if}
