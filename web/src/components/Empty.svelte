<script lang="ts">
  import type { Snippet } from 'svelte'

  let { children }: { children?: Snippet } = $props()
</script>

<div class="px-3 py-8 text-center text-[12px] text-faint">{@render children?.()}</div>
