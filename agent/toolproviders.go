package agent

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
	"strconv"
)

// 统一工具集成控制面（UTIS v1）工具提供方管理面（/admv1/tool-providers）与运行面
// （/v1/tool-providers）镜像 DTO 与方法（挂在 AgentNamespace 下，与 Kotlin/TS SDK 一致）。

// ToolProviderPEPCredentials 镜像 agent/ToolProviderResp.json 中的 pep_credentials
// 子对象（仅创建响应出现一次，其余读取响应为 nil）。
type ToolProviderPEPCredentials struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// ToolProviderResponse 镜像服务端 ToolProviderResp（agent/ToolProviderResp.json）。
type ToolProviderResponse struct {
	UUID                     string                      `json:"uuid"`
	Code                     string                      `json:"code"`
	DisplayName              string                      `json:"display_name"`
	ProviderType             string                      `json:"provider_type"`
	ResourceIndicator        string                      `json:"resource_indicator"`
	MCPEndpoint              string                      `json:"mcp_endpoint,omitempty"`
	RESTBaseURL              string                      `json:"rest_base_url,omitempty"`
	SpaceUUID                string                      `json:"space_uuid,omitempty"`
	IdentitySourceUUID       string                      `json:"identity_source_uuid,omitempty"`
	PEPApplicationUUID       string                      `json:"pep_application_uuid,omitempty"`
	AllowedClientTrustLevels []string                    `json:"allowed_client_trust_levels,omitempty"`
	AllowedScopes            []string                    `json:"allowed_scopes,omitempty"`
	RequireDPoP              bool                        `json:"require_dpop"`
	ManifestSchemaVersion    string                      `json:"manifest_schema_version,omitempty"`
	ManifestHash             string                      `json:"manifest_hash,omitempty"`
	LastSyncedAt             string                      `json:"last_synced_at,omitempty"`
	Status                   int                         `json:"status"`
	ToolCount                int64                       `json:"tool_count"`
	CreatedAt                string                      `json:"created_at,omitempty"`
	PEPCredentials           *ToolProviderPEPCredentials `json:"pep_credentials,omitempty"`
}

// ToolProviderCreateRequest 镜像 ToolProviderCreateReq（agent/ToolProviderCreateReq.json）。
type ToolProviderCreateRequest struct {
	Code                     string   `json:"code"`
	DisplayName              string   `json:"display_name"`
	ProviderType             string   `json:"provider_type"`
	ResourceIndicator        string   `json:"resource_indicator"`
	MCPEndpoint              string   `json:"mcp_endpoint,omitempty"`
	RESTBaseURL              string   `json:"rest_base_url,omitempty"`
	IdentitySourceUUID       string   `json:"identity_source_uuid,omitempty"`
	AllowedClientTrustLevels []string `json:"allowed_client_trust_levels,omitempty"`
	AllowedScopes            []string `json:"allowed_scopes,omitempty"`
	RequireDPoP              bool     `json:"require_dpop,omitempty"`
	CreatePEPApplication     *bool    `json:"create_pep_application,omitempty"`
}

// ToolProviderUpdateRequest 镜像 ToolProviderUpdateReq（agent/ToolProviderUpdateReq.json）。
type ToolProviderUpdateRequest struct {
	DisplayName              string   `json:"display_name,omitempty"`
	MCPEndpoint              string   `json:"mcp_endpoint,omitempty"`
	RESTBaseURL              string   `json:"rest_base_url,omitempty"`
	AllowedClientTrustLevels []string `json:"allowed_client_trust_levels,omitempty"`
	AllowedScopes            []string `json:"allowed_scopes,omitempty"`
	RequireDPoP              *bool    `json:"require_dpop,omitempty"`
	Status                   *int     `json:"status,omitempty"`
}

// ToolProviderRotateSecretResponse 镜像 ToolProviderRotateSecretResp（agent/ToolProviderRotateSecretResp.json）。
type ToolProviderRotateSecretResponse struct {
	ClientID           string `json:"client_id"`
	ClientSecret       string `json:"client_secret"`
	SecretExposedAt    string `json:"secret_exposed_at"`
	OldSecretExpiresAt string `json:"old_secret_expires_at,omitempty"`
}

// ToolProviderToolResponse 镜像 ToolProviderToolResp（agent/ToolProviderToolResp.json）。
type ToolProviderToolResponse struct {
	UUID                 string         `json:"uuid"`
	Name                 string         `json:"name"`
	LocalName            string         `json:"local_name,omitempty"`
	DisplayName          string         `json:"display_name,omitempty"`
	Description          string         `json:"description,omitempty"`
	Category             string         `json:"category,omitempty"`
	RiskLevel            string         `json:"risk_level"`
	RequiredPermission   string         `json:"required_permission,omitempty"`
	DataClassification   string         `json:"data_classification,omitempty"`
	OutboundProviderCode string         `json:"outbound_provider_code,omitempty"`
	DefaultObligations   map[string]any `json:"default_obligations,omitempty"`
	SyncStatus           string         `json:"sync_status"`
	Status               int            `json:"status"`
}

// ToolProviderDiscoverItem 镜像 ToolProviderDiscoverResp.data 元素。
type ToolProviderDiscoverItem struct {
	Code              string `json:"code"`
	DisplayName       string `json:"display_name"`
	ProviderType      string `json:"provider_type"`
	ResourceIndicator string `json:"resource_indicator"`
	MCPEndpoint       string `json:"mcp_endpoint,omitempty"`
	RESTBaseURL       string `json:"rest_base_url,omitempty"`
	ToolCount         int64  `json:"tool_count"`
}

// ToolProviderDiscoverResponse 镜像 ToolProviderDiscoverResp（agent/ToolProviderDiscoverResp.json）。
type ToolProviderDiscoverResponse struct {
	Data []ToolProviderDiscoverItem `json:"data"`
}

// OrgMembersResolveRequest 镜像 OrgMembersResolveReq（agent/OrgMembersResolveReq.json）。
type OrgMembersResolveRequest struct {
	OrgUUIDs []string `json:"org_uuids"`
}

// OrgMembersResolveResponse 镜像 OrgMembersResolveResp（agent/OrgMembersResolveResp.json）。
type OrgMembersResolveResponse struct {
	IdentityUUIDs   []string `json:"identity_uuids"`
	MembershipUUIDs []string `json:"membership_uuids"`
}

// ManifestPermission 镜像 ToolProviderManifestReq.permissions 元素。
type ManifestPermission struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Group string `json:"group,omitempty"`
}

// ManifestTool 镜像 ToolProviderManifestReq.tools 元素。
type ManifestTool struct {
	Name                 string         `json:"name"`
	LocalName            string         `json:"local_name,omitempty"`
	DisplayName          string         `json:"display_name,omitempty"`
	Description          string         `json:"description,omitempty"`
	Category             string         `json:"category,omitempty"`
	RiskLevel            string         `json:"risk_level,omitempty"`
	RequiredPermission   string         `json:"required_permission,omitempty"`
	DataClassification   string         `json:"data_classification,omitempty"`
	OutboundProviderCode string         `json:"outbound_provider_code,omitempty"`
	InputSchema          map[string]any `json:"input_schema,omitempty"`
	DefaultObligations   map[string]any `json:"default_obligations,omitempty"`
}

// ToolProviderManifestRequest 镜像 ToolProviderManifestReq（agent/ToolProviderManifestReq.json）。
type ToolProviderManifestRequest struct {
	SchemaVersion     string               `json:"schema_version,omitempty"`
	ProviderType      string               `json:"provider_type"`
	DisplayName       string               `json:"display_name"`
	ResourceIndicator string               `json:"resource_indicator"`
	MCPEndpoint       string               `json:"mcp_endpoint,omitempty"`
	RESTBaseURL       string               `json:"rest_base_url,omitempty"`
	SpaceCode         string               `json:"space_code,omitempty"`
	Permissions       []ManifestPermission `json:"permissions,omitempty"`
	Tools             []ManifestTool       `json:"tools,omitempty"`
}

// ToolProviderManifestSyncResponse 镜像 ToolProviderManifestSyncResp（agent/ToolProviderManifestSyncResp.json）。
type ToolProviderManifestSyncResponse struct {
	ProviderUUID      string `json:"provider_uuid"`
	ToolsCreated      int64  `json:"tools_created"`
	ToolsUpdated      int64  `json:"tools_updated"`
	ToolsMarkedStale  int64  `json:"tools_marked_stale"`
	PermissionsSynced int64  `json:"permissions_synced"`
	ManifestHash      string `json:"manifest_hash"`
}

// ToolProviderListQuery 是 GET /admv1/tool-providers 的查询参数。
type ToolProviderListQuery struct {
	Q            string
	ProviderType string
	Sort         string
	Page         int64
	Size         int64
}

// ListToolProviders GET /admv1/tool-providers：管理面分页查询工具提供方列表。
func (n *AgentNamespace) ListToolProviders(ctx context.Context, q ToolProviderListQuery) (*rest.PageResult[ToolProviderResponse], error) {
	query := url.Values{}
	if q.Q != "" {
		query.Set("q", q.Q)
	}
	if q.ProviderType != "" {
		query.Set("provider_type", q.ProviderType)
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
	var resp rest.PageResult[ToolProviderResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/tool-providers", query, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetToolProvider GET /admv1/tool-providers/{uuid}：管理面查询工具提供方详情。
func (n *AgentNamespace) GetToolProvider(ctx context.Context, uuid string) (*ToolProviderResponse, error) {
	var resp ToolProviderResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/tool-providers/"+url.PathEscape(uuid), nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateToolProvider POST /admv1/tool-providers：管理面创建工具提供方（201）。
func (n *AgentNamespace) CreateToolProvider(ctx context.Context, req *ToolProviderCreateRequest) (*ToolProviderResponse, error) {
	var resp ToolProviderResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/tool-providers", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateToolProvider PUT /admv1/tool-providers/{uuid}：管理面更新工具提供方。
func (n *AgentNamespace) UpdateToolProvider(ctx context.Context, uuid string, req *ToolProviderUpdateRequest) (*ToolProviderResponse, error) {
	var resp ToolProviderResponse
	if err := n.c.Do(ctx, http.MethodPut, "/admv1/tool-providers/"+url.PathEscape(uuid), nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteToolProvider DELETE /admv1/tool-providers/{uuid}：管理面删除工具提供方并停用绑定 PEP 应用。
func (n *AgentNamespace) DeleteToolProvider(ctx context.Context, uuid string) error {
	return n.c.Do(ctx, http.MethodDelete, "/admv1/tool-providers/"+url.PathEscape(uuid), nil, nil, nil, true)
}

// RotateToolProviderSecret POST /admv1/tool-providers/{uuid}/rotate-secret：轮换 PEP M2M 密钥。
func (n *AgentNamespace) RotateToolProviderSecret(ctx context.Context, uuid string) (*ToolProviderRotateSecretResponse, error) {
	var resp ToolProviderRotateSecretResponse
	path := "/admv1/tool-providers/" + url.PathEscape(uuid) + "/rotate-secret"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DiscoverToolProviders GET /v1/tool-providers/discover：运行面发现当前租户已启用工具提供方目录。
func (n *AgentNamespace) DiscoverToolProviders(ctx context.Context) (*ToolProviderDiscoverResponse, error) {
	var resp ToolProviderDiscoverResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/tool-providers/discover", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ResolveOrgMembers POST /v1/tool-providers/org-members/resolve：运行面组织活跃成员解析。
func (n *AgentNamespace) ResolveOrgMembers(ctx context.Context, req *OrgMembersResolveRequest) (*OrgMembersResolveResponse, error) {
	var resp OrgMembersResolveResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/tool-providers/org-members/resolve", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SyncToolProviderManifest PUT /v1/tool-providers/{providerCode}/manifest：运行面工具清单幂等同步。
func (n *AgentNamespace) SyncToolProviderManifest(ctx context.Context, providerCode string, req *ToolProviderManifestRequest) (*ToolProviderManifestSyncResponse, error) {
	var resp ToolProviderManifestSyncResponse
	path := "/v1/tool-providers/" + url.PathEscape(providerCode) + "/manifest"
	if err := n.c.Do(ctx, http.MethodPut, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
