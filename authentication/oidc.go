package authentication

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/url"
)

// ---- OIDC 令牌端点 DTO（服务端 /oidc/token，RFC 6749 表单 wire）----

// OIDCTokenResponse 是 POST /oidc/token 成功响应（RFC 6749 §5.1）。
// 机器令牌（client_credentials）不带 refresh_token。
type OIDCTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

// ClientCredentialsRequest 是 client_credentials grant（M2M 机器令牌）：
// client_secret_basic（HTTP Basic）认证 + grant_type 表单。真实服务端
// 机器令牌无 roles/permissions claim——授权按 subjectType=MACHINE 逐请求
// 查库，调用方以业务探针实测授权（403=未授权），不得以 claim 自证。
type ClientCredentialsRequest struct {
	// ClientID 应用 code（Basic 用户名）。
	ClientID string
	// ClientSecret 应用密钥（仅本请求使用，SDK 不落任何存储）。
	ClientSecret string
	// Scope 可选，缺省 openid。
	Scope string
}

// OIDCClient OIDC 令牌端点（服务端 /oidc/token）。与 uiam-sdk-typescript
// OidcNamespace.token() 平级；覆盖 client_credentials（M2M 机器令牌）与
// authorization_code（OAuth2.1 授权码换发，PKCE）两个 grant。
// 令牌不写 TokenStorage——机器令牌与会话令牌混存会污染用户态上下文。
type OIDCClient struct {
	c *rest.Client
}

// NewOIDCClient 构造 OIDC 令牌域（组合根接入 Client 时调用）。
func NewOIDCClient(c *rest.Client) *OIDCClient { return &OIDCClient{c: c} }

// ClientCredentials POST /oidc/token（grant_type=client_credentials）。
func (n *OIDCClient) ClientCredentials(ctx context.Context, req *ClientCredentialsRequest) (*OIDCTokenResponse, error) {
	scope := req.Scope
	if scope == "" {
		scope = "openid"
	}
	form := url.Values{
		"grant_type": {"client_credentials"},
		"scope":      {scope},
	}
	var resp OIDCTokenResponse
	if err := n.c.DoForm(ctx, "/oidc/token", form, req.ClientID, req.ClientSecret, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AuthorizationCodeRequest 是 authorization_code grant（OAuth2.1）：授权端点
// （SPA access_token 换 code，authentication.Authorize）签发的一次性 code
// 换取目标应用令牌。PKCE：授权请求带 code_challenge 时必须回 code_verifier。
type AuthorizationCodeRequest struct {
	// ClientID 应用 code（Basic 用户名）。
	ClientID string
	// ClientSecret 应用密钥（仅本请求使用，SDK 不落任何存储）。
	ClientSecret string
	// Code 授权端点签发的 authorization_code（一次性、短时效）。
	Code string
	// RedirectURI 必须与授权请求完全一致（服务端逐一比对）。
	RedirectURI string
	// CodeVerifier PKCE 校验器（S256 challenge 对应的原文）。
	CodeVerifier string
}

// AuthorizationCode POST /oidc/token（grant_type=authorization_code）。
// 与 ClientCredentials 同端点同响应 wire（OIDCTokenResponse，授权码流含
// refresh_token）；令牌不写 TokenStorage，由调用方显式装入目标实例。
func (n *OIDCClient) AuthorizationCode(ctx context.Context, req *AuthorizationCodeRequest) (*OIDCTokenResponse, error) {
	form := url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {req.Code},
		"redirect_uri": {req.RedirectURI},
	}
	if req.CodeVerifier != "" {
		form.Set("code_verifier", req.CodeVerifier)
	}
	var resp OIDCTokenResponse
	if err := n.c.DoForm(ctx, "/oidc/token", form, req.ClientID, req.ClientSecret, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
