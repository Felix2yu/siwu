<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    title,
    desc,
    right,
  }: {
    title: string
    desc?: string
    right?: Snippet
  } = $props()
</script>

<header class="flex items-start justify-between gap-3 border-b border-line-soft px-3 py-2">
  <div class="min-w-0">
    <h2 class="text-[13px] font-medium">{title}</h2>
    {#if desc}<p class="mt-0.5 text-[11px] text-faint">{desc}</p>{/if}
  </div>
  {#if right}{@render right()}{/if}
</header>
