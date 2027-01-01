<script lang="ts">
  import type { SystemInfo } from '../types'
  import Panel from './Panel.svelte'
  import PanelHead from './PanelHead.svelte'

  let { info }: { info: SystemInfo } = $props()

  type Row = { label: string; value: string; mono?: boolean }

  const rows = $derived.by((): Row[] => {
    const out: Row[] = []
    const mono = (label: string, value: string) => out.push({ label, value, mono: true })
    if (info.version) mono('版本', info.version)
    if (info.base_url) mono('对外地址', info.base_url)
    if (info.timezone) mono('时区', info.timezone)
    if (info.workers > 0) mono('抓取并发', String(info.workers))
    if (info.data_dir) mono('数据目录', info.data_dir)
    out.push({ label: '访问口令', value: info.auth_required ? '已启用' : '未设置' })
    out.push({ label: '订阅令牌', value: info.feed_token_required ? '已启用' : '未设置' })
    out.push({ label: '内网抓取', value: info.allow_private ? '已允许' : '已拦截' })
    if (info.browser_ws) mono('外置浏览器', info.browser_ws)
    if (info.chrome_path) mono('本机 Chrome', info.chrome_path)
    return out
  })
</script>

<Panel>
  <PanelHead title="系统" desc="来自启动参数与环境变量，修改后需重启服务" />
  <dl class="grid grid-cols-[88px_minmax(0,1fr)] gap-x-3 gap-y-1.5 px-3 py-3 text-[12px]">
    {#each rows as row (row.label)}
      <div class="contents">
        <dt class="text-faint">{row.label}</dt>
        <dd class="break-all text-muted">
          {#if row.mono}
            <span class="font-mono text-[11px]">{row.value}</span>
          {:else}
            {row.value}
          {/if}
        </dd>
      </div>
    {/each}
  </dl>
</Panel>
