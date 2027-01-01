<script lang="ts">
  import type { Snippet } from 'svelte'
  import { cn } from './ui'

  let {
    value = '',
    onchange,
    children,
    class: className = '',
    ...rest
  }: {
    value?: string | number
    onchange?: (value: string) => void
    children?: Snippet
    class?: string
    title?: string
    disabled?: boolean
    'aria-label'?: string
  } = $props()
</script>

<select
  value={value ?? ''}
  class={cn(
    'h-8 w-full rounded border border-line bg-panel px-2 text-[13px] outline-none',
    'focus:border-accent/70 focus:ring-1 focus:ring-accent/25',
    className,
  )}
  onchange={(e) => onchange?.(e.currentTarget.value)}
  {...rest}
>
  {@render children?.()}
</select>
