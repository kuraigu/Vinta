<script lang="ts">
  import { homeWidgetsVisibilityStore } from '../../store'
  import Calendar from '../../components/Calendar.svelte'
  import DeviceStatusWidget from '../../components/DeviceStatusWidget.svelte'
  import Weather from '../../components/Weather.svelte'

  interface Props {
    allMinimalWidgetsDisabled: boolean
    hasMinimalStatusSlot: boolean
  }

  let { allMinimalWidgetsDisabled, hasMinimalStatusSlot }: Props = $props()
</script>

<div class="minimal-view">
  {#if allMinimalWidgetsDisabled}
    <div class="minimal-slot minimal-empty-brand">
      <span class="minimal-empty-dot" aria-hidden="true"></span>
      <span>Vinta</span>
    </div>
  {:else}
    {#if hasMinimalStatusSlot}
      <div class="minimal-slot">
        <DeviceStatusWidget />
      </div>
    {/if}
    {#if $homeWidgetsVisibilityStore.weather}
      <div class="minimal-slot">
        <Weather expanded={false} />
      </div>
    {/if}
    {#if $homeWidgetsVisibilityStore.calendar}
      <div class="minimal-slot">
        <Calendar expanded={false} />
      </div>
    {/if}
  {/if}
</div>

<style src="../styles/home/HomeMinimalView.css"></style>
