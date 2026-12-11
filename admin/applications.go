package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// ---- 应用与模板（uiam-authn OAuth2ManagementController / AppTemplateController）；
// 管理面与消费端 ApplicationsNamespace（/v1/user/**）分立，与 SDK 三语族拆分一致 ----

// ApplicationResponse 是管理端应用 Resp（fixtures admin/ApplicationResp.json；
// 服务端逐字段显式 @JsonProperty 锁键照抄；status =
// DRAFT/PENDING/ACTIVE/SUSPENDED/REJECTED/LOCKED）。
type ApplicationResponse struct {
	ID                      string   `json:"id"`
	Code                    string   `json:"code"`
	Name                    string   `json:"name"`
	Description             string   `json:"description"`
	AppType                 string   `json:"app_type"` // WEB / NATIVE / SERVICE
	Protocol                string   `json:"protocol"` // OIDC / SAML / HEADER / LINK / LDAP_SERVER
	ClientID                string   `json:"client_id"`
	TenantID                string   `json:"tenant_id"`
	RedirectURIs            []string `json:"redirect_uris"`
	PostLogoutRedirectURIs  []string `json:"post_logout_redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	Scopes                  []string `json:"scopes"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	Status                  string   `json:"status"`
	IsDefaultLogin          bool     `json:"is_default_login"`
	LogoURL                 string   `json:"logo_url"`
	HomeURL                 string   `json:"home_url"`
	PrivacyURL              string   `json:"privacy_url"`
	TermsURL                string   `json:"terms_url"`
	ApprovalNotes           string   `json:"approval_notes"`
	JwksKids                []string `json:"jwks_kids"`
	ReuseRefreshTokens      bool     `json:"reuse_refresh_tokens"`
	Tags                    []string `json:"tags"`
	DefaultSpaceCode        string   `json:"default_space_code"`
	QrConfirmDeepLink       string   `json:"qr_confirm_deep_link"`
	IsCrossTenant           bool     `json:"is_cross_tenant"`
	CreatedAt               string   `json:"created_at"`
	UpdatedAt               string   `json:"updated_at"`
}

// ApplicationSecretResponse 是 instantiate/reset 的一次性密钥响应（fixtures
// admin/ApplicationSecretResp.json；明文 client_secret 仅此一次返回，必须持久化）。
type ApplicationSecretResponse struct {
	ID              string `json:"id"`
	ClientID        string `json:"client_id"`
	Name            string `json:"name"`
	ClientSecret    string `json:"client_secret"`
	SecretExposedAt string `json:"secret_exposed_at"`
}

// AdminApplicationCreateRequest 是 POST /admv1/applications 的请求体
// （服务端 ApplicationCreateReq 管理链必填子集；AppType：WEB|SPA|NATIVE|SERVICE）。
type AdminApplicationCreateRequest struct {
	Code         string   `json:"code"`
	Name         string   `json:"name"`
	Description  string   `json:"description,omitempty"`
	AppType      string   `json:"app_type"`
	RedirectURIs []string `json:"redirect_uris,omitempty"`
	GrantTypes   []string `json:"grant_types,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
	// TokenEndpointAuthMethod 缺省 client_secret_basic。
	TokenEndpointAuthMethod string `json:"token_endpoint_auth_method,omitempty"`
}

// AdminApplicationSecretResponse 是 POST /admv1/applications 与
// POST /admv1/applications/{id}/reset-secret 的响应（服务端
// ApplicationSecretResp）。ClientSecret 仅本次响应可见（一次性），SDK
// 不落任何存储——调用方须立即转存受控运行状态。
type AdminApplicationSecretResponse struct {
	ID              string `json:"id"`
	ClientID        string `json:"client_id"`
	Name            string `json:"name"`
	ClientSecret    string `json:"client_secret"`
	SecretExposedAt string `json:"secret_exposed_at"`
}

// ApplicationRolesRequest 是 PUT /admv1/applications/{id}/roles 的请求体
// （全量替换语义：覆盖 SA 的 MACHINE 主体角色集，下一次 M2M 请求即生效）。
type ApplicationRolesRequest struct {
	RoleIDs []string `json:"role_ids"`
}

// AdminApplicationResponse 是应用生命周期端点（suspend/activate）的响应
// （服务端 ApplicationResp 精简面）。
type AdminApplicationResponse struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	AppType  string `json:"app_type"`
	ClientID string `json:"client_id"`
	Status   string `json:"status"`
}

// ApplicationTokenListResult 是 GET /admv1/applications/{id}/tokens 的响应
// （controller 手拼 map：records/total + camelCase debug 节，非 PageResult 信封；
// records 元素为令牌记录 map，字段由服务端 TokenService 决定，SDK 不强行收窄）。
type ApplicationTokenListResult struct {
	Records []map[string]any `json:"records"`
	Total   int              `json:"total"`
	Debug   struct {
		AppID    string `json:"appId"`
		ClientID string `json:"clientId"`
		AppName  string `json:"appName"`
	} `json:"debug"`
}

// AppTemplateResponse 是 GET /admv1/app-templates 目录项（fixtures
// admin/AppTemplateResp.json；config_schema/default_paths 为任意 JSON，透传）。
type AppTemplateResponse struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Category     string `json:"category"` // standard/social/enterprise
	Protocol     string `json:"protocol"` // OIDC/SAML/HEADER/LINK/LDAP_SERVER
	IconURL      string `json:"icon_url"`
	DocsURL      string `json:"docs_url"`
	ConfigSchema any    `json:"config_schema"`
	DefaultPaths any    `json:"default_paths"`
	SortOrder    int    `json:"sort_order"`
	Enabled      bool   `json:"enabled"`
}

// TemplateInstantiateRequest 是 POST /admv1/app-templates/{code}/instantiate
// 与 /verify 的请求体（server TemplateInstantiateReq：只携带展示名 + 模板配置）。
type TemplateInstantiateRequest struct {
	Name   string            `json:"name,omitempty"` // 缺省用模板名称
	Config map[string]string `json:"config,omitempty"`
}

// TemplateCheck 是单项探测结果。
type TemplateCheck struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// TemplateVerifyResponse 是 POST /admv1/app-templates/{code}/verify 的响应
// （fixtures admin/TemplateVerifyResp.json；checks 逐项聚合，不抛网络异常）。
type TemplateVerifyResponse struct {
	OK     bool             `json:"ok"`
	Checks []*TemplateCheck `json:"checks"`
}

// CreateApplication POST /admv1/applications（管理面建应用；SERVICE 类型
// 附带服务账号）。守卫码 tenant:application:create。
func (n *AdminNamespace) CreateApplication(ctx context.Context,
	req *AdminApplicationCreateRequest) (*AdminApplicationSecretResponse, error) {
	var resp AdminApplicationSecretResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/applications", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ReplaceApplicationRoles PUT /admv1/applications/{id}/roles（SA/MACHINE 主体
// 角色全量替换——机器令牌无 roles claim，授权按 MACHINE 主体逐请求查库，
// 本端点是机器授权的唯一管理入口；返回替换后角色集）。守卫码
// tenant:application:update。
func (n *AdminNamespace) ReplaceApplicationRoles(ctx context.Context, appUUID string,
	roleUUIDs []string) (*rest.PageResult[RoleResponse], error) {
	path := "/admv1/applications/" + url.PathEscape(appUUID) + "/roles"
	var resp rest.PageResult[RoleResponse]
	if err := n.c.Do(ctx, http.MethodPut, path, nil,
		&ApplicationRolesRequest{RoleIDs: roleUUIDs}, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SuspendApplication POST /admv1/applications/{id}/suspend（挂起应用：
// 机器令牌断流，授权链即刻收紧）。
func (n *AdminNamespace) SuspendApplication(ctx context.Context,
	appUUID string) (*AdminApplicationResponse, error) {
	path := "/admv1/applications/" + url.PathEscape(appUUID) + "/suspend"
	var resp AdminApplicationResponse
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ActivateApplication POST /admv1/applications/{id}/activate（恢复应用）。
func (n *AdminNamespace) ActivateApplication(ctx context.Context,
	appUUID string) (*AdminApplicationResponse, error) {
	path := "/admv1/applications/" + url.PathEscape(appUUID) + "/activate"
	var resp AdminApplicationResponse
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListApplicationTokens GET /admv1/applications/{id}/tokens —— 应用活跃令牌清单。
func (n *AdminNamespace) ListApplicationTokens(ctx context.Context, appUUID string) (*ApplicationTokenListResult, error) {
	path := "/admv1/applications/" + url.PathEscape(appUUID) + "/tokens"
	var resp ApplicationTokenListResult
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RevokeApplicationTokens DELETE /admv1/applications/{id}/tokens —— 吊销应用
// 全部令牌（204 无响应体；存量 access token 立即 401、refresh 立即失效）。
func (n *AdminNamespace) RevokeApplicationTokens(ctx context.Context, appUUID string) error {
	path := "/admv1/applications/" + url.PathEscape(appUUID) + "/tokens"
	return n.c.Do(ctx, http.MethodDelete, path, nil, nil, nil, true)
}

// Application GET /admv1/applications/{id}（管理端应用详情；路径 id 为应用 uuid）。
func (n *AdminNamespace) Application(ctx context.Context, id string) (*ApplicationResponse, error) {
	var resp ApplicationResponse
	path := "/admv1/applications/" + url.PathEscape(id)
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Applications GET /admv1/applications（租户应用分页，uniscrm 查询标准入口）。
func (n *AdminNamespace) Applications(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[ApplicationResponse], error) {
	var resp rest.PageResult[ApplicationResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/applications", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ResetApplicationSecret POST /admv1/applications/{id}/reset-secret（重置密钥；
// 明文 client_secret 仅本次返回）。
func (n *AdminNamespace) ResetApplicationSecret(ctx context.Context, id string) (*ApplicationSecretResponse, error) {
	var resp ApplicationSecretResponse
	path := "/admv1/applications/" + url.PathEscape(id) + "/reset-secret"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AppTemplates GET /admv1/app-templates（模板目录，裸数组非分页信封；含
// enabled=false 的占位模板，按 sort_order 升序）。
func (n *AdminNamespace) AppTemplates(ctx context.Context) ([]*AppTemplateResponse, error) {
	var resp []*AppTemplateResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/app-templates", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// InstantiateAppTemplate POST /admv1/app-templates/{code}/instantiate（从模板
// 实例化应用；grantTypes/scopes 由模板 protocol 决定；client_secret 明文仅本次返回）。
func (n *AdminNamespace) InstantiateAppTemplate(ctx context.Context, code string, req *TemplateInstantiateRequest) (*ApplicationSecretResponse, error) {
	var resp ApplicationSecretResponse
	path := "/admv1/app-templates/" + url.PathEscape(code) + "/instantiate"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// VerifyAppTemplate POST /admv1/app-templates/{code}/verify（实例化前的连接
// 探测，checks 逐项聚合，不抛网络异常）。
func (n *AdminNamespace) VerifyAppTemplate(ctx context.Context, code string, req *TemplateInstantiateRequest) (*TemplateVerifyResponse, error) {
	var resp TemplateVerifyResponse
	path := "/admv1/app-templates/" + url.PathEscape(code) + "/verify"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
