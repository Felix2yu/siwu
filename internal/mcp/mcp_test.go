package mcp

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Felix2yu/siwu/internal/fetch"
	"github.com/Felix2yu/siwu/internal/httpapi"
	"github.com/Felix2yu/siwu/internal/model"
	"github.com/Felix2yu/siwu/internal/pipeline"
	"github.com/Felix2yu/siwu/internal/probe"
	"github.com/Felix2yu/siwu/internal/scheduler"
	"github.com/Felix2yu/siwu/internal/store"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// 本文件走真实 MCP 协议栈（内存传输 + initialize / tools/list / tools/call），
// 锁住对外承诺的工具清单、返回语义与写操作约束；不直接调 Deps 方法。

var wantTools = []string{
	"sources_list", "source_get", "source_create", "source_update", "source_delete",
	"source_run", "source_entries", "probe_fetch", "probe_extract", "probe_suggest",
	"try_draft", "runs_list", "stats_get", "opml_export",
}

func newTestDeps(t *testing.T) *Deps {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "siwu.db"))
	if err != nil {
		t.Fatalf("打开临时库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	fetcher := fetch.New(fetch.Options{AllowPrivate: true, MaxBytes: 8 << 20})
	pr := probe.New(fetcher)
	pipe := &pipeline.Deps{Store: st, Fetcher: fetcher, Log: log, Location: time.Local}
	return &Deps{
		Store:     st,
		Probe:     pr,
		Pipeline:  pipe,
		Scheduler: scheduler.New(pipe, st, log, 1),
		BaseURL:   "https://siwu.example",
	}
}

func connect(t *testing.T, d *Deps) *sdkmcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	clientT, serverT := sdkmcp.NewInMemoryTransports()
	ss, err := New(d).Connect(ctx, serverT, nil)
	if err != nil {
		t.Fatalf("服务端连接失败: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	c := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "siwu-test", Version: "0.0.1"}, nil)
	cs, err := c.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatalf("客户端连接失败: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func callTool(t *testing.T, cs *sdkmcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdkmcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("调用 %s 失败: %v", name, err)
	}
	var text string
	if len(res.Content) > 0 {
		if tc, ok := res.Content[0].(*sdkmcp.TextContent); ok {
			text = tc.Text
		}
	}
	return text, res.IsError
}

func TestToolList(t *testing.T) {
	cs := connect(t, newTestDeps(t))
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list 失败: %v", err)
	}
	got := map[string]bool{}
	for _, tool := range res.Tools {
		got[tool.Name] = true
	}
	if len(got) != len(wantTools) {
		t.Errorf("工具数量 = %d，期望 %d", len(got), len(wantTools))
	}
	for _, name := range wantTools {
		if !got[name] {
			t.Errorf("缺少工具 %s", name)
		}
	}
}

func TestSourceLifecycleAndProbe(t *testing.T) {
	page := `<!doctype html><html><head><title>公告</title></head><body><ul>
<li><a href="/a">第一条公告</a><time>2026-12-29</time></li>
<li><a href="/b">第二条公告</a><time>2026-12-28</time></li>
</ul></body></html>`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, page)
	}))
	defer ts.Close()

	d := newTestDeps(t)
	cs := connect(t, d)

	// 1) 试抓与抽取建议
	text, isErr := callTool(t, cs, "probe_fetch", map[string]any{"url": ts.URL})
	if isErr {
		t.Fatalf("probe_fetch 报错: %s", text)
	}
	var pf map[string]any
	if err := json.Unmarshal([]byte(text), &pf); err != nil {
		t.Fatalf("probe_fetch 输出不是合法 JSON: %v\n%s", err, text)
	}
	sid, _ := pf["sid"].(string)
	if sid == "" {
		t.Fatalf("probe_fetch 应返回 sid: %s", text)
	}

	extract := map[string]any{
		"item": "li",
		"fields": map[string]any{
			"title": map[string]any{"sel": "a"},
			"link":  map[string]any{"sel": "a", "attr": "href", "absolute": true},
		},
	}
	text, isErr = callTool(t, cs, "probe_extract", map[string]any{"sid": sid, "extract": extract})
	if isErr {
		t.Fatalf("probe_extract 报错: %s", text)
	}
	var pe struct {
		Items   []map[string]any `json:"items"`
		Matched int              `json:"matched"`
	}
	if err := json.Unmarshal([]byte(text), &pe); err != nil {
		t.Fatalf("probe_extract 输出不是合法 JSON: %v\n%s", err, text)
	}
	if pe.Matched != 2 || len(pe.Items) != 2 {
		t.Fatalf("probe_extract 应命中 2 条，实际 matched=%d items=%d\n%s", pe.Matched, len(pe.Items), text)
	}

	text, isErr = callTool(t, cs, "probe_suggest", map[string]any{"sid": sid, "xpath": "//li[1]/a"})
	if isErr {
		t.Fatalf("probe_suggest 报错: %s", text)
	}
	if !strings.Contains(text, `"candidates"`) {
		t.Errorf("probe_suggest 应返回候选选择器: %s", text)
	}

	// 2) 试跑草案（不写库）
	draft := map[string]any{
		"name": "测试源", "kind": "html", "url": ts.URL, "enabled": true,
		"extract": extract,
		"policy":  map[string]any{"interval_sec": 3600},
	}
	text, isErr = callTool(t, cs, "try_draft", draft)
	if isErr {
		t.Fatalf("try_draft 报错: %s", text)
	}
	var td struct {
		Found int              `json:"found"`
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal([]byte(text), &td); err != nil {
		t.Fatalf("try_draft 输出不是合法 JSON: %v\n%s", err, text)
	}
	if td.Found != 2 || len(td.Items) != 2 {
		t.Fatalf("try_draft 应命中 2 条，实际 found=%d items=%d\n%s", td.Found, len(td.Items), text)
	}
	if list, _ := d.Store.ListSources(); len(list) != 0 {
		t.Fatalf("try_draft 不应写库，实际有 %d 个源", len(list))
	}

	// 3) 保存源
	text, isErr = callTool(t, cs, "source_create", draft)
	if isErr {
		t.Fatalf("source_create 报错: %s", text)
	}
	var created sourceView
	if err := json.Unmarshal([]byte(text), &created); err != nil {
		t.Fatalf("source_create 输出不是合法 JSON: %v\n%s", err, text)
	}
	if created.ID == 0 || created.Slug == "" {
		t.Fatalf("source_create 应返回 id 与 slug: %s", text)
	}
	if !strings.HasSuffix(created.FeedRSS, "/f/"+created.Slug+".xml") {
		t.Errorf("FeedRSS 不符合预期: %s", created.FeedRSS)
	}

	// 4) 列表与详情
	text, isErr = callTool(t, cs, "sources_list", nil)
	if isErr {
		t.Fatalf("sources_list 报错: %s", text)
	}
	var list []sourceView
	if err := json.Unmarshal([]byte(text), &list); err != nil || len(list) != 1 {
		t.Fatalf("sources_list 应返回 1 个源: %v\n%s", err, text)
	}
	text, isErr = callTool(t, cs, "source_get", map[string]any{"id": created.ID})
	if isErr || !strings.Contains(text, `"测试源"`) {
		t.Fatalf("source_get 异常: isErr=%v text=%s", isErr, text)
	}

	// 5) 立即运行并读取条目
	text, isErr = callTool(t, cs, "source_run", map[string]any{"id": created.ID})
	if isErr {
		t.Fatalf("source_run 报错: %s", text)
	}
	if !strings.Contains(text, `"status": "ok"`) {
		t.Errorf("source_run 应返回 ok 状态: %s", text)
	}
	text, isErr = callTool(t, cs, "source_entries", map[string]any{"id": created.ID, "limit": 10})
	if isErr {
		t.Fatalf("source_entries 报错: %s", text)
	}
	var se struct {
		Total int              `json:"total"`
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal([]byte(text), &se); err != nil || se.Total != 2 || len(se.Items) != 2 {
		t.Fatalf("source_entries 应返回 2 条: %v total=%d\n%s", err, se.Total, text)
	}

	// 6) 改配置并重排下次运行
	upd := map[string]any{
		"id": created.ID, "name": "测试源", "slug": created.Slug, "kind": "html",
		"url": ts.URL, "enabled": true, "extract": extract,
		"policy": map[string]any{"interval_sec": 600},
	}
	text, isErr = callTool(t, cs, "source_update", upd)
	if isErr {
		t.Fatalf("source_update 报错: %s", text)
	}
	var updated sourceView
	if err := json.Unmarshal([]byte(text), &updated); err != nil {
		t.Fatalf("source_update 输出非法: %v\n%s", err, text)
	}
	if updated.Policy.IntervalSec != 600 {
		t.Errorf("更新后间隔应为 600，实际 %d", updated.Policy.IntervalSec)
	}

	// 7) 运行记录与统计
	text, isErr = callTool(t, cs, "runs_list", map[string]any{"source_id": created.ID})
	if isErr || !strings.Contains(text, `"source_id": `) {
		t.Errorf("runs_list 异常: isErr=%v text=%s", isErr, text)
	}
	text, isErr = callTool(t, cs, "stats_get", nil)
	if isErr {
		t.Fatalf("stats_get 报错: %s", text)
	}
	var st store.Stats
	if err := json.Unmarshal([]byte(text), &st); err != nil || st.Sources != 1 {
		t.Errorf("stats_get 应显示 1 个源: %v\n%s", err, text)
	}

	// 8) 删除需要二次确认
	text, isErr = callTool(t, cs, "source_delete", map[string]any{"id": created.ID})
	if isErr || !strings.Contains(text, `"dryRun": true`) {
		t.Errorf("未确认的删除应返回 dryRun 预览: isErr=%v text=%s", isErr, text)
	}
	if _, err := d.Store.GetSource(created.ID); err != nil {
		t.Fatalf("未确认的删除不应真的删源: %v", err)
	}
	text, isErr = callTool(t, cs, "source_delete", map[string]any{"id": created.ID, "confirm": true})
	if isErr || !strings.Contains(text, `"deleted": true`) {
		t.Errorf("确认删除应成功: isErr=%v text=%s", isErr, text)
	}
	if _, err := d.Store.GetSource(created.ID); err == nil {
		t.Fatal("确认删除后源应不存在")
	}
}

func TestResourcesAndPrompts(t *testing.T) {
	d := newTestDeps(t)
	cs := connect(t, d)
	ctx := context.Background()

	res, err := cs.ListResources(ctx, nil)
	if err != nil {
		t.Fatalf("resources/list 失败: %v", err)
	}
	uris := map[string]bool{}
	for _, r := range res.Resources {
		uris[r.URI] = true
	}
	for _, want := range []string{"siwu://schemas", "siwu://transforms"} {
		if !uris[want] {
			t.Errorf("缺少资源 %s", want)
		}
	}
	rr, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "siwu://transforms"})
	if err != nil {
		t.Fatalf("读取 siwu://transforms 失败: %v", err)
	}
	if len(rr.Contents) == 0 || !strings.Contains(rr.Contents[0].Text, "trim") {
		t.Errorf("transforms 资源应包含 trim: %+v", rr.Contents)
	}

	// 资源模板：根据 id 读取最新条目
	src := model.Source{
		Name: "源", Kind: model.KindHTML, URL: "https://example.com", Enabled: true,
		Extract: model.Extract{Item: "li", Fields: map[string]model.Field{"title": {Sel: "a"}}},
	}
	if err := httpapi.NormalizeSource(&src); err != nil {
		t.Fatal(err)
	}
	if err := d.Store.SaveSource(&src); err != nil {
		t.Fatal(err)
	}
	rr, err = cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "siwu://source/1/latest"})
	if err != nil {
		t.Fatalf("读取 siwu://source/1/latest 失败: %v", err)
	}
	if !strings.Contains(rr.Contents[0].Text, `"source"`) {
		t.Errorf("latest 资源应包含 source: %s", rr.Contents[0].Text)
	}
	if _, err := cs.ReadResource(ctx, &sdkmcp.ReadResourceParams{URI: "siwu://source/999/latest"}); err == nil {
		t.Error("不存在的源应返回错误")
	}

	pr, err := cs.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatalf("prompts/list 失败: %v", err)
	}
	names := map[string]bool{}
	for _, p := range pr.Prompts {
		names[p.Name] = true
	}
	for _, want := range []string{"build_source_from_url", "debug_empty_source", "digest_unread"} {
		if !names[want] {
			t.Errorf("缺少提示词 %s", want)
		}
	}
	gp, err := cs.GetPrompt(ctx, &sdkmcp.GetPromptParams{Name: "build_source_from_url"})
	if err != nil {
		t.Fatalf("获取提示词失败: %v", err)
	}
	if len(gp.Messages) == 0 || !strings.Contains(gp.Messages[0].Content.(*sdkmcp.TextContent).Text, "probe_fetch") {
		t.Errorf("提示词文案应提到 probe_fetch: %+v", gp.Messages)
	}
}

func TestMCPRouteRequiresToken(t *testing.T) {
	d := newTestDeps(t)
	srv := &httpapi.Server{
		Store:      d.Store,
		MCPHandler: HTTPHandler(d),
		MCPToken:   "secret-mcp",
	}
	h := srv.Handler()

	post := func(tok string) int {
		req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := post(""); code != http.StatusUnauthorized {
		t.Errorf("无令牌访问 /mcp 应 401，实际 %d", code)
	}
	if code := post("wrong"); code != http.StatusUnauthorized {
		t.Errorf("错误令牌访问 /mcp 应 401，实际 %d", code)
	}
	if code := post("secret-mcp"); code == http.StatusUnauthorized {
		t.Errorf("有效令牌访问 /mcp 不应 401，实际 %d", code)
	}
}
