package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// Legacy ERP Sidecar bridge 运行面（/v1/bridge/sources/*，sidecar M2M 凭证
// 调用）：启动清单、增量同步批次、拉取任务创建/完结、主体反映射与回写回执。
// 云端代理调用（proxy-invoke）的调用方是租户主体（人类 / 数字员工 JWT）而非
// sidecar 凭证，不入本 namespace。管理面身份源操作见 IdentitySourceNamespace。

// SovereigntyTransitionRequest 是 POST /admv1/identity-sources/{uuid}/sovereignty-transition
// 的请求体（uiam_master → hybrid 紧急回退必须显式 Force=true）。
type SovereigntyTransitionRequest struct {
	TargetMode       string `json:"target_mode"`
	WritebackEnabled *bool  `json:"writeback_enabled,omitempty"`
	Force            bool   `json:"force,omitempty"`
}

// BridgeClaimRequest 是 POST /admv1/identity-sources/{uuid}/claim 的请求体
// （ClaimAll 与 UUIDs 二选一）。
type BridgeClaimRequest struct {
	EntityType string   `json:"entity_type,omitempty"`
	UUIDs      []string `json:"uuids,omitempty"`
	ClaimAll   bool     `json:"claim_all,omitempty"`
}

// BridgeClaimResponse 镜像 admin/BridgeClaimResp.json。
type BridgeClaimResponse struct {
	EntityType string `json:"entity_type,omitempty"`
	Claimed    int    `json:"claimed"`
}

// BridgeSyncTaskResponse 镜像 admin/BridgeSyncTaskResp.json（同步任务出网视图）。
type BridgeSyncTaskResponse struct {
	UUID         string                    `json:"uuid,omitempty"`
	TriggerType  string                    `json:"trigger_type"`
	Status       string                    `json:"status"`
	Stats        map[string]map[string]int `json:"stats,omitempty"`
	ErrorSummary string                    `json:"error_summary,omitempty"`
	CreatedBy    string                    `json:"created_by,omitempty"`
	StartedAt    string                    `json:"started_at,omitempty"`
	FinishedAt   string                    `json:"finished_at,omitempty"`
	CreatedAt    string                    `json:"created_at,omitempty"`
	UpdatedAt    string                    `json:"updated_at,omitempty"`
}

// BridgeManifestResponse 镜像 admin/BridgeManifestResp.json（sidecar 启动清单）。
type BridgeManifestResponse struct {
	SourceUUID             string            `json:"source_uuid"`
	TenantCode             string            `json:"tenant_code"`
	SpaceUUID              string            `json:"space_uuid,omitempty"`
	SovereigntyMode        string            `json:"sovereignty_mode"`
	PassThroughAuthEnabled bool              `json:"pass_through_auth_enabled"`
	WritebackEnabled       bool              `json:"writeback_enabled"`
	SyncCursors            map[string]string `json:"sync_cursors,omitempty"`
	ServerTime             string            `json:"server_time"`
}

// BridgeSyncBatchRequest 是 POST /v1/bridge/sources/{uuid}/sync-batches 的请求体
// （Items 为无类型 JSON 对象数组，单批单一实体族）。
type BridgeSyncBatchRequest struct {
	SyncTaskUUID string           `json:"sync_task_uuid,omitempty"`
	EntityType   string           `json:"entity_type"`
	NextCursor   string           `json:"next_cursor,omitempty"`
	Items        []map[string]any `json:"items"`
}

// BridgeSyncCounts 镜像 admin/BridgeSyncBatchResp.json 中的 counts 子对象。
type BridgeSyncCounts struct {
	Created        int `json:"created"`
	Updated        int `json:"updated"`
	Unchanged      int `json:"unchanged"`
	SkippedClaimed int `json:"skipped_claimed"`
	Failed         int `json:"failed"`
}

// BridgeSyncFailure 镜像 admin/BridgeSyncBatchResp.json 中的 failed 条目。
type BridgeSyncFailure struct {
	Index      int    `json:"index"`
	ExternalID string `json:"external_id,omitempty"`
	Code       string `json:"code"`
	Message    string `json:"message,omitempty"`
}

// BridgeSyncBatchResponse 镜像 admin/BridgeSyncBatchResp.json（批次幂等落库结果）。
type BridgeSyncBatchResponse struct {
	EntityType     string              `json:"entity_type"`
	AcceptedCursor string              `json:"accepted_cursor,omitempty"`
	Counts         BridgeSyncCounts    `json:"counts"`
	Failed         []BridgeSyncFailure `json:"failed"`
}

// BridgeSubjectResolveRequest 是 POST /v1/bridge/sources/{uuid}/resolve-subject 的请求体。
type BridgeSubjectResolveRequest struct {
	MembershipUUID string `json:"membership_uuid"`
	AgentUUID      string `json:"agent_uuid,omitempty"`
}

// BridgeSubjectResolveResponse 镜像 admin/BridgeSubjectResolveResp.json
// （membership uuid → ERP 侧标识，供 Agent PDP 做外部 id 视角判定）。
type BridgeSubjectResolveResponse struct {
	MembershipUUID       string   `json:"membership_uuid"`
	Username             string   `json:"username"`
	ExternalUserID       string   `json:"external_user_id,omitempty"`
	AccountType          string   `json:"account_type"`
	PrimaryOrgExternalID string   `json:"primary_org_external_id,omitempty"`
	OrgExternalIDs       []string `json:"org_external_ids"`
	MemberStatus         string   `json:"member_status"`
	CacheTTLSeconds      int      `json:"cache_ttl_seconds"`
}

// BridgeWritebackAckRequest 是 POST /v1/bridge/sources/{uuid}/writeback-events/{eventUUID}/ack
// 的请求体（Applied=false = 应用失败需重试）。
type BridgeWritebackAckRequest struct {
	Applied      bool   `json:"applied"`
	ExternalID   string `json:"external_id,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// BridgeWritebackAckResponse 镜像 admin/BridgeWritebackAckResp.json（回执后状态）。
type BridgeWritebackAckResponse struct {
	EventUUID string `json:"event_uuid"`
	Status    string `json:"status"`
}

// BridgeSyncTaskCreateRequest 是 POST /v1/bridge/sources/{uuid}/sync-tasks 的请求体
// （sidecar 只能声明 scheduled / startup，manual 由管理端触发）。
type BridgeSyncTaskCreateRequest struct {
	TriggerType string `json:"trigger_type"`
}

// BridgeSyncTaskCompleteRequest 是 POST /v1/bridge/sources/{uuid}/sync-tasks/{taskUUID}/complete
// 的请求体（终态 + 分实体族统计）。
type BridgeSyncTaskCompleteRequest struct {
	Status       string                    `json:"status"`
	Stats        map[string]map[string]int `json:"stats,omitempty"`
	ErrorSummary string                    `json:"error_summary,omitempty"`
}

// BridgeProxyInvokeRequest 是 POST /v1/bridge/sources/{uuid}/proxy-invoke 的请求体
// （云端代理调用；本 SDK 不暴露该方法，契约随 fixtures 钉死供 mirror 对齐）。
type BridgeProxyInvokeRequest struct {
	Operation             string                  `json:"operation"`
	RiskLevel             string                  `json:"risk_level"`
	AgentUUID             string                  `json:"agent_uuid,omitempty"`
	SubjectMembershipUUID string                  `json:"subject_membership_uuid,omitempty"`
	Args                  map[string]any          `json:"args,omitempty"`
	MandateToken          string                  `json:"mandate_token,omitempty"`
	HTTP                  *BridgeProxyHTTPRequest `json:"http,omitempty"`
}

// BridgeProxyHTTPRequest 镜像 admin/BridgeProxyInvokeReq.json 中的 http 透传块。
type BridgeProxyHTTPRequest struct {
	Method     string            `json:"method,omitempty"`
	Path       string            `json:"path,omitempty"`
	Query      string            `json:"query,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	BodyBase64 string            `json:"body_base64,omitempty"`
}

// BridgeProxyInvokeResponse 镜像 admin/BridgeProxyInvokeResp.json（200 信封）。
type BridgeProxyInvokeResponse struct {
	Allowed     bool              `json:"allowed"`
	DecisionID  string            `json:"decision_id,omitempty"`
	ReasonCode  string            `json:"reason_code,omitempty"`
	Remediation map[string]any    `json:"remediation,omitempty"`
	StatusCode  *int              `json:"status_code,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	Data        any               `json:"data,omitempty"`
	BodyBase64  string            `json:"body_base64,omitempty"`
}

// BridgeNamespace legacy ERP sidecar bridge 运行面客户端。
type BridgeNamespace struct {
	c *rest.Client
}

// NewBridgeNamespace 构造 BridgeNamespace。
func NewBridgeNamespace(c *rest.Client) *BridgeNamespace {
	return &BridgeNamespace{c: c}
}

// GetManifest GET /v1/bridge/sources/{sourceUUID}/manifest：sidecar 启动清单
// （主权模式 / 功能开关 / 增量游标基线）。
func (n *BridgeNamespace) GetManifest(ctx context.Context, sourceUUID string) (*BridgeManifestResponse, error) {
	var resp BridgeManifestResponse
	path := "/v1/bridge/sources/" + url.PathEscape(sourceUUID) + "/manifest"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// PushSyncBatch POST /v1/bridge/sources/{sourceUUID}/sync-batches：幂等落库
// 一批实体，返回逐条计数与失败明细。
func (n *BridgeNamespace) PushSyncBatch(ctx context.Context, sourceUUID string, req *BridgeSyncBatchRequest) (*BridgeSyncBatchResponse, error) {
	var resp BridgeSyncBatchResponse
	path := "/v1/bridge/sources/" + url.PathEscape(sourceUUID) + "/sync-batches"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ResolveSubject POST /v1/bridge/sources/{sourceUUID}/resolve-subject：membership
// uuid → ERP 侧标识与组织外部 id 集合（Agent PDP 用）。
func (n *BridgeNamespace) ResolveSubject(ctx context.Context, sourceUUID string, req *BridgeSubjectResolveRequest) (*BridgeSubjectResolveResponse, error) {
	var resp BridgeSubjectResolveResponse
	path := "/v1/bridge/sources/" + url.PathEscape(sourceUUID) + "/resolve-subject"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AckWriteback POST /v1/bridge/sources/{sourceUUID}/writeback-events/{eventUUID}/ack：
// 回写事件回执（Applied=true 置 delivered，false 退避重排）。
func (n *BridgeNamespace) AckWriteback(ctx context.Context, sourceUUID, eventUUID string, req *BridgeWritebackAckRequest) (*BridgeWritebackAckResponse, error) {
	var resp BridgeWritebackAckResponse
	path := "/v1/bridge/sources/" + url.PathEscape(sourceUUID) + "/writeback-events/" + url.PathEscape(eventUUID) + "/ack"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateSyncTask POST /v1/bridge/sources/{sourceUUID}/sync-tasks：sidecar 创建
// 拉取任务（201）。
func (n *BridgeNamespace) CreateSyncTask(ctx context.Context, sourceUUID string, req *BridgeSyncTaskCreateRequest) (*BridgeSyncTaskResponse, error) {
	var resp BridgeSyncTaskResponse
	path := "/v1/bridge/sources/" + url.PathEscape(sourceUUID) + "/sync-tasks"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CompleteSyncTask POST /v1/bridge/sources/{sourceUUID}/sync-tasks/{taskUUID}/complete：
// 同步任务完结回执（终态 + 分实体族统计）。
func (n *BridgeNamespace) CompleteSyncTask(ctx context.Context, sourceUUID, taskUUID string, req *BridgeSyncTaskCompleteRequest) (*BridgeSyncTaskResponse, error) {
	var resp BridgeSyncTaskResponse
	path := "/v1/bridge/sources/" + url.PathEscape(sourceUUID) + "/sync-tasks/" + url.PathEscape(taskUUID) + "/complete"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
