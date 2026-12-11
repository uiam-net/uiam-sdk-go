package authn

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

// OIDCNamespace OIDC 令牌端点（服务端 /oidc/token）。与 uiam-sdk-typescript
// OidcNamespace.token() 平级；authorization_code/refresh_token/password grant
// 由其覆盖，本域先补 Go 侧缺口 client_credentials（M2M 验收链刚需）。
// 令牌不写 TokenStorage——机器令牌与会话令牌混存会污染用户态上下文。
type OIDCNamespace struct {
	c *rest.Client
}

// NewOIDCNamespace 构造 OIDC 令牌域（组合根接入 Client 时调用）。
func NewOIDCNamespace(c *rest.Client) *OIDCNamespace { return &OIDCNamespace{c: c} }

// ClientCredentials POST /oidc/token（grant_type=client_credentials）。
func (n *OIDCNamespace) ClientCredentials(ctx context.Context, req *ClientCredentialsRequest) (*OIDCTokenResponse, error) {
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
