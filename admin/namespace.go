// Package admin 装载 UIAM 管理面（/admv1/**）能力域：目录同步（组织/用户/
// 空间/角色/权限）、应用与注册令牌、多模型权限（RBAC/ABAC/ACL）、成员风险
// 画像、AI 治理洞察、访问申请、身份源与桥接、webhook、UTIS 工具提供方。
//
// 鉴权 = per-tenant SERVICE 应用的 client_credentials 机器 token（签发即绑定
// 租户），或具备管理权限的人类会话；空间上下文按 API 要求经
// Config.DefaultHeader 携带 X-Space-Id。DTO 逐字段镜像服务端消费端 wire 契约
// （snake_case），形状由 testdata/wire fixtures 测试钉死（唯一事实源在
// uiam-server 的 contract/wire）。
package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"net/url"
	"strconv"
)

// AdminNamespace 管理面（/admv1 目录同步 + AI 治理 + 多模型权限 + 风险画像）。
type AdminNamespace struct {
	c *rest.Client
}

// NewAdminNamespace 构造 AdminNamespace（由集成员挂到 Client）。
func NewAdminNamespace(c *rest.Client) *AdminNamespace { return &AdminNamespace{c: c} }

// mergeQuery 把零散参数并入标准分页参数（days/status 等端点专属筛选）。
func mergeQuery(p rest.PageQuery, extra [][2]string) url.Values {
	q := p.Values()
	for _, kv := range extra {
		if kv[1] != "" {
			q.Set(kv[0], kv[1])
		}
	}
	return q
}

// itoa 是 days 类可选查询参数的格式化；0 = 不携带。
func itoa(v int) string {
	if v <= 0 {
		return ""
	}
	return strconv.Itoa(v)
}
