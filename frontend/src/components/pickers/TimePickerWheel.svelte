<script lang="ts">
  import ScrollView from '../ScrollView.svelte'

  interface Props {
    is24H: boolean
    hoursList: number[]
    minutesList: number[]
    selectedHour: number
    selectedMinute: number
    selectedAmPm: 'AM' | 'PM'
    bindActiveHour: (node: HTMLElement, active: boolean) => any
    bindActiveMin: (node: HTMLElement, active: boolean) => any
    onSelectHour: (h: number) => void
    onSelectMinute: (m: number) => void
    onSelectAmPm: (period: 'AM' | 'PM') => void
  }

  let {
    is24H,
    hoursList,
    minutesList,
    selectedHour,
    selectedMinute,
    selectedAmPm,
    bindActiveHour,
    bindActiveMin,
    onSelectHour,
    onSelectMinute,
    onSelectAmPm
  }: Props = $props()
</script>

<div class="time-columns-row" class:has-ampm={!is24H}>
  <div class="time-col">
    <span class="col-title">Hour</span>
    <ScrollView class="col-scroll" enableSwipe={false}>
      <div class="col-items-list">
        {#each hoursList as h (h)}
          {@const isActive = selectedHour === h}
          <button
            type="button"
            class="col-item-btn"
            class:active={isActive}
            use:bindActiveHour={isActive}
            onclick={() => onSelectHour(h)}
          >
            {String(h).padStart(2, '0')}
          </button>
        {/each}
      </div>
    </ScrollView>
  </div>

  <div class="time-col">
    <span class="col-title">Min</span>
    <ScrollView class="col-scroll" enableSwipe={false}>
      <div class="col-items-list">
        {#each minutesList as m (m)}
          {@const isActive = selectedMinute === m}
          <button
            type="button"
            class="col-item-btn"
            class:active={isActive}
            use:bindActiveMin={isActive}
            onclick={() => onSelectMinute(m)}
          >
            {String(m).padStart(2, '0')}
          </button>
        {/each}
      </div>
    </ScrollView>
  </div>

  {#if !is24H}
    <div class="time-col ampm-col">
      <span class="col-title">Period</span>
      <div class="ampm-col-list">
        <button
          type="button"
          class="col-item-btn ampm-btn-item"
          class:active={selectedAmPm === 'AM'}
          onclick={() => onSelectAmPm('AM')}
        >
          AM
        </button>
        <button
          type="button"
          class="col-item-btn ampm-btn-item"
          class:active={selectedAmPm === 'PM'}
          onclick={() => onSelectAmPm('PM')}
        >
          PM
        </button>
      </div>
    </div>
  {/if}
</div>

<style>
  .time-columns-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
  }

  .time-columns-row.has-ampm {
    grid-template-columns: 1fr 1fr 0.85fr;
  }

  .time-col {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .col-title {
    font-size: 9px;
    font-weight: 700;
    color: var(--vinta-text-muted, #71717a);
    text-transform: uppercase;
    text-align: center;
  }

  :global(.col-scroll) {
    max-height: 110px;
    height: 110px;
    width: 100%;
  }

  .col-items-list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding-right: 2px;
  }

  .ampm-col-list {
    display: flex;
    flex-direction: column;
    gap: 3px;
    padding-top: 2px;
  }

  .col-item-btn {
    border: none;
    background: transparent;
    border-radius: 6px;
    padding: 3px 0;
    text-align: center;
    font-size: 11px;
    font-weight: 500;
    color: var(--vinta-text-primary, #e4e4e7);
    cursor: pointer;
    transition:
      transform 0.12s ease,
      opacity 0.12s ease;
  }

  .col-item-btn:hover {
    background: rgba(255, 255, 255, 0.09);
    color: #ffffff;
  }

  .col-item-btn.active {
    background: rgba(56, 189, 248, 0.2);
    color: var(--vinta-primary, #38bdf8);
    font-weight: 700;
  }

  .ampm-btn-item {
    padding: 6px 0;
  }
</style>
