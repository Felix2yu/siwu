<script lang="ts">
  import type { ArticlePreview } from '../types'
  import Badge from './Badge.svelte'

  let {
    view,
    error,
    picked,
    busy,
  }: {
    view: ArticlePreview | null
    error: string
    picked: string
    busy: string
  } = $props()
</script>

<div class="flex items-center justify-between gap-2 border-b border-line-soft px-4 py-1.5">
  <p class="text-[11px] tracking-wide text-muted uppercase">正文预览</p>
  <div class="flex min-w-0 items-center gap-2">
    {#if view?.method}
      <Badge tone="accent">
        {view.method === 'selector' ? '选择器命中' : 'readability 兜底'}
      </Badge>
    {/if}
    {#if picked}
      <span class="truncate font-mono text-[10px] text-faint" title={picked}>{picked}</span>
    {/if}
  </div>
</div>
<div class="px-4 py-2">
  {#if error}
    <p class="text-[12px] text-danger">{error}</p>
  {:else if view}
    {#if view.title}
      <p class="text-[13px] font-medium">{view.title}</p>
    {/if}
    {#if view.date}
      <p class="mb-2 font-mono text-[11px] text-faint">{view.date}</p>
    {/if}
    <!-- eslint-disable svelte/no-at-html-tags -- 正文已在 article.Extract 里用 bluemonday 净化 -->
    <div class="article-preview mt-1">
      {@html view.content_html}
    </div>
    <!-- eslint-enable svelte/no-at-html-tags -->
  {:else}
    <p class="text-[12px] text-faint">
      {busy === 'article' ? '正在识别正文…' : '在右侧详情页点选正文容器，或点上方「重新识别正文」'}
    </p>
  {/if}
</div>
