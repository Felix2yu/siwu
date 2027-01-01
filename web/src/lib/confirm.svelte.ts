// 统一的二次确认契约（原 React 版 lib/confirm.ts 的 Svelte 5 等价物）：
// 替换散落的 window.confirm——原生弹窗样式不可控、会卡住页面，而且危险操作的默认焦点
// 落在「确定」上，肌肉记忆按回车就会触发一次不可恢复的删除。
// 用法：`if (await confirm({...})) mutate()`，宿主组件是 components/ConfirmHost.svelte（挂在 +layout）。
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

interface PendingConfirm extends ConfirmOptions {
  resolve: (ok: boolean) => void
}

// 单例：同一时刻只有一个确认框。后开的确认会把前一个按「取消」结算，
// 避免堆叠后分不清答的是哪个。
let pending = $state<PendingConfirm | null>(null)

/** 弹出确认框，await 到用户的选择；未挂宿主时不会 resolve，故宿主必须常驻布局。 */
export function confirm(options: ConfirmOptions): Promise<boolean> {
  pending?.resolve(false)
  return new Promise<boolean>((resolve) => {
    pending = { ...options, resolve }
  })
}

export function answerConfirm(ok: boolean): void {
  const current = pending
  pending = null
  current?.resolve(ok)
}

/** 宿主组件渲染时读取当前待确认项（读取即订阅，弹层随状态自动出现/消失）。 */
export function getPending(): PendingConfirm | null {
  return pending
}
