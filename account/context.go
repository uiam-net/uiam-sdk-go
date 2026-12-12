package account

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wire"
	"github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// ---- 租户/空间上下文 DTO（服务端 UserContextController /v1/user/** 与
// SpaceController GET /v1/user/spaces；对齐 fixtures context/*.json）----

// TenantRef 是关联租户的小对象（uuid-only 外部契约）。
type TenantRef struct {
	UUID string `json:"uuid"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// SpaceRef 是关联空间的小对象。
type SpaceRef struct {
	UUID string `json:"uuid"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// IdentityRef 是关联身份的小对象。
type IdentityRef struct {
	UUID     string `json:"uuid"`
	Username string `json:"username"`
}

// UserTenantResponse 是 GET /v1/user/tenants 条目（fixtures UserTenantResp.json）。
type UserTenantResponse struct {
	UUID       string `json:"uuid"`
	TenantCode string `json:"tenant_code"`
	TenantName string `json:"tenant_name"`
	IsPrimary  bool   `json:"is_primary"`
	// AccessLevel：FULL / READONLY（一期恒为 FULL）。
	AccessLevel string `json:"access_level"`
}

// SpaceResponse 由 admin 包声明（GET /admv1/spaces 分页元素）——GET /v1/user/spaces
// 返回的是同一个服务端 core SpaceResp（SpaceController 的 UserSpacesResp
// current_space/spaces 字段），wire 形状一致，此处直接复用不重复声明。

// UserSpacesResponse 是 GET /v1/user/spaces 的响应：主空间优先排序，
// 消费方可取 CurrentSpace/首元素为默认。
type UserSpacesResponse struct {
	CurrentSpace *management.SpaceResponse   `json:"current_space"`
	Spaces       []*management.SpaceResponse `json:"spaces"`
}

// UserSpaceResponse 是 GET /v1/user/tenants/{tenantId}/spaces 的条目
// （服务端 UserContextController listSpaces → UserSpaceResp；
// fixtures context/UserSpaceResp.json）。
type UserSpaceResponse struct {
	UUID      string `json:"uuid"`
	Code      string `json:"space_code"`
	Name      string `json:"space_name"`
	IsPrimary bool   `json:"is_primary"`
}

// UserContextResponse 是 GET /v1/user/context 的响应（fixtures UserContextResp.json）：
// 当前租户/空间/身份 Ref + membership uuid。
type UserContextResponse struct {
	Tenant       TenantRef   `json:"tenant"`
	Space        SpaceRef    `json:"space"`
	Identity     IdentityRef `json:"identity"`
	MembershipID string      `json:"membership_id"`
}

// SwitchContextRequest 是 POST /v1/user/context 的请求体（两字段均为 uuid）。
type SwitchContextRequest struct {
	// TenantID 是目标租户 uuid。
	TenantID string `json:"tenant_id"`
	// SpaceID 是目标空间 uuid。
	SpaceID string `json:"space_id"`
}

// SwitchContextResult 是 POST /v1/user/context 的响应（fixtures SwitchContextResult.json）：
// 携带新 membership 的重签令牌 + 新上下文。
type SwitchContextResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	MembershipID string `json:"membership_id"`
	TenantID     string `json:"tenant_id"`
	SpaceID      string `json:"space_id"`
}

// ContextClient 租户/空间上下文（服务端 UserContextController /v1/user/**，
// 需 JWT）。外部标识一律 uuid；列表与当前上下文返回 Ref 小对象。
type ContextClient struct {
	c *rest.Client
}

// NewContextClient 构造上下文域（集成员接入 Client 时调用）。
func NewContextClient(c *rest.Client) *ContextClient { return &ContextClient{c: c} }

// Tenants GET /v1/user/tenants（当前身份可达租户，去重，带 is_primary/access_level）。
func (n *ContextClient) Tenants(ctx context.Context) ([]*UserTenantResponse, error) {
	var resp wire.ListData[*UserTenantResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/tenants", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// Spaces GET /v1/user/spaces（当前用户可访问空间列表，主空间优先，含当前空间）。
func (n *ContextClient) Spaces(ctx context.Context) (*UserSpacesResponse, error) {
	var resp UserSpacesResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/spaces", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// TenantSpaces GET /v1/user/tenants/{tenantId}/spaces（指定可达租户下的空间
// 列表，path 为租户 uuid——选租户后选空间的上下文路径）。
func (n *ContextClient) TenantSpaces(ctx context.Context, tenantUUID string) ([]*UserSpaceResponse, error) {
	path := "/v1/user/tenants/" + url.PathEscape(tenantUUID) + "/spaces"
	var resp wire.ListData[*UserSpaceResponse]
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetContext GET /v1/user/context（当前租户/空间/身份上下文 + membership uuid）。
func (n *ContextClient) Get(ctx context.Context) (*UserContextResponse, error) {
	var resp UserContextResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/context", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SwitchContext POST /v1/user/context（校验 membership 后重签目标上下文令牌；
// 成功且 access_token 非空时自动写入 TokenStorage，响应未带 refresh_token 时
// 保留存量，对齐 Kotlin ContextService 策略）。
func (n *ContextClient) Switch(ctx context.Context, req *SwitchContextRequest) (*SwitchContextResult, error) {
	var resp SwitchContextResult
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/context", nil, req, &resp, true); err != nil {
		return nil, err
	}
	if resp.AccessToken != "" {
		_, oldRefresh := n.c.Tokens().Get()
		refresh := resp.RefreshToken
		if refresh == "" {
			refresh = oldRefresh
		}
		n.c.Tokens().Set(resp.AccessToken, refresh)
	}
	return &resp, nil
}
