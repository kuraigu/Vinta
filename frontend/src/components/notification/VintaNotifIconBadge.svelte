<script module lang="ts">
  export function isVintaSemanticIcon(
    icon: string | null | undefined
  ): icon is string {
    return typeof icon === 'string' && icon.startsWith('vinta-icon:')
  }
</script>

<script lang="ts">
  import {
    AlarmClock,
    Bell,
    Calendar,
    CheckCircle2,
    Cpu,
    Download,
    EyeOff,
    ListChecks,
    Megaphone,
    Monitor
  } from 'lucide-svelte'

  interface Props {
    icon: string
    size?: number
  }

  let { icon, size = 18 }: Props = $props()

  let kind = $derived(icon.slice('vinta-icon:'.length))
</script>

<span
  class="vinta-notif-semantic-icon"
  style="display: inline-flex; align-items: center; justify-content: center; width: 100%; height: 100%;"
  aria-hidden="true"
>
  {#if kind === 'update'}
    <Download {size} color="var(--vinta-text-secondary, currentColor)" />
  {:else if kind === 'updated'}
    <CheckCircle2
      {size}
      color="var(--vinta-success, var(--vinta-text-secondary, currentColor))"
    />
  {:else if kind === 'calendar'}
    <Calendar {size} color="var(--vinta-text-secondary, currentColor)" />
  {:else if kind === 'habit'}
    <ListChecks {size} color="var(--vinta-text-secondary, currentColor)" />
  {:else if kind === 'autohide'}
    <EyeOff {size} color="var(--vinta-text-secondary, currentColor)" />
  {:else if kind === 'display'}
    <Monitor {size} color="var(--vinta-text-secondary, currentColor)" />
  {:else if kind === 'timer'}
    <AlarmClock {size} color="var(--vinta-text-secondary, currentColor)" />
  {:else if kind === 'memory'}
    <Cpu {size} color="var(--vinta-text-secondary, currentColor)" />
  {:else if kind === 'announcement'}
    <Megaphone {size} color="var(--vinta-text-secondary, currentColor)" />
  {:else}
    <Bell {size} color="var(--vinta-text-secondary, currentColor)" />
  {/if}
</span>
