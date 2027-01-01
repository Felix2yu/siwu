<script lang="ts">
  import { Copy, Trash2 } from '@lucide/svelte'
  import { resolve } from '$app/paths'
  import { api } from '../api'
  import Button from './Button.svelte'
  import Empty from './Empty.svelte'
  import PageHead from './PageHead.svelte'
  import { fmtTime } from './ui'
  import { createQuery, invalidate } from '../lib/query.svelte'

  const PAGE_SIZE = 50

  let { sourceId }: { sourceId: number } = $props()

  let open = $state<number | null>(null)
  let offset = $state(0)

  // svelte-ignore state_referenced_locally —— 键与取数闭包只在挂载时定（换参数由 +page 的 {#key} 重建）
  const source = createQuery(`source|${sourceId}`, () => api.source(sourceId))
  // svelte-ignore state_referenced_locally
  const entries = createQuery(`entries|${sourceId}|${offset}`, () =>
    api.entries(sourceId, PAGE_SIZE, offset),
  )

  async function setOffset(next: number) {
    offset = Math.max(0, next)
    // 换页 = 换键：清空旧数据再取，对齐 react-query 的 queryKey 变化
    await entries.reload()
  }

  async function remove(entryId: number) {
    try {
      await api.deleteEntry(entryId)
      invalidate(`entries|${sourceId}`, `source|${sourceId}`)
    } catch {
      // 与原 react-query 一致：删除失败静默，刷新后自然反映真实状态
    }
  }
</script>

<div class="flex h-full flex-col">
  <PageHead
    title={`条目 · ${source.data?.name ?? ''}`}
    desc={`共 ${entries.data?.total ?? 0} 条；RSS 里按发布时间倒序输出`}
  >
    {#snippet actions()}
      <Button
        variant="ghost"
        onclick={() => {
          if (source.data) void navigator.clipboard?.writeText(source.data.feed_rss)
        }}
      >
        <Copy size={13} /> 复制订阅地址
      </Button>
      <a href={resolve('/sources/[id]', { id: String(sourceId) })}>
        <Button variant="ghost">编辑配置</Button>
      </a>
    {/snippet}
  </PageHead>
  <div class="flex-1 overflow-auto">
    {#if entries.isLoading}
      <Empty>加载中…</Empty>
    {:else if !entries.data?.items?.length}
      <Empty>还没有条目。回监控源点一次「运行」。</Empty>
    {:else}
      <table class="w-full border-collapse text-[12px]">
        <thead class="sticky top-0 bg-void text-[11px] text-faint">
          <tr class="border-b border-line-soft">
            <th class="px-5 py-2 text-left font-normal">标题</th>
            <th class="px-2 py-2 text-left font-normal">发布时间</th>
            <th class="px-2 py-2 text-left font-normal">分类</th>
            <th class="px-2 py-2 text-left font-normal">已通知</th>
            <th class="px-5 py-2 text-right font-normal">操作</th>
          </tr>
        </thead>
        <tbody>
          {#each entries.data.items as e (e.id)}
            <tr class="border-b border-line-soft/60 align-top hover:bg-panel/40">
              <td class="px-5 py-2">
                <button
                  type="button"
                  class="text-left hover:text-accent"
                  onclick={() => (open = open === e.id ? null : e.id)}
                >
                  {e.title || '（无标题）'}
                </button>
                {#if open === e.id}
                  <div class="mt-1 max-w-3xl space-y-1 text-[11px] text-muted">
                    <!-- eslint-disable svelte/no-navigation-without-resolve -- 条目原文是第三方站点链接，不是 Kit 路由 -->
                    <a
                      href={e.link}
                      target="_blank"
                      rel="noreferrer"
                      class="block truncate font-mono text-faint hover:text-accent"
                    >
                      {e.link}
                    </a>
                    <!-- eslint-enable svelte/no-navigation-without-resolve -->
                    <!-- eslint-disable svelte/no-at-html-tags -- 正文已在服务端用 bluemonday 净化 -->
                    <div
                      class="max-h-56 overflow-auto rounded border border-line-soft bg-panel p-2 text-[12px] leading-relaxed"
                    >
                      {@html e.content_html || e.summary || '（无正文）'}
                    </div>
                    <!-- eslint-enable svelte/no-at-html-tags -->
                  </div>
                {/if}
              </td>
              <td class="px-2 py-2 font-mono text-[11px] whitespace-nowrap text-muted">
                {fmtTime(e.published_at || e.first_seen_at)}
              </td>
              <td class="px-2 py-2 text-muted">{e.category || '—'}</td>
              <td class="px-2 py-2 font-mono text-[11px] whitespace-nowrap text-faint">
                {e.notified_at ? fmtTime(e.notified_at) : '—'}
              </td>
              <td class="px-5 py-2 text-right">
                <Button
                  size="sm"
                  variant="ghost"
                  class="text-danger"
                  onclick={() => void remove(e.id)}
                >
                  <Trash2 size={12} />
                </Button>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
  {#if (entries.data?.total ?? 0) > PAGE_SIZE}
    <div
      class="flex items-center justify-between border-t border-line-soft px-5 py-2 text-[11px] text-muted"
    >
      <span class="font-mono">
        {`${offset + 1}–${Math.min(offset + PAGE_SIZE, entries.data?.total ?? 0)} / ${entries.data?.total ?? 0}`}
      </span>
      <div class="flex gap-1">
        <Button
          size="sm"
          variant="ghost"
          disabled={offset === 0}
          onclick={() => void setOffset(offset - PAGE_SIZE)}
        >
          上一页
        </Button>
        <Button
          size="sm"
          variant="ghost"
          disabled={offset + PAGE_SIZE >= (entries.data?.total ?? 0)}
          onclick={() => void setOffset(offset + PAGE_SIZE)}
        >
          下一页
        </Button>
      </div>
    </div>
  {/if}
</div>
