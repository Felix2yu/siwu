<script lang="ts">
  import { cn } from './ui'

  let {
    label,
    checked,
    onchange,
    disabled,
    title,
  }: {
    label: string
    checked: boolean
    onchange: (next: boolean) => void
    disabled?: boolean
    title?: string
  } = $props()
</script>

<button
  type="button"
  role="switch"
  aria-checked={checked}
  {disabled}
  {title}
  onclick={() => onchange(!checked)}
  class={cn(
    'inline-flex items-center gap-2 text-[12px] transition-opacity disabled:opacity-40',
    checked ? 'text-ink' : 'text-muted',
  )}
>
  <span
    aria-hidden="true"
    class={cn(
      'relative inline-flex h-4 w-7 shrink-0 items-center rounded-full border transition-colors',
      checked ? 'border-accent/70 bg-accent/80' : 'border-line bg-panel-2',
    )}
  >
    <span
      class={cn(
        'absolute size-3 rounded-full bg-panel shadow-sm transition-all',
        checked ? 'left-3.5' : 'left-0.5',
      )}
    ></span>
  </span>
  {label}
</button>
