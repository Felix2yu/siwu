import type {
  AppSettings,
  ArticlePreview,
  Candidate,
  Entry,
  RawItem,
  RunOutcome,
  RunRow,
  Source,
  SourceDefaults,
  SourceView,
  Stats,
  Suggestion,
  Target,
} from './types'
import { ApiError as TransportApiError, createHttpClient } from './http-client'
import type { RequestOptions, ResponseContext } from './http-client'

// 传输层（30s 超时、调用方 AbortSignal 合并、断网/超时归一、统一读 body）来自
// web-presets 逐字节同步的 ./http-client.ts；这里只适配思晤自有的错误 envelope
// （{"error": "..."}）与历史返回约定（空 body -> null，非 JSON -> 原始文本）。
const client = createHttpClient({
  resolveErrorMessage: ({ json, status }) => {
    if (json && typeof json === 'object' && 'error' in json) {
      return String((json as { error: unknown }).error)
    }
    return `请求失败（HTTP ${status}）`
  },
  // 思晤旧实现对空响应体返回 null（而非 undefined），保持调用方契约不变。
  normalize: normalizeData,
})

function normalizeData<T>(ctx: ResponseContext): T {
  if (ctx.text === '') return null as T
  return (ctx.jsonOk ? ctx.json : ctx.text) as T
}

async function req<T>(path: string, init?: RequestOptions): Promise<T> {
  const headers = new Headers(init?.headers)
  // 与旧实现一致：仅在有请求体且未显式指定 Content-Type 时补 JSON 头。
  if (init?.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  try {
    return await client.request<T>(path, { ...init, headers })
  } catch (err) {
    // 页面与既有测试按普通 Error + message 消费（不依赖 ApiError 子类），在此归一；
    // cause 保留传输层 ApiError（含 status/code/body），既满足 preserve-caught-error 也便于排查。
    if (err instanceof TransportApiError) throw new Error(err.message, { cause: err })
    throw err
  }
}

export const api = {
  me: () => req<{ authenticated: boolean; auth_required: boolean }>('/api/me'),
  login: (password: string) =>
    req<{ ok: boolean }>('/api/login', { method: 'POST', body: JSON.stringify({ password }) }),
  logout: () => req<{ ok: boolean }>('/api/logout', { method: 'POST' }),

  sources: () => req<SourceView[]>('/api/sources'),
  source: (id: number) => req<SourceView>(`/api/sources/${id}`),
  createSource: (s: Source) =>
    req<SourceView>('/api/sources', { method: 'POST', body: JSON.stringify(s) }),
  updateSource: (s: Source) =>
    req<SourceView>(`/api/sources/${s.id}`, { method: 'PUT', body: JSON.stringify(s) }),
  deleteSource: (id: number) => req<{ ok: boolean }>(`/api/sources/${id}`, { method: 'DELETE' }),
  runSource: (id: number) =>
    req<RunOutcome>(`/api/sources/${id}/run`, { method: 'POST', body: '{}' }),
  tryDraft: (s: Source) =>
    req<{ items: RawItem[] | null; found: number; warnings: string[] | null; error?: string }>(
      '/api/try',
      {
        method: 'POST',
        body: JSON.stringify(s),
      },
    ),

  entries: (id: number, limit = 50, offset = 0) =>
    req<{ items: Entry[] | null; total: number }>(
      `/api/sources/${id}/entries?limit=${limit}&offset=${offset}`,
    ),
  deleteEntry: (id: number) => req<{ ok: boolean }>(`/api/entries/${id}`, { method: 'DELETE' }),
  runs: (sourceId = 0, limit = 50) =>
    req<RunRow[]>(`/api/runs?source_id=${sourceId}&limit=${limit}`),
  stats: () => req<Stats>('/api/stats'),
  transforms: () => req<{ ops: string[] }>('/api/transforms'),
  flushNotify: () => req<{ ok: boolean }>('/api/notify/flush', { method: 'POST', body: '{}' }),
  opmlUrl: '/api/export/opml',

  settings: () => req<AppSettings>('/api/settings'),
  saveSettings: (defaults: SourceDefaults) =>
    req<{ defaults: SourceDefaults }>('/api/settings', {
      method: 'PUT',
      body: JSON.stringify({ defaults }),
    }),

  probeFetch: (body: {
    url: string
    engine: string
    kind?: string
    api?: {
      url: string
      method?: string
      headers?: Record<string, string>
      body?: string
      in_browser?: boolean
      wait_ms?: number
    }
    headers?: Record<string, string>
    cookies?: Record<string, string>
    proxy?: string
    wait_ms?: number
    wait_selector?: string
    timeout_sec?: number
    browser_ws?: string
    charset?: string
  }) =>
    req<{
      sid: string
      url: string
      title: string
      bytes: number
      kind: string
      warnings: string[] | null
    }>('/api/probe/fetch', {
      method: 'POST',
      body: JSON.stringify(body),
      // 探针可能驱动浏览器、按 timeout_sec 长时间抓取，服务端已有界；不套统一 30s。
      timeoutMs: 0,
    }),
  probeArticle: (sid: string, article: Source['article']) =>
    req<ArticlePreview>('/api/probe/article', {
      method: 'POST',
      body: JSON.stringify({ sid, article }),
      timeoutMs: 0,
    }),
  probeExtract: (sid: string, extract: Source['extract'], rules: Source['rules']) =>
    req<{ items: RawItem[] | null; matched: number; warnings: string[] | null }>(
      '/api/probe/extract',
      {
        method: 'POST',
        body: JSON.stringify({ sid, extract, rules }),
        timeoutMs: 0,
      },
    ),
  probeSuggest: (sid: string, xpath: string, item = '') =>
    req<Suggestion>('/api/probe/suggest', {
      method: 'POST',
      body: JSON.stringify({ sid, xpath, item }),
      timeoutMs: 0,
    }),
  probeCount: (sid: string, selector: string) =>
    req<{ count: number; samples: string[] | null }>('/api/probe/count', {
      method: 'POST',
      body: JSON.stringify({ sid, selector }),
      timeoutMs: 0,
    }),

  targets: () => req<Target[]>('/api/targets'),
  createTarget: (t: { name: string; url: string }) =>
    req<Target>('/api/targets', { method: 'POST', body: JSON.stringify({ ...t, enabled: true }) }),
  updateTarget: (t: { id: number; name: string; url?: string; enabled: boolean }) =>
    req<{ ok: boolean }>(`/api/targets/${t.id}`, { method: 'PUT', body: JSON.stringify(t) }),
  deleteTarget: (id: number) => req<{ ok: boolean }>(`/api/targets/${id}`, { method: 'DELETE' }),
  testTargets: (body: { url?: string; ids?: number[] }) =>
    req<{ ok: boolean; sent: number }>('/api/targets/test', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  schemas: () => req<{ schemas: string[] }>('/api/schemas'),
}

export type { Candidate }
