<script lang="ts">
  import { api } from '../api'
  import { intervalMinutes, intervalSeconds, type SourceDefaults } from '../types'
  import Button from './Button.svelte'
  import Field from './Field.svelte'
  import Input from './Input.svelte'
  import Panel from './Panel.svelte'
  import PanelHead from './PanelHead.svelte'
  import Select from './Select.svelte'
  import Switch from './Switch.svelte'
  import { invalidate } from '../lib/query.svelte'

  let { initial }: { initial: SourceDefaults } = $props()

  // svelte-ignore state_referenced_locally —— 表单初值只在挂载时取一次
  let form = $state<SourceDefaults>(initial)
  let message = $state('')
  let saving = $state(false)

  async function save() {
    saving = true
    try {
      const res = await api.saveSettings(form)
      form = res.defaults
      message = '已保存，之后新建的源会套用'
      invalidate('settings')
    } catch (err) {
      message = err instanceof Error ? err.message : '保存失败'
    } finally {
      saving = false
    }
  }
</script>

<Panel>
  <PanelHead title="新建源默认值" desc="只影响之后创建的源，已有源保持原配置" />
  <div class="space-y-2 px-3 py-3">
    <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
      <Field label="间隔（分钟）" hint="随机漂移几分钟，不固定整点">
        <Input
          type="number"
          min={1}
          step={1}
          value={intervalMinutes(form.interval_sec)}
          oninput={(v) => (form.interval_sec = intervalSeconds(Number(v)))}
        />
      </Field>
      <Field label="输出条数">
        <Input type="number" value={form.max_items} oninput={(v) => (form.max_items = Number(v))} />
      </Field>
      <Field label="保留天数" hint="0 表示永久">
        <Input
          type="number"
          value={form.retention_days}
          oninput={(v) => (form.retention_days = Number(v))}
        />
      </Field>
      <Field label="去重策略">
        <Select value={form.update_mode} onchange={(v) => (form.update_mode = v)}>
          <option value="update">变更时更新</option>
          <option value="ignore">只看新增</option>
          <option value="archive">变更留版本</option>
        </Select>
      </Field>
    </div>
    <div class="flex items-center justify-between gap-3 border-t border-line-soft pt-2">
      <Switch
        label="新建源默认跟进详情页取正文"
        checked={form.article_enabled}
        onchange={(next) => (form.article_enabled = next)}
      />
      <Button variant="primary" size="sm" onclick={() => void save()} disabled={saving}>
        {saving ? '保存中…' : '保存默认值'}
      </Button>
    </div>
    {#if message}<p class="text-[11px] text-faint">{message}</p>{/if}
  </div>
</Panel>
