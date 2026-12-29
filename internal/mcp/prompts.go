package mcp

import (
	"context"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerPrompts 提供三个工作流提示词：从 URL 搭建监控源、排查连续空跑、汇总未读条目。
func (d *Deps) registerPrompts(s *sdkmcp.Server) {
	s.AddPrompt(&sdkmcp.Prompt{
		Name:        "build_source_from_url",
		Title:       "从 URL 搭建监控源",
		Description: "按「试抓 → 选条目 → 字段建议 → 试跑 → 保存」流程，把网页或接口做成 RSS 监控源",
	}, func(_ context.Context, _ *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		return promptResult("从 URL 搭建监控源", `请按以下顺序协助用户把网页做成监控源，每一步先做只读验证再推进：
1. 用 probe_fetch 试抓目标 URL（页面用 kind=html，接口用 kind=json 并在 api 里给出地址；遇到动态渲染再改 engine=browser）；
2. 用 probe_suggest 让系统推断候选条目选择器与字段，必要时用 probe_extract 抽几条验证 title/link/date 是否正确；
3. 用 try_draft 以草案配置试跑（不写库），确认 found 与条目内容符合预期，必要时调整选择器或加清洗规则（算子见资源 siwu://transforms）；
4. 向用户展示试跑结果并确认后，再调用 source_create 保存（先征求同意，不要擅自写入）。`)
	})

	s.AddPrompt(&sdkmcp.Prompt{
		Name:        "debug_empty_source",
		Title:       "排查连续空跑",
		Description: "针对连续空跑或报错的监控源，结合运行记录与试抓结果定位原因",
	}, func(_ context.Context, _ *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		return promptResult("排查监控源连续空跑", `请先调用 stats_get 与 runs_list 找到连续空跑（status=empty）或报错的源，
再调用 source_get 查看其配置，工作流如下：
1. 对照 runs_list 的错误与 warnings，判断是选择器失效、页面改版、被风控还是抓取参数（超时/字符集/等待选择器/浏览器通道）问题；
2. 用 probe_fetch 重新试抓同一地址，再用 probe_extract/probe_suggest 验证当前页面是否还能命中原选择器；
3. 给出定位结论与修改建议；只有用户确认后才用 source_update 保存修改或 source_run 重跑。`)
	})

	s.AddPrompt(&sdkmcp.Prompt{
		Name:        "digest_unread",
		Title:       "汇总新增条目",
		Description: "汇总各监控源最近的未读/新增条目，按主题分组给出摘要",
	}, func(_ context.Context, _ *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		return promptResult("汇总最近新增条目", `请先调用 sources_list 了解有哪些监控源，再对需要的源调用 source_entries 读取最近条目。
将条目按源与主题分组：先给出 3 条以内的要点摘要，再列出值得点开的链接与发布时间。
不要编造摘要字段里没有的内容；若用户想导出订阅，可告知可使用 opml_export 获取 OPML。`)
	})
}

func promptResult(desc, text string) (*sdkmcp.GetPromptResult, error) {
	return &sdkmcp.GetPromptResult{
		Description: desc,
		Messages: []*sdkmcp.PromptMessage{{
			Role:    "user",
			Content: &sdkmcp.TextContent{Text: text},
		}},
	}, nil
}
