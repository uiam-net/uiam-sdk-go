package authentication

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ---- 认证核心 DTO（wire snake_case；对齐 fixtures auth/*.json）----

// AuthTokenResponse 是令牌签发的公共形态（fixtures AuthTokenResp.json）。
// 置空契约：flow continuation 为 PENDING/DENIED 时服务端置 access_token 空、
// refresh_token null（防 refresh 换新绕过）——SDK 侧空值即不落存储。
type AuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
	// Flow 是认证流程会话续接（可选，nil = 传统行为）。请求带 flow_token 时由服务端挂载；
	// flow.state 为 PENDING/DENIED 时服务端同时置空 AccessToken/RefreshToken，
	// MFA 补验或拒绝必须先在 flow 会话上完成。
	Flow *FlowInstanceResponse `json:"flow,omitempty"`
}

// UserInfo 是登录响应中的用户摘要（fixtures LoginResp.user）。
type UserInfo struct {
	UserID     string `json:"user_id"`
	Username   string `json:"username"`
	Nickname   string `json:"nickname"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Avatar     string `json:"avatar"`
	TenantID   string `json:"tenant_id"`
	TenantCode string `json:"tenant_code"`
	TenantName string `json:"tenant_name"`
	SpaceID    string `json:"space_id"`
}

// TenantInfo 是候选租户项。
type TenantInfo struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Logo string `json:"logo"`
}

// SpaceInfo 是候选空间项。
type SpaceInfo struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	TenantID string `json:"tenant_id"`
}

// LoginResponse 是登录类端点的完整响应（fixtures LoginResp.json）：
// 令牌 + 用户 + 三类 pending 门（MFA / 租户选择 / 空间选择）。
type LoginResponse struct {
	AuthTokenResponse
	User *UserInfo `json:"user"`

	RequiresTenantSelection bool          `json:"requires_tenant_selection"`
	AvailableTenants        []*TenantInfo `json:"available_tenants"`
	RequiresSpaceSelection  bool          `json:"requires_space_selection"`
	AvailableSpaces         []*SpaceInfo  `json:"available_spaces"`
	RequiresMfa             bool          `json:"requires_mfa"`
	MfaToken                string        `json:"mfa_token"`
}

// CurrentUserResponse 是 GET /v1/auth/me 的响应（fixtures CurrentUserResp.json）。
type CurrentUserResponse struct {
	ID              string `json:"id"`
	Username        string `json:"username"`
	DisplayName     string `json:"display_name"`
	Email           string `json:"email"`
	Avatar          string `json:"avatar"`
	RoleCode        string `json:"role_code"`
	RoleLevel       int    `json:"role_level"`
	IsPlatformAdmin bool   `json:"is_platform_admin"`
	TenantID        string `json:"tenant_id"`
	TenantCode      string `json:"tenant_code"`
	TenantName      string `json:"tenant_name"`
	SpaceID         string `json:"space_id"`
	SpaceName       string `json:"space_name"`
	ExpiresAt       string `json:"expires_at"`
}

// AvailableTenantsResponse 是 GET /v1/auth/available-tenants 的响应。
type AvailableTenantsResponse struct {
	Identifier string        `json:"identifier"`
	Tenants    []*TenantInfo `json:"tenants"`
	Count      int           `json:"count"`
}

// AuthClient handles sessions after FlowClient completes authentication.
type AuthClient struct {
	c *rest.Client
}

// NewAuthClient 构造认证域（Client 装配时调用）。
func NewAuthClient(c *rest.Client) *AuthClient { return &AuthClient{c: c} }

func (a *AuthClient) storeTokens(r *LoginResponse) {
	if r.AccessToken != "" {
		a.c.Tokens().Set(r.AccessToken, r.RefreshToken)
	}
}

// AvailableTenants GET /v1/auth/available-tenants?identifier=（跨租户账号的候选租户）。
func (a *AuthClient) AvailableTenants(ctx context.Context, identifier string) (*AvailableTenantsResponse, error) {
	q := url.Values{"identifier": []string{identifier}}
	var resp AvailableTenantsResponse
	if err := a.c.Do(ctx, http.MethodGet, "/v1/auth/available-tenants", q, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Refresh POST /v1/refresh。refreshToken 为空时取 TokenStorage 中的存量；
// 两者皆无则报错（对齐 TS SDK 行为）。
func (a *AuthClient) Refresh(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	if refreshToken == "" {
		_, refreshToken = a.c.Tokens().Get()
	}
	if refreshToken == "" {
		return nil, fmt.Errorf("uiam: no refresh token available: pass refreshToken or login first")
	}
	var resp LoginResponse
	body := map[string]string{"refresh_token": refreshToken}
	if err := a.c.Do(ctx, http.MethodPost, "/v1/refresh", nil, body, &resp, false); err != nil {
		return nil, err
	}
	a.storeTokens(&resp)
	return &resp, nil
}

// Me GET /v1/auth/me（当前登录用户）。
func (a *AuthClient) Me(ctx context.Context) (*CurrentUserResponse, error) {
	var resp CurrentUserResponse
	if err := a.c.Do(ctx, http.MethodGet, "/v1/auth/me", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SwitchTenant POST /v1/token/switch-tenant（重签目标租户令牌并写回存储）。
func (a *AuthClient) SwitchTenant(ctx context.Context, targetTenantCode string) (*LoginResponse, error) {
	var resp LoginResponse
	body := map[string]string{"target_tenant_code": targetTenantCode}
	if err := a.c.Do(ctx, http.MethodPost, "/v1/token/switch-tenant", nil, body, &resp, true); err != nil {
		return nil, err
	}
	a.storeTokens(&resp)
	return &resp, nil
}

// Logout POST /v1/logout（吊销当前令牌；成功后清空本地令牌）。
func (a *AuthClient) Logout(ctx context.Context) error {
	if err := a.c.Do(ctx, http.MethodPost, "/v1/logout", nil, nil, nil, true); err != nil {
		return err
	}
	a.c.Tokens().Clear()
	return nil
}

// LogoutAll POST /v1/logout/all（全端登出；userId 为空时作用于当前用户）。
func (a *AuthClient) LogoutAll(ctx context.Context, userId string) error {
	body := struct {
		UserID string `json:"user_id,omitempty"`
	}{UserID: userId}
	if err := a.c.Do(ctx, http.MethodPost, "/v1/logout/all", nil, body, nil, true); err != nil {
		return err
	}
	a.c.Tokens().Clear()
	return nil
}

// ConsumeBridgeToken POST /v1/authn/bridge/consume（社交登录回跳后用一次性
// 桥接令牌换令牌）。
func (a *AuthClient) ConsumeBridgeToken(ctx context.Context, bridgeToken string) (*AuthTokenResponse, error) {
	var resp AuthTokenResponse
	body := map[string]string{"bridge_token": bridgeToken}
	if err := a.c.Do(ctx, http.MethodPost, "/v1/authn/bridge/consume", nil, body, &resp, false); err != nil {
		return nil, err
	}
	if resp.AccessToken != "" {
		a.c.Tokens().Set(resp.AccessToken, resp.RefreshToken)
	}
	return &resp, nil
}
