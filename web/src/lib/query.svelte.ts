import { onDestroy } from 'svelte'
import { SvelteMap, SvelteSet } from 'svelte/reactivity'

/**
 * react-query 的最小替代（迁移自 @tanstack/react-query，语义对齐本仓用法）：
 * - 组件挂载即取数；`data / error / isLoading / isError` 与 useQuery 同名同义；
 * - `invalidate(prefix)` 只刷新「当前挂载着的」同键查询（React 版 refetch 语义），
 *   未挂载的缓存本来就在挂载时重新拉取，无需保留；
 * - 换键场景（分页 offset 变化）用 `reload()`：清空旧数据再取，等价 react-query 换 key。
 *
 * 键约定：字符串键用 `|` 分段（`source|5`、`entries|5|0`），
 * invalidate 按「整段前缀」匹配，`source` 不会误中 `sources`。
 */
type Refetch = () => Promise<void>

// 登记表在组件挂载/卸载与 invalidate 中被反复读写，用响应式容器保证失效通知能被跟踪
const active = new SvelteMap<string, SvelteSet<Refetch>>()

/** 让所有已挂载、键匹配前缀的查询重新取数（对齐 invalidateQueries）。 */
export function invalidate(...prefixes: string[]): void {
  for (const prefix of prefixes) {
    for (const [key, set] of active) {
      if (key !== prefix && !key.startsWith(prefix + '|')) continue
      for (const refetch of set) void refetch()
    }
  }
}

export interface Query<T> {
  /** 最近一次成功取到的数据；未取到过为 undefined */
  readonly data: T | undefined
  /** 最近一次失败的错误；成功后清空 */
  readonly error: Error | undefined
  /** 还没有数据且正在取（对齐 react-query 的 isLoading：只描述「首屏」） */
  readonly isLoading: boolean
  /** 最近一次取数失败（对齐 react-query 的 isError） */
  readonly isError: boolean
  /** 保留旧数据重新取数（后台刷新，loading 不翻转） */
  refetch: () => Promise<void>
  /** 清空数据后重新取数（换键语义） */
  reload: () => Promise<void>
}

export function createQuery<T>(key: string, fn: () => Promise<T>): Query<T> {
  let data = $state<T | undefined>(undefined)
  let error = $state<Error | undefined>(undefined)
  let fetching = $state(false)
  let seq = 0

  async function refetch(): Promise<void> {
    fetching = true
    const mine = ++seq
    try {
      const value = await fn()
      if (mine !== seq) return
      data = value
      error = undefined
    } catch (err) {
      if (mine !== seq) return
      error = err instanceof Error ? err : new Error(String(err))
    } finally {
      if (mine === seq) fetching = false
    }
  }

  async function reload(): Promise<void> {
    data = undefined
    error = undefined
    await refetch()
  }

  const set = active.get(key) ?? new SvelteSet<Refetch>()
  set.add(refetch)
  active.set(key, set)
  onDestroy(() => {
    active.get(key)?.delete(refetch)
  })
  void refetch()

  return {
    get data() {
      return data
    },
    get error() {
      return error
    },
    get isLoading() {
      return data === undefined && fetching
    },
    get isError() {
      return error !== undefined
    },
    refetch,
    reload,
  }
}
