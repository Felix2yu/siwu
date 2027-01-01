<script lang="ts">
  import { goto } from '$app/navigation'
  import { resolve } from '$app/paths'
  import {
    ArrowLeft,
    Crosshair,
    Loader2,
    Locate,
    Maximize2,
    Minimize2,
    Play,
    RefreshCw,
    Save,
    Trash2,
  } from '@lucide/svelte'
  import { onMount } from 'svelte'
  import { api } from '../api'
  import { confirm } from '../lib/confirm.svelte'
  import { createQuery, invalidate } from '../lib/query.svelte'
  import type { ArticlePreview, Candidate, FieldSpec, RawItem, Source, Suggestion } from '../types'
  import { MIN_INTERVAL_MIN, intervalMinutes, intervalSeconds } from '../types'
  import ArticlePreviewPane from './ArticlePreviewPane.svelte'
  import Badge from './Badge.svelte'
  import Button from './Button.svelte'
  import Checkbox from './Checkbox.svelte'
  import Field from './Field.svelte'
  import Input from './Input.svelte'
  import PageHead from './PageHead.svelte'
  import Select from './Select.svelte'
  import Switch from './Switch.svelte'
  import TextArea from './TextArea.svelte'
  import { cn } from './ui'

  const FIELD_NAMES = ['title', 'link', 'date', 'summary', 'category', 'content'] as const
  // 兜底列表：服务端 /api/transforms 会返回权威全集
  const OPS = [
    'regex_replace',
    'regex_extract',
    'trim',
    'collapse_ws',
    'lower',
    'upper',
    'strip_prefix',
    'strip_suffix',
    'replace_literal',
    'date_parse',
    'truncate',
    'remove_tags',
    'html_unescape',
  ]

  const TRIGGERS = [
    { value: 'new_entry', label: '有新条目' },
    { value: 'content_changed', label: '内容被修改' },
    { value: 'failure', label: '运行失败' },
    { value: 'recovery', label: '故障恢复' },
    { value: 'silent_empty', label: '连续空跑' },
  ]

  function linesToMap(raw: string): Record<string, string> {
    const out: Record<string, string> = {}
    for (const line of raw.split('\n')) {
      const i = line.indexOf(':')
      if (i <= 0) continue
      const k = line.slice(0, i).trim()
      const v = line.slice(i + 1).trim()
      if (k) out[k] = v
    }
    return out
  }

  function mapToLines(map: Record<string, string> | undefined): string {
    if (!map) return ''
    return Object.entries(map)
      .map(([k, v]) => `${k}: ${v}`)
      .join('\n')
  }

  function emptyField(): FieldSpec {
    return {
      sel: '',
      attr: '',
      absolute: false,
      fallback: [],
      optional: false,
      template: '',
      transforms: [],
    }
  }

  let {
    initial,
    editing,
    id = 0,
  }: {
    initial: Source
    editing: boolean
    id?: number
  } = $props()

  // svelte-ignore state_referenced_locally —— 表单状态只在挂载时取一次（与原 React useState 一致）
  let draft = $state<Source>(initial)
  // svelte-ignore state_referenced_locally
  let headersText = $state(mapToLines(initial.request.headers))
  let sid = $state('')
  let picked = $state('')
  // 预览形态：接口响应渲染成可点选的 JSON 树，HTML 页面才是框选
  let previewKind = $state<'html' | 'json'>('html')
  let previewWarn = $state<string[]>([])
  let previewMeta = $state<{ title: string; bytes: number } | null>(null)
  let suggestion = $state<Suggestion | null>(null)
  let probeItems = $state<RawItem[]>([])
  let probeWarn = $state<string[]>([])
  let message = $state('')
  let busy = $state('')
  let pickTarget = $state<'item' | 'article'>('item')
  // 预览宽度：移动端 H5 按桌面宽度渲染会把列表挤出首屏，必须能切到手机宽度
  let viewWidth = $state<'auto' | '390' | '768'>('auto')
  let expand = $state(false)
  let detail = $state<{ sid: string; url: string; title: string } | null>(null)
  let articleLink = $state('')
  let articlePicked = $state('')
  let articleView = $state<ArticlePreview | null>(null)
  let articleError = $state('')
  let savePending = $state(false)
  let tryPending = $state(false)
  let frame: HTMLIFrameElement | undefined = $state(undefined)

  const targets = createQuery('targets', api.targets)
  const transformOps = createQuery('transforms', api.transforms)

  const ops = $derived(transformOps.data?.ops?.length ? transformOps.data.ops : OPS)
  const isJSON = $derived(draft.kind === 'json')
  const isHTML = $derived(draft.kind === 'html')
  const isPage = $derived(draft.kind === 'page')
  const targetList = $derived(targets.data ?? [])
  const rows = $derived(Array.isArray(probeItems) ? probeItems : [])
  const fieldRows = $derived(
    FIELD_NAMES.map((name) => ({ name, f: draft.extract.fields[name] ?? emptyField() })),
  )
  // 接口响应也走 iframe：预览渲染成可点选的 JSON 树
  const frameSid = $derived(
    pickTarget === 'article' && detail
      ? detail.sid
      : isHTML || isPage || previewKind === 'json'
        ? sid
        : '',
  )

  function patch(fn: (d: Source) => void) {
    const next = structuredClone(draft)
    fn(next)
    draft = next
  }

  async function pickElement(xpath: string, isJSONPick = false) {
    if (pickTarget === 'article') {
      if (!detail) return
      try {
        articlePicked = xpath
        const next = { ...draft.article, content: xpath }
        patch((d) => void (d.article.content = xpath))
        message = '已把选中元素写入正文选择器'
        await runArticlePreview(detail.sid, next)
      } catch (err) {
        message = err instanceof Error ? err.message : '正文抽取失败'
      }
      return
    }
    if (!sid) return
    try {
      busy = 'suggest'
      picked = xpath
      const sug = await api.probeSuggest(sid, xpath, draft.extract.item)
      suggestion = sug
      message = isJSONPick
        ? `已选中 ${xpath}，候选与字段推断见下方`
        : `已选中 <${sug.tag}>，命中候选见右侧`
    } catch (err) {
      message = err instanceof Error ? err.message : '解析选中元素失败'
    } finally {
      busy = ''
    }
  }

  // 以「条目节点」为根重新推断字段，再抽取。框选后点候选、或改完条目选择器都能复用。
  async function inferAndExtract(itemSel: string) {
    let sug = suggestion
    if (sid && picked) {
      try {
        sug = await api.probeSuggest(sid, picked, itemSel)
        suggestion = sug
      } catch {
        /* 推断失败不影响手动填写 */
      }
    }
    const fields = { ...draft.extract.fields }
    if (sug) {
      for (const g of sug.fields) {
        if (!FIELD_NAMES.includes(g.name as (typeof FIELD_NAMES)[number])) continue
        fields[g.name] = { ...(fields[g.name] ?? emptyField()), sel: g.sel, attr: g.attr }
      }
    }
    patch((d) => {
      d.extract.item = itemSel
      d.extract.fields = fields
    })
    await runProbeExtract({ ...draft.extract, item: itemSel, fields }, draft.rules)
  }

  function rememberArticleLink(items: RawItem[] | null | undefined) {
    const link = (items ?? []).find((it) => it.link)?.link
    if (!link) return
    let abs = link
    try {
      abs = new URL(link, draft.url || undefined).toString()
    } catch {
      /* 相对链接补全失败就原样保留 */
    }
    articleLink = articleLink || abs
  }

  async function runArticlePreview(sessionSid = detail?.sid ?? '', spec = draft.article) {
    if (!sessionSid) {
      message = '先点「预览正文」抓取一条详情页'
      return
    }
    try {
      busy = 'article'
      articleError = ''
      const res = await api.probeArticle(sessionSid, spec)
      articleView = res
      const chars = res.content_text.length
      message =
        res.method === 'readability'
          ? `readability 识别到正文，${chars} 字`
          : `正文选择器命中，${chars} 字`
    } catch (err) {
      const text = err instanceof Error ? err.message : '正文抽取失败'
      articleView = null
      articleError = text
      message = text
    } finally {
      busy = ''
    }
  }

  async function openDetail() {
    const link = articleLink.trim()
    if (!link) {
      message = '先填一条详情页地址，或先抽取条目自动带入'
      return
    }
    try {
      busy = 'detail'
      message = ''
      articleError = ''
      articleView = null
      articlePicked = ''
      const res = await api.probeFetch({
        url: link,
        engine: draft.engine,
        headers: linesToMap(headersText),
        cookies: draft.request.cookies,
        proxy: draft.request.proxy,
        wait_ms: draft.request.wait_ms,
        wait_selector: draft.request.wait_selector,
        timeout_sec: draft.request.timeout_sec,
        browser_ws: draft.request.browser_ws,
        charset: draft.request.charset,
      })
      detail = { sid: res.sid, url: res.url, title: res.title }
      pickTarget = 'article'
      message = '详情页已载入：在右侧点选正文容器，或在下方点「重新识别正文」'
      await runArticlePreview(res.sid, draft.article)
    } catch (err) {
      message = err instanceof Error ? err.message : '详情页抓取失败'
    } finally {
      busy = ''
    }
  }

  // 拾取器通过 postMessage 回传选中的元素；Svelte 的闭包读到的永远是最新的
  // draft / pickTarget，不需要 React 那层 useEffectEvent。
  onMount(() => {
    function onMessage(e: MessageEvent) {
      const data = e.data as {
        source?: string
        type?: string
        xpath?: string
        json?: boolean
      } | null
      if (!data || data.source !== 'siwu-picker') return
      // 正文预览可能没经过列表预览，不能用 sid 作为拾取器的前置条件
      if (data.type === 'picked' && data.xpath) void pickElement(data.xpath, !!data.json)
    }
    window.addEventListener('message', onMessage)
    return () => window.removeEventListener('message', onMessage)
  })

  async function fetchPreview() {
    if (!draft.url) {
      message = '先填写页面地址'
      return
    }
    try {
      busy = 'preview'
      message = ''
      const res = await api.probeFetch({
        url: draft.url,
        engine: draft.engine,
        kind: draft.kind,
        api: draft.request.api,
        headers: linesToMap(headersText),
        cookies: draft.request.cookies,
        proxy: draft.request.proxy,
        wait_ms: draft.request.wait_ms,
        wait_selector: draft.request.wait_selector,
        timeout_sec: draft.request.timeout_sec,
        browser_ws: draft.request.browser_ws,
        charset: draft.request.charset,
      })
      sid = res.sid
      previewKind = res.kind === 'json' ? 'json' : 'html'
      previewWarn = res.warnings ?? []
      previewMeta = { title: res.title, bytes: res.bytes }
      suggestion = null
      probeItems = []
      pickTarget = 'item'
      detail = null
      articleView = null
      articleError = ''
      message =
        res.kind === 'json'
          ? '接口响应已展开：点任意一行选中该路径（点 ▸ 展开层级）'
          : '预览已就绪：在右侧页面里点击要监控的条目'
    } catch (err) {
      message = err instanceof Error ? err.message : '抓取失败'
    } finally {
      busy = ''
    }
  }

  async function runProbeExtract(nextExtract = draft.extract, nextRules = draft.rules) {
    if (!sid) return
    try {
      busy = 'extract'
      const res = await api.probeExtract(sid, nextExtract, nextRules)
      const items = (res.items ?? []) as unknown as RawItem[]
      probeItems = items
      rememberArticleLink(items)
      probeWarn = res.warnings ?? []
      message = `抽取命中 ${res.matched} 个节点，产出 ${res.items?.length ?? 0} 条`
      // 只要命中了节点就滚过去：定位看的是 DOM，跟字段填没填全无关
      if (res.matched > 0) scrollToFirstMatch(nextExtract.item)
    } catch (err) {
      message = err instanceof Error ? err.message : '抽取失败'
    } finally {
      busy = ''
    }
  }

  // 让预览 iframe 把第一条命中滚进视野：抽到不等于看得见
  function scrollToFirstMatch(sel = draft.extract.item) {
    if (!sel) return
    frame?.contentWindow?.postMessage({ source: 'siwu-host', type: 'scrollTo', sel }, '*')
  }

  function applyCandidate(c: Candidate) {
    void inferAndExtract(c.xpath)
  }

  function applyFieldGuesses() {
    void inferAndExtract(draft.extract.item)
  }

  async function save() {
    savePending = true
    try {
      const payload = structuredClone(draft)
      payload.request.headers = linesToMap(headersText)
      const res = editing ? await api.updateSource(payload) : await api.createSource(payload)
      // 单源缓存也要回填，否则退出再编辑会拿到保存前的旧值（改间隔后尤其明显）
      invalidate(`source|${res.id}`, 'sources')
      message = `已保存：${res.slug}`
      if (!editing) goto(resolve('/sources/[id]', { id: String(res.id) }))
    } catch (err) {
      message = err instanceof Error ? err.message : '保存失败'
    } finally {
      savePending = false
    }
  }

  async function tryRun() {
    tryPending = true
    try {
      const payload = structuredClone(draft)
      payload.request.headers = linesToMap(headersText)
      const res = await api.tryDraft(payload)
      const items = (res.items ?? []) as unknown as RawItem[]
      probeItems = items
      rememberArticleLink(items)
      probeWarn = res.warnings ?? []
      message = res.error ? `试跑失败：${res.error}` : `试跑完成：${res.found} 条`
    } catch (err) {
      message = err instanceof Error ? err.message : '试跑失败'
    } finally {
      tryPending = false
    }
  }

  async function removeSource() {
    const ok = await confirm({
      title: '删除这个监控源？',
      description: '将同时删除该源、抓取条目与运行记录，此操作不可撤销。',
      confirmLabel: '删除',
      danger: true,
    })
    if (!ok) return
    await api.deleteSource(Number(id))
    invalidate('sources')
    goto(resolve('/'))
  }
</script>

<div class="flex h-full flex-col">
  <PageHead
    title={editing ? `编辑 · ${draft.name || draft.slug}` : '新建监控源'}
    desc="填写地址 → 抓取预览 → 框选条目 → 核对抽取结果 → 保存"
  >
    {#snippet actions()}
      <Button variant="ghost" onclick={() => goto(resolve('/'))}>返回</Button>
      <Button
        variant="default"
        onclick={() => void tryRun()}
        disabled={tryPending || !draft.url}
        title="用当前配置真抓一次，不写库"
      >
        {#if tryPending}
          <Loader2 size={13} class="animate-spin" />
        {:else}
          <Play size={13} />
        {/if}
        试跑
      </Button>
      <Button variant="primary" onclick={() => void save()} disabled={savePending}>
        {#if savePending}
          <Loader2 size={13} class="animate-spin" />
        {:else}
          <Save size={13} />
        {/if}
        保存
      </Button>
    {/snippet}
  </PageHead>

  {#if message}
    <div class="border-b border-line-soft bg-panel/40 px-5 py-1.5 text-[12px] text-muted">
      {message}
    </div>
  {/if}

  <div class="grid min-h-0 flex-1 grid-cols-[minmax(360px,420px)_1fr]">
    <!-- 左：配置 -->
    <div class="min-h-0 overflow-y-auto border-r border-line-soft px-4 py-3">
      <section class="space-y-2">
        <Field label="名称">
          <Input value={draft.name} oninput={(v) => patch((d) => void (d.name = v))} />
        </Field>
        <Field label="页面地址" hint="列表型填列表页；接口型填触发风控的前置页面">
          <Input
            value={draft.url}
            placeholder="https://example.com/news"
            oninput={(v) => patch((d) => void (d.url = v))}
          />
        </Field>
        <div class="grid grid-cols-2 gap-2">
          <Field label="形态">
            <Select
              value={draft.kind}
              onchange={(v) =>
                patch((d) => {
                  d.kind = v as Source['kind']
                  // 切到接口型时先建好 api 骨架，否则下面的输入框改了也不生效
                  if (d.kind === 'json' && !d.request.api) {
                    d.request.api = {
                      url: '',
                      method: 'GET',
                      headers: {},
                      body: '',
                      in_browser: true,
                      wait_ms: 5000,
                    }
                  }
                })}
            >
              <option value="html">列表（HTML）</option>
              <option value="json">接口（JSON）</option>
              <option value="page">整页 / 区域快照</option>
              <option value="rss">已有 RSS</option>
            </Select>
          </Field>
          <Field label="抓取通道">
            <Select
              value={draft.engine}
              onchange={(v) =>
                patch((d) => {
                  d.engine = v as Source['engine']
                })}
            >
              <option value="http">HTTP（快，静态页够用）</option>
              <option value="browser">浏览器（JS 渲染 / 风控）</option>
            </Select>
          </Field>
        </div>
        <div class="flex items-center gap-3 pt-1">
          <Checkbox
            label="启用定时"
            checked={draft.enabled}
            onchange={(next) => patch((d) => void (d.enabled = next))}
          />
          <Field label="间隔（分钟）" class="w-28">
            <Input
              type="number"
              min={MIN_INTERVAL_MIN}
              step={1}
              value={intervalMinutes(draft.policy.interval_sec)}
              oninput={(v) =>
                patch((d) => void (d.policy.interval_sec = intervalSeconds(Number(v))))}
            />
          </Field>
          <Field label="输出条数" class="w-24">
            <Input
              type="number"
              value={draft.policy.max_items}
              oninput={(v) => patch((d) => void (d.policy.max_items = Number(v)))}
            />
          </Field>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <Field label="cron 表达式" hint="如 0 9 * * 1-5，优先于间隔；实际触发会随机延后几分钟">
            <Input
              value={draft.policy.cron}
              placeholder="留空则用间隔"
              class="font-mono text-[12px]"
              oninput={(v) => patch((d) => void (d.policy.cron = v))}
            />
          </Field>
          <Field label="保留天数" hint="0 表示永久保留">
            <Input
              type="number"
              value={draft.policy.retention_days}
              oninput={(v) => patch((d) => void (d.policy.retention_days = Number(v)))}
            />
          </Field>
        </div>
      </section>

      <details class="mt-3 rounded border border-line-soft bg-panel/40 px-3 py-2">
        <summary class="cursor-pointer text-[12px] text-muted">
          抓取参数（请求头 / 等待 / 代理）
        </summary>
        <div class="mt-2 space-y-2">
          <Field label="请求头" hint="每行一条：Key: Value">
            <TextArea
              rows={3}
              value={headersText}
              placeholder="Referer: https://example.com
Accept-Language: zh-CN"
              oninput={(v) => (headersText = v)}
            />
          </Field>
          <div class="grid grid-cols-2 gap-2">
            <Field label="渲染后等待（ms）" hint="浏览器通道有效；0 用默认 3000ms">
              <Input
                type="number"
                value={draft.request.wait_ms}
                oninput={(v) => patch((d) => void (d.request.wait_ms = Number(v)))}
              />
            </Field>
            <Field label="等待选择器">
              <Input
                value={draft.request.wait_selector}
                placeholder="css:.list"
                oninput={(v) => patch((d) => void (d.request.wait_selector = v))}
              />
            </Field>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <Field label="代理" hint="留空走系统环境变量">
              <Input
                value={draft.request.proxy}
                placeholder="http://127.0.0.1:7890"
                class="font-mono text-[12px]"
                oninput={(v) => patch((d) => void (d.request.proxy = v))}
              />
            </Field>
            <Field label="超时（秒）">
              <Input
                type="number"
                value={draft.request.timeout_sec}
                oninput={(v) => patch((d) => void (d.request.timeout_sec = Number(v)))}
              />
            </Field>
          </div>
          <Field label="浏览器 CDP 地址" hint="留空则用本机 Chrome / 全局 SIWU_BROWSER_WS">
            <Input
              value={draft.request.browser_ws}
              placeholder="ws://browser:9222"
              oninput={(v) => patch((d) => void (d.request.browser_ws = v))}
            />
          </Field>
        </div>
      </details>

      {#if isJSON}
        <section class="mt-3 space-y-2 rounded border border-line-soft bg-panel/40 px-3 py-2">
          <p class="text-[11px] tracking-wide text-muted uppercase">接口</p>
          <Field label="API 地址">
            <Input
              value={draft.request.api?.url ?? ''}
              oninput={(v) =>
                patch((d) => {
                  d.request.api = {
                    ...(d.request.api ?? {
                      url: '',
                      method: 'GET',
                      headers: {},
                      body: '',
                      in_browser: true,
                      wait_ms: 5000,
                    }),
                    url: v,
                  }
                })}
            />
          </Field>
          <div class="grid grid-cols-2 gap-2">
            <Field label="方法">
              <Select
                value={draft.request.api?.method ?? 'GET'}
                onchange={(v) =>
                  patch((d) => {
                    if (d.request.api) d.request.api.method = v
                  })}
              >
                <option>GET</option>
                <option>POST</option>
              </Select>
            </Field>
            <Field label="风控等待（ms）">
              <Input
                type="number"
                value={draft.request.api?.wait_ms ?? 5000}
                oninput={(v) =>
                  patch((d) => {
                    if (d.request.api) d.request.api.wait_ms = Number(v)
                  })}
              />
            </Field>
          </div>
          <Checkbox
            label="在浏览器页面上下文里请求（穿透 WAF 签名）"
            checked={draft.request.api?.in_browser ?? false}
            onchange={(next) =>
              patch((d) => {
                if (d.request.api) d.request.api.in_browser = next
              })}
          />
          <Field label="接口请求头" hint="每行一条，如 Origin: https://site">
            <TextArea
              rows={2}
              value={mapToLines(draft.request.api?.headers)}
              oninput={(v) =>
                patch((d) => {
                  if (d.request.api) d.request.api.headers = linesToMap(v)
                })}
            />
          </Field>
          <Field label="item 路径（JSON）">
            <Input
              value={draft.extract.item}
              placeholder="$.data.dataList"
              oninput={(v) => patch((d) => void (d.extract.item = v))}
            />
          </Field>
        </section>
      {/if}

      {#if isPage}
        <section class="mt-3 space-y-2">
          <Field label="监控区域选择器" hint="留空则监控整页">
            <Input
              value={draft.extract.scope}
              placeholder="xpath://div[@id='main']"
              oninput={(v) => patch((d) => void (d.extract.scope = v))}
            />
          </Field>
          <div class="grid grid-cols-2 gap-2">
            <Field label="变化行数阈值" hint="低于该值视为未变化，0=不启用">
              <Input
                type="number"
                value={draft.policy.min_changed_lines}
                oninput={(v) => patch((d) => void (d.policy.min_changed_lines = Number(v)))}
              />
            </Field>
            <Field label="排除区域" hint="每行一个选择器，如 css:.ad">
              <TextArea
                rows={2}
                value={draft.extract.exclude.join('\n')}
                placeholder="css:.sidebar-ad"
                oninput={(v) =>
                  patch((d) => void (d.extract.exclude = v.split('\n').filter(Boolean)))}
              />
            </Field>
          </div>
          <Field label="忽略变化的正则" hint="每行一条，用于剔除访问量、时间戳等噪声">
            <TextArea
              rows={2}
              value={draft.extract.ignore_regex.join('\n')}
              oninput={(v) =>
                patch((d) => void (d.extract.ignore_regex = v.split('\n').filter(Boolean)))}
            />
          </Field>
        </section>
      {/if}

      {#if isHTML || draft.kind === 'rss'}
        <section class="mt-3 space-y-2">
          {#if isHTML}
            <Field label="条目选择器" hint="框选后自动填入；也可手写 xpath: 或 css:">
              <Input
                value={draft.extract.item}
                placeholder="xpath://div[@class='list']//li"
                oninput={(v) => patch((d) => void (d.extract.item = v))}
              />
            </Field>
            <Field label="排除条目" hint="命中这些选择器的条目会被丢弃，如 css:li.ad">
              <TextArea
                rows={2}
                value={draft.extract.exclude.join('\n')}
                oninput={(v) =>
                  patch((d) => void (d.extract.exclude = v.split('\n').filter(Boolean)))}
              />
            </Field>
          {/if}
          <Field label="判重时忽略的正则" hint="每行一条；命中的片段不参与内容哈希，如访问量">
            <TextArea
              rows={2}
              value={draft.extract.normalize.join('\n')}
              oninput={(v) =>
                patch((d) => void (d.extract.normalize = v.split('\n').filter(Boolean)))}
            />
          </Field>
        </section>
      {/if}

      {#if !isPage && draft.kind !== 'rss'}
        <section class="mt-3">
          <div class="mb-1 flex items-center justify-between">
            <p class="text-[11px] tracking-wide text-muted uppercase">字段</p>
            <Button size="sm" variant="ghost" onclick={() => void runProbeExtract()}>
              重新抽取
            </Button>
          </div>
          <div class="space-y-1.5">
            {#each fieldRows as { name, f } (name)}
              <div class="grid grid-cols-[62px_1fr_82px] items-center gap-1.5">
                <span class="font-mono text-[11px] text-muted">{name}</span>
                <Input
                  value={isJSON ? f.template || f.sel : f.sel}
                  placeholder={isJSON ? '$.field 或模板' : 'css:a / .//a'}
                  class="font-mono text-[12px]"
                  oninput={(v) =>
                    patch((d) => {
                      const cur = d.extract.fields[name] ?? emptyField()
                      if (isJSON) {
                        if (v.includes('{')) cur.template = v
                        else {
                          cur.sel = v
                          cur.template = ''
                        }
                      } else {
                        cur.sel = v
                      }
                      d.extract.fields[name] = cur
                    })}
                />
                {#if isJSON}
                  <span class="text-[11px] text-faint">路径</span>
                {:else}
                  <Input
                    value={f.attr}
                    placeholder="href"
                    class="font-mono text-[12px]"
                    oninput={(v) =>
                      patch((d) => {
                        const cur = d.extract.fields[name] ?? emptyField()
                        cur.attr = v
                        d.extract.fields[name] = cur
                      })}
                  />
                {/if}
              </div>
            {/each}
          </div>
        </section>
      {/if}

      <section class="mt-3">
        <div class="mb-1 flex items-center justify-between">
          <p class="text-[11px] tracking-wide text-muted uppercase">清洗规则</p>
          <Button
            size="sm"
            variant="ghost"
            onclick={() =>
              patch((d) => {
                d.rules.push({
                  id: `r${d.rules.length + 1}`,
                  target: ['title'],
                  op: 'regex_replace',
                  pattern: '',
                  replace: '',
                  flags: 'i',
                  value: '',
                  layouts: [],
                  tz: 'Asia/Shanghai',
                  n: 0,
                })
              })}
          >
            + 规则
          </Button>
        </div>
        <div class="space-y-1.5">
          {#if draft.rules.length === 0}
            <p class="text-[11px] text-faint">
              例：去掉标题末尾的 NEW —— 正则 <code class="font-mono">\s*NEW\s*$</code>
              ，替换留空。
            </p>
          {/if}
          {#each draft.rules as r, idx (idx)}
            <div class="rounded border border-line-soft bg-panel/40 p-1.5">
              <div class="flex items-center gap-1.5">
                <Input
                  value={r.id}
                  class="w-20 font-mono text-[11px]"
                  oninput={(v) => patch((d) => void (d.rules[idx]!.id = v))}
                />
                <Select
                  value={r.op}
                  class="w-36 text-[12px]"
                  onchange={(v) => patch((d) => void (d.rules[idx]!.op = v))}
                >
                  {#each ops as op (op)}
                    <option value={op}>{op}</option>
                  {/each}
                </Select>
                <Input
                  value={r.target.join(',')}
                  placeholder="title"
                  class="w-24 font-mono text-[11px]"
                  oninput={(v) =>
                    patch((d) => void (d.rules[idx]!.target = v.split(',').filter(Boolean)))}
                />
                <Button
                  size="sm"
                  variant="ghost"
                  onclick={() => patch((d) => d.rules.splice(idx, 1))}
                >
                  <Trash2 size={12} />
                </Button>
              </div>
              {#if r.op === 'regex_replace' || r.op === 'regex_extract'}
                <div class="mt-1 grid grid-cols-2 gap-1.5">
                  <Input
                    value={r.pattern}
                    placeholder="正则"
                    class="font-mono text-[11px]"
                    oninput={(v) => patch((d) => void (d.rules[idx]!.pattern = v))}
                  />
                  <Input
                    value={r.replace}
                    placeholder="替换为（可空）"
                    class="font-mono text-[11px]"
                    oninput={(v) => patch((d) => void (d.rules[idx]!.replace = v))}
                  />
                </div>
              {/if}
              {#if r.op === 'date_parse'}
                <Input
                  value={r.layouts.join(',')}
                  placeholder="2006-01-02,2006/01/02"
                  class="mt-1 font-mono text-[11px]"
                  oninput={(v) =>
                    patch((d) => void (d.rules[idx]!.layouts = v.split(',').filter(Boolean)))}
                />
              {/if}
              {#if r.op === 'strip_prefix' || r.op === 'strip_suffix' || r.op === 'replace_literal'}
                <Input
                  value={r.value}
                  placeholder="文本"
                  class="mt-1 font-mono text-[11px]"
                  oninput={(v) => patch((d) => void (d.rules[idx]!.value = v))}
                />
              {/if}
            </div>
          {/each}
        </div>
      </section>

      <section class="mt-3 space-y-2 rounded border border-line-soft bg-panel/40 px-3 py-2">
        <p class="text-[11px] tracking-wide text-muted uppercase">过滤与去重</p>
        <div class="grid grid-cols-2 gap-2">
          <Field label="去重策略" hint="内容变更时同步 / 只看新增 / 变更留版本">
            <Select
              value={draft.policy.update_mode}
              onchange={(v) => patch((d) => void (d.policy.update_mode = v))}
            >
              <option value="update">内容变更时更新</option>
              <option value="ignore">只看新增</option>
              <option value="archive">变更留版本</option>
            </Select>
          </Field>
          <Field label="匹配字段">
            <Select
              value={draft.filter.field}
              onchange={(v) => patch((d) => void (d.filter.field = v))}
            >
              <option value="title">标题</option>
              <option value="summary">摘要</option>
              <option value="link">链接</option>
              <option value="category">分类</option>
            </Select>
          </Field>
        </div>
        <Field label="必须包含" hint="每行一条；留空表示不限制">
          <TextArea
            rows={2}
            value={draft.filter.include.join('\n')}
            placeholder="招生"
            oninput={(v) => patch((d) => void (d.filter.include = v.split('\n').filter(Boolean)))}
          />
        </Field>
        <Field label="排除关键词" hint="每行一条；命中即丢弃该条">
          <TextArea
            rows={2}
            value={draft.filter.exclude.join('\n')}
            placeholder="招聘
广告"
            oninput={(v) => patch((d) => void (d.filter.exclude = v.split('\n').filter(Boolean)))}
          />
        </Field>
        <Checkbox
          label="按正则匹配（而不是纯文本包含）"
          checked={draft.filter.regex}
          onchange={(next) => patch((d) => void (d.filter.regex = next))}
        />
      </section>

      {#if !isPage}
        <section class="mt-3 space-y-2 rounded border border-line-soft bg-panel/40 px-3 py-2">
          <Switch
            label="跟进详情页取正文（写入 RSS 正文）"
            checked={draft.article.enabled}
            onchange={(next) => patch((d) => void (d.article.enabled = next))}
          />
          {#if draft.article.enabled}
            <Field label="正文选择器" hint="留空则用 readability 自动识别">
              <Input
                value={draft.article.content}
                placeholder="css:#zoom / xpath://div[@class='article']"
                oninput={(v) => patch((d) => void (d.article.content = v))}
              />
            </Field>
            <div class="flex items-end gap-1.5">
              <Field label="详情页地址（预览用）" class="min-w-0 flex-1">
                <Input
                  value={articleLink}
                  placeholder="https://example.com/news/1"
                  class="font-mono text-[12px]"
                  oninput={(v) => (articleLink = v)}
                />
              </Field>
              <Button
                variant="default"
                onclick={() => void openDetail()}
                disabled={busy === 'detail' || busy === 'article' || !articleLink.trim()}
                title="抓取这条详情页，在右侧预览并点选正文容器"
              >
                {#if busy === 'detail'}
                  <Loader2 size={13} class="animate-spin" />
                {:else}
                  <Crosshair size={13} />
                {/if}
                预览正文
              </Button>
            </div>
            <Switch
              label="选择器未命中时回退 readability"
              checked={draft.article.readability}
              onchange={(next) => patch((d) => void (d.article.readability = next))}
            />
            <details class="rounded border border-line-soft/70 px-2 py-1.5">
              <summary class="cursor-pointer text-[11px] text-muted">正文字段（可选）</summary>
              <div class="mt-1.5 space-y-1.5">
                <Field label="正文标题选择器" hint="留空沿用条目标题">
                  <Input
                    value={draft.article.title}
                    class="font-mono text-[12px]"
                    oninput={(v) => patch((d) => void (d.article.title = v))}
                  />
                </Field>
                <Field label="发布时间选择器" hint="留空沿用列表里的日期">
                  <Input
                    value={draft.article.date}
                    class="font-mono text-[12px]"
                    oninput={(v) => patch((d) => void (d.article.date = v))}
                  />
                </Field>
                <Field label="正文截断字符数" hint="0 表示不截断；只影响纯文本">
                  <Input
                    type="number"
                    value={draft.article.max_chars}
                    oninput={(v) => patch((d) => void (d.article.max_chars = Number(v)))}
                  />
                </Field>
              </div>
            </details>
          {/if}
        </section>
      {/if}

      <section class="mt-3 space-y-2 rounded border border-line-soft bg-panel/40 px-3 py-2">
        <p class="text-[11px] tracking-wide text-muted uppercase">通知</p>
        <div class="flex flex-wrap gap-2">
          {#if targetList.length === 0}
            <span class="text-[11px] text-faint">
              还没有通道，去「通知通道」页添加 ntfy / Telegram / Bark 等地址
            </span>
          {:else}
            {#each targetList as t (t.id)}
              <Checkbox
                label={t.name}
                checked={draft.policy.notify.target_ids.includes(t.id)}
                onchange={(next) =>
                  patch((d) => {
                    const cur = d.policy.notify.target_ids
                    d.policy.notify.target_ids = next
                      ? cur.includes(t.id)
                        ? cur
                        : [...cur, t.id]
                      : cur.filter((id) => id !== t.id)
                  })}
              />
            {/each}
          {/if}
        </div>
        <div class="flex flex-wrap gap-x-3 gap-y-1.5 border-t border-line-soft/60 pt-2">
          {#each TRIGGERS as tr (tr.value)}
            <Checkbox
              label={tr.label}
              checked={draft.policy.notify.triggers.includes(tr.value)}
              onchange={(next) =>
                patch((d) => {
                  const cur = d.policy.notify.triggers
                  d.policy.notify.triggers = next
                    ? cur.includes(tr.value)
                      ? cur
                      : [...cur, tr.value]
                    : cur.filter((v) => v !== tr.value)
                })}
            />
          {/each}
        </div>
        <div class="grid grid-cols-2 gap-2">
          <Field label="发送时机" hint="内容逐条推送，点击进原文；batch/digest 只是延后发送">
            <Select
              value={draft.policy.notify.timing}
              onchange={(v) => patch((d) => void (d.policy.notify.timing = v))}
            >
              <option value="immediate">立即</option>
              <option value="batch">合并（30 秒窗口）</option>
              <option value="digest">每日汇总</option>
            </Select>
          </Field>
          <Field label="内容详略" hint="无论哪档都会带可点击原文链接">
            <Select
              value={draft.policy.notify.detail}
              onchange={(v) => patch((d) => void (d.policy.notify.detail = v))}
            >
              <option value="none">只发标题</option>
              <option value="summary">标题 + 摘要</option>
              <option value="full">标题 + 全文</option>
            </Select>
          </Field>
        </div>
        {#if draft.policy.notify.timing === 'digest'}
          <Field label="汇总时刻" hint="每天这个时间把当天变化合成一条消息">
            <Input
              type="time"
              value={draft.policy.notify.digest_at}
              oninput={(v) => patch((d) => void (d.policy.notify.digest_at = v))}
            />
          </Field>
        {/if}
        <div class="grid grid-cols-2 gap-2">
          <Field label="静默时段" hint="如 22:00-08:00，故障通知不受限">
            <Input
              value={draft.policy.notify.quiet_hours}
              placeholder="22:00-08:00"
              class="font-mono text-[12px]"
              oninput={(v) => patch((d) => void (d.policy.notify.quiet_hours = v))}
            />
          </Field>
          <Field label="空跑告警阈值" hint="连续多少次 0 命中算静默失效">
            <Input
              type="number"
              value={draft.policy.notify.silent_after}
              oninput={(v) => patch((d) => void (d.policy.notify.silent_after = Number(v)))}
            />
          </Field>
        </div>
        <Field label="同源节流（秒）" hint="窗口内同源只发一次；故障与恢复不受此限制">
          <Input
            type="number"
            value={draft.policy.notify.throttle_sec}
            oninput={(v) => patch((d) => void (d.policy.notify.throttle_sec = Number(v)))}
          />
        </Field>
      </section>
    </div>

    <!-- 右：预览 / 抽取结果 -->
    <div class="flex min-h-0 flex-col">
      <div class="flex items-center gap-2 border-b border-line-soft px-4 py-2">
        {#if pickTarget === 'item' && (isHTML || isPage || isJSON)}
          <Button onclick={() => void fetchPreview()} disabled={busy === 'preview' || !draft.url}>
            {#if busy === 'preview'}
              <Loader2 size={13} class="animate-spin" />
            {:else}
              <RefreshCw size={13} />
            {/if}
            抓取预览
          </Button>
          <Button
            variant="ghost"
            onclick={() => void runProbeExtract()}
            disabled={!sid || busy === 'extract'}
            title={previewKind === 'json'
              ? '用当前 item 路径在接口响应上抽取'
              : '用当前选择器在预览 DOM 上抽取'}
          >
            <Crosshair size={13} /> 按当前选择器抽取
          </Button>
          <Button
            variant="ghost"
            onclick={() => scrollToFirstMatch()}
            disabled={!sid || !draft.extract.item}
            title={previewKind === 'json'
              ? '滚动到 item 路径所在的行'
              : '把第一条命中滚进视野（移动端页面列表常在首屏之外）'}
          >
            <Locate size={13} /> 定位首条
          </Button>
          {#if previewKind !== 'json'}
            <Select
              value={viewWidth}
              onchange={(v) => (viewWidth = v as typeof viewWidth)}
              class="w-[86px]"
              title="预览宽度：移动端 H5 用「手机」才不会被桌面布局挤走内容"
            >
              <option value="auto">全宽</option>
              <option value="390">手机</option>
              <option value="768">平板</option>
            </Select>
          {/if}
          {#if previewKind !== 'json'}
            <Button
              variant="ghost"
              onclick={() => (expand = !expand)}
              title={expand
                ? '收起预览，回到抽取结果'
                : '放大预览：移动端页面顶部有吸顶筛选栏，面板太矮会挡住列表'}
              class="shrink-0"
            >
              {#if expand}
                <Minimize2 size={13} />
              {:else}
                <Maximize2 size={13} />
              {/if}
              {expand ? '收起' : '放大'}
            </Button>
          {/if}
        {/if}
        {#if pickTarget === 'article' && detail}
          <Button variant="ghost" onclick={() => (pickTarget = 'item')}>
            <ArrowLeft size={13} /> 返回列表预览
          </Button>
          <Button
            variant="ghost"
            onclick={() => void runArticlePreview()}
            disabled={busy === 'article'}
            title="用当前正文选择器在详情页上重新识别"
          >
            {#if busy === 'article'}
              <Loader2 size={13} class="animate-spin" />
            {:else}
              <RefreshCw size={13} />
            {/if}
            重新识别正文
          </Button>
        {/if}
        <span class="ml-auto truncate font-mono text-[11px] text-faint">
          {pickTarget === 'article' && detail
            ? `${detail.title || '（无标题）'} · 详情页`
            : previewMeta
              ? `${previewMeta.title || '（无标题）'} · ${(previewMeta.bytes / 1024).toFixed(1)} KB`
              : ''}
          {pickTarget === 'item' && sid ? ` · sid ${sid.slice(0, 6)}` : ''}
        </span>
      </div>

      <div class="relative flex min-h-0 flex-1 justify-center overflow-hidden bg-void">
        {#if previewWarn.length}
          <div
            class="absolute inset-x-0 top-0 z-10 border-b border-warn/40 bg-warn/10 px-4 py-1.5 text-[11px] leading-relaxed text-warn"
          >
            {#each previewWarn as w (w)}
              <div>{w}</div>
            {/each}
          </div>
        {/if}
        {#if frameSid}
          <iframe
            bind:this={frame}
            title="preview"
            src={`/api/preview/${frameSid}`}
            sandbox="allow-scripts"
            class="h-full border-0 bg-white"
            style={viewWidth === 'auto' ? 'width: 100%' : `width: ${viewWidth}px`}
          ></iframe>
        {:else}
          <div
            class="flex h-full items-center justify-center px-6 text-center text-[12px] text-faint"
          >
            {#if isHTML || isPage}
              填好地址后点「抓取预览」，在页面里点击要监控的条目（悬停高亮，↑ 选父级，↓ 选子级）
            {:else if draft.kind === 'json'}
              填好 API 地址后点「抓取预览」，在右侧接口响应里点选字段路径（点 ▸ 展开层级）
            {:else if draft.article.enabled}
              在左侧「正文」区填一条详情页地址，点「预览正文」，就能在右侧点选正文容器
            {:else}
              订阅转发不需要框选：填好地址后点右上「试跑」，能解析就行
            {/if}
          </div>
        {/if}
      </div>

      <div
        class={cn(
          'flex min-h-[200px] shrink-0 flex-col overflow-auto border-t border-line-soft',
          expand ? 'hidden' : 'h-[40%]',
        )}
      >
        {#if pickTarget === 'article'}
          <ArticlePreviewPane
            view={articleView}
            error={articleError}
            picked={articlePicked}
            {busy}
          />
        {:else}
          {#if suggestion}
            <div class="border-b border-line-soft px-4 py-2">
              <div class="mb-1 flex items-center gap-2">
                <span class="text-[11px] tracking-wide text-muted uppercase">候选选择器</span>
                <Button size="sm" variant="ghost" onclick={applyFieldGuesses}>套用字段推断</Button>
              </div>
              <div class="flex flex-wrap gap-1.5">
                {#each suggestion.candidates as c (`${c.kind}-${c.xpath}`)}
                  <button
                    type="button"
                    onclick={() => applyCandidate(c)}
                    class={cn(
                      'rounded border px-2 py-1 text-left font-mono text-[11px]',
                      draft.extract.item === c.xpath
                        ? 'border-accent/60 bg-accent/10 text-accent'
                        : 'border-line text-muted hover:border-muted',
                    )}
                    title={c.xpath}
                  >
                    {c.label} · 命中 {c.count}
                  </button>
                {/each}
              </div>
              {#if suggestion.fields.length}
                <div class="mt-1.5 flex flex-wrap gap-1.5 text-[11px] text-faint">
                  字段推断：
                  {#each suggestion.fields as f (f.name)}
                    <span class="font-mono">
                      {f.name}=<span class="text-muted">{f.text.slice(0, 16) || f.sel}</span>
                    </span>
                  {/each}
                </div>
              {/if}
            </div>
          {/if}

          <div class="flex items-center justify-between gap-2 px-4 py-1.5">
            <p class="shrink-0 text-[11px] tracking-wide text-muted uppercase">
              抽取结果 <span class="font-mono text-faint">{rows.length}</span>
            </p>
            {#if probeWarn.length}
              <div
                class="flex min-w-0 flex-wrap items-center justify-end gap-1"
                title={probeWarn.join('\n')}
              >
                {#each probeWarn.slice(0, 6) as w (w)}
                  <Badge tone="warn">{w}</Badge>
                {/each}
                {#if probeWarn.length > 6}
                  <span class="shrink-0 text-[11px] text-faint">+{probeWarn.length - 6}</span>
                {/if}
              </div>
            {/if}
          </div>
          {#if rows.length === 0}
            <p class="px-4 pb-4 text-[12px] text-faint">
              还没有结果。先框选条目，或点「按当前选择器抽取」。
            </p>
          {:else}
            <table class="w-full border-collapse text-[12px]">
              <thead class="text-[11px] text-faint">
                <tr class="border-b border-line-soft">
                  <th class="px-4 py-1 text-left font-normal">标题</th>
                  <th class="px-2 py-1 text-left font-normal">日期</th>
                  <th class="px-2 py-1 text-left font-normal">链接</th>
                </tr>
              </thead>
              <tbody>
                {#each rows.slice(0, 30) as it, i (i)}
                  <tr class="border-b border-line-soft/50">
                    <td class="max-w-[280px] truncate px-4 py-1">{it.title || '—'}</td>
                    <td class="px-2 py-1 font-mono text-[11px] whitespace-nowrap text-muted">
                      {String(it.date || '—').slice(0, 19)}
                    </td>
                    <td class="max-w-[320px] truncate px-2 py-1 font-mono text-[11px] text-faint">
                      {it.link}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          {/if}
        {/if}
      </div>
    </div>
  </div>
  {#if editing}
    <div class="border-t border-line-soft px-5 py-2">
      <Button variant="danger" size="sm" onclick={() => void removeSource()}>
        <Trash2 size={12} /> 删除此源
      </Button>
    </div>
  {/if}
</div>
