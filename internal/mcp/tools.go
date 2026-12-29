package mcp

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Felix2yu/siwu/internal/httpapi"
	"github.com/Felix2yu/siwu/internal/model"
	"github.com/Felix2yu/siwu/internal/scheduler"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// 以下 *_in 结构是工具入参的镜像：与 model 字段一一对应，但全部带 omitempty
// （SDK 按 omitempty 判定非必填字段），并在 handler 内转成 model 类型后复用
// httpapi.NormalizeSource 校验与 store/pipeline 领域层逻辑。

type apiIn struct {
	URL       string            `json:"url,omitempty" jsonschema:"接口地址"`
	Method    string            `json:"method,omitempty" jsonschema:"HTTP 方法，缺省 GET"`
	Headers   map[string]string `json:"headers,omitempty" jsonschema:"请求头"`
	Body      string            `json:"body,omitempty" jsonschema:"请求体"`
	InBrowser bool              `json:"in_browser,omitempty" jsonschema:"是否在已加载页面的浏览器上下文里发请求"`
	WaitMS    int               `json:"wait_ms,omitempty" jsonschema:"请求前等待毫秒数"`
}

type requestIn struct {
	Headers      map[string]string `json:"headers,omitempty" jsonschema:"请求头"`
	Cookies      map[string]string `json:"cookies,omitempty" jsonschema:"Cookie 键值"`
	Proxy        string            `json:"proxy,omitempty" jsonschema:"代理地址"`
	TimeoutSec   int               `json:"timeout_sec,omitempty" jsonschema:"整次抓取超时秒数，缺省 20 / 预览缺省 45"`
	Charset      string            `json:"charset,omitempty" jsonschema:"页面字符集"`
	BrowserWS    string            `json:"browser_ws,omitempty" jsonschema:"覆盖全局 CDP 地址"`
	WaitMS       int               `json:"wait_ms,omitempty" jsonschema:"浏览器渲染后额外等待毫秒数"`
	WaitSelector string            `json:"wait_selector,omitempty" jsonschema:"等到该选择器出现再取内容"`
	API          *apiIn            `json:"api,omitempty" jsonschema:"接口型源的 API 规格"`
}

type fieldIn struct {
	Sel        string   `json:"sel,omitempty" jsonschema:"取值选择器（html）或 JSON 路径（json 型，以 $ 开头）"`
	Attr       string   `json:"attr,omitempty" jsonschema:"取节点属性名，如 href；留空取文本"`
	Absolute   bool     `json:"absolute,omitempty" jsonschema:"相对链接是否转成绝对地址"`
	Fallback   []string `json:"fallback,omitempty" jsonschema:"备用选择器列表"`
	Optional   bool     `json:"optional,omitempty" jsonschema:"字段缺失时是否允许为空"`
	Template   string   `json:"template,omitempty" jsonschema:"模板字符串（可引用其他字段）"`
	Transforms []string `json:"transforms,omitempty" jsonschema:"引用的清洗规则 ID 列表"`
}

type extractIn struct {
	Item        string             `json:"item,omitempty" jsonschema:"条目选择器（html 型）或以 $ 开头的 JSON 路径（json 型）"`
	Limit       int                `json:"limit,omitempty" jsonschema:"最多取多少条，缺省 50"`
	Fields      map[string]fieldIn `json:"fields,omitempty" jsonschema:"字段取值规则，常用 title/link/date/summary/category/content/guid"`
	Scope       string             `json:"scope,omitempty" jsonschema:"page 型的监控区域选择器"`
	Exclude     []string           `json:"exclude,omitempty" jsonschema:"要排除的条目选择器"`
	Normalize   []string           `json:"normalize,omitempty" jsonschema:"归一化正则（替换为空后再算哈希）"`
	IgnoreRegex []string           `json:"ignore_regex,omitempty" jsonschema:"命中即忽略条目的正则"`
}

type ruleIn struct {
	ID      string   `json:"id,omitempty" jsonschema:"规则 ID（字段 transforms 引用它）"`
	Target  []string `json:"target,omitempty" jsonschema:"作用的字段名列表"`
	Op      string   `json:"op,omitempty" jsonschema:"算子，见资源 siwu://transforms"`
	Pattern string   `json:"pattern,omitempty" jsonschema:"正则或查找模式"`
	Replace string   `json:"replace,omitempty" jsonschema:"替换内容"`
	Flags   string   `json:"flags,omitempty" jsonschema:"正则标志"`
	Value   string   `json:"value,omitempty" jsonschema:"模板/字面量值"`
	Layouts []string `json:"layouts,omitempty" jsonschema:"日期解析的候选布局"`
	TZ      string   `json:"tz,omitempty" jsonschema:"日期解析时区"`
	N       int      `json:"n,omitempty" jsonschema:"截断长度等数值参数"`
}

type filterIn struct {
	Include []string `json:"include,omitempty" jsonschema:"包含关键词/正则"`
	Exclude []string `json:"exclude,omitempty" jsonschema:"排除关键词/正则"`
	Field   string   `json:"field,omitempty" jsonschema:"过滤作用的字段"`
	Regex   bool     `json:"regex,omitempty" jsonschema:"是否按正则解释"`
}

type articleIn struct {
	Enabled     bool   `json:"enabled,omitempty" jsonschema:"是否跟进详情页取正文"`
	Content     string `json:"content,omitempty" jsonschema:"正文选择器"`
	Title       string `json:"title,omitempty" jsonschema:"正文标题选择器"`
	Date        string `json:"date,omitempty" jsonschema:"正文时间选择器"`
	Readability bool   `json:"readability,omitempty" jsonschema:"是否用 Readability 兜底抽正文"`
	MaxChars    int    `json:"max_chars,omitempty" jsonschema:"正文最大字符数"`
}

type notifyPolicyIn struct {
	Triggers    []string `json:"triggers,omitempty" jsonschema:"触发条件：new_entry / content_changed / failure / recovery / silent_empty"`
	Timing      string   `json:"timing,omitempty" jsonschema:"通知时机：immediate / batch / digest"`
	TargetIDs   []int64  `json:"target_ids,omitempty" jsonschema:"通知目标 ID 列表"`
	ThrottleSec int      `json:"throttle_sec,omitempty" jsonschema:"节流秒数"`
	Detail      string   `json:"detail,omitempty" jsonschema:"详略：none / summary / full"`
	QuietHours  string   `json:"quiet_hours,omitempty" jsonschema:"静默时段，格式 HH:MM-HH:MM"`
	DigestAt    string   `json:"digest_at,omitempty" jsonschema:"digest 模式的汇总时刻 HH:MM"`
	SilentAfter int      `json:"silent_after,omitempty" jsonschema:"连续多少次空跑算静默失效"`
}

type policyIn struct {
	IntervalSec     int            `json:"interval_sec,omitempty" jsonschema:"抓取间隔秒数"`
	Cron            string         `json:"cron,omitempty" jsonschema:"cron 表达式（非空时优先于 interval_sec）"`
	MaxItems        int            `json:"max_items,omitempty" jsonschema:"每次最多处理条目数"`
	RetentionDays   int            `json:"retention_days,omitempty" jsonschema:"条目保留天数，0 表示不清理"`
	MinChangedLines int            `json:"min_changed_lines,omitempty" jsonschema:"整页快照判定变化的最小行数"`
	UpdateMode      string         `json:"update_mode,omitempty" jsonschema:"去重策略：ignore / update / archive"`
	Notify          notifyPolicyIn `json:"notify,omitempty" jsonschema:"通知策略"`
}

// sourceIn 是监控源配置入参；id 必填仅对更新有意义。
type sourceIn struct {
	ID      int64     `json:"id,omitempty" jsonschema:"监控源 ID（source_update 必填，其它工具忽略）"`
	Slug    string    `json:"slug,omitempty" jsonschema:"订阅路径片段，留空按名称或域名推导；更新时留空沿用原值"`
	Name    string    `json:"name,omitempty" jsonschema:"名称（必填）"`
	Kind    string    `json:"kind,omitempty" jsonschema:"抽取形态：html（列表）/ page（整页快照）/ json（接口）/ rss，缺省 html"`
	URL     string    `json:"url,omitempty" jsonschema:"监控页面地址（必填）"`
	Engine  string    `json:"engine,omitempty" jsonschema:"抓取通道：http 或 browser，缺省 http"`
	Enabled bool      `json:"enabled,omitempty" jsonschema:"是否启用定时抓取"`
	Request requestIn `json:"request,omitempty" jsonschema:"抓取参数"`
	Extract extractIn `json:"extract,omitempty" jsonschema:"抽取规则"`
	Rules   []ruleIn  `json:"rules,omitempty" jsonschema:"清洗规则列表"`
	Filter  filterIn  `json:"filter,omitempty" jsonschema:"关键词/正则过滤"`
	Article articleIn `json:"article,omitempty" jsonschema:"正文跟进设置"`
	Policy  policyIn  `json:"policy,omitempty" jsonschema:"调度、去重与通知策略"`
}

func (in sourceIn) toSource() model.Source {
	src := model.Source{
		ID:      in.ID,
		Slug:    in.Slug,
		Name:    in.Name,
		Kind:    model.Kind(in.Kind),
		URL:     in.URL,
		Engine:  model.Engine(in.Engine),
		Enabled: in.Enabled,
		Request: model.Request{
			Headers: in.Request.Headers, Cookies: in.Request.Cookies, Proxy: in.Request.Proxy,
			TimeoutSec: in.Request.TimeoutSec, Charset: in.Request.Charset,
			BrowserWS: in.Request.BrowserWS, WaitMS: in.Request.WaitMS,
			WaitSelector: in.Request.WaitSelector,
		},
		Extract: toExtract(in.Extract),
		Rules:   toRules(in.Rules),
		Filter: model.Filter{
			Include: in.Filter.Include, Exclude: in.Filter.Exclude,
			Field: in.Filter.Field, Regex: in.Filter.Regex,
		},
		Article: model.Article{
			Enabled: in.Article.Enabled, Content: in.Article.Content, Title: in.Article.Title,
			Date: in.Article.Date, Readability: in.Article.Readability, MaxChars: in.Article.MaxChars,
		},
		Policy: model.Policy{
			IntervalSec: in.Policy.IntervalSec, Cron: in.Policy.Cron,
			MaxItems: in.Policy.MaxItems, RetentionDays: in.Policy.RetentionDays,
			MinChangedLines: in.Policy.MinChangedLines, UpdateMode: in.Policy.UpdateMode,
			Notify: model.NotifyPolicy{
				Triggers: in.Policy.Notify.Triggers, Timing: in.Policy.Notify.Timing,
				TargetIDs: in.Policy.Notify.TargetIDs, ThrottleSec: in.Policy.Notify.ThrottleSec,
				Detail: in.Policy.Notify.Detail, QuietHours: in.Policy.Notify.QuietHours,
				DigestAt: in.Policy.Notify.DigestAt, SilentAfter: in.Policy.Notify.SilentAfter,
			},
		},
	}
	if in.Request.API != nil {
		src.Request.API = &model.APISpec{
			URL: in.Request.API.URL, Method: in.Request.API.Method,
			Headers: in.Request.API.Headers, Body: in.Request.API.Body,
			InBrowser: in.Request.API.InBrowser, WaitMS: in.Request.API.WaitMS,
		}
	}
	return src
}

func fieldMap(in map[string]fieldIn) map[string]model.Field {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]model.Field, len(in))
	for name, f := range in {
		out[name] = model.Field{
			Sel: f.Sel, Attr: f.Attr, Absolute: f.Absolute, Fallback: f.Fallback,
			Optional: f.Optional, Template: f.Template, Transforms: f.Transforms,
		}
	}
	return out
}

func toExtract(in extractIn) model.Extract {
	return model.Extract{
		Item: in.Item, Limit: in.Limit, Fields: fieldMap(in.Fields), Scope: in.Scope,
		Exclude: in.Exclude, Normalize: in.Normalize, IgnoreRegex: in.IgnoreRegex,
	}
}

func toRules(in []ruleIn) []model.Rule {
	if len(in) == 0 {
		return nil
	}
	out := make([]model.Rule, 0, len(in))
	for _, r := range in {
		out = append(out, model.Rule{
			ID: r.ID, Target: r.Target, Op: r.Op, Pattern: r.Pattern,
			Replace: r.Replace, Flags: r.Flags, Value: r.Value,
			Layouts: r.Layouts, TZ: r.TZ, N: r.N,
		})
	}
	return out
}

// probeFetchIn 是试抓参数，与 POST /api/probe/fetch 同构。
type probeFetchIn struct {
	URL          string            `json:"url" jsonschema:"要抓取的页面或接口地址"`
	Engine       string            `json:"engine,omitempty" jsonschema:"抓取通道：http 或 browser，缺省 http"`
	Kind         string            `json:"kind,omitempty" jsonschema:"预览类型：html / page / json，缺省 html"`
	API          *apiIn            `json:"api,omitempty" jsonschema:"接口型源的 API 规格（json 型预览用）"`
	Headers      map[string]string `json:"headers,omitempty" jsonschema:"请求头"`
	Cookies      map[string]string `json:"cookies,omitempty" jsonschema:"Cookie 键值"`
	Proxy        string            `json:"proxy,omitempty" jsonschema:"代理地址"`
	WaitMS       int               `json:"wait_ms,omitempty" jsonschema:"浏览器渲染后额外等待毫秒数"`
	WaitSelector string            `json:"wait_selector,omitempty" jsonschema:"等到该选择器出现再取内容"`
	TimeoutSec   int               `json:"timeout_sec,omitempty" jsonschema:"整次抓取超时秒数，缺省 45"`
	BrowserWS    string            `json:"browser_ws,omitempty" jsonschema:"覆盖全局 CDP 地址"`
	Charset      string            `json:"charset,omitempty" jsonschema:"页面字符集"`
}

// registerTools 注册全部 MCP 工具。读工具无副作用；写工具复用既有校验与调度逻辑，
// 试跑类工具始终 dryRun；删除源要求 confirm 二次确认。
func (d *Deps) registerTools(s *sdkmcp.Server) {
	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "sources_list",
		Description: "列出全部监控源：配置摘要、条目数、订阅地址（RSS/Atom/JSON）与最近运行状态",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, _ struct{}) (*sdkmcp.CallToolResult, Result, error) {
		list, err := d.Store.ListSources()
		if err != nil {
			return d.result(nil, err)
		}
		out := make([]sourceView, 0, len(list))
		for _, src := range list {
			out = append(out, d.view(src))
		}
		return d.result(out, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "source_get",
		Description: "读取单个监控源的完整配置（抓取参数、抽取字段、清洗规则、过滤、策略）与订阅地址",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in struct {
		ID int64 `json:"id" jsonschema:"监控源 ID"`
	}) (*sdkmcp.CallToolResult, Result, error) {
		src, err := d.Store.GetSource(in.ID)
		if err != nil {
			return d.result(nil, fmt.Errorf("源不存在 (id=%d)", in.ID))
		}
		return d.result(d.view(src), nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name: "source_create",
		Description: "新建监控源。配置结构与 REST 一致（字段含义见资源 siwu://transforms）：" +
			"html 型需 extract.item 选择器与至少 title/link 字段；json 型需 request.api.url 与以 $ 开头的 extract.item；" +
			"建议先用 probe_fetch / probe_suggest 探索页面，再用 try_draft 试跑确认命中数后再保存",
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in sourceIn) (*sdkmcp.CallToolResult, Result, error) {
		src := in.toSource()
		src.ID = 0
		if err := httpapi.NormalizeSource(&src); err != nil {
			return d.result(nil, err)
		}
		if err := d.Store.SaveSource(&src); err != nil {
			return d.result(nil, fmt.Errorf("保存失败（slug 可能重复）: %w", err))
		}
		if d.Scheduler != nil {
			d.Scheduler.Kick()
		}
		return d.result(d.view(src), nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name: "source_update",
		Description: "整体更新监控源配置（需带 id，其余字段语义同 source_create；写入前先 Normalize 校验）。" +
			"修改抓取间隔或 cron 时从现在重排下次运行时间",
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in sourceIn) (*sdkmcp.CallToolResult, Result, error) {
		if in.ID <= 0 {
			return d.result(nil, errors.New("id 必填"))
		}
		old, err := d.Store.GetSource(in.ID)
		if err != nil {
			return d.result(nil, fmt.Errorf("源不存在 (id=%d)", in.ID))
		}
		src := in.toSource()
		src.CreatedAt = old.CreatedAt
		src.LastRunAt = old.LastRunAt
		src.Failures = old.Failures
		if strings.TrimSpace(src.Slug) == "" {
			src.Slug = old.Slug
		}
		if err := httpapi.NormalizeSource(&src); err != nil {
			return d.result(nil, err)
		}
		src.NextRunAt = old.NextRunAt
		if src.Enabled && scheduleChanged(old, src) {
			src.NextRunAt = scheduler.NextAfter(src, time.Now()).Unix()
		}
		if err := d.Store.SaveSource(&src); err != nil {
			return d.result(nil, err)
		}
		if d.Scheduler != nil {
			d.Scheduler.Kick()
		}
		return d.result(d.view(src), nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "source_delete",
		Description: "删除监控源及其全部条目。破坏性操作：未带 confirm=true 时只返回待删除对象预览，不执行删除",
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in struct {
		ID      int64 `json:"id" jsonschema:"监控源 ID"`
		Confirm bool  `json:"confirm,omitempty" jsonschema:"传 true 才真正执行删除"`
	}) (*sdkmcp.CallToolResult, Result, error) {
		src, err := d.Store.GetSource(in.ID)
		if err != nil {
			return d.result(nil, fmt.Errorf("源不存在 (id=%d)", in.ID))
		}
		if !in.Confirm {
			return d.result(map[string]any{
				"dryRun": true,
				"action": "delete_source",
				"source": d.view(src),
				"hint":   "确认要删除该源及其全部条目后，再传 confirm=true 调用",
			}, nil)
		}
		if err := d.Store.DeleteSource(in.ID); err != nil {
			return d.result(nil, err)
		}
		return d.result(map[string]any{"deleted": true, "id": in.ID, "slug": src.Slug}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name: "source_run",
		Description: "立即抓取指定监控源（手动触发，与定时运行走同一条 pipeline），" +
			"返回本次运行记录、新增条目与告警",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in struct {
		ID int64 `json:"id" jsonschema:"监控源 ID"`
	}) (*sdkmcp.CallToolResult, Result, error) {
		src, err := d.Store.GetSource(in.ID)
		if err != nil {
			return d.result(nil, fmt.Errorf("源不存在 (id=%d)", in.ID))
		}
		ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		out, runErr := d.Scheduler.RunSource(ctx, src, "manual")
		if errors.Is(runErr, scheduler.ErrBusy) {
			return d.result(nil, errors.New("该源正在运行，请稍候"))
		}
		resp := map[string]any{
			"run":      out.Run,
			"items":    entryBriefs(out.NewEntries),
			"updated":  out.Updated,
			"warnings": out.Warnings,
		}
		if runErr != nil {
			resp["error"] = runErr.Error()
		}
		return d.result(resp, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "source_entries",
		Description: "分页读取监控源的已抓取条目（返回摘要而非全文）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in struct {
		ID     int64 `json:"id" jsonschema:"监控源 ID"`
		Limit  int   `json:"limit,omitempty" jsonschema:"每页条数，缺省 50，上限 200"`
		Offset int   `json:"offset,omitempty" jsonschema:"偏移量，缺省 0"`
	}) (*sdkmcp.CallToolResult, Result, error) {
		if _, err := d.Store.GetSource(in.ID); err != nil {
			return d.result(nil, fmt.Errorf("源不存在 (id=%d)", in.ID))
		}
		limit := clampLimit(in.Limit, 50, 200)
		if in.Offset < 0 {
			in.Offset = 0
		}
		entries, err := d.Store.Entries(in.ID, limit, in.Offset)
		if err != nil {
			return d.result(nil, err)
		}
		total, _ := d.Store.CountEntries(in.ID)
		return d.result(map[string]any{
			"items":  entryBriefs(entries),
			"total":  total,
			"limit":  limit,
			"offset": in.Offset,
		}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name: "probe_fetch",
		Description: "试抓一个页面或接口，返回预览会话 sid（后续 probe_extract / probe_suggest 使用）。" +
			"不写库；抓取结果只在预览期（约 15 分钟）内有效",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in probeFetchIn) (*sdkmcp.CallToolResult, Result, error) {
		if strings.TrimSpace(in.URL) == "" {
			return d.result(nil, errors.New("url 必填"))
		}
		engine := model.Engine(in.Engine)
		if engine == "" {
			engine = model.EngineHTTP
		}
		kind := model.Kind(in.Kind)
		if kind == "" {
			kind = model.KindHTML
		}
		req := model.Request{
			Headers: in.Headers, Cookies: in.Cookies, Proxy: in.Proxy,
			WaitMS: in.WaitMS, WaitSelector: in.WaitSelector,
			TimeoutSec: in.TimeoutSec, BrowserWS: in.BrowserWS, Charset: in.Charset,
		}
		if in.API != nil {
			req.API = &model.APISpec{
				URL: in.API.URL, Method: in.API.Method, Headers: in.API.Headers,
				Body: in.API.Body, InBrowser: in.API.InBrowser, WaitMS: in.API.WaitMS,
			}
		}
		if req.TimeoutSec <= 0 {
			req.TimeoutSec = 45
		}
		src := model.Source{URL: in.URL, Engine: engine, Kind: kind, Request: req}
		ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
		sess, err := d.Probe.Fetch(ctx, src)
		if err != nil {
			return d.result(nil, fmt.Errorf("抓取失败: %w", err))
		}
		return d.result(map[string]any{
			"sid":      sess.ID,
			"url":      sess.URL,
			"title":    sess.Title,
			"bytes":    len(sess.HTML),
			"kind":     sess.Kind,
			"warnings": sess.Warnings,
		}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "probe_extract",
		Description: "在 probe_fetch 得到的预览会话上按抽取规格试抽条目，返回样例条目、命中数与告警",
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in struct {
		SID     string    `json:"sid" jsonschema:"probe_fetch 返回的预览会话 ID"`
		Extract extractIn `json:"extract" jsonschema:"抽取规格（item 选择器与 fields 字段规则）"`
		Rules   []ruleIn  `json:"rules,omitempty" jsonschema:"清洗规则列表"`
	}) (*sdkmcp.CallToolResult, Result, error) {
		res, err := d.Probe.Extract(in.SID, toExtract(in.Extract), toRules(in.Rules))
		if err != nil {
			return d.result(nil, err)
		}
		return d.result(map[string]any{
			"items":    res.Items,
			"matched":  res.Matched,
			"warnings": res.Warnings,
		}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "probe_suggest",
		Description: "在预览会话上按某个元素的 XPath 推断候选条目选择器与字段建议（可同时给已有的条目选择器作推断根）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in struct {
		SID   string `json:"sid" jsonschema:"probe_fetch 返回的预览会话 ID"`
		XPath string `json:"xpath" jsonschema:"要分析的元素 XPath（必填，如 //ul/li[1]/a）"`
		Item  string `json:"item,omitempty" jsonschema:"已有的条目选择器（可留空）"`
	}) (*sdkmcp.CallToolResult, Result, error) {
		sug, err := d.Probe.Suggest(in.SID, in.XPath, in.Item)
		if err != nil {
			return d.result(nil, err)
		}
		return d.result(sug, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name: "try_draft",
		Description: "用草案配置试跑一次（不写库、不产生订阅），返回命中条目与告警；" +
			"保存前应先调用本工具确认命中数与字段质量",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in sourceIn) (*sdkmcp.CallToolResult, Result, error) {
		src := in.toSource()
		src.ID = 0
		if err := httpapi.NormalizeSource(&src); err != nil {
			return d.result(nil, err)
		}
		ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		out, err := d.Pipeline.Execute(ctx, src, "test", true)
		if err != nil {
			return d.result(map[string]any{"error": err.Error(), "warnings": out.Warnings}, nil)
		}
		items := make([]map[string]any, 0, len(out.NewEntries))
		for _, e := range out.NewEntries {
			date := ""
			if e.PublishedAt > 0 {
				date = time.Unix(e.PublishedAt, 0).Format("2006-01-02 15:04")
			}
			items = append(items, map[string]any{
				"title": e.Title, "link": e.Link, "date": date,
				"summary": e.Summary, "category": e.Category,
				"content": e.ContentHTML, "guid": e.GUID,
			})
		}
		return d.result(map[string]any{
			"items":    items,
			"found":    out.ItemsFound,
			"warnings": out.Warnings,
		}, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "runs_list",
		Description: "查询运行记录（可按 source_id 过滤），含状态、命中/新增/更新计数与告警",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in struct {
		SourceID int64 `json:"source_id,omitempty" jsonschema:"只看某个监控源（0 表示全部）"`
		Limit    int   `json:"limit,omitempty" jsonschema:"返回条数，缺省 50，上限 200"`
	}) (*sdkmcp.CallToolResult, Result, error) {
		limit := clampLimit(in.Limit, 50, 200)
		runs, err := d.Store.ListRuns(in.SourceID, limit)
		if err != nil {
			return d.result(nil, err)
		}
		return d.result(runs, nil)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "stats_get",
		Description: "全局概览：监控源数、条目数、今日新增、24 小时错误与空跑次数、最近/下次运行时间",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, _ struct{}) (*sdkmcp.CallToolResult, Result, error) {
		st, err := d.Store.GetStats(time.Now().Unix())
		return d.result(st, err)
	})

	sdkmcp.AddTool(s, &sdkmcp.Tool{
		Name:        "opml_export",
		Description: "导出全部已启用监控源的 OPML 订阅清单（可直接导入 Feedly / NetNewsWire 等阅读器）",
		Annotations: &sdkmcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, _ struct{}) (*sdkmcp.CallToolResult, Result, error) {
		list, err := d.Store.ListSources()
		if err != nil {
			return d.result(nil, err)
		}
		type outline struct {
			Text    string `xml:"text,attr"`
			Title   string `xml:"title,attr"`
			Type    string `xml:"type,attr"`
			XMLURL  string `xml:"xmlUrl,attr"`
			HTMLURL string `xml:"htmlUrl,attr,omitempty"`
		}
		type body struct {
			Outlines []outline `xml:"outline"`
		}
		type head struct {
			Title string `xml:"title"`
		}
		doc := struct {
			XMLName xml.Name `xml:"opml"`
			Version string   `xml:"version,attr"`
			Head    head     `xml:"head"`
			Body    body     `xml:"body"`
		}{Version: "2.0", Head: head{Title: "司寤订阅"}}
		suffix := ""
		if d.FeedToken != "" {
			suffix = "?k=" + d.FeedToken
		}
		base := strings.TrimRight(d.BaseURL, "/")
		count := 0
		for _, src := range list {
			if !src.Enabled {
				continue
			}
			count++
			doc.Body.Outlines = append(doc.Body.Outlines, outline{
				Text:    src.Name,
				Title:   src.Name,
				Type:    "rss",
				XMLURL:  fmt.Sprintf("%s/f/%s.xml%s", base, src.Slug, suffix),
				HTMLURL: src.URL,
			})
		}
		out, err := xml.MarshalIndent(doc, "", "  ")
		if err != nil {
			return d.result(nil, err)
		}
		return d.result(map[string]any{"sources": count, "opml": xml.Header + string(out)}, nil)
	})
}

func scheduleChanged(old, next model.Source) bool {
	return old.Policy.IntervalSec != next.Policy.IntervalSec ||
		strings.TrimSpace(old.Policy.Cron) != strings.TrimSpace(next.Policy.Cron)
}
