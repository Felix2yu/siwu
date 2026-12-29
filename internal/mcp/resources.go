package mcp

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/Felix2yu/siwu/internal/notify"
	"github.com/Felix2yu/siwu/internal/transform"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// registerResources 暴露数据源配置 Schema、清洗算子清单与指定源的最新条目摘要。
func (d *Deps) registerResources(s *sdkmcp.Server) {
	s.AddResource(&sdkmcp.Resource{
		URI:         "siwu://schemas",
		Name:        "schemas",
		Title:       "通知协议 Schema",
		Description: "通知目标可用的 Apprise 协议清单及各协议字段说明",
		MIMEType:    "application/json",
	}, func(_ context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		return jsonResource(req.Params.URI, map[string]any{"schemas": notify.Schemas()})
	})

	s.AddResource(&sdkmcp.Resource{
		URI:         "siwu://transforms",
		Name:        "transforms",
		Title:       "清洗算子",
		Description: "字段清洗可用的变换算子列表（对应字段 transforms 与规则 op）",
		MIMEType:    "application/json",
	}, func(_ context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		return jsonResource(req.Params.URI, map[string]any{"ops": transform.Ops})
	})

	s.AddResourceTemplate(&sdkmcp.ResourceTemplate{
		URITemplate: "siwu://source/{id}/latest",
		Name:        "source_latest",
		Title:       "源最新条目",
		Description: "指定监控源最近抓取的条目摘要（默认 10 条）",
		MIMEType:    "application/json",
	}, func(_ context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
		rest := strings.TrimPrefix(req.Params.URI, "siwu://source/")
		rest = strings.TrimSuffix(rest, "/latest")
		id, err := strconv.ParseInt(rest, 10, 64)
		if err != nil {
			return nil, sdkmcp.ResourceNotFoundError(req.Params.URI)
		}
		src, err := d.Store.GetSource(id)
		if err != nil {
			return nil, sdkmcp.ResourceNotFoundError(req.Params.URI)
		}
		entries, err := d.Store.Entries(id, 10, 0)
		if err != nil {
			return nil, err
		}
		return jsonResource(req.Params.URI, map[string]any{
			"source":  d.view(src),
			"entries": entryBriefs(entries),
		})
	})
}

func jsonResource(uri string, v any) (*sdkmcp.ReadResourceResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return &sdkmcp.ReadResourceResult{
		Contents: []*sdkmcp.ResourceContents{{
			URI: uri, MIMEType: "application/json", Text: string(b),
		}},
	}, nil
}
