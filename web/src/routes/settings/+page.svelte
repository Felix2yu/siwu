<script lang="ts">
  import { Monitor, Moon, Sun } from '@lucide/svelte'
  import { api } from '../../api'
  import DefaultsPanel from '../../components/DefaultsPanel.svelte'
  import Empty from '../../components/Empty.svelte'
  import PageHead from '../../components/PageHead.svelte'
  import Panel from '../../components/Panel.svelte'
  import PanelHead from '../../components/PanelHead.svelte'
  import SystemPanel from '../../components/SystemPanel.svelte'
  import { cn } from '../../components/ui'
  import { createQuery } from '../../lib/query.svelte'
  import { loadThemeMode, saveThemeMode, type ThemeMode } from '../../theme'

  const THEMES = [
    { value: 'system', label: '跟随系统', icon: Monitor },
    { value: 'light', label: '浅色', icon: Sun },
    { value: 'dark', label: '深色', icon: Moon },
  ] as const

  let theme = $state<ThemeMode>(loadThemeMode())
  const settings = createQuery('settings', api.settings)

  function chooseTheme(next: ThemeMode) {
    theme = next
    saveThemeMode(next)
  }
</script>

<div class="flex h-full flex-col">
  <PageHead title="设置" desc="外观即时生效，只影响当前浏览器；默认值作用于整个实例" />
  <div class="flex-1 overflow-auto">
    <div class="mx-auto w-full max-w-3xl space-y-4 px-5 py-5">
      <Panel>
        <PanelHead title="外观" desc="浅色、深色，或跟随系统自动切换" />
        <div class="flex flex-wrap items-center gap-1.5 px-3 py-3">
          {#each THEMES as item (item.value)}
            <button
              type="button"
              aria-pressed={theme === item.value}
              onclick={() => chooseTheme(item.value)}
              class={cn(
                'inline-flex h-8 items-center gap-1.5 rounded border px-2.5 text-[12px] transition-colors',
                theme === item.value
                  ? 'border-accent/60 bg-accent/12 text-accent'
                  : 'border-line text-muted hover:bg-panel-2 hover:text-ink',
              )}
            >
              <item.icon size={13} />
              {item.label}
            </button>
          {/each}
        </div>
      </Panel>

      {#if settings.isLoading}
        <Panel>
          <Empty>加载中…</Empty>
        </Panel>
      {:else if settings.isError}
        <Panel>
          <Empty>读取设置失败：{settings.error?.message}</Empty>
        </Panel>
      {:else if settings.data}
        <DefaultsPanel initial={settings.data.defaults} />
        <SystemPanel info={settings.data.system} />
      {/if}
    </div>
  </div>
</div>
