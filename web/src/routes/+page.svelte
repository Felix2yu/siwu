<script lang="ts">
  import { Download, Loader2, Play, Plus, Power, Settings2 } from '@lucide/svelte'
  import { resolve } from '$app/paths'
  import { api } from '../api'
  import Badge from '../components/Badge.svelte'
  import Button from '../components/Button.svelte'
  import Empty from '../components/Empty.svelte'
  import FeedCopyMenu from '../components/FeedCopyMenu.svelte'
  import Metric from '../components/Metric.svelte'
  import PageHead from '../components/PageHead.svelte'
  import { fmtTime, relTime } from '../components/ui'
  import { confirm } from '../lib/confirm.svelte'
  import { createLive } from '../lib/live.svelte'
  import { createQuery, invalidate } from '../lib/query.svelte'
  import { toSource, type SourceView } from '../types'

  const kindLabel: Record<string, string> = {
    html: '列表',
    json: '接口',
    page: '快照',
    rss: '转发',
  }

  const sources = createQuery('sources', api.sources)
  const stats = createQuery('stats', api.stats)
  const live = createLive()

  let notice = $state('')
  let runPending = $state(false)
  let togglePending = $state(false)

  function statusOf(s: SourceView, busy: boolean) {
    if (busy) return { text: '运行中', tone: 'accent' as const }
    if (!s.enabled) return { text: '已停用', tone: 'neutral' as const }
    if (s.consecutive_failures > 0)
      return { text: `连续失败 ${s.consecutive_failures}`, tone: 'danger' as const }
    if (!s.last_run_at) return { text: '待首跑', tone: 'warn' as const }
    return { text: '正常', tone: 'accent' as const }
  }

  async function run(id: number) {
    runPending = true
    try {
      const res = await api.runSource(id)
      notice = `${res.run.status === 'error' ? '运行失败' : '运行完成'}：命中 ${res.run.items_found} 条，新增 ${res.run.items_new} 条${
        res.updated ? `，更新 ${res.updated} 条` : ''
      }${res.run.duration_ms ? `，${res.run.duration_ms}ms` : ''}${res.error ? `（${res.error}）` : ''}`
      invalidate('sources', 'runs', 'stats')
    } catch (err) {
      notice = err instanceof Error ? err.message : '运行失败'
    } finally {
      runPending = false
    }
  }

  async function toggle(s: SourceView) {
    togglePending = true
    try {
      const res = await api.updateSource({ ...toSource(s), enabled: !s.enabled })
      notice = res.enabled
        ? `已启用「${res.name}」，将按计划定时抓取`
        : `已停用「${res.name}」，不再定时抓取`
      invalidate('sources', 'stats')
    } catch (err) {
      notice = err instanceof Error ? err.message : '操作失败'
    } finally {
      togglePending = false
    }
  }

  async function remove(id: number) {
    try {
      await api.deleteSource(id)
      invalidate('sources', 'stats')
    } catch {
      // 与原 react-query 一致：删除失败静默，列表刷新后自然反映真实状态
    }
  }
</script>

<div class="flex h-full flex-col">
  <PageHead title="监控源" desc="每个源定时抓取一次，产出 RSS / Atom / JSON Feed，并按策略推送通知">
    {#snippet actions()}
      <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- 下载链接指向 Go 后端的 /api 接口，不是 Kit 路由 -->
      <a href={api.opmlUrl} download="feeds.opml">
        <Button variant="ghost" title="把所有订阅导出为 OPML，可导入任意阅读器">
          <Download size={13} /> OPML
        </Button>
      </a>
      <a href={resolve('/sources/new')}>
        <Button variant="primary">
          <Plus size={14} /> 新建监控源
        </Button>
      </a>
    {/snippet}
  </PageHead>
  {#if notice}
    <div class="border-b border-line-soft bg-panel/40 px-5 py-2 text-[12px] text-muted">
      {notice}
    </div>
  {/if}
  {#if stats.data}
    <div class="flex flex-wrap items-start gap-x-8 gap-y-2 border-b border-line-soft px-5 py-3">
      <Metric label="监控源" value={stats.data.sources} hint={`${stats.data.enabled} 个启用`} />
      <Metric label="条目总数" value={stats.data.entries} />
      <Metric label="今日新增" value={stats.data.new_today} />
      <Metric
        label="24h 异常"
        value={stats.data.errors_24h}
        hint={stats.data.errors_24h > 0 ? '检查运行记录' : '无'}
      />
      <Metric
        label="24h 空跑"
        value={stats.data.empty_runs_24h}
        hint={stats.data.empty_runs_24h > 0 ? '选择器可能失效' : '无'}
      />
      <div class="ml-auto self-center text-right text-[11px] text-faint">
        <p>上次运行 {relTime(stats.data.last_run_at)}</p>
        <p>下次运行 {relTime(stats.data.next_run_at)}</p>
      </div>
    </div>
  {/if}
  <div class="flex-1 overflow-auto">
    {#if sources.isLoading}
      <Empty>加载中…</Empty>
    {:else if sources.isError}
      <Empty>读取失败：{sources.error?.message}</Empty>
    {:else if !sources.data?.length}
      <Empty>
        还没有监控源。点右上角「新建监控源」，填网址后可以直接在页面里框选要监控的区域。
      </Empty>
    {:else}
      <table class="w-full border-collapse text-[12px]">
        <thead class="sticky top-0 z-10 bg-void text-[11px] text-faint">
          <tr class="border-b border-line-soft">
            <th class="px-5 py-2 text-left font-normal">名称</th>
            <th class="px-2 py-2 text-left font-normal">形态</th>
            <th class="px-2 py-2 text-left font-normal">通道</th>
            <th class="px-2 py-2 text-right font-normal">条目</th>
            <th class="px-2 py-2 text-left font-normal">上次运行</th>
            <th class="px-2 py-2 text-left font-normal">下次</th>
            <th class="px-2 py-2 text-left font-normal">状态</th>
            <th class="px-5 py-2 text-right font-normal">操作</th>
          </tr>
        </thead>
        <tbody>
          {#each sources.data as s (s.id)}
            <tr class="border-b border-line-soft/60 hover:bg-panel/50">
              <td class="px-5 py-2">
                <a
                  href={resolve('/sources/[id]', { id: String(s.id) })}
                  class="text-ink hover:text-accent"
                >
                  {s.name}
                </a>
                <div class="truncate font-mono text-[11px] text-faint" style="max-width: 420px">
                  {s.url}
                </div>
              </td>
              <td class="px-2 py-2 text-muted">{kindLabel[s.kind] ?? s.kind}</td>
              <td class="px-2 py-2">
                <Badge tone={s.engine === 'browser' ? 'warn' : 'neutral'}>
                  {s.engine === 'browser' ? '浏览器' : 'HTTP'}
                </Badge>
              </td>
              <td class="px-2 py-2 text-right font-mono tabular-nums">{s.entry_count}</td>
              <td class="px-2 py-2 text-muted" title={fmtTime(s.last_run_at)}>
                {relTime(s.last_run_at)}
              </td>
              <td class="px-2 py-2 text-muted" title={fmtTime(s.next_run_at)}>
                {s.enabled ? relTime(s.next_run_at) : '—'}
              </td>
              <td class="px-2 py-2">
                <Badge tone={statusOf(s, live.running.has(s.id)).tone}>
                  {statusOf(s, live.running.has(s.id)).text}
                </Badge>
              </td>
              <td class="px-5 py-2">
                <div class="flex items-center justify-end gap-1">
                  <Button
                    size="sm"
                    variant="ghost"
                    onclick={() => void run(s.id)}
                    disabled={runPending || live.running.has(s.id)}
                  >
                    {#if live.running.has(s.id)}
                      <Loader2 size={12} class="animate-spin" />
                    {:else}
                      <Play size={12} />
                    {/if}
                    {live.running.has(s.id) ? '运行中' : '运行'}
                  </Button>
                  <a href={resolve('/sources/[id]/entries', { id: String(s.id) })}>
                    <Button size="sm" variant="ghost">条目</Button>
                  </a>
                  <FeedCopyMenu source={s} onCopied={(message) => (notice = message)} />
                  <a href={resolve('/sources/[id]', { id: String(s.id) })}>
                    <Button size="sm" variant="ghost" title="编辑">
                      <Settings2 size={12} />
                    </Button>
                  </a>
                  <Button
                    size="sm"
                    variant="ghost"
                    title={s.enabled ? '停用后不再定时抓取' : '启用后按计划定时抓取'}
                    onclick={() => void toggle(s)}
                    disabled={togglePending}
                  >
                    <Power size={12} />
                    {s.enabled ? '停用' : '启用'}
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    class="text-danger"
                    onclick={async () => {
                      const ok = await confirm({
                        title: `删除「${s.name}」及其全部条目？`,
                        description: '将同时删除该监控源、抓取条目与运行记录，此操作不可撤销。',
                        confirmLabel: '删除',
                        danger: true,
                      })
                      if (ok) void remove(s.id)
                    }}
                  >
                    删除
                  </Button>
                </div>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
</div>
