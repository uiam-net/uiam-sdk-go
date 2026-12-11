package system

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"errors"
	"net/http"
	"net/url"
)

// ---- 企业开通编排 DTO（wire snake_case；对齐 fixtures provision/*.json）----
//
// 逐字段镜像 uiam-sdk-kotlin tech.zhenbei.uiam.sdk.provision.model.ProvisionModels.kt
// （它镜像 server TenantProvisioningController 的 TenantProvisionReq/Resp 契约，
// 多词键由服务端显式 @JsonProperty 锁定，照抄）。

// TenantProvisionSpaceSpec 是空间节；mode: eiam|ciam，tier: system|tenant|workspace|resource。
type TenantProvisionSpaceSpec struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Mode string `json:"mode,omitempty"` // 缺省 eiam
	Tier string `json:"tier,omitempty"` // 缺省 tenant
}

// TenantProvisionAdminSpec 是管理员节；mode = NEW 建号 / LATER 跳过
// （LATER 后补走 ProvisionNamespace.BindAdmin）。
type TenantProvisionAdminSpec struct {
	Mode        string `json:"mode,omitempty"` // 缺省 NEW
	Username    string `json:"username,omitempty"`
	Password    string `json:"password,omitempty"`
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
}

// TenantProvisionRoleSpec 是角色模板节；permissions 为权限码，未登记的引用码
// 自动并入登记集兜底导入。
type TenantProvisionRoleSpec struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

// TenantProvisionApplicationSpec 是应用节；appType: WEB|SPA|NATIVE|SERVICE。
type TenantProvisionApplicationSpec struct {
	Code             string   `json:"code"`
	Name             string   `json:"name"`
	AppType          string   `json:"app_type,omitempty"` // 缺省 WEB
	RedirectURIs     []string `json:"redirect_uris,omitempty"`
	GrantTypes       []string `json:"grant_types,omitempty"`
	Scopes           []string `json:"scopes,omitempty"`
	DefaultSpaceCode string   `json:"default_space_code,omitempty"`
	Description      string   `json:"description,omitempty"`
}

// TenantProvisionConnectorSpec 是连接器节（以 type+spaceCode 标识）。
type TenantProvisionConnectorSpec struct {
	Type      string         `json:"type"`
	SpaceCode string         `json:"space_code"`
	Name      string         `json:"name,omitempty"`
	Enabled   *bool          `json:"enabled,omitempty"` // 缺省 true
	Config    map[string]any `json:"config,omitempty"`
}

// TenantProvisionPermissionSpec 是权限码登记节；type: menu|button|api|data。
type TenantProvisionPermissionSpec struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Type        string `json:"type,omitempty"` // 缺省 api
	SpaceCode   string `json:"space_code,omitempty"`
	Path        string `json:"path,omitempty"`
	Method      string `json:"method,omitempty"`
	Description string `json:"description,omitempty"`
}

// TenantProvisionRequest 是 POST /sysv1/tenants/provision 的请求体：一次调用
// 建齐 租户 + 空间(eiam/ciam) + 管理员 + 角色 + 应用 + 连接器 + 权限码。
// 幂等键 = Code：同 code 重调逐节返回 EXISTED，不报错、密码不重置。
type TenantProvisionRequest struct {
	Code         string                            `json:"code"`                   // 租户代码（幂等键，^[a-z0-9-_]{3,50}$）
	Name         string                            `json:"name"`                   // 企业名
	ExpireTime   string                            `json:"expire_time,omitempty"`  // ISO-8601 文本（可选）
	QuotaUsers   *int                              `json:"quota_users,omitempty"`  // 用户配额，-1 = 不限
	QuotaSpaces  *int                              `json:"quota_spaces,omitempty"` // 空间配额，-1 = 不限
	Spaces       []*TenantProvisionSpaceSpec       `json:"spaces,omitempty"`       // 缺省 = staff(eiam) + portal(ciam) 两个
	Admin        *TenantProvisionAdminSpec         `json:"admin,omitempty"`
	Roles        []*TenantProvisionRoleSpec        `json:"roles,omitempty"`
	Applications []*TenantProvisionApplicationSpec `json:"applications,omitempty"` // 如 per-tenant SERVICE 应用
	Connectors   []*TenantProvisionConnectorSpec   `json:"connectors,omitempty"`
	Permissions  []*TenantProvisionPermissionSpec  `json:"permissions,omitempty"`
}

// ProvisionTenantSection 是租户节（status: CREATED / EXISTED）。
type ProvisionTenantSection struct {
	UUID   string `json:"uuid"`
	Code   string `json:"code"`
	Status string `json:"status"`
}

// ProvisionSpaceSection 是空间节。
type ProvisionSpaceSection struct {
	UUID   string `json:"uuid"`
	Code   string `json:"code"`
	Mode   string `json:"mode"`
	Status string `json:"status"`
}

// ProvisionAdminSection 是管理员节；也是 BindAdmin 的响应类型
// （fixtures provision/AdminSection.json）。
type ProvisionAdminSection struct {
	MembershipUUID string `json:"membership_uuid"`
	Username       string `json:"username"`
	Status         string `json:"status"`
}

// ProvisionItemSection 是角色节条目。
type ProvisionItemSection struct {
	UUID   string `json:"uuid"`
	Code   string `json:"code"`
	Status string `json:"status"`
}

// ProvisionApplicationSection 是应用节。client_secret 仅 status=CREATED 当次
// 返回；EXISTED 重调不重发且服务端不可再查——首次响应必须持久化。
type ProvisionApplicationSection struct {
	UUID         string `json:"uuid"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Status       string `json:"status"`
}

// ProvisionConnectorSection 是连接器节（以 type+spaceCode 标识，无 uuid/code）。
type ProvisionConnectorSection struct {
	SpaceCode string `json:"space_code"`
	Type      string `json:"type"`
	Status    string `json:"status"`
}

// ProvisionPermissionSection 是权限节。
type ProvisionPermissionSection struct {
	Code   string `json:"code"`
	Status string `json:"status"`
}

// TenantProvisionResponse 是开通清单 manifest（fixtures
// provision/TenantProvisionResp.json；各节 status 取值 CREATED/EXISTED/UPSERTED）。
type TenantProvisionResponse struct {
	Tenant       ProvisionTenantSection         `json:"tenant"`
	Spaces       []*ProvisionSpaceSection       `json:"spaces"`
	Admin        *ProvisionAdminSection         `json:"admin"`
	Roles        []*ProvisionItemSection        `json:"roles"`
	Applications []*ProvisionApplicationSection `json:"applications"`
	Connectors   []*ProvisionConnectorSection   `json:"connectors"`
	Permissions  []*ProvisionPermissionSection  `json:"permissions"`
}

// ProvisionNamespace 企业开通编排（server TenantProvisioningController，
// /sysv1/tenants）。
//
// 鉴权 = 全局 S2S：system 租户内绑定 tenant_provisioner 角色的 M2M 应用，
// 先经 client_credentials 换机器 token 再调用（两个端点均要求
// ROLE_system_admin / ROLE_tenant_provisioner）。
type ProvisionNamespace struct {
	c *rest.Client
}

// NewProvisionNamespace 构造 ProvisionNamespace（由集成员挂到 Client）。
func NewProvisionNamespace(c *rest.Client) *ProvisionNamespace { return &ProvisionNamespace{c: c} }

// ProvisionTenant POST /sysv1/tenants/provision（企业开通编排；幂等键 = 请求
// code，同 code 重调逐节返回 EXISTED）。
func (n *ProvisionNamespace) ProvisionTenant(ctx context.Context, req *TenantProvisionRequest) (*TenantProvisionResponse, error) {
	var resp TenantProvisionResponse
	if err := n.c.Do(ctx, http.MethodPost, "/sysv1/tenants/provision", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BindAdmin POST /sysv1/tenants/{tenantUuid}/admin（补绑企业管理员：开通时
// admin 节 LATER 模式的后续补绑通道）。
func (n *ProvisionNamespace) BindAdmin(ctx context.Context, tenantUUID string, admin *TenantProvisionAdminSpec) (*ProvisionAdminSection, error) {
	var resp ProvisionAdminSection
	path := "/sysv1/tenants/" + url.PathEscape(tenantUUID) + "/admin"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, admin, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AuthorizationProbeResult 是机器授权探针的判定结果（无副作用观测）。
type AuthorizationProbeResult struct {
	// Authorized：true = 400 校验错（调用方持有 provision 权限，请求已进入
	// 校验阶段）或 2xx 意外通过；false = 401/403 认证或授权拒绝。
	Authorized bool `json:"authorized"`
	// HTTPStatus 原始状态码（证据留档）。
	HTTPStatus int `json:"http_status"`
	// Code problem+json 业务码（如 forbidden / validation_error）。
	Code string `json:"code"`
}

// ProbeAuthorization 以空体 POST /sysv1/tenants/provision 实测机器授权。
//
// 背景（2026-12-11 实跑校准）：机器令牌（client_credentials）无 roles/
// permissions claim，授权按 subjectType=MACHINE 逐请求查库——SDK 不提供
// 以 claim 自证授权的路径，唯一可信观测是业务探针：
//
//	401/403 = 未授权（角色绑定未生效/密钥错）
//	400     = 已授权（请求进入参数校验，缺 code 的校验错）
//	2xx     = 已授权（不应出现——空体必缺 code；出现即契约漂移，仍判已授权
//	          并以状态码暴露给调用方复核）
//
// bearerToken 显式传入：机器令牌不落 TokenStorage（与 OIDCNamespace 同纪律）。
// 其余非预期状态（5xx 等）返回原始错误——探针不吞故障。
func (n *ProvisionNamespace) ProbeAuthorization(ctx context.Context, bearerToken string) (*AuthorizationProbeResult, error) {
	err := n.c.DoWithHeaders(ctx, http.MethodPost, "/sysv1/tenants/provision", nil,
		map[string]string{"Authorization": "Bearer " + bearerToken},
		map[string]any{}, nil, false)
	if err == nil {
		return &AuthorizationProbeResult{Authorized: true, HTTPStatus: http.StatusOK}, nil
	}
	var apiErr *rest.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.HTTPStatus {
		case http.StatusBadRequest:
			return &AuthorizationProbeResult{Authorized: true, HTTPStatus: apiErr.HTTPStatus, Code: apiErr.Code}, nil
		case http.StatusUnauthorized, http.StatusForbidden:
			return &AuthorizationProbeResult{Authorized: false, HTTPStatus: apiErr.HTTPStatus, Code: apiErr.Code}, nil
		}
	}
	return nil, err
}
