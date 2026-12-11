package admin

import (
	"context"
	"net/http"
	"net/url"
)

// ---- RFC 7591 注册令牌（服务端 OAuth2RegistrationTokenController.kt
// /admv1/registration-tokens，@since S091；DTO 逐字段对照
// RegistrationTokenResp.kt / RegistrationTokenSecretResp.kt /
// RegistrationTokenIssueReq.kt，fixtures admin/RegistrationToken*.json）----

// RegistrationTokenIssueRequest 是 POST /admv1/registration-tokens 的请求体
// （RegistrationTokenIssueReq）；MaxUses -1=不限（nil=服务端默认 10），
// TTLHours nil=服务端默认 24。
type RegistrationTokenIssueRequest struct {
	Name          string   `json:"name"`
	MaxUses       *int     `json:"max_uses,omitempty"`
	TTLHours      *int     `json:"ttl_hours,omitempty"`
	AllowedScopes []string `json:"allowed_scopes,omitempty"`
}

// RegistrationTokenResponse 是 GET /admv1/registration-tokens 列表条目
// （不含明文/哈希；Status ACTIVE / REVOKED）。
type RegistrationTokenResponse struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Status        string   `json:"status"`
	MaxUses       int      `json:"max_uses"`
	UseCount      int      `json:"use_count"`
	AllowedScopes []string `json:"allowed_scopes"`
	ExpiresAt     string   `json:"expires_at"`
	CreatedAt     string   `json:"created_at"`
}

// RegistrationTokenSecretResponse 是签发当次响应：明文 `rt-` 令牌仅此一次
// 返回，服务端只存 SHA-256 哈希。
type RegistrationTokenSecretResponse struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Token         string   `json:"token"`
	MaxUses       int      `json:"max_uses"`
	AllowedScopes []string `json:"allowed_scopes"`
	ExpiresAt     string   `json:"expires_at"`
	CreatedAt     string   `json:"created_at"`
}

// registrationTokenRevokeResponse 是吊销响应（服务端 mapOf("success" to revoked)）。
type registrationTokenRevokeResponse struct {
	Success bool `json:"success"`
}

// IssueRegistrationToken POST /admv1/registration-tokens（签发 RFC 7591
// 初始访问令牌；令牌归属当前管理员租户）。
func (n *AdminNamespace) IssueRegistrationToken(ctx context.Context, req *RegistrationTokenIssueRequest) (*RegistrationTokenSecretResponse, error) {
	var resp RegistrationTokenSecretResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/registration-tokens", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RegistrationTokens GET /admv1/registration-tokens（本租户全部注册令牌，
// 签发时间倒序，不含明文）。
func (n *AdminNamespace) RegistrationTokens(ctx context.Context) ([]*RegistrationTokenResponse, error) {
	var resp []*RegistrationTokenResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/registration-tokens", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// RevokeRegistrationToken DELETE /admv1/registration-tokens/{id}（吊销后该
// 令牌立即无法用于动态注册）。
func (n *AdminNamespace) RevokeRegistrationToken(ctx context.Context, id string) (bool, error) {
	path := "/admv1/registration-tokens/" + url.PathEscape(id)
	var resp registrationTokenRevokeResponse
	if err := n.c.Do(ctx, http.MethodDelete, path, nil, nil, &resp, true); err != nil {
		return false, err
	}
	return resp.Success, nil
}
