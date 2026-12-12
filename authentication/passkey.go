package authentication

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wire"
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// WebAuthn / Passkey（服务端 WebAuthnController，前缀 /v1/authn/passkey）。
//
// 浏览器驱动 ceremony，SDK 只透传 Base64URL 透明工件。该组是服务端全局
// SNAKE_CASE 策略下的混合 wire 方言（对齐 fixtures passkey/*.json 与服务端
// Req 类逐字段 @JsonProperty 锁定）：
//   - 请求体走 camel 锁定直传（clientDataJSON 等是 WebAuthn 浏览器惯例）；
//     两个 snake 锁定特例：attestation options 的 `display_name`（服务端 Req
//     未注解，按全局策略收 snake 键）、assertion options 的 `user_identifier`
//     （服务端显式 @JsonProperty 锁 snake）;
//   - 响应键大多被服务端锁 camel（rpId / displayName / credentialId / …），
//     唯 authenticatorSelection 按 wire `authenticator_selection` 收 snake 键
//     （fixtures passkey/WebAuthnRegistrationResp.json）。
//
// json tag 即 wire 键原样，不做用例归一层。

// WebAuthnAttestationOptionsRequest 是 POST /v1/authn/passkey/attestation/options
// 的请求体（wire 键 display_name——服务端 Req 未锁注解，按全局 SNAKE_CASE 收键）。
type WebAuthnAttestationOptionsRequest struct {
	DisplayName string `json:"display_name,omitempty"`
}

// WebAuthnAssertionOptionsRequest 是 POST /v1/authn/passkey/assertion/options
// 的请求体（服务端锁定 snake 键的唯一例外：@JsonProperty("user_identifier")）。
type WebAuthnAssertionOptionsRequest struct {
	UserIdentifier string `json:"user_identifier,omitempty"`
}

// WebAuthnRegistrationRequest 是 POST /v1/authn/passkey/attestation/result 的
// 请求体（wire 键锁定 camel）。clientDataJSON / attestationObject 原样透传
// 浏览器 PublicKeyCredential 的对应字段。
type WebAuthnRegistrationRequest struct {
	DisplayName       string   `json:"displayName"`
	ClientDataJSON    string   `json:"clientDataJSON"`
	AttestationObject string   `json:"attestationObject"`
	Transports        []string `json:"transports,omitempty"`
}

// WebAuthnLoginRequest 是 POST /v1/authn/passkey/assertion/result 的请求体
// （wire 键锁定 camel，WebAuthn 浏览器惯例）。
type WebAuthnLoginRequest struct {
	UserIdentifier    string `json:"userIdentifier"`
	CredentialID      string `json:"credentialId"`
	ClientDataJSON    string `json:"clientDataJSON"`
	AuthenticatorData string `json:"authenticatorData"`
	Signature         string `json:"signature"`
	UserHandle        string `json:"userHandle,omitempty"`
}

// WebAuthnUserResponse 是 options 响应中的用户摘要（wire 键 id/name/displayName/icon）。
type WebAuthnUserResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Icon        string `json:"icon"`
}

// WebAuthnCredentialDescriptorResponse 是 exclude/allowCredentials 项
// （单词键，服务端无用例覆盖）。
type WebAuthnCredentialDescriptorResponse struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Transports []string `json:"transports"`
}

// WebAuthnAuthenticatorResponse 是 authenticator_selection 载荷
// （wire 键 authenticatorAttachment/requireUserVerification/residentKey）。
type WebAuthnAuthenticatorResponse struct {
	AuthenticatorAttachment string `json:"authenticatorAttachment"`
	RequireUserVerification bool   `json:"requireUserVerification"`
	ResidentKey             string `json:"residentKey"`
}

// WebAuthnRegistrationResponse 是 POST /v1/authn/passkey/attestation/options
// 的响应（fixtures passkey/WebAuthnRegistrationResp.json；PublicKeyCredentialCreationOptions）。
type WebAuthnRegistrationResponse struct {
	Challenge          string                                  `json:"challenge"`
	RPID               string                                  `json:"rpId"`
	RPName             string                                  `json:"rpName"`
	User               *WebAuthnUserResponse                   `json:"user"`
	Timeout            int64                                   `json:"timeout"`
	UserVerification   string                                  `json:"userVerification"`
	Attestation        string                                  `json:"attestation"`
	ExcludeCredentials []*WebAuthnCredentialDescriptorResponse `json:"excludeCredentials"`
	// AuthenticatorSelection 是服务端唯一未锁 camel 的键（wire authenticator_selection）。
	AuthenticatorSelection *WebAuthnAuthenticatorResponse `json:"authenticator_selection"`
	Extensions             map[string]any                 `json:"extensions"`
}

// WebAuthnLoginResponse 是 /assertion/options 与 /assertion/result 共用响应
// （fixtures passkey/WebAuthnLoginResp.json）。assertion 成功时 token 为
// 第一方 access token 字符串。flow 是认证 flow 会话 continuation（可选，
// nil=旧行为）：断言请求携带 flow_token 时挂载；flow 为 PENDING/DENIED 时
// 服务端硬置 token 为空，MFA 补验/拒绝必须先在 flow 会话上完成。
type WebAuthnLoginResponse struct {
	Challenge        string                                  `json:"challenge"`
	RPID             string                                  `json:"rpId"`
	Timeout          int64                                   `json:"timeout"`
	UserVerification string                                  `json:"userVerification"`
	AllowCredentials []*WebAuthnCredentialDescriptorResponse `json:"allowCredentials"`
	Extensions       map[string]any                          `json:"extensions"`
	User             *WebAuthnUserResponse                   `json:"user"`
	Token            string                                  `json:"token"`
	Success          bool                                    `json:"success"`
	Flow             *FlowInstanceResponse                   `json:"flow"`
}

// WebAuthnCredentialResponse 是 GET /v1/authn/passkey/credentials 项
// （fixtures passkey/WebAuthnCredentialResp.json；时间为 ISO-8601 文本）。
type WebAuthnCredentialResponse struct {
	CredentialID     string   `json:"credentialId"`
	Type             string   `json:"type"`
	DisplayName      string   `json:"displayName"`
	Transports       []string `json:"transports"`
	AttestationType  string   `json:"attestationType"`
	AAGUID           string   `json:"aaguid"`
	IsDiscoverable   bool     `json:"isDiscoverable"`
	IsBackup         bool     `json:"isBackup"`
	IsBackupEligible bool     `json:"isBackupEligible"`
	LastUsedAt       string   `json:"lastUsedAt"`
	CreatedAt        string   `json:"createdAt"`
	IconURL          string   `json:"iconUrl"`
}

// PasskeyClient WebAuthn / Passkey 认证。
type PasskeyClient struct {
	c *rest.Client
}

// NewPasskeyClient 构造 passkey namespace（集成员装配进 Client）。
func NewPasskeyClient(c *rest.Client) *PasskeyClient {
	return &PasskeyClient{c: c}
}

const passkeyBase = "/v1/authn/passkey"

// AttestationOptions POST /v1/authn/passkey/attestation/options — 注册挑战
// （PublicKeyCredentialCreationOptions；需登录态）。
func (n *PasskeyClient) AttestationOptions(ctx context.Context, req *WebAuthnAttestationOptionsRequest) (*WebAuthnRegistrationResponse, error) {
	if req == nil {
		req = &WebAuthnAttestationOptionsRequest{}
	}
	var resp WebAuthnRegistrationResponse
	if err := n.c.Do(ctx, http.MethodPost, passkeyBase+"/attestation/options", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AttestationResult POST /v1/authn/passkey/attestation/result — 校验浏览器
// attestation 并落库凭证（需登录态）。
func (n *PasskeyClient) AttestationResult(ctx context.Context, req *WebAuthnRegistrationRequest) (bool, error) {
	var ok bool
	if err := n.c.Do(ctx, http.MethodPost, passkeyBase+"/attestation/result", nil, req, &ok, true); err != nil {
		return false, err
	}
	return ok, nil
}

// AssertionOptions POST /v1/authn/passkey/assertion/options — 登录挑战
// （PublicKeyCredentialRequestOptions；匿名可调，服务端按 IP 限流）。
func (n *PasskeyClient) AssertionOptions(ctx context.Context, req *WebAuthnAssertionOptionsRequest) (*WebAuthnLoginResponse, error) {
	if req == nil {
		req = &WebAuthnAssertionOptionsRequest{}
	}
	var resp WebAuthnLoginResponse
	if err := n.c.Do(ctx, http.MethodPost, passkeyBase+"/assertion/options", nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AssertionResult POST /v1/authn/passkey/assertion/result — 校验浏览器断言；
// 响应携带 access token 时自动写入 TokenStorage（响应不含 refresh token，
// 保留存量——对齐 Kotlin 镜像语义）。
func (n *PasskeyClient) AssertionResult(ctx context.Context, req *WebAuthnLoginRequest) (*WebAuthnLoginResponse, error) {
	var resp WebAuthnLoginResponse
	if err := n.c.Do(ctx, http.MethodPost, passkeyBase+"/assertion/result", nil, req, &resp, false); err != nil {
		return nil, err
	}
	if resp.Token != "" {
		_, refresh := n.c.Tokens().Get()
		n.c.Tokens().Set(resp.Token, refresh)
	}
	return &resp, nil
}

// ListCredentials GET /v1/authn/passkey/credentials — 当前用户的 passkey 列表
// （需登录态）。
func (n *PasskeyClient) ListCredentials(ctx context.Context) ([]*WebAuthnCredentialResponse, error) {
	var resp wire.ListData[*WebAuthnCredentialResponse]
	if err := n.c.Do(ctx, http.MethodGet, passkeyBase+"/credentials", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// DeleteCredential DELETE /v1/authn/passkey/credentials/{credentialId} —
// 移除 passkey（需登录态）。
func (n *PasskeyClient) DeleteCredential(ctx context.Context, credentialID string) (bool, error) {
	path := passkeyBase + "/credentials/" + url.PathEscape(credentialID)
	var ok bool
	if err := n.c.Do(ctx, http.MethodDelete, path, nil, nil, &ok, true); err != nil {
		return false, err
	}
	return ok, nil
}

// UpdateCredential PUT /v1/authn/passkey/credentials/{credentialId} — 重命名
// passkey（需登录态）。服务端以 ModelAttribute 绑定（无 @RequestBody），
// displayName 走 query 参数、不经 JSON body（对齐 Kotlin 镜像与服务端控制器）。
func (n *PasskeyClient) UpdateCredential(ctx context.Context, credentialID, displayName string) (bool, error) {
	path := passkeyBase + "/credentials/" + url.PathEscape(credentialID)
	q := url.Values{"displayName": []string{displayName}}
	var ok bool
	if err := n.c.Do(ctx, http.MethodPut, path, q, nil, &ok, true); err != nil {
		return false, err
	}
	return ok, nil
}
