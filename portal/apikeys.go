package portal

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ---- 个人 API Key DTO（服务端 PersonalApiKeyController，前缀 /v1/user/apikeys；
// 对齐 fixtures apikey/*.json 与 TS api-keys.ts / Kotlin ApiKeyService）----

// CreateApiKeyRequest 是 POST /v1/user/apikeys 的请求体。
type CreateApiKeyRequest struct {
	Name string `json:"name"`
	// ExpiresAt 是 ISO-8601 时间字符串；空表示永不过期。
	ExpiresAt string `json:"expires_at,omitempty"`
	// RoleScope："full"（默认，继承全部角色）| "custom"（限定指定角色）。
	// 留空时服务端按 full 处理。
	RoleScope string `json:"role_scope,omitempty"`
	// RoleID 是 roleScope=custom 时页面单选的角色 uuid（服务端要求 custom 下必且只选一个）。
	RoleID string `json:"role_id,omitempty"`
	// RoleIDs 是兼容旧版多选入参，仅 roleScope=custom 时有效。
	RoleIDs []string `json:"role_ids,omitempty"`
}

// CreateApiKeyResponse 是 POST /v1/user/apikeys 的响应（fixtures CreateApiKeyResp.json）：
// Key 是完整明文密钥，仅创建时返回一次。
type CreateApiKeyResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Key       string `json:"key"`
	Prefix    string `json:"prefix"`
	Preview   string `json:"preview"`
	ExpiresAt string `json:"expires_at"`
	CreatedAt string `json:"created_at"`
	Warning   string `json:"warning"`
}

// ApiKeyItemResponse 是 GET /v1/user/apikeys 的列表条目（fixtures ApiKeyItemResp.json）；
// 不含明文 key。
type ApiKeyItemResponse struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Prefix     string   `json:"prefix"`
	Preview    string   `json:"preview"`
	Status     int      `json:"status"`
	RoleScope  string   `json:"role_scope"`
	RoleIDs    []string `json:"role_ids"`
	LastUsedAt string   `json:"last_used_at"`
	ExpiresAt  string   `json:"expires_at"`
	CreatedAt  string   `json:"created_at"`
}

// ApiKeyIntrospectRequest 是 POST /v1/api-keys/introspect 的请求体。
type ApiKeyIntrospectRequest struct {
	ApiKey string `json:"api_key"`
}

// ApiKeyIntrospectResponse 是 POST /v1/api-keys/introspect 的响应（fixtures
// apikey/ApiKeyIntrospectResp.json）；含 UTIS v1 新增字段 IdentityUUID 与 Status。
type ApiKeyIntrospectResponse struct {
	Active           bool     `json:"active"`
	KeyID            string   `json:"key_id,omitempty"`
	MembershipID     string   `json:"membership_id,omitempty"`
	TenantID         string   `json:"tenant_id,omitempty"`
	TenantCode       string   `json:"tenant_code,omitempty"`
	Username         string   `json:"username,omitempty"`
	Identifier       string   `json:"identifier,omitempty"`
	CreatedBy        string   `json:"created_by,omitempty"`
	Name             string   `json:"name,omitempty"`
	RoleScope        string   `json:"role_scope,omitempty"`
	RoleIDs          []string `json:"role_ids,omitempty"`
	EffectiveRoleIDs []string `json:"effective_role_ids,omitempty"`
	ExpiresAt        string   `json:"expires_at,omitempty"`
	CreatedAt        string   `json:"created_at,omitempty"`
	LastUsedAt       string   `json:"last_used_at,omitempty"`
	IdentityUUID     string   `json:"identity_uuid,omitempty"`
	Status           string   `json:"status,omitempty"`
}

// ApiKeysNamespace 个人 API Key（服务端 PersonalApiKeyController，前缀
// /v1/user/apikeys，需 JWT）。列表为 RSQL 过滤查询；q 是服务端显式拒绝的
// 保留参数（name 存于 secret_metadata JSON，无跨方言检索），SDK 不暴露。
type ApiKeysNamespace struct {
	c *rest.Client
}

// NewApiKeysNamespace 构造 API Key 域（集成员接入 Client 时调用）。
func NewApiKeysNamespace(c *rest.Client) *ApiKeysNamespace { return &ApiKeysNamespace{c: c} }

// ApiKeyListQuery 是 GET /v1/user/apikeys 的查询参数（服务端标准分页参数）。
type ApiKeyListQuery struct {
	// Filter 是 RSQL 过滤表达式，如 name=="prod"。
	Filter string
	// Sort 是排序表达式。
	Sort string
	// Page 是 1-based 页码（服务端钳制）。
	Page int64
	// Size 是每页大小（服务端默认 20）。
	Size int64
}

// Create POST /v1/user/apikeys（铸造密钥；完整明文仅本次响应携带，请立即保存）。
func (n *ApiKeysNamespace) Create(ctx context.Context, req *CreateApiKeyRequest) (*CreateApiKeyResponse, error) {
	var resp CreateApiKeyResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/apikeys", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// List GET /v1/user/apikeys（当前用户的密钥分页列表，服务端按 createdBy 收敛）。
func (n *ApiKeysNamespace) List(ctx context.Context, q ApiKeyListQuery) (*rest.PageResult[ApiKeyItemResponse], error) {
	query := url.Values{}
	if q.Filter != "" {
		query.Set("filter", q.Filter)
	}
	if q.Sort != "" {
		query.Set("sort", q.Sort)
	}
	if q.Page > 0 {
		query.Set("page", strconv.FormatInt(q.Page, 10))
	}
	if q.Size > 0 {
		query.Set("size", strconv.FormatInt(q.Size, 10))
	}
	var resp rest.PageResult[ApiKeyItemResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/apikeys", query, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Introspect POST /v1/api-keys/introspect（第三方服务 / PEP 校验个人 API Key
// 有效性；introspectToken 非空时附 X-Introspect-Token 请求头）。
func (n *ApiKeysNamespace) Introspect(ctx context.Context, apiKey, introspectToken string) (*ApiKeyIntrospectResponse, error) {
	var headers map[string]string
	if introspectToken != "" {
		headers = map[string]string{"X-Introspect-Token": introspectToken}
	}
	var resp ApiKeyIntrospectResponse
	if err := n.c.DoWithHeaders(ctx, http.MethodPost, "/v1/api-keys/introspect", nil, headers, &ApiKeyIntrospectRequest{ApiKey: apiKey}, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Revoke DELETE /v1/user/apikeys/{id}（吊销自己的密钥；204）。
func (n *ApiKeysNamespace) Revoke(ctx context.Context, id string) error {
	path := "/v1/user/apikeys/" + url.PathEscape(id)
	return n.c.Do(ctx, http.MethodDelete, path, nil, nil, nil, true)
}
