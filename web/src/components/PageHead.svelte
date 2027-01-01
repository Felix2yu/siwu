<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    title,
    desc,
    actions,
  }: {
    title: string
    desc?: string
    actions?: Snippet
  } = $props()
</script>

<header class="flex items-end justify-between gap-4 border-b border-line-soft px-5 py-3">
  <div>
    <h1 class="text-[15px] font-medium">{title}</h1>
    {#if desc}<p class="mt-0.5 text-[11px] text-faint">{desc}</p>{/if}
  </div>
  <div class="flex items-center gap-2">
    {#if actions}{@render actions()}{/if}
  </div>
</header>
