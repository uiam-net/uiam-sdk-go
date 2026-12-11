package rest

import (
	"fmt"
	"regexp"
	"strings"
)

// Filter 构建 filter 查询参数的 RSQL 表达式（服务端 API_CONVENTIONS 的
// AND-only 子集：比较算子 + in；分号 ; 是 AND，不支持 or）。零值 Filter
// 的 String() 为空串，PageQuery.Values() 随之不发送 filter 参数。
//
// 用法：
//
//	f := rest.Filter{}.Eq("name", "prod").In("status", "active", "open")
//	q := rest.PageQuery{Page: 1, Size: 20, Filter: f.String()}
//	// filter=name=="prod";status=in=(active,open)
//
// 算子集合为标准 RSQL/FIQL 文法；各端点实际支持的字段与算子以服务端为准
// （如 admin users 的 external_id==<value>、spaces 的 code=={code}）。
type Filter struct {
	parts []string
}

// Eq 追加相等条件 field==value。
func (f Filter) Eq(field, value string) Filter { return f.cmp(field, "==", value) }

// Ne 追加不等条件 field!=value。
func (f Filter) Ne(field, value string) Filter { return f.cmp(field, "!=", value) }

// Gt 追加大于条件 field=gt=value。
func (f Filter) Gt(field, value string) Filter { return f.cmp(field, "=gt=", value) }

// Ge 追加大于等于条件 field=ge=value。
func (f Filter) Ge(field, value string) Filter { return f.cmp(field, "=ge=", value) }

// Lt 追加小于条件 field=lt=value。
func (f Filter) Lt(field, value string) Filter { return f.cmp(field, "=lt=", value) }

// Le 追加小于等于条件 field=le=value。
func (f Filter) Le(field, value string) Filter { return f.cmp(field, "=le=", value) }

// In 追加集合条件 field=in=(v1,v2,…)。
func (f Filter) In(field string, values ...string) Filter {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = quoteRSQL(v)
	}
	return f.push(fmt.Sprintf("%s=in=(%s)", field, strings.Join(quoted, ",")))
}

func (f Filter) cmp(field, op, value string) Filter {
	return f.push(field + op + quoteRSQL(value))
}

func (f Filter) push(expr string) Filter {
	parts := make([]string, len(f.parts), len(f.parts)+1)
	copy(parts, f.parts)
	return Filter{parts: append(parts, expr)}
}

// String 渲染为 RSQL 表达式；多个条件以 ;（AND）连接。
func (f Filter) String() string { return strings.Join(f.parts, ";") }

// unreserved 匹配可裸写的 RSQL 简单值（字母数字与 -_.~:@+，不含空串）。
var unreserved = regexp.MustCompile(`^[A-Za-z0-9\-_.~:@+]+$`)

// quoteRSQL 按 RSQL 文法给值定界：仅含非保留字符时裸写，否则用双引号
// 包裹，并将内部的 " 与 \ 转义。
func quoteRSQL(v string) string {
	if unreserved.MatchString(v) {
		return v
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) + `"`
}
