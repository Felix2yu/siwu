import { useEffect, useRef, type ReactNode, type RefObject } from 'react'
import { X } from 'lucide-react'
import { Button } from './ui'

const FOCUSABLE =
  'a[href], button:not([disabled]), textarea:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])'

export interface ModalProps {
  open: boolean
  title: string
  onClose: () => void
  children: ReactNode
  /** 宽弹层（编辑器/表格类内容）；默认 max-w-lg 承载确认框。 */
  wide?: boolean
  /** 打开时优先聚焦的元素（如危险确认框的「取消」按钮）；缺省聚焦面板本身。 */
  initialFocusRef?: RefObject<HTMLElement | null> | null
}

// 思晤自有的无障碍模态壳（契约对齐批次 3 参考集）：
// role=dialog + aria-modal、Esc 关闭、Tab/Shift+Tab 焦点陷阱、打开时焦点入面板/指定初始元素、
// 关闭后焦点归还、背景滚动锁。点击遮罩空白关闭（面板是遮罩的兄弟节点，面板内拖选不会误关）。
export function Modal({ open, title, onClose, children, wide, initialFocusRef }: ModalProps) {
  const panelRef = useRef<HTMLDivElement>(null)
  const onCloseRef = useRef(onClose)

  useEffect(() => {
    onCloseRef.current = onClose
  }, [onClose])

  // 背景滚动锁；卸载或关闭时恢复进入前的值（支持嵌套时各层还原自己的快照）。
  useEffect(() => {
    if (!open) return
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = previousOverflow
    }
  }, [open])

  useEffect(() => {
    if (!open) return
    const previouslyFocused = document.activeElement as HTMLElement | null
    const panel = panelRef.current
    // 初始焦点的唯一入口：调用方通过 initialFocusRef 指定（危险操作指定取消按钮），否则入面板。
    ;(initialFocusRef?.current ?? panel)?.focus()

    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.stopPropagation()
        onCloseRef.current()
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
      previouslyFocused?.focus?.()
    }
  }, [open, initialFocusRef])

  if (!open) return null

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div
        className="absolute inset-0 bg-black/50"
        aria-hidden="true"
        onMouseDown={(event) => {
          // 只响应直接落在遮罩层本身的按下；面板是该层的兄弟节点，正常不会冒泡到这里。
          if (event.target === event.currentTarget) onClose()
        }}
      />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-label={title}
        tabIndex={-1}
        className={`relative flex max-h-[85vh] w-full flex-col overflow-hidden rounded-lg border border-line bg-panel shadow-xl outline-none ${
          wide ? 'max-w-4xl' : 'max-w-lg'
        }`}
      >
        <header className="flex items-center justify-between gap-3 border-b border-line-soft px-4 py-2.5">
          <h2 className="truncate text-[13px] font-medium">{title}</h2>
          <Button
            variant="ghost"
            size="sm"
            aria-label="关闭对话框"
            title="关闭（Esc）"
            onClick={() => onClose()}
          >
            <X size={14} />
          </Button>
        </header>
        <div className="overflow-y-auto px-4 py-3 text-[13px] leading-6 text-ink">{children}</div>
      </div>
    </div>
  )
}
