package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// ---- 2B 出站授权（Token Vault 取票）+ 3LO 用户连接（outbound-grants）----

// OutboundProviderResponse 镜像 OutboundProviderResp。
type OutboundProviderResponse struct {
	ID                  string         `json:"id"`
	Code                string         `json:"code"`
	DisplayName         string         `json:"display_name"`
	Description         string         `json:"description,omitempty"`
	ProviderType        string         `json:"provider_type"`
	GrantIsolationMode  string         `json:"grant_isolation_mode"`
	AuthorizationURL    string         `json:"authorization_url,omitempty"`
	TokenURL            string         `json:"token_url"`
	RevocationURL       string         `json:"revocation_url,omitempty"`
	ClientID            string         `json:"client_id"`
	HasClientSecret     bool           `json:"has_client_secret"`
	DefaultScopes       []string       `json:"default_scopes"`
	AllowedRedirectURIs []string       `json:"allowed_redirect_uris"`
	TargetAudience      string         `json:"target_audience,omitempty"`
	PkceEnabled         bool           `json:"pkce_enabled"`
	ExtraParams         map[string]any `json:"extra_params,omitempty"`
	Status              int            `json:"status"`
	CreatedAt           string         `json:"created_at,omitempty"`
	UpdatedAt           string         `json:"updated_at,omitempty"`
}

// OutboundGrantResponse 镜像 OutboundGrantResp。
type OutboundGrantResponse struct {
	ID                  string   `json:"id"`
	ProviderCode        string   `json:"provider_code"`
	ProviderDisplayName string   `json:"provider_display_name"`
	MembershipUUID      string   `json:"membership_uuid"`
	AgentUUID           string   `json:"agent_uuid,omitempty"`
	TokenType           string   `json:"token_type"`
	GrantedScopes       []string `json:"granted_scopes"`
	ExpiresAt           string   `json:"expires_at,omitempty"`
	ExternalAccountID   string   `json:"external_account_id,omitempty"`
	Status              string   `json:"status"`
	LastRefreshedAt     string   `json:"last_refreshed_at,omitempty"`
	LastUsedAt          string   `json:"last_used_at,omitempty"`
	CreatedAt           string   `json:"created_at,omitempty"`
}

// OutboundOAuthStartRequest 是 POST /v1/user/outbound-grants/{providerCode}/authorize 的请求体。
type OutboundOAuthStartRequest struct {
	RedirectURI string   `json:"redirect_uri"`
	Scopes      []string `json:"scopes,omitempty"`
	AgentUUID   string   `json:"agent_uuid,omitempty"`
}

// OutboundOAuthStartResponse 镜像 OutboundOAuthStartResp。
type OutboundOAuthStartResponse struct {
	AuthorizeURL string `json:"authorize_url"`
	State        string `json:"state"`
	ExpiresIn    int64  `json:"expires_in"`
}

// OutboundOAuthCallbackRequest 是 POST /v1/user/outbound-grants/callback 的请求体。
type OutboundOAuthCallbackRequest struct {
	Code        string `json:"code"`
	State       string `json:"state"`
	RedirectURI string `json:"redirect_uri,omitempty"`
}

// OutboundToolAuthzResponse 镜像 OutboundToolAuthzResp。
type OutboundToolAuthzResponse struct {
	ID                   string `json:"id"`
	ToolName             string `json:"tool_name"`
	AgentUUID            string `json:"agent_uuid,omitempty"`
	SubjectType          string `json:"subject_type"`
	SubjectUUID          string `json:"subject_uuid"`
	Effect               string `json:"effect"`
	OutboundProviderCode string `json:"outbound_provider_code,omitempty"`
	Status               int    `json:"status"`
	CreatedAt            string `json:"created_at,omitempty"`
}

// OutboundCredentialPayload 镜像 OutboundAuthorizeResp.credential。
type OutboundCredentialPayload struct {
	AccessToken string   `json:"access_token"`
	TokenType   string   `json:"token_type"`
	ExpiresAt   string   `json:"expires_at,omitempty"`
	Scopes      []string `json:"scopes"`
}

// OutboundConsentPayload 镜像 OutboundAuthorizeResp.consent。
type OutboundConsentPayload struct {
	AuthorizeURL   string   `json:"authorize_url"`
	ProviderCode   string   `json:"provider_code"`
	RequiredScopes []string `json:"required_scopes"`
	ExpiresIn      int64    `json:"expires_in"`
}

// OutboundAuthorizeRequest 是 POST /v1/agents/outbound/authorize 的请求体。
type OutboundAuthorizeRequest struct {
	ToolUUID              string         `json:"tool_uuid,omitempty"`
	ToolVersion           int            `json:"tool_version,omitempty"`
	ToolName              string         `json:"tool_name"`
	ProviderCode          string         `json:"provider_code,omitempty"`
	AgentUUID             string         `json:"agent_uuid,omitempty"`
	SubjectMembershipUUID string         `json:"subject_membership_uuid,omitempty"`
	RequiredScopes        []string       `json:"required_scopes,omitempty"`
	ActionArgs            map[string]any `json:"action_args,omitempty"`
	MandateToken          string         `json:"mandate_token,omitempty"`
	BizRef                string         `json:"biz_ref,omitempty"`
	RedirectURI           string         `json:"redirect_uri,omitempty"`
	ToolRiskLevel         string         `json:"tool_risk_level,omitempty"`
	ToolCategory          string         `json:"tool_category,omitempty"`
	// Context 与 POST /v1/authz/decisions 同构；未带 biz_ref 时服务端回落顶层 biz_ref。
	Context *ProgrammaticDecisionContext `json:"context,omitempty"`
}

// MarshalJSON 保留受管无参调用显式传入的空对象。Go 1.22 的 omitempty 会丢弃空 map。
func (r OutboundAuthorizeRequest) MarshalJSON() ([]byte, error) {
	type wire OutboundAuthorizeRequest
	if r.Context != nil && r.Context.ExecutionUUID != "" && r.ActionArgs != nil && len(r.ActionArgs) == 0 {
		return json.Marshal(struct {
			wire
			Args map[string]any `json:"action_args"`
		}{wire(r), r.ActionArgs})
	}
	return json.Marshal(wire(r))
}

// OutboundAuthorizeResponse 镜像 OutboundAuthorizeResp。
type OutboundAuthorizeResponse struct {
	Decision     string                     `json:"decision"`
	DecisionID   string                     `json:"decision_id"`
	Reason       string                     `json:"reason,omitempty"`
	Obligations  map[string]any             `json:"obligations,omitempty"`
	ToolName     string                     `json:"tool_name,omitempty"`
	ProviderCode string                     `json:"provider_code,omitempty"`
	Credential   *OutboundCredentialPayload `json:"credential,omitempty"`
	Consent      *OutboundConsentPayload    `json:"consent,omitempty"`
	// Remediation 结构化补救指引（ALLOW 时为空）；与 ProgrammaticDecisionResponse.Remediation 同构。
	Remediation *ProgrammaticRemediation `json:"remediation,omitempty"`
}

// AuthorizeOutbound POST /v1/agents/outbound/authorize：2B 运行期出站决策与 Token Vault 取票。
func (n *OutboundClient) Authorize(ctx context.Context, req *OutboundAuthorizeRequest) (*OutboundAuthorizeResponse, error) {
	var resp OutboundAuthorizeResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/agents/outbound/authorize", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListConnectableProviders GET /v1/user/outbound-providers：查询用户可连接的第三方出站应用。
func (n *OutboundClient) ListProviders(ctx context.Context) ([]OutboundProviderResponse, error) {
	var resp []OutboundProviderResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/outbound-providers", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// StartOutboundOAuth POST /v1/user/outbound-grants/{providerCode}/authorize：发起 3LO 授权连接。
func (n *OutboundClient) StartOAuth(ctx context.Context, providerCode string, req *OutboundOAuthStartRequest) (*OutboundOAuthStartResponse, error) {
	var resp OutboundOAuthStartResponse
	path := "/v1/user/outbound-grants/" + url.PathEscape(providerCode) + "/authorize"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CompleteOutboundOAuth POST /v1/user/outbound-grants/callback：完成 3LO 回调换票。
func (n *OutboundClient) CompleteOAuth(ctx context.Context, req *OutboundOAuthCallbackRequest) (*OutboundGrantResponse, error) {
	var resp OutboundGrantResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/outbound-grants/callback", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListMyGrants GET /v1/user/outbound-grants：查询当前用户已授权第三方连接。
func (n *OutboundClient) MyGrants(ctx context.Context) ([]OutboundGrantResponse, error) {
	var resp []OutboundGrantResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/outbound-grants", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// RevokeMyGrant DELETE /v1/user/outbound-grants/{grantUUID}：撤销当前用户某条出站授权。
func (n *OutboundClient) RevokeGrant(ctx context.Context, grantUUID string) error {
	return n.c.Do(ctx, http.MethodDelete, "/v1/user/outbound-grants/"+url.PathEscape(grantUUID), nil, nil, nil, true)
}
