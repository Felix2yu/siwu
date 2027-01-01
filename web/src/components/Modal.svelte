<script lang="ts">
  import type { Snippet } from 'svelte'
  import { X } from '@lucide/svelte'
  import Button from './Button.svelte'

  const FOCUSABLE =
    'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])'

  // 思晤自有的无障碍模态壳（契约对齐批次 3 参考集）：
  // role=dialog + aria-modal、Esc 关闭、Tab/Shift+Tab 焦点陷阱、打开时焦点入面板/指定初始元素、
  // 关闭后焦点归还、背景滚动锁。点击遮罩空白关闭（面板是遮罩的兄弟节点，面板内拖选不会误关）。
  // 父组件按「打开时」条件渲染本组件，open 语义由挂载/卸载承担。
  let {
    title,
    onClose,
    children,
    wide = false,
    initialFocus,
  }: {
    title: string
    onClose: () => void
    children: Snippet
    /** 宽弹层（编辑器/表格类内容）；默认 max-w-lg 承载确认框。 */
    wide?: boolean
    /** 打开时优先聚焦的元素（如危险确认框的「取消」按钮）；缺省聚焦面板本身。
     *  只在嵌套回调里读取：父组件每次渲染都会传新函数，effect 本体读到会反复重跑。 */
    initialFocus?: () => HTMLElement | null
  } = $props()

  let panel: HTMLDivElement | undefined = $state()

  $effect(() => {
    // 背景滚动锁；卸载时恢复进入前的值（支持嵌套时各层还原自己的快照）。
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const previouslyFocused = document.activeElement as HTMLElement | null
    const raf = requestAnimationFrame(() => {
      // 初始焦点的唯一入口：调用方通过 initialFocus 指定（危险操作指定取消按钮），否则入面板。
      ;(initialFocus?.() ?? panel)?.focus()
    })

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.stopPropagation()
        onClose()
        return
      }
      if (event.key !== 'Tab' || !panel) return
      const nodes = Array.from(panel.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(
        (el) => el.offsetParent !== null || el === document.activeElement,
      )
      if (nodes.length === 0) {
        event.preventDefault()
        return
      }
      const first = nodes[0]
      const last = nodes[nodes.length - 1]
      if (!first || !last) {
        event.preventDefault()
        return
      }
      const active = document.activeElement as HTMLElement | null
      if (event.shiftKey && (active === first || !panel.contains(active))) {
        event.preventDefault()
        last.focus()
      } else if (!event.shiftKey && active === last) {
        event.preventDefault()
        first.focus()
      }
    }

    document.addEventListener('keydown', onKeyDown, true)
    return () => {
      document.removeEventListener('keydown', onKeyDown, true)
      cancelAnimationFrame(raf)
      document.body.style.overflow = previousOverflow
      previouslyFocused?.focus?.()
    }
  })
</script>

<div class="fixed inset-0 z-50 flex items-center justify-center p-4">
  <div
    class="absolute inset-0 bg-black/50"
    aria-hidden="true"
    onmousedown={(event) => {
      // 只响应直接落在遮罩层本身的按下；面板是该层的兄弟节点，正常不会冒泡到这里。
      if (event.target === event.currentTarget) onClose()
    }}
  ></div>
  <div
    bind:this={panel}
    role="dialog"
    aria-modal="true"
    aria-label={title}
    tabindex={-1}
    class="relative flex max-h-[85vh] w-full flex-col overflow-hidden rounded-lg border border-line bg-panel shadow-xl outline-none {wide
      ? 'max-w-4xl'
      : 'max-w-lg'}"
  >
    <header class="flex items-center justify-between gap-3 border-b border-line-soft px-4 py-2.5">
      <h2 class="truncate text-[13px] font-medium">{title}</h2>
      <Button
        variant="ghost"
        size="sm"
        aria-label="关闭对话框"
        title="关闭（Esc）"
        onclick={() => onClose()}
      >
        <X size={14} />
      </Button>
    </header>
    <div class="overflow-y-auto px-4 py-3 text-[13px] leading-6 text-ink">{@render children()}</div>
  </div>
</div>
