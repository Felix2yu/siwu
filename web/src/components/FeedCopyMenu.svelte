<script lang="ts">
  import { Copy } from '@lucide/svelte'
  import Button from './Button.svelte'
  import type { SourceView } from '../types'

  const FEED_FORMATS = [
    { label: 'RSS', suffix: '.xml', field: 'feed_rss' },
    { label: 'Atom', suffix: '.atom', field: 'feed_atom' },
    { label: 'JSON Feed', suffix: '.json', field: 'feed_json' },
  ] as const

  let {
    source,
    onCopied,
  }: {
    source: SourceView
    onCopied: (message: string) => void
  } = $props()

  let open = $state(false)
  let openUp = $state(false)
  let box: HTMLDivElement | undefined = $state()

  $effect(() => {
    if (!open) return
    const onPointerDown = (e: PointerEvent) => {
      if (box && !box.contains(e.target as Node)) open = false
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') open = false
    }
    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  })
</script>

<div bind:this={box} class="relative">
  <Button
    size="sm"
    variant="ghost"
    title="复制订阅地址"
    aria-haspopup="menu"
    aria-expanded={open}
    onclick={(e) => {
      // 表格底部行向下展开会被滚动容器裁掉，空间不够就朝上弹
      const rect = e.currentTarget.getBoundingClientRect()
      openUp = window.innerHeight - rect.bottom < 140
      open = !open
    }}
  >
    <Copy size={12} />
  </Button>
  {#if open}
    <div
      role="menu"
      class="absolute right-0 z-20 min-w-[148px] rounded border border-line bg-panel-2 py-1 shadow-lg {openUp
        ? 'bottom-full mb-1'
        : 'top-full mt-1'}"
    >
      {#each FEED_FORMATS as f (f.field)}
        <button
          type="button"
          role="menuitem"
          class="flex w-full items-center justify-between gap-3 px-2.5 py-1.5 text-left text-[12px] text-muted hover:bg-panel hover:text-ink"
          onclick={() => {
            const url = source[f.field]
            void navigator.clipboard?.writeText(url)
            onCopied(`已复制 ${f.label}：${url}`)
            open = false
          }}
        >
          <span>{f.label}</span>
          <span class="font-mono text-[10px] text-faint">{f.suffix}</span>
        </button>
      {/each}
    </div>
  {/if}
</div>
