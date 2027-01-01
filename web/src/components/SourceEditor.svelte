<script lang="ts">
  import { api } from '../api'
  import { applySourceDefaults, blankSource, toSource } from '../types'
  import EditorForm from './EditorForm.svelte'
  import { createQuery } from '../lib/query.svelte'

  // 路由外壳：编辑态按 id 取源、新建态取实例默认值，取到之前先出加载/错误占位，
  // 与原 React 版 EditorPage 的三段早退一致（EditorForm 只在数据就绪后挂载）。
  let { editing, id = 0 }: { editing: boolean; id?: number } = $props()

  // svelte-ignore state_referenced_locally —— 路由参数由外层 {#key} 保证重建，这里只在挂载时取一次
  const existing = editing ? createQuery(`source|${id}`, () => api.source(id)) : null
  // svelte-ignore state_referenced_locally
  const appSettings = editing ? null : createQuery('settings', api.settings)
</script>

{#if editing && existing?.isLoading}
  <div class="p-6 text-[12px] text-faint">加载中…</div>
{:else if editing && (existing?.isError || !existing?.data)}
  <div class="p-6 text-[12px] text-danger">
    读取失败：{existing?.error?.message ?? '源不存在'}
  </div>
{:else if !editing && appSettings?.isLoading}
  <div class="p-6 text-[12px] text-faint">加载中…</div>
{:else}
  <EditorForm
    initial={existing?.data
      ? toSource(existing.data)
      : applySourceDefaults(blankSource(), appSettings?.data?.defaults)}
    {editing}
    {id}
  />
{/if}
