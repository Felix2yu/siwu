<script lang="ts">
  import '../index.css'
  import { onMount } from 'svelte'
  import { page } from '$app/state'
  import { resolve } from '$app/paths'
  import { Activity, Bell, Radar, Settings } from '@lucide/svelte'
  import { api } from '../api'
  import ConfirmHost from '../components/ConfirmHost.svelte'
  import Login from '../components/Login.svelte'
  import Mark from '../components/Mark.svelte'
  import { cn } from '../components/ui'
  import { createLive, startLive } from '../lib/live.svelte'
  import { createQuery, invalidate } from '../lib/query.svelte'
  import { applyTheme, loadThemeMode } from '../theme'

  let { children } = $props()

  const me = createQuery('me', api.me)
  const live = createLive()

  const nav = [
    { to: '/', label: '监控源', icon: Radar, end: true },
    { to: '/runs', label: '运行记录', icon: Activity, end: false },
    { to: '/targets', label: '通知通道', icon: Bell, end: false },
    { to: '/settings', label: '设置', icon: Settings, end: false },
  ] as const

  function isActive(href: string, end: boolean): boolean {
    const path = page.url.pathname
    if (end) return path === href
    return path === href || path.startsWith(href + '/')
  }

  onMount(() => {
    // 跟随系统时，操作系统切换深浅色要立刻反映到页面；手动主题不受影响。
    const scheme = window.matchMedia('(prefers-color-scheme: dark)')
    const onSchemeChange = () => applyTheme(loadThemeMode())
    scheme.addEventListener('change', onSchemeChange)

    // 登录后订阅服务端事件：运行结束就刷新列表、图表与运行记录
    startLive((e) => {
      if (e.type !== 'run.finish' && e.type !== 'notify.ok' && e.type !== 'notify.fail') return
      invalidate('sources', 'stats')
      if (e.type === 'run.finish') {
        invalidate('runs')
        if (e.source_id) invalidate(`source|${e.source_id}`, `entries|${e.source_id}`)
      }
    })

    return () => scheme.removeEventListener('change', onSchemeChange)
  })
</script>

{#if me.isLoading}
  <div class="flex h-full items-center justify-center text-[12px] text-faint">加载中…</div>
{:else if me.data?.auth_required && !me.data.authenticated}
  <Login onDone={() => void me.refetch()} />
{:else}
  <div class="flex h-full">
    <aside class="flex w-[196px] shrink-0 flex-col border-r border-line-soft bg-panel/60">
      <div class="flex items-center gap-2 px-4 pt-4 pb-3">
        <Mark size={20} />
        <span class="text-[17px] tracking-[0.22em]">司寤</span>
      </div>
      <nav class="flex flex-col gap-0.5 px-2">
        {#each nav as item (item.to)}
          <a
            href={resolve(item.to)}
            class={cn(
              'flex h-8 items-center gap-2 rounded px-2 text-[13px]',
              isActive(item.to, item.end)
                ? 'bg-accent/12 text-accent'
                : 'text-muted hover:bg-panel-2 hover:text-ink',
            )}
          >
            <item.icon size={14} strokeWidth={1.6} />
            {item.label}
          </a>
        {/each}
      </nav>
      <div class="mt-auto px-4 py-3 text-[11px] leading-relaxed text-faint">
        <p class="flex items-center gap-1.5">
          <span
            class={cn(
              'inline-block size-1.5 rounded-full',
              live.connected ? 'bg-accent' : 'bg-muted/50',
            )}
            title={live.connected ? '实时事件已连接' : '实时事件未连接'}
          ></span>
          <span class="font-mono">{live.connected ? 'live' : 'offline'}</span>
          {#if live.running.size > 0}
            <span class="text-accent">· {live.running.size} 个源在跑</span>
          {/if}
        </p>
        <p class="mt-1 font-mono">司夜守更 · 见变即告</p>
        {#if me.data?.auth_required}
          <button
            class="mt-1 text-faint underline-offset-2 hover:text-muted hover:underline"
            onclick={async () => {
              await api.logout()
              await me.refetch()
            }}
          >
            退出登录
          </button>
        {/if}
      </div>
    </aside>
    <main class="min-w-0 flex-1 overflow-y-auto">
      {@render children()}
    </main>
  </div>
{/if}

<ConfirmHost />
