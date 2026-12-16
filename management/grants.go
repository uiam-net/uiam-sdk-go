package management

// ---- 应用授权（app-parity grants）DTO（wire snake_case；对齐 fixtures grant/*.json）----
//
// 逐字段镜像 uiam-sdk-ts src/management/grants.ts（它镜像 server GrantController
// /admv1/installations/{installationUuid}/grants|grant-previews|grant-batches 与
// ApplicationAccessDecisionController /v1/application-access-decisions 的契约）。
// uuid-only 契约（uniscrm）：对外一律 uuid string，无雪花 Long id；枚举小写串。

// GrantInstallationRefResponse 是安装最小引用（服务端 GrantResp.InstallationRefResp）。
type GrantInstallationRefResponse struct {
	UUID    string  `json:"uuid"`
	Status  *string `json:"status"` // pending/active/suspended/failed（小写枚举）
	Version *int64  `json:"version"`
}

// GrantSubjectRefResponse 是授权主体（服务端 GrantResp.GrantSubjectRef；
// 含 username 展示字段）。
type GrantSubjectRefResponse struct {
	Type               string  `json:"type"` // 主体类型（如 membership）
	UUID               string  `json:"uuid"`
	IncludeDescendants bool    `json:"include_descendants"`
	Username           *string `json:"username"` // membership 主体的用户名展示字段，可空
}

// GrantPreviewIssueResponse 是预览问题行（服务端 GrantPreviewIssue）。
type GrantPreviewIssueResponse struct {
	Index   int                      `json:"index"`   // items 下标（0 起）
	Subject *GrantSubjectRefResponse `json:"subject"` // 问题主体，可空
	Reason  string                   `json:"reason"`
}

// GrantResponse 是准入授权 Resp（fixtures grant/GrantResp.json；uuid-only、
// snake_case、小写枚举）。
type GrantResponse struct {
	UUID         string                       `json:"uuid"`
	Installation GrantInstallationRefResponse `json:"installation"` // 所属安装 Ref
	Space        SpaceRefSnapshot             `json:"space"`        // 作用域空间 Ref
	Subject      GrantSubjectRefResponse      `json:"subject"`      // 授权主体（含展示字段）
	Effect       string                       `json:"effect"`       // allow / deny
	Status       string                       `json:"status"`       // active / revoked（小写枚举）
	ValidFrom    *string                      `json:"valid_from"`   // 生效时间（左闭；null = 立即）
	ValidUntil   *string                      `json:"valid_until"`  // 失效时间（右开；null = 长期）
	Version      int64                        `json:"version"`
	CreatedAt    string                       `json:"created_at"`
	UpdatedAt    string                       `json:"updated_at"`
}

// GrantPreviewResponse 是批量授权预览 Resp（fixtures grant/GrantPreviewResp.json）。
// Version 为预览时的授权目录版本（提交时复核，不符 409 grant_preview_stale）；
// ValidUntil 为预览失效时刻（5 分钟）；任一拒绝项存在时整批不得提交。
type GrantPreviewResponse struct {
	UUID          string                       `json:"uuid"`
	Installation  GrantInstallationRefResponse `json:"installation"`   // 目标安装 Ref
	Version       int64                        `json:"version"`        // 预览载荷/目录版本；提交时复核
	ValidUntil    string                       `json:"valid_until"`    // 预览失效时刻（创建后 5 分钟）
	Total         int                          `json:"total"`          // 提交行数
	AffectedCount int                          `json:"affected_count"` // 影响人数（按主体类型直接成员计数）
	Duplicates    []GrantPreviewIssueResponse  `json:"duplicates"`     // 重复行（同作用域同主体同 effect 已有当前记录）
	Conflicts     []GrantPreviewIssueResponse  `json:"conflicts"`      // 冲突行（同作用域同主体已有相反 effect）
	Rejected      []GrantPreviewIssueResponse  `json:"rejected"`       // 拒绝行（任一存在时整批不得提交）
}

// GrantBatchResponse 是批量授权提交 Resp（fixtures grant/GrantBatchResp.json）。
type GrantBatchResponse struct {
	UUID         string                       `json:"uuid"`
	Installation GrantInstallationRefResponse `json:"installation"` // 目标安装 Ref
	Applied      int                          `json:"applied"`      // 实际写入的授权行数（去重后）
	CreatedAt    string                       `json:"created_at"`
}

// ApplicationAccessDecisionResponse 是在线准入决策 Resp
// （fixtures grant/ApplicationAccessDecisionResp.json，
// POST /v1/application-access-decisions）。业务拒绝也是 200（Allowed=false）；
// 资源端转换为 403。
type ApplicationAccessDecisionResponse struct {
	Allowed     bool    `json:"allowed"`      // 是否准入；业务拒绝为 false
	Reason      string  `json:"reason"`       // grant_matched / no_active_grant / denied_by_explicit_deny / …
	AccessEpoch int64   `json:"access_epoch"` // 目标安装准入代次（暂停递增；旧令牌不复活）
	CheckedAt   string  `json:"checked_at"`   // 决策时刻（UTC RFC 3339）
	ValidUntil  *string `json:"valid_until"`  // 正向缓存截止（允许时为决策时刻 + 30 秒；拒绝时为 null）
}
