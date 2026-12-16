package platform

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
