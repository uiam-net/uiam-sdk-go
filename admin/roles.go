package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// ---- 角色管理面（服务端 tenant/RoleController /admv1/roles**）+ 角色挖掘（uiam-authz）；
// 全局 SNAKE_CASE wire，RoleResp 无显式注解、随全局策略输出 ----

// RoleResponse 是 /admv1/roles 系响应的角色形状（服务端 RoleResp）。
// AllPermissionsScope 非 null 时为 system/tenant/space：scope 角色按 scope
// 展开权限（system 吸收全局目录），null = 仅显式绑定权限。
type RoleResponse struct {
	ID                  string `json:"id"`
	TenantID            string `json:"tenant_id"`
	Name                string `json:"name"`
	Code                string `json:"code"`
	Type                string `json:"type"`
	ParentRoleUUID      string `json:"parent_role_uuid"`
	MaxMembers          int64  `json:"max_members"`
	AllPermissionsScope string `json:"all_permissions_scope"`
	Status              int    `json:"status"`
	Sort                int    `json:"sort"`
}

// AdminRoleCreateRequest 是 POST /admv1/roles 的请求体（服务端 RoleCreateReq
// 管理链子集；建角色需 X-Space-Id 空间上下文——角色是空间级资源）。
type AdminRoleCreateRequest struct {
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	PermissionIDs []string `json:"permission_ids,omitempty"`
}

// AssignRolePermissionsRequest 是 POST /admv1/roles/{id}/permissions 的请求体
// （覆盖语义：重写角色全量权限绑定）。
type AssignRolePermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids"`
}

// AddUsersToRoleRequest 是 POST /admv1/roles/{roleId}/users 的请求体
// （增量追加；user_ids 为 membership uuid）。
type AddUsersToRoleRequest struct {
	UserIDs []string `json:"user_ids"`
}

// RoleSummarySuggestionResponse 是 POST /admv1/roles/{id}/summarize 的响应
// （fixtures admin/RoleSummarySuggestionResp.json；只读建议，确认后走既有
// 角色更新接口回写 description）。
type RoleSummarySuggestionResponse struct {
	RoleID               string `json:"role_id"`
	RoleCode             string `json:"role_code"`
	RoleName             string `json:"role_name"`
	SuggestedDescription string `json:"suggested_description"`
	Status               string `json:"status"`
	Message              string `json:"message"`
}

// PermissionCodeName 是权限简引（code + 名称；RoleChangeImpact.added/removed、
// RoleSlimming unused/borderline、OffboardingChecklist.roles 共用同一 wire 形状）。
type PermissionCodeName struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// RoleChangeImpactResponse 是 POST /admv1/roles/{id}/change-impact 的响应
// （fixtures admin/RoleChangeImpactResp.json；只读，保存走既有分配接口）。
type RoleChangeImpactResponse struct {
	RoleID        string                `json:"role_id"`
	RoleCode      string                `json:"role_code"`
	RoleName      string                `json:"role_name"`
	Added         []*PermissionCodeName `json:"added"`
	Removed       []*PermissionCodeName `json:"removed"`
	HolderCount   int                   `json:"holder_count"`
	ImpactSummary string                `json:"impact_summary"`
	RiskItems     []string              `json:"risk_items"`
	Disclaimer    string                `json:"disclaimer"`
	Status        string                `json:"status"`
}

// RolePermissionUsageRowResponse 是角色权限使用矩阵行（fixtures
// admin/RolePermissionUsageRowResp.json；持有者使用口径）。
type RolePermissionUsageRowResponse struct {
	RoleUUID          string `json:"role_uuid"`
	RoleCode          string `json:"role_code"`
	RoleName          string `json:"role_name"`
	HolderCount       int    `json:"holder_count"`
	PermissionUUID    string `json:"permission_uuid"`
	PermissionCode    string `json:"permission_code"`
	PermissionName    string `json:"permission_name"`
	Method            string `json:"method"`
	Path              string `json:"path"`
	TotalUseCount     int64  `json:"total_use_count"`
	MemberCount       int    `json:"member_count"`
	ActiveMemberCount int    `json:"active_member_count"`
	LastUsedAt        string `json:"last_used_at"`
	UsageStatus       string `json:"usage_status"` // ACTIVE / DORMANT / NEVER_USED
}

// RoleSlimmingRecommendation 是单角色瘦身建议（KEEP / TRIM）。
type RoleSlimmingRecommendation struct {
	RoleUUID              string                `json:"role_uuid"`
	RoleCode              string                `json:"role_code"`
	RoleName              string                `json:"role_name"`
	HolderCount           int                   `json:"holder_count"`
	Verdict               string                `json:"verdict"` // KEEP / TRIM
	UnusedPermissions     []*PermissionCodeName `json:"unused_permissions"`
	BorderlinePermissions []*PermissionCodeName `json:"borderline_permissions"`
	Rationale             string                `json:"rationale"`
}

// RoleSlimmingAnalysisResponse 是 POST /admv1/role-mining/slimming-analysis 的
// 响应（fixtures admin/RoleSlimmingAnalysisResp.json；白名单钳制，零写入）。
type RoleSlimmingAnalysisResponse struct {
	WindowDays      int                           `json:"window_days"`
	ConsideredRoles int                           `json:"considered_roles"`
	ConsideredRows  int                           `json:"considered_rows"`
	Truncated       bool                          `json:"truncated"`
	Summary         string                        `json:"summary"`
	Recommendations []*RoleSlimmingRecommendation `json:"recommendations"`
	Disclaimer      string                        `json:"disclaimer"`
	Status          string                        `json:"status"`
}

// Roles GET /admv1/roles（分页 + 标准参数：filter=code==X 直接可用）。
func (n *AdminNamespace) Roles(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[RoleResponse], error) {
	var resp rest.PageResult[RoleResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/roles", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateRole POST /admv1/roles（空间级资源：spaceUUID 必填，随 X-Space-Id 头
// 提供，缺省头由服务端 requireSpaceContext 拒绝）。守卫码 tenant:role:create。
func (n *AdminNamespace) CreateRole(ctx context.Context, spaceUUID string,
	req *AdminRoleCreateRequest) (*RoleResponse, error) {
	var resp RoleResponse
	if err := n.c.DoWithHeaders(ctx, http.MethodPost, "/admv1/roles", nil,
		map[string]string{"X-Space-Id": spaceUUID}, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AssignRolePermissions POST /admv1/roles/{id}/permissions（覆盖式绑码；
// permissionIDs 为 /admv1/spaces/permissions 返回的权限 uuid）。
// 守卫码 tenant:role:assign。
func (n *AdminNamespace) AssignRolePermissions(ctx context.Context, roleUUID string,
	permissionIDs []string) error {
	path := "/admv1/roles/" + url.PathEscape(roleUUID) + "/permissions"
	return n.c.Do(ctx, http.MethodPost, path, nil,
		&AssignRolePermissionsRequest{PermissionIDs: permissionIDs}, nil, true)
}

// AddUsersToRole POST /admv1/roles/{roleId}/users（增量绑定用户，返回绑定数）。
// 守卫码 tenant:role:assign。
func (n *AdminNamespace) AddUsersToRole(ctx context.Context, roleUUID string,
	userIDs []string) (int, error) {
	path := "/admv1/roles/" + url.PathEscape(roleUUID) + "/users"
	var count int
	if err := n.c.Do(ctx, http.MethodPost, path, nil,
		&AddUsersToRoleRequest{UserIDs: userIDs}, &count, true); err != nil {
		return 0, err
	}
	return count, nil
}

// SummarizeRole POST /admv1/roles/{id}/summarize（角色摘要建议，只读）。
func (n *AdminNamespace) SummarizeRole(ctx context.Context, roleID string) (*RoleSummarySuggestionResponse, error) {
	var resp RoleSummarySuggestionResponse
	path := "/admv1/roles/" + url.PathEscape(roleID) + "/summarize"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ExplainRoleChangeImpact POST /admv1/roles/{id}/change-impact（角色权限变更
// 影响说明，只读；permissionUUIDs 为候选完整权限集）。
func (n *AdminNamespace) ExplainRoleChangeImpact(ctx context.Context, roleID string, permissionUUIDs []string) (*RoleChangeImpactResponse, error) {
	var resp RoleChangeImpactResponse
	path := "/admv1/roles/" + url.PathEscape(roleID) + "/change-impact"
	body := map[string][]string{"permission_uuids": permissionUUIDs}
	if err := n.c.Do(ctx, http.MethodPost, path, nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RolePermissionUsageMatrix GET /admv1/role-mining/usage（角色权限使用矩阵，
// 只读；days 观察窗口，status 可选 ACTIVE/DORMANT/NEVER_USED）。
func (n *AdminNamespace) RolePermissionUsageMatrix(ctx context.Context, days int, status string, pq rest.PageQuery) (*rest.PageResult[RolePermissionUsageRowResponse], error) {
	q := mergeQuery(pq, [][2]string{{"days", itoa(days)}, {"status", status}})
	var resp rest.PageResult[RolePermissionUsageRowResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/role-mining/usage", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RoleSlimmingAnalysis POST /admv1/role-mining/slimming-analysis（AI 角色瘦身
// 分析，只读；days<=0 时不携带，服务端默认 30）。
func (n *AdminNamespace) RoleSlimmingAnalysis(ctx context.Context, days int) (*RoleSlimmingAnalysisResponse, error) {
	var resp RoleSlimmingAnalysisResponse
	var body any
	if days > 0 {
		body = map[string]int{"days": days}
	}
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/role-mining/slimming-analysis", nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
