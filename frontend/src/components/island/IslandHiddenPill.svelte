<!--
  @component IslandHiddenPill
  @description Renders the compact hidden-state island indicator (clock + micro chevron, or 45-degree downward chevron).
-->
<script lang="ts">
  import { fade } from 'svelte/transition'
  import Clock from '../Clock.svelte'
  import { animScaleStore, autoHideDisplayStore } from '../../store'

  interface Props {
    wasExpandedBeforeHide?: boolean
    isHiddenNudging?: boolean
  }

  let { wasExpandedBeforeHide = false, isHiddenNudging = false }: Props =
    $props()
</script>

{#if $autoHideDisplayStore === 'clock'}
  <div
    class="hidden-widget-pill"
    transition:fade={{
      duration: Math.round(140 * $animScaleStore),
      delay: wasExpandedBeforeHide ? Math.round(180 * $animScaleStore) : 0
    }}
  >
    <Clock expanded={false} />
    <!-- vinta-ignore icon-size -->
    <svg
      class="hidden-arrow-mini"
      class:is-nudging={isHiddenNudging}
      class:anim-disabled={$animScaleStore <= 0}
      width="10"
      height="6"
      viewBox="0 0 10 6"
      fill="none"
      shape-rendering="geometricPrecision"
      aria-hidden="true"
    >
      <path
        d="M2 1.75L5 4.5L8 1.75"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </div>
{:else}
  <div
    class="hidden-arrow-wrap"
    aria-hidden="true"
    transition:fade={{
      duration: Math.round(140 * $animScaleStore),
      delay: wasExpandedBeforeHide ? Math.round(180 * $animScaleStore) : 0
    }}
  >
    <!-- vinta-ignore icon-size -->
    <svg
      class="hidden-arrow"
      class:is-nudging={isHiddenNudging}
      class:anim-disabled={$animScaleStore <= 0}
      width="14"
      height="8"
      viewBox="0 0 14 8"
      fill="none"
      shape-rendering="geometricPrecision"
    >
      <path
        d="M2.5 2L7 6L11.5 2"
        stroke="currentColor"
        stroke-width="1.9"
        stroke-linecap="round"
        stroke-linejoin="round"
      />
    </svg>
  </div>
{/if}

<style src="../styles/island/IslandHiddenPill.css"></style>
