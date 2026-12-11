package authn

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
)

// ---- 公开发现 DTO（服务端 TenantDiscoveryController，前缀 /api/public；
// 对齐 fixtures discovery/DiscoveryResponse.json）----

// TenantDiscoveryItem 是发现的租户入口链接。
type TenantDiscoveryItem struct {
	TenantName string `json:"tenant_name"`
	ConsoleURL string `json:"console_url"`
	AuthURL    string `json:"auth_url"`
}

// TenantDiscoveryResponse 是 POST /api/public/tenant-discovery 的响应
// （fixtures DiscoveryResponse.json）；found=false 时服务端不泄露存在性，
// tenants 缺省（nil）。
type TenantDiscoveryResponse struct {
	Found   bool                   `json:"found"`
	Message string                 `json:"message"`
	Tenants []*TenantDiscoveryItem `json:"tenants"`
}

// DiscoveryNamespace 公开发现（登录页用，无需认证；服务端
// TenantDiscoveryController /api/public/tenant-discovery）。
type DiscoveryNamespace struct {
	c *rest.Client
}

// NewDiscoveryNamespace 构造发现域（集成员接入 Client 时调用）。
func NewDiscoveryNamespace(c *rest.Client) *DiscoveryNamespace { return &DiscoveryNamespace{c: c} }

// TenantDiscovery POST /api/public/tenant-discovery（body {identifier}，按
// 邮箱/手机号发现关联租户入口；无需认证——注意服务端仅 POST，无 GET 形态）。
func (n *DiscoveryNamespace) TenantDiscovery(ctx context.Context, identifier string) (*TenantDiscoveryResponse, error) {
	var resp TenantDiscoveryResponse
	body := map[string]string{"identifier": identifier}
	if err := n.c.Do(ctx, http.MethodPost, "/api/public/tenant-discovery", nil, body, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}
