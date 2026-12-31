// Package transform 是字段清洗规则管线：正则替换、去前后缀、日期归一、模板等。
package transform

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Felix2yu/siwu/internal/model"
	xhtml "golang.org/x/net/html"
)

// Ops 列出所有支持的算子，供前端下拉。
var Ops = []string{
	"trim", "collapse_ws", "lower", "upper", "regex_replace", "regex_extract",
	"strip_prefix", "strip_suffix", "remove_tags", "html_unescape", "date_parse",
	"truncate", "replace_literal",
}

// wsRunRE 折叠连续空白，包级编译一次复用。
var wsRunRE = regexp.MustCompile(`\s+`)

// defaultDateLayouts date_parse 的缺省布局集合（包级避免每次调用重新分配切片）。
var defaultDateLayouts = []string{"2006-01-02", "2006/01/02", "2006-01-02 15:04", "01-02", "2006年01月02日"}

// compileKey 规则内容的可比较指纹：同内容的规则只编译一次变换函数，
// 避免每条目每字段每规则都重新 regexp.Compile / 构造闭包。
type compileKey struct {
	op, pattern, flags, value, replace, tz, layouts string
	n                                               int
}

type compiledRule struct {
	fn  func(string) string
	err error
}

var (
	compileCacheMu sync.RWMutex
	compileCache   = make(map[compileKey]compiledRule)
)

const compileCacheLimit = 512

func cacheKey(r model.Rule) compileKey {
	k := compileKey{
		op: strings.TrimSpace(r.Op), pattern: r.Pattern, flags: r.Flags,
		value: r.Value, replace: r.Replace, tz: r.TZ, n: r.N,
	}
	if len(r.Layouts) > 0 {
		k.layouts = strings.Join(r.Layouts, "\x00")
	}
	return k
}

// Compile 校验并编译一条规则，返回变换函数。相同内容的规则走缓存，只编译一次。
func Compile(r model.Rule) (func(string) string, error) {
	key := cacheKey(r)
	compileCacheMu.RLock()
	if c, ok := compileCache[key]; ok {
		compileCacheMu.RUnlock()
		return c.fn, c.err
	}
	compileCacheMu.RUnlock()

	fn, err := compileRule(r)
	compileCacheMu.Lock()
	if len(compileCache) >= compileCacheLimit {
		clear(compileCache)
	}
	compileCache[key] = compiledRule{fn: fn, err: err}
	compileCacheMu.Unlock()
	return fn, err
}

// compileRule 真正编译一条规则（未命中缓存时调用）。
func compileRule(r model.Rule) (func(string) string, error) {
	op := strings.TrimSpace(r.Op)
	if op == "" {
		return nil, fmt.Errorf("规则 %q 缺少 op", r.ID)
	}
	switch op {
	case "trim":
		return strings.TrimSpace, nil
	case "collapse_ws":
		return func(s string) string { return strings.TrimSpace(wsRunRE.ReplaceAllString(s, " ")) }, nil
	case "lower":
		return strings.ToLower, nil
	case "upper":
		return strings.ToUpper, nil
	case "regex_replace", "regex_extract":
		expr := r.Pattern
		if strings.Contains(r.Flags, "i") {
			expr = "(?i)" + expr
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			return nil, fmt.Errorf("规则 %q 正则非法: %w", r.ID, err)
		}
		if op == "regex_extract" {
			return func(s string) string {
				m := re.FindStringSubmatch(s)
				if len(m) == 0 {
					return s
				}
				return m[len(m)-1]
			}, nil
		}
		return func(s string) string { return re.ReplaceAllString(s, r.Replace) }, nil
	case "strip_prefix":
		return func(s string) string { return strings.TrimPrefix(s, r.Value) }, nil
	case "strip_suffix":
		return func(s string) string { return strings.TrimSuffix(s, r.Value) }, nil
	case "replace_literal":
		return func(s string) string { return strings.ReplaceAll(s, r.Value, r.Replace) }, nil
	case "remove_tags":
		return RemoveTags, nil
	case "html_unescape":
		return html.UnescapeString, nil
	case "truncate":
		n := r.N
		if n <= 0 {
			n = 200
		}
		return func(s string) string {
			rs := []rune(s)
			if len(rs) <= n {
				return s
			}
			return strings.TrimSpace(string(rs[:n])) + "…"
		}, nil
	case "date_parse":
		layouts := r.Layouts
		if len(layouts) == 0 {
			layouts = defaultDateLayouts
		}
		loc := time.Local
		if r.TZ != "" {
			if l, err := time.LoadLocation(r.TZ); err == nil {
				loc = l
			}
		}
		return func(s string) string {
			return NormalizeDate(s, layouts, loc)
		}, nil
	default:
		return nil, fmt.Errorf("规则 %q 的 op %q 不受支持", r.ID, op)
	}
}

// RemoveTags 去标签并折叠空白：用 tokenizer 流式扫描，不再构造整棵 DOM 树。
func RemoveTags(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	z := xhtml.NewTokenizer(strings.NewReader(s))
	var b strings.Builder
	skip := 0
	for {
		tt := z.Next()
		if tt == xhtml.ErrorToken {
			break
		}
		switch tt {
		case xhtml.StartTagToken:
			name, _ := z.TagName()
			if string(name) == "script" || string(name) == "style" {
				skip++
			}
		case xhtml.EndTagToken:
			name, _ := z.TagName()
			if (string(name) == "script" || string(name) == "style") && skip > 0 {
				skip--
			}
		case xhtml.TextToken:
			if skip == 0 {
				b.Write(z.Text())
				b.WriteByte(' ')
			}
		}
	}
	return strings.TrimSpace(wsRunRE.ReplaceAllString(b.String(), " "))
}

// Apply 按顺序执行规则，只作用于 target 命中的字段（target 为空表示全部）。
func Apply(field, value string, rules []model.Rule) string {
	for _, r := range rules {
		if len(r.Target) > 0 && !contains(r.Target, field) && !contains(r.Target, "*") {
			continue
		}
		fn, err := Compile(r)
		if err != nil {
			continue
		}
		value = fn(value)
	}
	return value
}

// ApplyField 是抽取阶段唯一入口：带 Target 的规则按字段自动生效，
// 不带 Target 的规则只在字段的 transforms 里按 id 显式引用时生效。
func ApplyField(field, value string, names []string, rules []model.Rule) string {
	for _, r := range rules {
		var hit bool
		if len(r.Target) > 0 {
			hit = contains(r.Target, field) || contains(r.Target, "*")
		} else {
			hit = contains(names, r.ID)
		}
		if !hit {
			continue
		}
		if fn, err := Compile(r); err == nil {
			value = fn(value)
		}
	}
	return value
}

// NormalizeDate 把多种日期串归一为 RFC3339；无法解析时原样返回。
func NormalizeDate(raw string, layouts []string, loc *time.Location) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, s, loc); err == nil {
			if l == "01-02" || l == "1-2" {
				now := time.Now().In(loc)
				t = time.Date(now.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
			}
			return t.Format(time.RFC3339)
		}
	}
	// 常见中文/英文格式兜底
	for _, l := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(l, s, loc); err == nil {
			return t.Format(time.RFC3339)
		}
	}
	return s
}

// dateLayouts 是「发布时间」能接受的形状，一律要求带年份：
// 没有年份的日期在 RSS/Atom 里是残缺的（跨年算错、排序也乱）。
var dateLayouts = []string{
	time.RFC3339,
	"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02",
	"2006/01/02 15:04", "2006/01/02", "2006.01.02",
	"2006年1月2日", "2006年01月02日", "2006年1月2日 15:04",
	"2006-1-2", "2006/1/2",
}

// rangeMarks 表示这是一段区间。演出/活动的「起止时间」不是条目的发布时间，
// 更塞不进 RSS 的 pubDate——一整段不是一个时间点。
var rangeMarks = []string{"—", "–", "~", " 至 ", " 到 ", " 至", " 到", " 起"}

// LooksLikeDate 判断一段文本是不是一个确定的时间点。
// 只用于「没有 <time datetime> 时按文本猜日期」这条路，判据必须紧：
// 带年份、能解析、且不是区间。宁可不猜，也不要把活动时间当成发布时间。
func LooksLikeDate(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	for _, m := range rangeMarks {
		if strings.Contains(s, m) {
			return false
		}
	}
	_, ok := parseDateAs(s)
	return ok
}

func parseDateAs(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	for _, l := range dateLayouts {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// ParseDate 解析归一后的日期为 Unix 秒；失败返回 0。
func ParseDate(raw string) int64 {
	if raw == "" {
		return 0
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.Unix()
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		if n > 1e12 { // 毫秒
			return n / 1000
		}
		return n
	}
	for _, l := range []string{"2006-01-02 15:04:05", "2006-01-02", "2006/01/02", "01-02"} {
		if t, err := time.ParseInLocation(l, raw, time.Local); err == nil {
			return t.Unix()
		}
	}
	// 与 LooksLikeDate 用同一套形状，免得「看着能解析」却在流水线里算成 0
	if t, ok := parseDateAs(raw); ok {
		return t.Unix()
	}
	return 0
}

// Validate 校验全部规则，返回第一个错误。
func Validate(rules []model.Rule) error {
	for _, r := range rules {
		if _, err := Compile(r); err != nil {
			return err
		}
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
