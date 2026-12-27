package management

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// Legacy ERP Sidecar 身份源管理面（/admv1/identity-sources）：身份源 CRUD、
// Sidecar 密钥轮换（双密钥重叠）、三阶段主权切换、实体接管与同步任务管理。
// sidecar 运行面（/v1/bridge/sources/*）见 BridgeClient。

// IdentitySourceSpaceRef 镜像 admin/IdentitySourceResp.json 中的 space 子对象
// （归属空间引用，缺省 = 租户级身份源）。
type IdentitySourceSpaceRef struct {
	UUID string `json:"uuid"`
	Code string `json:"code,omitempty"`
	Name string `json:"name,omitempty"`
}

// IdentitySourceSidecarCredentials 镜像 admin/IdentitySourceResp.json 中的
// sidecar_credentials 子对象（仅在颁发/轮换时返回一次，明文不落库）。
type IdentitySourceSidecarCredentials struct {
	ClientID        string `json:"client_id"`
	ClientSecret    string `json:"client_secret"`
	SecretExposedAt string `json:"secret_exposed_at"`
}

// IdentitySourceCreateRequest 是 POST /admv1/identity-sources 的请求体
// （type = erp_sidecar 时供给专用 M2M 应用并一次性返回凭据）。
type IdentitySourceCreateRequest struct {
	Name                   string `json:"name"`
	Type                   string `json:"type"`
	Code                   string `json:"code,omitempty"`
	Config                 string `json:"config,omitempty"`
	SpaceUUID              string `json:"space_uuid,omitempty"`
	PassThroughAuthEnabled bool   `json:"pass_through_auth_enabled,omitempty"`
	WritebackEnabled       bool   `json:"writeback_enabled,omitempty"`
}

// IdentitySourceUpdateRequest 是 PUT /admv1/identity-sources/{uuid} 的请求体
// （全字段可选，nil/空 = 保持现状）。
type IdentitySourceUpdateRequest struct {
	Name                   string `json:"name,omitempty"`
	Config                 string `json:"config,omitempty"`
	Status                 *int   `json:"status,omitempty"`
	SyncEnabled            *bool  `json:"sync_enabled,omitempty"`
	PassThroughAuthEnabled *bool  `json:"pass_through_auth_enabled,omitempty"`
	WritebackEnabled       *bool  `json:"writeback_enabled,omitempty"`
}

// IdentitySourceResponse 镜像 admin/IdentitySourceResp.json（身份源出网视图）。
type IdentitySourceResponse struct {
	ID                     string                            `json:"id"`
	Name                   string                            `json:"name"`
	Type                   string                            `json:"type"`
	Code                   string                            `json:"code,omitempty"`
	Status                 int                               `json:"status"`
	TenantID               string                            `json:"tenant_id,omitempty"`
	Config                 string                            `json:"config,omitempty"`
	SyncEnabled            bool                              `json:"sync_enabled"`
	LastSyncedAt           string                            `json:"last_synced_at,omitempty"`
	CreatedAt              string                            `json:"created_at,omitempty"`
	UpdatedAt              string                            `json:"updated_at,omitempty"`
	Space                  *IdentitySourceSpaceRef           `json:"space,omitempty"`
	SovereigntyMode        string                            `json:"sovereignty_mode"`
	PassThroughAuthEnabled bool                              `json:"pass_through_auth_enabled"`
	WritebackEnabled       bool                              `json:"writeback_enabled"`
	TunnelStatus           string                            `json:"tunnel_status"`
	LastHeartbeatAt        string                            `json:"last_heartbeat_at,omitempty"`
	SyncCursors            map[string]string                 `json:"sync_cursors,omitempty"`
	ClientID               string                            `json:"client_id,omitempty"`
	ClientSecretMasked     string                            `json:"client_secret_masked,omitempty"`
	SidecarCredentials     *IdentitySourceSidecarCredentials `json:"sidecar_credentials,omitempty"`
}

// IdentitySourceRotateSecretResponse 镜像 admin/IdentitySourceRotateSecretResp.json
// （新明文 client_secret 仅本次返回，旧密钥宽限窗口内并行有效）。
type IdentitySourceRotateSecretResponse struct {
	ClientID           string `json:"client_id"`
	ClientSecret       string `json:"client_secret"`
	SecretExposedAt    string `json:"secret_exposed_at"`
	OldSecretExpiresAt string `json:"old_secret_expires_at"`
}

// List GET /admv1/identity-sources：身份源列表（标准分页 +
// q 关键词 / RSQL filter）。
func (n *IdentitySourcesClient) List(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[IdentitySourceResponse], error) {
	var resp rest.PageResult[IdentitySourceResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/identity-sources", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get GET /admv1/identity-sources/{uuid}：身份源详情。
func (n *IdentitySourcesClient) Get(ctx context.Context, uuid string) (*IdentitySourceResponse, error) {
	var resp IdentitySourceResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/identity-sources/"+url.PathEscape(uuid), nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Create POST /admv1/identity-sources：创建身份源（201）。
func (n *IdentitySourcesClient) Create(ctx context.Context, req *IdentitySourceCreateRequest) (*IdentitySourceResponse, error) {
	var resp IdentitySourceResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/identity-sources", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RotateSecret POST /admv1/identity-sources/{uuid}/rotate-secret：轮换 Sidecar
// 密钥（新明文仅本次返回）。
func (n *IdentitySourcesClient) RotateSecret(ctx context.Context, uuid string) (*IdentitySourceRotateSecretResponse, error) {
	var resp IdentitySourceRotateSecretResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/identity-sources/"+url.PathEscape(uuid)+"/rotate-secret", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// TransitionSovereignty POST /admv1/identity-sources/{uuid}/sovereignty-transition：
// 三阶段主权切换（erp_master → hybrid → uiam_master）。
func (n *IdentitySourcesClient) TransitionSovereignty(ctx context.Context, uuid string, req *SovereigntyTransitionRequest) (*IdentitySourceResponse, error) {
	var resp IdentitySourceResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/identity-sources/"+url.PathEscape(uuid)+"/sovereignty-transition", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Claim POST /admv1/identity-sources/{uuid}/claim：hybrid 阶段实体接管
// （claim_all 或按 uuids 二选一）。
func (n *IdentitySourcesClient) Claim(ctx context.Context, uuid string, req *BridgeClaimRequest) (*BridgeClaimResponse, error) {
	var resp BridgeClaimResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/identity-sources/"+url.PathEscape(uuid)+"/claim", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateSyncTask POST /admv1/identity-sources/{uuid}/sync-tasks：手动触发同步
// 任务（201，落 pending 行）。
func (n *IdentitySourcesClient) CreateSyncTask(ctx context.Context, uuid string) (*BridgeSyncTaskResponse, error) {
	var resp BridgeSyncTaskResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/identity-sources/"+url.PathEscape(uuid)+"/sync-tasks", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListSyncTasks GET /admv1/identity-sources/{uuid}/sync-tasks：同步任务历史
// （标准分页 sort/page/size）。
func (n *IdentitySourcesClient) ListSyncTasks(ctx context.Context, uuid string, pq rest.PageQuery) (*rest.PageResult[BridgeSyncTaskResponse], error) {
	var resp rest.PageResult[BridgeSyncTaskResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/identity-sources/"+url.PathEscape(uuid)+"/sync-tasks", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (n *IdentitySourcesClient) PreviewAdmission(ctx context.Context, uuid string, req AdmissionPreviewRequest) (*AdmissionPreviewResponse, error) {
	var resp AdmissionPreviewResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/identity-sources/"+url.PathEscape(uuid)+"/admission-previews", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (n *IdentitySourcesClient) ApplyAdmission(ctx context.Context, uuid string, req AdmissionApplicationRequest) (*AdmissionApplicationResponse, error) {
	var resp AdmissionApplicationResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/identity-sources/"+url.PathEscape(uuid)+"/admission-applications", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
