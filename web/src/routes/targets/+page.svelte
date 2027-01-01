<script lang="ts">
  import { Send, Trash2 } from '@lucide/svelte'
  import { api } from '../../api'
  import Badge from '../../components/Badge.svelte'
  import Button from '../../components/Button.svelte'
  import Empty from '../../components/Empty.svelte'
  import Field from '../../components/Field.svelte'
  import Input from '../../components/Input.svelte'
  import PageHead from '../../components/PageHead.svelte'
  import Panel from '../../components/Panel.svelte'
  import PanelHead from '../../components/PanelHead.svelte'
  import { createQuery, invalidate } from '../../lib/query.svelte'

  const EXAMPLES = [
    { label: 'ntfy', url: 'ntfys://ntfy.example.com/monitor' },
    { label: 'Telegram', url: 'tgram://bot_token/chat_id' },
    { label: 'Bark (iOS)', url: 'bark://host/key' },
    { label: '企业微信群机器人', url: 'wecom://key' },
    { label: '飞书', url: 'feishu://token' },
    { label: '通用 JSON webhook', url: 'json://host/path' },
  ]

  let name = $state('')
  let url = $state('')
  let message = $state('')
  let createPending = $state(false)
  let flushPending = $state(false)
  let testPending = $state(false)

  const targets = createQuery('targets', api.targets)
  const schemas = createQuery('schemas', api.schemas)

  async function create() {
    createPending = true
    try {
      await api.createTarget({ name, url })
      name = ''
      url = ''
      message = '已添加'
      invalidate('targets')
    } catch (err) {
      message = err instanceof Error ? err.message : '添加失败'
    } finally {
      createPending = false
    }
  }

  async function remove(id: number) {
    try {
      await api.deleteTarget(id)
      invalidate('targets')
    } catch {
      // 与原 react-query 一致：删除失败静默
    }
  }

  async function update(t: { id: number; name: string; enabled: boolean }) {
    try {
      await api.updateTarget(t)
      message = '已更新'
      invalidate('targets')
    } catch (err) {
      message = err instanceof Error ? err.message : '更新失败'
    }
  }

  async function flush() {
    flushPending = true
    try {
      await api.flushNotify()
      message = '已冲刷合并/汇总队列'
    } catch (err) {
      message = err instanceof Error ? err.message : '冲刷失败'
    } finally {
      flushPending = false
    }
  }

  async function test(body: { url?: string; ids?: number[] }) {
    testPending = true
    try {
      const res = await api.testTargets(body)
      message = `测试消息已发往 ${res.sent} 个目标`
    } catch (err) {
      message = err instanceof Error ? err.message : '发送失败'
    } finally {
      testPending = false
    }
  }
</script>

<div class="flex h-full flex-col">
  <PageHead
    title="通知通道"
    desc={`通过 apprise-go 发送，当前构建支持 ${schemas.data?.schemas.length ?? '…'} 个协议；地址里的 token 会加密落库`}
  >
    {#snippet actions()}
      <Button variant="ghost" onclick={() => void flush()} disabled={flushPending}>
        <Send size={13} /> 冲刷合并队列
      </Button>
    {/snippet}
  </PageHead>
  {#if message}
    <div class="border-b border-line-soft bg-panel/40 px-5 py-1.5 text-[12px] text-muted">
      {message}
    </div>
  {/if}
  <div class="grid flex-1 grid-cols-[minmax(420px,1fr)_360px] gap-4 overflow-auto p-5">
    <div>
      {#if targets.isLoading}
        <Empty>加载中…</Empty>
      {:else if !targets.data?.length}
        <Empty>还没有通知通道。右侧填一个地址，先点「测试」确认能收到，再保存。</Empty>
      {:else}
        <table class="w-full border-collapse text-[12px]">
          <thead class="text-[11px] text-faint">
            <tr class="border-b border-line-soft">
              <th class="py-2 text-left font-normal">名称</th>
              <th class="py-2 text-left font-normal">地址</th>
              <th class="py-2 text-right font-normal">操作</th>
            </tr>
          </thead>
          <tbody>
            {#each targets.data as t (t.id)}
              <tr class="border-b border-line-soft/60">
                <td class="py-2">
                  <button
                    type="button"
                    class="text-left hover:text-accent"
                    title="点击改名"
                    onclick={() => {
                      const v = prompt('通道名称', t.name)
                      if (v && v.trim() && v !== t.name) {
                        void update({ id: t.id, name: v.trim(), enabled: t.enabled })
                      }
                    }}
                  >
                    {t.name}
                  </button>
                  {#if !t.enabled}
                    <span class="ml-2">
                      <Badge tone="neutral">已停用</Badge>
                    </span>
                  {/if}
                </td>
                <td class="py-2 font-mono text-[11px] text-faint">{t.masked}</td>
                <td class="py-2 text-right">
                  <label
                    class="mr-1 inline-flex cursor-pointer items-center gap-1 text-[11px] text-faint"
                    title={t.enabled ? '停用后不再发往此通道' : '启用'}
                  >
                    <input
                      type="checkbox"
                      class="size-3.5 accent-[var(--c-accent)]"
                      checked={t.enabled}
                      onchange={(e) =>
                        void update({ id: t.id, name: t.name, enabled: e.currentTarget.checked })}
                    />
                  </label>
                  <Button size="sm" variant="ghost" onclick={() => void test({ ids: [t.id] })}>
                    <Send size={12} /> 测试
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    class="text-danger"
                    onclick={() => void remove(t.id)}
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

    <Panel class="h-fit">
      <PanelHead title="添加通道" desc="地址来自 Apprise，粘贴后先测试再保存" />
      <div class="space-y-2 p-3">
        <Field label="名称">
          <Input value={name} placeholder="我的手机" oninput={(v) => (name = v)} />
        </Field>
        <Field label="Apprise 地址">
          <Input
            value={url}
            placeholder="ntfys://ntfy.example.com/monitor"
            oninput={(v) => (url = v)}
          />
        </Field>
        <div class="flex flex-wrap gap-1">
          {#each EXAMPLES as ex (ex.label)}
            <button
              type="button"
              class="rounded border border-line px-1.5 py-0.5 text-[11px] text-muted hover:border-muted hover:text-ink"
              onclick={() => (url = ex.url)}
            >
              {ex.label}
            </button>
          {/each}
        </div>
        <div class="flex items-center gap-2 pt-1">
          <Button
            variant="ghost"
            onclick={() => url && void test({ url })}
            disabled={!url || testPending}
          >
            <Send size={13} /> 测试
          </Button>
          <Button
            variant="primary"
            onclick={() => void create()}
            disabled={!name || !url || createPending}
          >
            保存
          </Button>
        </div>
        <div class="pt-1 text-[11px] text-faint">
          <p class="mb-1">可用协议（部分）：</p>
          <div class="flex max-h-32 flex-wrap gap-1 overflow-auto">
            {#each (schemas.data?.schemas ?? []).slice(0, 80) as s (s)}
              <Badge>{s}</Badge>
            {/each}
          </div>
        </div>
      </div>
    </Panel>
  </div>
</div>
