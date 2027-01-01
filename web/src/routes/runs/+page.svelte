<script lang="ts">
  import { ChevronDown, ChevronRight } from '@lucide/svelte'
  import { api } from '../../api'
  import Badge from '../../components/Badge.svelte'
  import Empty from '../../components/Empty.svelte'
  import PageHead from '../../components/PageHead.svelte'
  import Select from '../../components/Select.svelte'
  import { cn, fmtTime } from '../../components/ui'
  import { createLive } from '../../lib/live.svelte'
  import { createQuery } from '../../lib/query.svelte'
  import type { RunRow } from '../../types'

  const tone = (status: string) => {
    switch (status) {
      case 'ok':
        return 'accent' as const
      case 'empty':
        return 'warn' as const
      case 'error':
        return 'danger' as const
      case 'running':
        return 'neutral' as const
      default:
        return 'neutral' as const
    }
  }

  const statusLabel: Record<string, string> = {
    ok: '正常',
    empty: '0 命中',
    error: '失败',
    running: '运行中',
    interrupted: '已中断',
  }

  const triggerLabel: Record<string, string> = {
    manual: '手动',
    test: '试跑',
    schedule: '定时',
  }

  let sourceId = $state(0)
  let open = $state<number | null>(null)
  const live = createLive()
  // 换源时 reload（对齐 react-query 换 queryKey：清空旧数据再取）
  const runs = createQuery('runs', () => api.runs(sourceId, 100))
  const sources = createQuery('sources', api.sources)

  const nameOf = (id: number) => sources.data?.find((s) => s.id === id)?.name ?? `#${id}`

  // 有错误或警告的行才有可展开的明细
  const hasDetail = (r: RunRow) => Boolean(r.error) || Boolean(r.warnings?.length)

  async function changeSource(value: string) {
    sourceId = Number(value)
    await runs.reload()
  }
</script>

<div class="flex h-full flex-col">
  <PageHead title="运行记录" desc="每次抓取的命中数、新增数与耗时；连续 0 命中说明选择器可能已失效">
    {#snippet actions()}
      <Select value={String(sourceId)} class="w-52" onchange={(v) => void changeSource(v)}>
        <option value="0">全部监控源</option>
        {#each sources.data ?? [] as s (s.id)}
          <option value={String(s.id)}>{s.name}</option>
        {/each}
      </Select>
    {/snippet}
  </PageHead>
  {#if live.running.size > 0}
    <div class="border-b border-line-soft bg-accent/8 px-5 py-1.5 text-[11px] text-accent">
      正在运行 {live.running.size} 个源：{[...live.running].map(nameOf).join('、')}
    </div>
  {/if}
  <div class="flex-1 overflow-auto">
    {#if runs.isLoading}
      <Empty>加载中…</Empty>
    {:else if !runs.data?.length}
      <Empty>还没有运行记录。</Empty>
    {:else}
      <table class="w-full border-collapse text-[12px]">
        <thead class="sticky top-0 z-10 bg-void text-[11px] text-faint">
          <tr class="border-b border-line-soft">
            <th class="w-6 px-2 py-2"></th>
            <th class="px-2 py-2 text-left font-normal">时间</th>
            <th class="px-2 py-2 text-left font-normal">监控源</th>
            <th class="px-2 py-2 text-left font-normal">触发</th>
            <th class="px-2 py-2 text-left font-normal">状态</th>
            <th class="px-2 py-2 text-right font-normal">命中</th>
            <th class="px-2 py-2 text-right font-normal">新增</th>
            <th class="px-2 py-2 text-right font-normal">更新</th>
            <th class="px-2 py-2 text-right font-normal">耗时</th>
            <th class="px-5 py-2 text-left font-normal">异常 / 警告</th>
          </tr>
        </thead>
        <tbody>
          {#each runs.data as r (r.id)}
            <tr
              class={cn(
                'border-b border-line-soft/60 hover:bg-panel/40',
                hasDetail(r) && 'cursor-pointer',
              )}
              onclick={() => {
                if (hasDetail(r)) open = open === r.id ? null : r.id
              }}
            >
              <td class="px-2 py-2 text-faint">
                {#if hasDetail(r)}
                  {#if open === r.id}
                    <ChevronDown size={12} />
                  {:else}
                    <ChevronRight size={12} />
                  {/if}
                {/if}
              </td>
              <td class="px-2 py-2 font-mono text-[11px] whitespace-nowrap text-muted">
                {fmtTime(r.started_at)}
              </td>
              <td class="px-2 py-2">{nameOf(r.source_id)}</td>
              <td class="px-2 py-2 text-muted">
                {triggerLabel[r.trigger] ?? r.trigger ?? '—'}
              </td>
              <td class="px-2 py-2">
                <Badge tone={tone(r.status)}>{statusLabel[r.status] ?? r.status}</Badge>
              </td>
              <td class="px-2 py-2 text-right font-mono tabular-nums">{r.items_found}</td>
              <td class="px-2 py-2 text-right font-mono tabular-nums">{r.items_new}</td>
              <td class="px-2 py-2 text-right font-mono text-muted tabular-nums">
                {r.items_updated || 0}
              </td>
              <td class="px-2 py-2 text-right font-mono text-muted tabular-nums">
                {r.duration_ms}ms
              </td>
              <td class="max-w-[360px] truncate px-5 py-2 text-[11px] text-muted">
                {#if r.error}
                  <span class="text-danger">{r.error}</span>
                {/if}
                {!r.error && r.warnings?.length ? r.warnings[0] : null}
                {!r.error && !r.warnings?.length ? '—' : null}
                {!r.error && (r.warnings?.length ?? 0) > 1 ? ` …等 ${r.warnings?.length} 条` : null}
              </td>
            </tr>
            {#if open === r.id}
              <tr class="bg-panel/40">
                <td></td>
                <td colspan={9} class="px-2 pb-3 text-[11px] leading-relaxed">
                  {#if r.error}
                    <p class="mb-1 text-danger">错误：{r.error}</p>
                  {/if}
                  {#each r.warnings ?? [] as w, i (i)}
                    <p class="text-muted">· {w}</p>
                  {/each}
                </td>
              </tr>
            {/if}
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
</div>
