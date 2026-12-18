import { useCallback, useRef, useState, type ReactNode } from 'react'
import { ConfirmContext, type ConfirmFn, type ConfirmOptions } from '../lib/confirm'
import { Button } from './ui'
import { Modal } from './Modal'

// 全站唯一的确认对话框宿主：挂在 main.tsx 的 Provider 树里，
// 任意组件 const confirm = useConfirm() 后 `if (await confirm({...})) mutate()`。
// 一次只显示一个：后开的确认会把前一个按「取消」结算，避免堆叠后分不清答的是哪个。
export function ConfirmProvider({ children }: { children: ReactNode }) {
  const [options, setOptions] = useState<ConfirmOptions | null>(null)
  const resolverRef = useRef<((ok: boolean) => void) | null>(null)
  const cancelRef = useRef<HTMLButtonElement | null>(null)
  const okRef = useRef<HTMLButtonElement | null>(null)

  const confirm = useCallback<ConfirmFn>((next) => {
    resolverRef.current?.(false)
    return new Promise<boolean>((resolve) => {
      resolverRef.current = resolve
      setOptions(next)
    })
  }, [])

  const answer = useCallback((ok: boolean) => {
    setOptions(null)
    const resolve = resolverRef.current
    resolverRef.current = null
    resolve?.(ok)
  }, [])

  return (
    <ConfirmContext.Provider value={confirm}>
      {children}
      {options ? (
        <Modal
          open
          title={options.title}
          onClose={() => answer(false)}
          initialFocusRef={options.danger ? cancelRef : okRef}
        >
          {options.description ? (
            <p className="text-[12px] leading-5 text-muted">{options.description}</p>
          ) : null}
          <div className="mt-4 flex justify-end gap-2">
            <Button ref={cancelRef} variant="default" onClick={() => answer(false)}>
              {options.cancelLabel ?? '取消'}
            </Button>
            <Button
              ref={okRef}
              variant={options.danger ? 'danger' : 'primary'}
              onClick={() => answer(true)}
            >
              {options.confirmLabel ?? '确认'}
            </Button>
          </div>
        </Modal>
      ) : null}
    </ConfirmContext.Provider>
  )
}
