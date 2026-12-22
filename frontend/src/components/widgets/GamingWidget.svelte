<!--
  @component GamingWidget
  @description Modular Home gaming widget with `data-vinta-widget="gaming"` scoping.
-->
<script lang="ts">
  import WidgetFrame from './WidgetFrame.svelte'
  import GamingGlance from '../GamingGlance.svelte'
  import type { WidgetSizePreset } from '../../stores/settings'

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
</script>

<WidgetFrame
  id="gaming"
  {size}
  {showMenuButton}
  {onreorder}
  {oncontextmenu}
>
  <GamingGlance expanded={active} />
</WidgetFrame>
