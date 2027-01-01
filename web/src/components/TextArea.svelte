<script lang="ts">
  import { cn } from './ui'

  let {
    value = '',
    oninput,
    class: className = '',
    rows,
    ...rest
  }: {
    value?: string
    oninput?: (value: string) => void
    class?: string
    rows?: number
    placeholder?: string
    title?: string
    disabled?: boolean
    'aria-label'?: string
  } = $props()
</script>

<textarea
  {rows}
  value={value ?? ''}
  class={cn(
    'w-full rounded border border-line bg-panel px-2 py-1.5 font-mono text-[12px] outline-none',
    'placeholder:text-faint focus:border-accent/70 focus:ring-1 focus:ring-accent/25',
    className,
  )}
  oninput={(e) => oninput?.(e.currentTarget.value)}
  {...rest}></textarea>
