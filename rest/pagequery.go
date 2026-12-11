package rest

import (
	"net/url"
	"strconv"
)

// PageQuery 是服务端列表查询标准参数（API_CONVENTIONS：page 1-based、
// size 默认 20 服务端钳 100、sort `field,-field`、q 关键词、filter RSQL
// AND-only 子集；对齐 Kotlin SDK PageRequest.toQuery()）。零值字段不发送，
// 服务端按默认值处理。Filter 建议用 Filter DSL 构建后经 String() 填入。
type PageQuery struct {
	Page   int64
	Size   int64
	Sort   string
	Q      string
	Filter string
}

// Values 渲染为 url.Values，零值字段省略。
func (p PageQuery) Values() url.Values {
	q := url.Values{}
	if p.Page > 0 {
		q.Set("page", strconv.FormatInt(p.Page, 10))
	}
	if p.Size > 0 {
		q.Set("size", strconv.FormatInt(p.Size, 10))
	}
	if p.Sort != "" {
		q.Set("sort", p.Sort)
	}
	if p.Q != "" {
		q.Set("q", p.Q)
	}
	if p.Filter != "" {
		q.Set("filter", p.Filter)
	}
	return q
}
