import { createContext, useContext } from 'react'

// 统一的二次确认契约（前端治理批次 4，对齐 .github/web-presets/react/lib/confirm.ts）：
// 替换散落的 window.confirm——原生弹窗样式不可控、会卡住页面，而且危险操作的默认焦点
// 落在「确定」上，肌肉记忆按回车就会触发一次不可恢复的删除。
export interface ConfirmOptions {
  title: string
  description?: string
  confirmLabel?: string
  cancelLabel?: string
  /**
   * 删除/清空这类不可逆动作：确认按钮用 danger 样式，初始焦点落在「取消」。
   * 普通操作显式传 false（或省略，默认 false），避免「什么都像要删库」。
   */
  danger?: boolean
}

export type ConfirmFn = (options: ConfirmOptions) => Promise<boolean>

// 未挂 Provider 时退回「取消」而不是抛异常：独立渲染的测试/嵌入式页面不会白屏。
export const ConfirmContext = createContext<ConfirmFn>(async () => false)

export function useConfirm(): ConfirmFn {
  return useContext(ConfirmContext)
}
