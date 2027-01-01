<script lang="ts">
  import type { Snippet } from 'svelte'
  import { cn } from './ui'

  let {
    children,
    tone = 'neutral',
  }: {
    children?: Snippet
    tone?: 'neutral' | 'accent' | 'warn' | 'danger'
  } = $props()

  const tones = {
    neutral: 'border-line text-muted',
    accent: 'border-accent/40 bg-accent/10 text-accent',
    warn: 'border-warn/40 bg-warn/10 text-warn',
    danger: 'border-danger/40 bg-danger/10 text-danger',
  }
</script>

<span
  class={cn(
    // 徽标不换行也不压缩：告警一多时 flex 会把每个徽标挤成一条竖排长缝
    'inline-flex shrink-0 items-center rounded border px-1.5 py-0.5 text-[11px] leading-none whitespace-nowrap',
    tones[tone],
  )}
>
  {@render children?.()}
</span>
