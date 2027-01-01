// 框架无关的展示辅助函数（原 components/ui.tsx 里不依赖 React 的部分）。
// 组件本体已拆到同目录的 *.svelte；本文件被 src/components/ui.test.ts 直接引用。
export function cn(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(' ')
}

export function fmtTime(ts?: number): string {
  if (!ts) return '—'
  const d = new Date(ts * 1000)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function relTime(ts?: number): string {
  if (!ts) return '—'
  const diff = Date.now() / 1000 - ts
  // 未来时间（下次运行）不能落到「刚刚」分支里
  if (diff < -30) {
    const ahead = -diff
    if (ahead < 90) return '即将'
    if (ahead < 3600) return `${Math.round(ahead / 60)} 分钟后`
    if (ahead < 86400) return `${Math.round(ahead / 3600)} 小时后`
    return `${Math.round(ahead / 86400)} 天后`
  }
  if (diff < 60) return '刚刚'
  if (diff < 3600) return `${Math.floor(diff / 60)} 分钟前`
  if (diff < 86400) return `${Math.floor(diff / 3600)} 小时前`
  return `${Math.floor(diff / 86400)} 天前`
}
