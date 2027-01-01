<script lang="ts">
  import type { Snippet } from 'svelte'
  import { cn } from './ui'

  let {
    label,
    hint,
    children,
    class: className = '',
  }: {
    label: string
    hint?: string
    children?: Snippet
    class?: string
  } = $props()
</script>

<label class={cn('flex flex-col gap-1', className)}>
  <span class="text-[11px] tracking-wide text-muted uppercase">{label}</span>
  {@render children?.()}
  {#if hint}<span class="text-[11px] text-faint">{hint}</span>{/if}
</label>
