import { onDestroy } from 'svelte'
import { getLive, startLive, subscribeLive, type LiveState } from '../live'

export { startLive }

/**
 * 把框架无关的进程内实时状态（src/live.ts）接进 Svelte 5 响应式世界：
 * 订阅时复制一份 $state 快照，SSE 每来一条事件就整体换新，读取方自动重渲染。
 */
export function createLive(): LiveState {
  let snapshot = $state<LiveState>(getLive())
  const unsubscribe = subscribeLive(() => {
    snapshot = getLive()
  })
  onDestroy(unsubscribe)
  return {
    get connected() {
      return snapshot.connected
    },
    get running() {
      return snapshot.running
    },
    get last() {
      return snapshot.last
    },
    get recent() {
      return snapshot.recent
    },
  }
}
