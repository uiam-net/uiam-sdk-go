package authn

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// SPA 单点登录授权（服务端 AuthorizeController，前缀 /v1/auth）。
//
// SPA 携带 access_token 为目标应用换取 authorization_code 的 JSON API：
// AuthorizeParams 校验应用与 consent 状态 →（如需）Consent 记录同意 →
// Authorize 换取带 code 的 redirect_url，再用 OIDC token 端点换令牌。
// 对齐 uiam-sdk-typescript AuthorizeNamespace。

// AuthorizeRequest 是 POST /v1/auth/authorize 的请求体。
type AuthorizeRequest struct {
	ClientID            string `json:"client_id"`
	RedirectURI         string `json:"redirect_uri"`
	Scope               string `json:"scope,omitempty"` // 空格分隔，默认 "openid profile"
	State               string `json:"state,omitempty"`
	CodeChallenge       string `json:"code_challenge,omitempty"`
	CodeChallengeMethod string `json:"code_challenge_method,omitempty"`
	Nonce               string `json:"nonce,omitempty"`
	Resource            string `json:"resource,omitempty"`
}

// AuthorizeResponse 是 POST /v1/auth/authorize 的响应。
type AuthorizeResponse struct {
	// RedirectURL 是携带 code/state 的重定向地址。
	RedirectURL string `json:"redirect_url"`
}

// ScopeInfoResponse 是应用已登记 scope 的展示信息。
type ScopeInfoResponse struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name,omitempty"`
	Description string `json:"description,omitempty"`
}

// AuthorizeParamsRequest 是 GET /v1/auth/authorize/params 的查询参数。
type AuthorizeParamsRequest struct {
	ClientID    string `json:"client_id"`
	RedirectURI string `json:"redirect_uri"`
	Scope       string `json:"scope,omitempty"`
}

// AuthorizeParamsResponse 是 GET /v1/auth/authorize/params 的响应：
// 校验应用与 redirect_uri 并返回 consent 状态。
type AuthorizeParamsResponse struct {
	Valid           bool                 `json:"valid"`
	AppName         string               `json:"app_name"`
	AppType         string               `json:"app_type"`
	SpaceID         string               `json:"space_id"`
	RequiresConsent bool                 `json:"requires_consent"`
	Scopes          []*ScopeInfoResponse `json:"scopes"`
	Error           string               `json:"error"`
	ApprovedScopes  []string             `json:"approved_scopes,omitempty"`
}

// ConsentRequest 是 POST /v1/auth/consent 的请求体（Action: approve / deny）。
type ConsentRequest struct {
	ClientID    string `json:"client_id"`
	Action      string `json:"action"`
	Scope       string `json:"scope,omitempty"`
	State       string `json:"state,omitempty"`
	RedirectURI string `json:"redirect_uri,omitempty"`
}

// ConsentResponse 是 POST /v1/auth/consent 的响应（deny 时 success=false）。
type ConsentResponse struct {
	Success     bool   `json:"success"`
	Status      string `json:"status,omitempty"`
	RedirectURL string `json:"redirect_url,omitempty"`
}

// AuthorizeNamespace SPA 单点登录授权（服务端 /v1/auth，需 JWT）。
type AuthorizeNamespace struct {
	c *rest.Client
}

// NewAuthorizeNamespace 构造授权 namespace（集成员装配进 Client）。
func NewAuthorizeNamespace(c *rest.Client) *AuthorizeNamespace {
	return &AuthorizeNamespace{c: c}
}

// Authorize POST /v1/auth/authorize：access_token 换 authorization_code（需已登录）。
func (n *AuthorizeNamespace) Authorize(ctx context.Context, req *AuthorizeRequest) (*AuthorizeResponse, error) {
	var resp AuthorizeResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/auth/authorize", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AuthorizeParams GET /v1/auth/authorize/params?client_id=&redirect_uri=：
// 校验参数并返回应用/consent 信息（Authorization 头可选，有 token 即携带）。
func (n *AuthorizeNamespace) AuthorizeParams(ctx context.Context, req *AuthorizeParamsRequest) (*AuthorizeParamsResponse, error) {
	q := url.Values{
		"client_id":    []string{req.ClientID},
		"redirect_uri": []string{req.RedirectURI},
	}
	if req.Scope != "" {
		q.Set("scope", req.Scope)
	}
	var resp AuthorizeParamsResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/auth/authorize/params", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Consent POST /v1/auth/consent：记录用户对应用的授权同意/拒绝（需已登录）。
func (n *AuthorizeNamespace) Consent(ctx context.Context, req *ConsentRequest) (*ConsentResponse, error) {
	var resp ConsentResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/auth/consent", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
