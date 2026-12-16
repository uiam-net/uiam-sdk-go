package platform

import (
	"context"
	"net/http"
	"net/url"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

// ---- 应用接入安装域 DTO（wire snake_case；对齐 fixtures installation/*.json）----
//
// 逐字段镜像 uiam-sdk-ts src/platform/installations.ts（它镜像 server
// ProductController /sysv1/products、InstallationController
// /sysv1/tenants/{tenantUuid}/installations、InstallationOperationAppController
// /v1/installation-operations 的契约）。uuid-only 契约（uniscrm）：对外一律
// uuid string，无雪花 Long id。

// ProductRefResponse 是产品 Ref 小对象（服务端 ProductRef）。
type ProductRefResponse struct {
	UUID string  `json:"uuid"`
	Code *string `json:"code"`
	Name *string `json:"name"`
}

// TenantRefResponse 是租户 Ref 小对象（服务端 TenantRef）。
type TenantRefResponse struct {
	UUID string  `json:"uuid"`
	Code *string `json:"code"`
	Name *string `json:"name"`
}

// SpaceRefResponse 是空间 Ref 小对象（服务端 SpaceRef，瘦引用）。
type SpaceRefResponse struct {
	UUID string  `json:"uuid"`
	Code *string `json:"code"`
	Name *string `json:"name"`
}

// MembershipRefResponse 是首管成员 Ref 小对象（服务端 MembershipRef）。
type MembershipRefResponse struct {
	UUID     string  `json:"uuid"`
	Username *string `json:"username"`
}

// OperationRefResponse 是安装操作 Ref 小对象（服务端 OperationRef）。
type OperationRefResponse struct {
	UUID       string `json:"uuid"`
	Generation int64  `json:"generation"` // 操作引用时刻的授权目录代次
}

// InstallationRefResponse 是安装最小 Ref（服务端 InstallationRef：操作引用
// 时刻的安装状态快照；status pending/active/suspended/failed 小写枚举）。
type InstallationRefResponse struct {
	UUID    string  `json:"uuid"`
	Status  *string `json:"status"`
	Version *int64  `json:"version"`
}

// ClientRefResponse 是轮换签发的 OAuth 客户端 Ref（服务端 ClientRef）。
type ClientRefResponse struct {
	UUID string  `json:"uuid"`
	Code *string `json:"code"`
	Name *string `json:"name"`
}

// ProductResponse 是产品 Resp（fixtures installation/ProductResp.json；
// created_at/updated_at 为 RFC3339 文本，必填）。
type ProductResponse struct {
	UUID         string   `json:"uuid"`
	Code         string   `json:"code"`
	Name         string   `json:"name"`
	Audience     string   `json:"audience"`
	Status       string   `json:"status"`
	Capabilities []string `json:"capabilities"`
	RedirectURIs []string `json:"redirect_uris"`
	Version      int64    `json:"version"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
}

// InstallationResponse 是企业安装 Resp（fixtures installation/InstallationResp.json；
// uuid-only、无凭据字段）。initial_admin/initialized_at/operation/error_code 均可空
// （error_code 仅安装 failed 时携带当前操作的应用侧失败码）。
type InstallationResponse struct {
	UUID          string                 `json:"uuid"`
	Product       ProductRefResponse     `json:"product"`
	Tenant        TenantRefResponse      `json:"tenant"`
	Spaces        []SpaceRefResponse     `json:"spaces"`
	Status        string                 `json:"status"` // pending/active/suspended/failed（小写枚举）
	Version       int64                  `json:"version"`
	AccessEpoch   int64                  `json:"access_epoch"`  // 准入代次（暂停递增；旧令牌不复活）
	InitialAdmin  *MembershipRefResponse `json:"initial_admin"` // null = 未指定首管
	InitializedAt *string                `json:"initialized_at"`
	Operation     *OperationRefResponse  `json:"operation"` // null = 无未决操作
	ErrorCode     *string                `json:"error_code"`
	CreatedAt     string                 `json:"created_at"`
	UpdatedAt     string                 `json:"updated_at"`
}

// OperationResponse 是安装操作 Resp（fixtures installation/OperationResp.json；
// 2026-12-16 wire 对齐：原 InstallationOperationResp 按契约更名 OperationResp，
// category 移出 wire，status/step 映射契约枚举）。
type OperationResponse struct {
	UUID         string                  `json:"uuid"`
	Installation InstallationRefResponse `json:"installation"` // 操作引用时刻的安装状态快照
	Generation   int64                   `json:"generation"`
	Step         string                  `json:"step"`   // persist_installation / issue_client_credentials / local_initialization / activate
	Status       string                  `json:"status"` // pending / succeeded / failed
	Attempt      int                     `json:"attempt"`
	ErrorCode    *string                 `json:"error_code"`
	NextRetryAt  *string                 `json:"next_retry_at"`
	Resumable    bool                    `json:"resumable"` // 是否可显式恢复（recovery-attempts 可引用）
	CreatedAt    string                  `json:"created_at"`
	UpdatedAt    string                  `json:"updated_at"`
}

// InstallationCredentialRotationResponse 是凭据轮换 Resp
// （fixtures installation/InstallationCredentialRotationResp.json）：新明文密钥
// 仅本次受信后端响应出现（一次性交付，201）；幂等重放（同键）返回 200 且
// Secret 恒为 null。
type InstallationCredentialRotationResponse struct {
	UUID              string                  `json:"uuid"` // = 轮换审计操作的 uuid
	Installation      InstallationRefResponse `json:"installation"`
	Client            ClientRefResponse       `json:"client"`
	Purpose           string                  `json:"purpose"` // login/directory/exchange（小写枚举）
	CredentialVersion int64                   `json:"credential_version"`
	Status            string                  `json:"status"` // active/revoked（小写枚举）
	Secret            *string                 `json:"secret"` // 仅本次轮换响应返回，重放为 null
	CreatedAt         string                  `json:"created_at"`
}

// ReceiptResponse 是回执 Resp（fixtures installation/ReceiptResp.json，
// PUT /v1/installation-operations/{O}/receipt）：回执受理后的双侧当前状态——
// 安装与操作各返回完整 Resp。
type ReceiptResponse struct {
	Installation InstallationResponse `json:"installation"`
	Operation    OperationResponse    `json:"operation"`
}

// InstallationClientCredentialResponse 是安装客户端凭据申请 Resp
// （fixtures installation/InstallationClientCredentialResp.json，契约 §3.2，
// POST /v1/installation-operations/{operationUuid}/client-credentials）：
// 应用后端服务身份按操作代次申请本代已批准用途的客户端，新明文密钥只在
// 201 受信响应一次性交付。自然键幂等：安装已有该用途客户端时（无论
// Idempotency-Key 异同）返回 200 当前状态且 Secret 恒为 null——重复申请
// 永不重发密钥；丢响应必须显式轮换（credential-rotations 端点）。
type InstallationClientCredentialResponse struct {
	UUID              string                  `json:"uuid"` // 安装客户端自身标识（authn_installation_clients.uuid）
	Installation      InstallationRefResponse `json:"installation"`
	Client            ClientRefResponse       `json:"client"`
	ClientID          string                  `json:"client_id"` // OAuth client_id（背后应用的对外标识）
	Purpose           string                  `json:"purpose"`   // login/directory/exchange（小写枚举）
	CredentialVersion int64                   `json:"credential_version"`
	Status            string                  `json:"status"` // active/revoked（小写枚举）
	Secret            *string                 `json:"secret"` // 仅首次申请（201）返回，重放为 null
	CreatedAt         string                  `json:"created_at"`
}

// ---- 安装操作者范围绑定（R05，2026-12-16）----

// OperatorRefRequest 是操作者 Ref（服务端 InstallationOperatorBindReq.OperatorRef；
// 写入只需 uuid）。
type OperatorRefRequest struct {
	UUID string `json:"uuid"`
}

// InstallationOperatorBindRequest 是安装操作者绑定 Req（服务端
// InstallationOperatorBindReq，POST
// /sysv1/tenants/{tenantUuid}/installations/{installationUuid}/operators）。
// User.UUID 为操作者的成员关系（membership）UUID——操作者必须是平台（system）
// 空间成员。绑定按 (installation, operator) 自然键幂等：重复绑定返回现状（200），
// 无需 Idempotency-Key。
type InstallationOperatorBindRequest struct {
	User OperatorRefRequest `json:"user"`
}

// InstallationOperatorResponse 是安装操作者绑定 Resp（fixtures
// installation/InstallationOperatorResp.json；operator.uuid 为操作者的成员关系
// UUID，system 空间成员、平台身份）。绑定后该操作者仅可管理该安装（详情/变更/恢复/
// 凭据轮换）；未绑定 403 forbidden，平台专员 system_admin/tenant_provisioner 旁路。
type InstallationOperatorResponse struct {
	UUID         string                  `json:"uuid"`
	Installation InstallationRefResponse `json:"installation"` // 绑定时刻的安装状态快照
	Operator     MembershipRefResponse   `json:"operator"`     // system 空间成员，平台身份
	CreatedAt    string                  `json:"created_at"`
}

// InstallationsClient 企业安装（服务端 InstallationController，
// /sysv1/tenants/{tenantUuid}/installations）。R05 安装操作者范围绑定：
// 操作者必须是平台（system）空间成员；绑定后仅可管理该安装。
type InstallationsClient struct {
	c *rest.Client
}

// NewInstallationsClient 构造 InstallationsClient（由集成员挂到 Client）。
func NewInstallationsClient(c *rest.Client) *InstallationsClient { return &InstallationsClient{c: c} }

// BindOperator POST /sysv1/tenants/{tenantUuid}/installations/{installationUuid}/operators
// （绑定限界操作者；自然键 (installation, operator) 幂等：201 新建 / 200 重放现状，
// 无需 Idempotency-Key）。
func (n *InstallationsClient) BindOperator(ctx context.Context, tenantUUID, installationUUID string, req *InstallationOperatorBindRequest) (*InstallationOperatorResponse, error) {
	var resp InstallationOperatorResponse
	path := "/sysv1/tenants/" + url.PathEscape(tenantUUID) + "/installations/" + url.PathEscape(installationUUID) + "/operators"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListOperators GET /sysv1/tenants/{tenantUuid}/installations/{installationUuid}/operators
// （安装的操作者绑定列表，裸数组）。
func (n *InstallationsClient) ListOperators(ctx context.Context, tenantUUID, installationUUID string) ([]InstallationOperatorResponse, error) {
	var resp []InstallationOperatorResponse
	path := "/sysv1/tenants/" + url.PathEscape(tenantUUID) + "/installations/" + url.PathEscape(installationUUID) + "/operators"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}
