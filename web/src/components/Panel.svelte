<script lang="ts">
  import type { Snippet } from 'svelte'
  import { cn } from './ui'

  let {
    children,
    class: className = '',
  }: {
    children?: Snippet
    class?: string
  } = $props()
</script>

<section class={cn('rounded-lg border border-line-soft bg-panel', className)}>
  {@render children?.()}
</section>
