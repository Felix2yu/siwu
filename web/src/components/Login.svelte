<script lang="ts">
  import { api } from '../api'
  import Button from './Button.svelte'
  import Input from './Input.svelte'
  import Mark from './Mark.svelte'

  let { onDone }: { onDone: () => void } = $props()

  let password = $state('')
  let error = $state('')
  let busy = $state(false)

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    busy = true
    error = ''
    try {
      await api.login(password)
      onDone()
    } catch (err) {
      error = err instanceof Error ? err.message : '登录失败'
    } finally {
      busy = false
    }
  }
</script>

<div class="flex h-full items-center justify-center px-6">
  <form onsubmit={submit} class="w-full max-w-xs rounded-lg border border-line-soft bg-panel p-5">
    <div class="mb-4 flex items-center gap-2.5">
      <Mark size={22} />
      <span class="text-[18px] tracking-[0.2em]">司寤</span>
    </div>
    <Input
      type="password"
      autofocus
      placeholder="访问口令"
      value={password}
      oninput={(v) => (password = v)}
    />
    {#if error}<p class="mt-2 text-[12px] text-danger">{error}</p>{/if}
    <Button type="submit" variant="primary" class="mt-3 w-full justify-center" disabled={busy}>
      {busy ? '验证中…' : '进入'}
    </Button>
  </form>
</div>
