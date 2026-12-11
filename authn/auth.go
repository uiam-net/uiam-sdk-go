package authn

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ---- 认证核心 DTO（wire snake_case；对齐 fixtures auth/*.json）----

// LoginRequest 是 POST /v1/login 的请求体。
type LoginRequest struct {
	TenantCode string `json:"tenant_code,omitempty"`
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
	CaptchaKey string `json:"captcha_key,omitempty"`
	Captcha    string `json:"captcha,omitempty"`
}

// MfaVerifyRequest 是 POST /v1/auth/mfa/verify 的请求体。
type MfaVerifyRequest struct {
	MfaToken string `json:"mfa_token"`
	Code     string `json:"code"`
}

// SelectTenantRequest 是 POST /v1/login/select-tenant 的请求体
// （selection_token 免密与 identifier+password 重登双路径）。
type SelectTenantRequest struct {
	Identifier     string `json:"identifier,omitempty"`
	Password       string `json:"password,omitempty"`
	TenantCode     string `json:"tenant_code"`
	SpaceCode      string `json:"space_code,omitempty"`
	SelectionToken string `json:"selection_token,omitempty"`
}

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
	SelectionToken          string        `json:"selection_token"`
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

// LoginConnectorOption 是登录方式协商中的社交连接器入口项。
type LoginConnectorOption struct {
	Type string `json:"type"`
	Mode string `json:"mode"`
}

// LoginOptionsResponse 是 GET /v1/auth/login-options 的响应（fixtures LoginOptionsResp.json）。
type LoginOptionsResponse struct {
	AppName           string                  `json:"app_name"`
	SpaceID           string                  `json:"space_id"`
	Connectors        []*LoginConnectorOption `json:"connectors"`
	PasskeyEnabled    bool                    `json:"passkey_enabled"`
	QrEnabled         bool                    `json:"qr_enabled"`
	SelfSignupEnabled bool                    `json:"self_signup_enabled"`
}

// AuthNamespace 认证核心（服务端 AuthController，前缀 /v1）。
// 登录类成功响应自动写入 TokenStorage，此后请求自动附 Bearer。
//
// login / verify-mfa / select-tenant 三端点服务端已标 @deprecated（行为不变，
// 保留至 v3.0；新接入可等服务端 flow 编排面进入 Go SDK，见 README 路线图）。
type AuthNamespace struct {
	c *rest.Client
}

// NewAuthNamespace 构造认证域（Client 装配时调用）。
func NewAuthNamespace(c *rest.Client) *AuthNamespace { return &AuthNamespace{c: c} }

func (a *AuthNamespace) storeTokens(r *LoginResponse) {
	if r.AccessToken != "" {
		a.c.Tokens().Set(r.AccessToken, r.RefreshToken)
	}
}

// Login POST /v1/login（密码登录；响应可能带 MFA / 租户选择 pending 门）。
func (a *AuthNamespace) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	var resp LoginResponse
	if err := a.c.Do(ctx, http.MethodPost, "/v1/login", nil, req, &resp, false); err != nil {
		return nil, err
	}
	a.storeTokens(&resp)
	return &resp, nil
}

// VerifyMFA POST /v1/auth/mfa/verify（二段验证；成功换回完整令牌）。
func (a *AuthNamespace) VerifyMFA(ctx context.Context, req *MfaVerifyRequest) (*LoginResponse, error) {
	var resp LoginResponse
	if err := a.c.Do(ctx, http.MethodPost, "/v1/auth/mfa/verify", nil, req, &resp, false); err != nil {
		return nil, err
	}
	a.storeTokens(&resp)
	return &resp, nil
}

// SelectTenant POST /v1/login/select-tenant（登录期租户/空间选择）。
func (a *AuthNamespace) SelectTenant(ctx context.Context, req *SelectTenantRequest) (*LoginResponse, error) {
	var resp LoginResponse
	if err := a.c.Do(ctx, http.MethodPost, "/v1/login/select-tenant", nil, req, &resp, false); err != nil {
		return nil, err
	}
	a.storeTokens(&resp)
	return &resp, nil
}

// AvailableTenants GET /v1/auth/available-tenants?identifier=（跨租户账号的候选租户）。
func (a *AuthNamespace) AvailableTenants(ctx context.Context, identifier string) (*AvailableTenantsResponse, error) {
	q := url.Values{"identifier": []string{identifier}}
	var resp AvailableTenantsResponse
	if err := a.c.Do(ctx, http.MethodGet, "/v1/auth/available-tenants", q, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// LoginOptions GET /v1/auth/login-options（第一方门户登录方式协商；
// clientId 可选，走应用空间解析）。
func (a *AuthNamespace) LoginOptions(ctx context.Context, clientId string) (*LoginOptionsResponse, error) {
	q := url.Values{}
	if clientId != "" {
		q.Set("client_id", clientId)
	}
	var resp LoginOptionsResponse
	if err := a.c.Do(ctx, http.MethodGet, "/v1/auth/login-options", q, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Refresh POST /v1/refresh。refreshToken 为空时取 TokenStorage 中的存量；
// 两者皆无则报错（对齐 TS SDK 行为）。
func (a *AuthNamespace) Refresh(ctx context.Context, refreshToken string) (*LoginResponse, error) {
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
func (a *AuthNamespace) Me(ctx context.Context) (*CurrentUserResponse, error) {
	var resp CurrentUserResponse
	if err := a.c.Do(ctx, http.MethodGet, "/v1/auth/me", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SwitchTenant POST /v1/token/switch-tenant（重签目标租户令牌并写回存储）。
func (a *AuthNamespace) SwitchTenant(ctx context.Context, targetTenantCode string) (*LoginResponse, error) {
	var resp LoginResponse
	body := map[string]string{"target_tenant_code": targetTenantCode}
	if err := a.c.Do(ctx, http.MethodPost, "/v1/token/switch-tenant", nil, body, &resp, true); err != nil {
		return nil, err
	}
	a.storeTokens(&resp)
	return &resp, nil
}

// Logout POST /v1/logout（吊销当前令牌；成功后清空本地令牌）。
func (a *AuthNamespace) Logout(ctx context.Context) error {
	if err := a.c.Do(ctx, http.MethodPost, "/v1/logout", nil, nil, nil, true); err != nil {
		return err
	}
	a.c.Tokens().Clear()
	return nil
}

// LogoutAll POST /v1/logout/all（全端登出；userId 为空时作用于当前用户）。
func (a *AuthNamespace) LogoutAll(ctx context.Context, userId string) error {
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
func (a *AuthNamespace) ConsumeBridgeToken(ctx context.Context, bridgeToken string) (*AuthTokenResponse, error) {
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
