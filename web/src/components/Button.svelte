<script lang="ts">
  import type { Snippet } from 'svelte'
  import { cn } from './ui'

  type Variant = 'default' | 'primary' | 'ghost' | 'danger'

  let {
    children,
    variant = 'default',
    size = 'md',
    class: className = '',
    type = 'button',
    ref = $bindable(null),
    ...rest
  }: {
    children?: Snippet
    variant?: Variant
    size?: 'sm' | 'md'
    class?: string
    type?: 'button' | 'submit' | 'reset'
    ref?: HTMLButtonElement | null
    disabled?: boolean
    title?: string
    onclick?: (event: MouseEvent & { currentTarget: EventTarget & HTMLButtonElement }) => void
    'aria-label'?: string
    'aria-haspopup'?: 'dialog' | 'menu' | 'grid' | 'listbox' | 'tree' | boolean | 'true' | 'false'
    'aria-expanded'?: boolean
  } = $props()

  const base =
    'inline-flex items-center gap-1.5 whitespace-nowrap rounded border transition-colors disabled:opacity-40 disabled:cursor-not-allowed'
  const sizes = $derived(size === 'sm' ? 'h-7 px-2 text-[12px]' : 'h-8 px-3')
  const variants: Record<Variant, string> = {
    default: 'border-line bg-panel-2 text-ink hover:border-muted hover:bg-line-soft',
    primary: 'border-accent/60 bg-accent/15 text-accent hover:bg-accent/25',
    ghost: 'border-transparent bg-transparent text-muted hover:bg-panel-2 hover:text-ink',
    danger: 'border-danger/50 bg-danger/10 text-danger hover:bg-danger/20',
  }
</script>

<button {type} class={cn(base, sizes, variants[variant], className)} bind:this={ref} {...rest}>
  {@render children?.()}
</button>
