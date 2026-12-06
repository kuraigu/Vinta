<script lang="ts">
  import { Trash2 } from 'lucide-svelte'
  import { tStore } from '../../store'
  import type { CalendarEvent } from '../../stores/calendarStore'
  import EditorModal from '../EditorModal.svelte'
  import ScrollView from '../ScrollView.svelte'
  import CustomDatePicker from '../CustomDatePicker.svelte'
  import CustomTimePicker from '../CustomTimePicker.svelte'

  interface Props {
    isOpen: boolean
    modalMode: 'create' | 'edit'
    formTitle: string
    formDate: string
    formIsAllDay: boolean
    formStartTime: string
    formEndTime: string
    formColor: CalendarEvent['color']
    formLocation: string
    formDescription: string
    onSave: () => void
    onDelete: () => void
  }

  let {
    isOpen = $bindable(false),
    modalMode,
    formTitle = $bindable(''),
    formDate = $bindable(''),
    formIsAllDay,
    formStartTime = $bindable(''),
    formEndTime = $bindable(''),
    formColor = $bindable('indigo'),
    formLocation = $bindable(''),
    formDescription = $bindable(''),
    onSave,
    onDelete
  }: Props = $props()
</script>

<EditorModal
  {isOpen}
  title={modalMode === 'edit'
    ? $tStore('calendar.edit_event')
    : $tStore('calendar.new_event')}
  onClose={() => (isOpen = false)}
>
  <ScrollView class="modal-form-scroll">
    <div class="modal-form">
      <div class="form-group">
        <div class="form-label-row">
          <label class="form-label" for="cal-event-title">
            {$tStore('calendar.field_title')}
          </label>
          <span class="char-count">{formTitle.length}/60</span>
        </div>
        <input
          id="cal-event-title"
          class="form-input"
          type="text"
          maxlength="60"
          bind:value={formTitle}
        />
      </div>

      <div class="form-group">
        <span class="form-label">{$tStore('calendar.field_date')}</span>
        <CustomDatePicker
          bind:value={formDate}
          ariaLabel={$tStore('calendar.field_date')}
        />
      </div>

      {#if !formIsAllDay}
        <div class="form-row time-pickers-row">
          <div class="form-group time-field">
            <span class="form-label">
              {$tStore('calendar.field_start_time')}
            </span>
            <CustomTimePicker
              bind:value={formStartTime}
              ariaLabel={$tStore('calendar.field_start_time')}
              align="left"
            />
          </div>
          <div class="form-group time-field">
            <span class="form-label">{$tStore('calendar.field_end_time')}</span>
            <CustomTimePicker
              bind:value={formEndTime}
              ariaLabel={$tStore('calendar.field_end_time')}
              align="right"
            />
          </div>
        </div>
      {/if}

      <div class="form-group">
        <span class="form-label">{$tStore('calendar.field_color')}</span>
        <div class="color-pills-row">
          {#each ['indigo', 'emerald', 'amber', 'purple', 'rose', 'sky'] as color (color)}
            <button
              class="color-pill-btn {color}"
              class:active={formColor === color}
              onclick={() => (formColor = color as CalendarEvent['color'])}
              type="button"
              aria-label="{color} category"
            ></button>
          {/each}
        </div>
      </div>

      <div class="form-group">
        <div class="form-label-row">
          <label class="form-label" for="cal-event-loc">
            Location (Optional)
          </label>
          <span class="char-count">{formLocation.length}/80</span>
        </div>
        <input
          id="cal-event-loc"
          class="form-input"
          type="text"
          placeholder="Room, office, or meeting link"
          maxlength="80"
          bind:value={formLocation}
        />
      </div>

      <div class="form-group">
        <div class="form-label-row">
          <label class="form-label" for="cal-event-desc">
            Description (Optional)
          </label>
          <span class="char-count">{formDescription.length}/200</span>
        </div>
        <textarea
          id="cal-event-desc"
          class="form-input form-textarea"
          placeholder="Additional notes"
          maxlength="200"
          rows="2"
          bind:value={formDescription}></textarea>
      </div>
    </div>
  </ScrollView>

  {#snippet footer()}
    {#if modalMode === 'edit'}
      <button
        type="button"
        class="modal-btn-delete"
        onclick={onDelete}
        aria-label={$tStore('calendar.delete_event')}
      >
        <Trash2 size={14} />
        <span>{$tStore('calendar.delete')}</span>
      </button>
    {:else}
      <div></div>
    {/if}

    <div class="modal-footer-right">
      <button
        type="button"
        class="modal-btn-cancel"
        onclick={() => (isOpen = false)}
      >
        {$tStore('calendar.cancel')}
      </button>
      <button
        type="button"
        class="modal-btn-submit"
        onclick={onSave}
        disabled={!formTitle.trim()}
      >
        {modalMode === 'edit'
          ? $tStore('calendar.save_changes')
          : $tStore('calendar.create_event')}
      </button>
    </div>
  {/snippet}
</EditorModal>

<style src="../styles/calendar/CalendarEventModal.css"></style>
