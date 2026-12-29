// Package mcp 把「司寤」的网页监控源、试抓预览、运行记录与 OPML 导出暴露为 MCP 服务，
// 供 AI 客户端按「probe → 建议选择器 → try 试跑 → 保存源 → 运行」的流程配置监控源。
//
// 所有工具复用 store / probe / pipeline / scheduler 领域层，不在 MCP 层写 SQL 或
// 另写抓取逻辑；/mcp 通过 httpapi 注入，鉴权由 SIWU_MCP_TOKEN 或站点登录态承担。
package mcp

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Felix2yu/siwu/internal/model"
	"github.com/Felix2yu/siwu/internal/pipeline"
	"github.com/Felix2yu/siwu/internal/probe"
	"github.com/Felix2yu/siwu/internal/scheduler"
	"github.com/Felix2yu/siwu/internal/store"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Deps 是 MCP 工具所需的依赖。
type Deps struct {
	Store     *store.Store
	Probe     *probe.Probe
	Pipeline  *pipeline.Deps
	Scheduler *scheduler.Scheduler
	BaseURL   string
	FeedToken string
}

// Result 是工具的文本输出。
type Result struct {
	Text string `json:"text"`
}

// New 构造 MCP 服务器并注册全部工具、资源与提示词。
func New(deps *Deps) *sdkmcp.Server {
	s := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "siwu", Version: "1.0.0"}, nil)
	deps.registerTools(s)
	deps.registerResources(s)
	deps.registerPrompts(s)
	return s
}

// HTTPHandler 返回以 Streamable HTTP 暴露的处理器，由 httpapi 挂在 /mcp。
// 无状态 + JSON 响应：不保存会话，重启不掉线；纯 application/json 避免
// 反向代理对 SSE 的缓冲问题。
func HTTPHandler(deps *Deps) http.Handler {
	srv := New(deps)
	return sdkmcp.NewStreamableHTTPHandler(
		func(*http.Request) *sdkmcp.Server { return srv },
		&sdkmcp.StreamableHTTPOptions{
			Stateless:                  true,
			JSONResponse:               true,
			DisableLocalhostProtection: true,
		},
	)
}

// result 把领域层返回值编码为 JSON 文本；错误折叠为 IsError 结果，
// 让模型能读到失败原因并自我纠正，而不是只拿到协议层报错。
func (d *Deps) result(v any, err error) (*sdkmcp.CallToolResult, Result, error) {
	if err != nil {
		msg := err.Error()
		return &sdkmcp.CallToolResult{
			Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: "操作失败: " + msg}},
			IsError: true,
		}, Result{Text: msg}, nil
	}
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		msg := "序列化结果失败: " + err.Error()
		return &sdkmcp.CallToolResult{
			Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: msg}},
			IsError: true,
		}, Result{Text: msg}, nil
	}
	text := string(b)
	return &sdkmcp.CallToolResult{
		Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: text}},
	}, Result{Text: text}, nil
}

// sourceView 是监控源的对外视图，与 REST 列表同口径（含条目数与订阅地址）。
type sourceView struct {
	model.Source
	EntryCount int    `json:"entry_count"`
	FeedRSS    string `json:"feed_rss"`
	FeedAtom   string `json:"feed_atom"`
	FeedJSON   string `json:"feed_json"`
}

func (d *Deps) view(src model.Source) sourceView {
	n, _ := d.Store.CountEntries(src.ID)
	base := strings.TrimRight(d.BaseURL, "/")
	suffix := ""
	if d.FeedToken != "" {
		suffix = "?k=" + d.FeedToken
	}
	return sourceView{
		Source:     src,
		EntryCount: n,
		FeedRSS:    base + "/f/" + src.Slug + ".xml" + suffix,
		FeedAtom:   base + "/f/" + src.Slug + ".atom" + suffix,
		FeedJSON:   base + "/f/" + src.Slug + ".json" + suffix,
	}
}

// entryBrief 是条目列表的摘要形状，避免把整页正文塞给模型。
type entryBrief struct {
	ID          int64  `json:"id"`
	SourceID    int64  `json:"source_id"`
	Title       string `json:"title"`
	Link        string `json:"link"`
	Summary     string `json:"summary,omitempty"`
	Category    string `json:"category,omitempty"`
	PublishedAt int64  `json:"published_at"`
	FirstSeenAt int64  `json:"first_seen_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

func entryBriefs(entries []model.Entry) []entryBrief {
	out := make([]entryBrief, 0, len(entries))
	for _, e := range entries {
		out = append(out, entryBrief{
			ID: e.ID, SourceID: e.SourceID, Title: e.Title, Link: e.Link,
			Summary: e.Summary, Category: e.Category,
			PublishedAt: e.PublishedAt, FirstSeenAt: e.FirstSeenAt, UpdatedAt: e.UpdatedAt,
		})
	}
	return out
}

func clampLimit(v, def, max int) int {
	if v <= 0 {
		return def
	}
	if v > max {
		return max
	}
	return v
}
