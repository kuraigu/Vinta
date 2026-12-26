<script lang="ts">
  import { tStore } from '../../store'

  interface Props {
    viewMode: 'calendar' | 'months' | 'decade'
    viewYear: number
    viewMonth: number
    selectedValue: string
    weekDays: string[]
    monthShort: string[]
    blanks: unknown[]
    days: number[]
    decadeYears: number[]
    jumpYearInput: string
    onSelectDay: (day: number) => void
    onSelectMonth: (monthIndex: number) => void
    onSelectYear: (year: number) => void
    onJumpYearSubmit: (e: Event) => void
  }

  let {
    viewMode,
    viewYear,
    viewMonth,
    selectedValue,
    weekDays,
    monthShort,
    blanks,
    days,
    decadeYears,
    jumpYearInput = $bindable(''),
    onSelectDay,
    onSelectMonth,
    onSelectYear,
    onJumpYearSubmit
  }: Props = $props()
</script>

{#if viewMode === 'calendar'}
  <div class="popover-weekdays">
    {#each weekDays as wd (wd)}
      <span class="popover-weekday">{wd}</span>
    {/each}
  </div>

  <div class="popover-days-grid">
    {#each blanks as _, idx (idx)}
      <div class="popover-day-cell blank" aria-hidden="true"></div>
    {/each}

    {#each days as day (day)}
      {@const today = new Date()}
      {@const isToday =
        viewYear === today.getFullYear() &&
        viewMonth === today.getMonth() &&
        day === today.getDate()}
      {@const dateStr = `${viewYear}-${String(viewMonth + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`}
      {@const isSelected = selectedValue === dateStr}

      <button
        type="button"
        class="popover-day-cell"
        class:today={isToday}
        class:selected={isSelected}
        onclick={() => onSelectDay(day)}
      >
        <span>{day}</span>
      </button>
    {/each}
  </div>
{:else if viewMode === 'months'}
  <div class="months-selector-grid">
    {#each monthShort as mName, idx (mName)}
      <button
        type="button"
        class="month-item-btn"
        class:active={viewMonth === idx}
        onclick={() => onSelectMonth(idx)}
      >
        {mName}
      </button>
    {/each}
  </div>
{:else if viewMode === 'decade'}
  <form class="decade-jump-form" onsubmit={onJumpYearSubmit}>
    <input
      type="number"
      class="decade-jump-input"
      placeholder={$tStore('calendar.go_to_year')}
      min="1900"
      max="2100"
      bind:value={jumpYearInput}
    />
    <button type="submit" class="decade-jump-btn">
      {$tStore('calendar.go')}
    </button>
  </form>

  <div class="decade-selector-grid">
    {#each decadeYears as yr (yr)}
      {@const isSelected = viewYear === yr}
      {@const startYear = Math.floor(viewYear / 10) * 10}
      {@const isOuter = yr < startYear || yr > startYear + 9}
      <button
        type="button"
        class="decade-item-btn"
        class:active={isSelected}
        class:outer={isOuter}
        onclick={() => onSelectYear(yr)}
      >
        {yr}
      </button>
    {/each}
  </div>
{/if}

<style>
  .popover-weekdays {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    text-align: center;
    gap: 2px;
  }

  .popover-weekday {
    font-size: 9px;
    font-weight: 700;
    color: var(--vinta-text-muted, #71717a);
    text-transform: uppercase;
  }

  .popover-days-grid {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: 2px;
  }

  .popover-day-cell {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 30px;
    border-radius: 6px;
    background: transparent;
    border: none;
    color: var(--vinta-text-primary);
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    transition:
      transform 0.12s ease,
      opacity 0.12s ease;
    padding: 0;
  }

  .popover-day-cell:hover:not(.blank) {
    background: var(--vinta-contrast-hover);
    color: var(--vinta-text-primary);
  }

  .popover-day-cell.today {
    color: var(--vinta-accent-primary);
    font-weight: 700;
  }

  .popover-day-cell.selected {
    background: var(--vinta-accent-primary) !important;
    color: var(--vinta-text-on-accent) !important;
    font-weight: 700;
  }

  .popover-day-cell.blank {
    cursor: default;
    pointer-events: none;
  }

  .months-selector-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 5px;
    padding: 4px 0;
  }

  .month-item-btn {
    padding: 10px 0;
    border-radius: 7px;
    background: var(--vinta-contrast-bg);
    border: 1px solid var(--vinta-border);
    color: var(--vinta-text-primary);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition:
      transform 0.15s ease,
      opacity 0.15s ease;
  }

  .month-item-btn:hover {
    background: var(--vinta-contrast-hover);
    color: var(--vinta-text-primary);
  }

  .month-item-btn.active {
    background: var(--vinta-accent-muted);
    border-color: var(--vinta-border-accent);
    color: var(--vinta-accent-primary);
  }

  .decade-jump-form {
    display: flex;
    align-items: center;
    gap: 5px;
    background: var(--vinta-contrast-bg);
    border: 1px solid var(--vinta-border);
    border-radius: 7px;
    padding: 2px 6px;
  }

  .decade-jump-input {
    flex: 1;
    min-width: 0;
    background: transparent;
    border: none;
    outline: none;
    color: var(--vinta-text-primary);
    font-size: 11px;
    font-weight: 600;
    font-family: inherit;
    padding: 2px 0;
  }

  .decade-jump-input::placeholder {
    color: var(--vinta-text-muted);
  }

  .decade-jump-btn {
    padding: 2px 7px;
    border-radius: 5px;
    background: var(--vinta-accent-muted);
    border: 1px solid var(--vinta-border-accent);
    color: var(--vinta-accent-primary);
    font-size: 10px;
    font-weight: 700;
    cursor: pointer;
    transition:
      transform 0.15s ease,
      opacity 0.15s ease;
  }

  .decade-jump-btn:hover {
    background: color-mix(in srgb, var(--vinta-accent-primary) 26%, transparent);
  }

  .decade-selector-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 4px;
    padding: 4px 0;
  }

  .decade-item-btn {
    padding: 7px 0;
    border-radius: 6px;
    background: var(--vinta-contrast-bg);
    border: 1px solid var(--vinta-border);
    color: var(--vinta-text-primary);
    font-size: 11px;
    font-weight: 600;
    cursor: pointer;
    transition:
      transform 0.15s ease,
      opacity 0.15s ease;
  }

  .decade-item-btn:hover {
    background: var(--vinta-contrast-hover);
    color: var(--vinta-text-primary);
  }

  .decade-item-btn.outer {
    color: var(--vinta-text-muted);
    opacity: 0.6;
  }

  .decade-item-btn.active {
    background: var(--vinta-accent-muted);
    border-color: var(--vinta-border-accent);
    color: var(--vinta-primary, #38bdf8);
    font-weight: 700;
  }
</style>
