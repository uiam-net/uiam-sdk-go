package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// ---- 多模型权限系统（uiam-authz；DTO 镜像 Kotlin AdminModels.kt「多模型权限系统」节，
// 路径证据 server 控制器）----

// SpaceRefSnapshot 是空间最小简引（uuid 键控）。
type SpaceRefSnapshot struct {
	UUID string `json:"uuid"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// AbacPolicyResponse 是 ABAC 属性策略（fixtures admin/AbacPolicyResp.json）。
type AbacPolicyResponse struct {
	UUID         string            `json:"uuid"`
	Space        *SpaceRefSnapshot `json:"space"` // null = 租户全局策略
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Effect       string            `json:"effect"` // PERMIT / DENY
	Action       string            `json:"action"` // 动作/权限码（支持尾部 * 通配）
	ResourceType string            `json:"resource_type"`
	Condition    string            `json:"condition"` // SpEL 条件（null = 恒真）
	Enabled      *bool             `json:"enabled"`
	CreatedAt    string            `json:"created_at"`
}

// AclEntryResponse 是 ACL 资源授权条目（fixtures admin/AclEntryResp.json）。
type AclEntryResponse struct {
	UUID         string            `json:"uuid"`
	Space        *SpaceRefSnapshot `json:"space"` // null = 租户全局条目
	ResourceType string            `json:"resource_type"`
	ResourceUUID string            `json:"resource_uuid"`
	SubjectType  string            `json:"subject_type"` // USER / ORGANIZATION / GROUP / MACHINE
	Subject      *MemberRef        `json:"subject"`
	Action       string            `json:"action"`
	Effect       string            `json:"effect"` // PERMIT / DENY
	ExpiresAt    string            `json:"expires_at"`
	CreatedAt    string            `json:"created_at"`
}

// RoleConflictResponse 是角色互斥约束（fixtures admin/RoleConflictResp.json；
// conflict_type = SSD 分配期拒绝 / DSD 激活期裁剪）。
type RoleConflictResponse struct {
	UUID         string   `json:"uuid"`
	ConflictType string   `json:"conflict_type"`
	RoleA        *RoleRef `json:"role_a"`
	RoleB        *RoleRef `json:"role_b"`
	Description  string   `json:"description"`
	Enabled      *bool    `json:"enabled"`
	CreatedAt    string   `json:"created_at"`
}

// AuthorizationDecisionResponse 是授权判定解释（fixtures
// admin/AuthorizationDecisionResp.json；model 为产出判定的模型，fail-closed 时为空）。
type AuthorizationDecisionResponse struct {
	Decision          string `json:"decision"` // PERMIT / DENY / NOT_APPLICABLE
	Model             string `json:"model"`    // rbac / abac / acl
	Reason            string `json:"reason"`
	MatchedPolicyUUID string `json:"matched_policy_uuid"`
}

// AuthzDecisionCheckRequest 是 POST /admv1/authz/decisions 的请求体（server
// AuthzDecisionCheckReq：以当前登录者为主体做一次判定并返回解释）。
type AuthzDecisionCheckRequest struct {
	Action       string `json:"action"`                  // 动作/权限码（必填）
	ResourceType string `json:"resource_type,omitempty"` // 默认 api
	ResourceUUID string `json:"resource_uuid,omitempty"` // 动作级检查可省略
}

// AuthzModelBindingResponse 是空间授权模型绑定（fixtures
// admin/AuthzModelBindingResp.json；model = rbac / abac / acl）。
type AuthzModelBindingResponse struct {
	Space         *SpaceRefSnapshot `json:"space"`
	Model         string            `json:"model"`
	InheritedFrom *SpaceRefSnapshot `json:"inherited_from"`
}

// AuthzModelBindingPreviewResponse 是模型切换预检（dry-run，fixtures
// admin/AuthzModelBindingPreviewResp.json）。
type AuthzModelBindingPreviewResponse struct {
	Space           *SpaceRefSnapshot `json:"space"`
	CurrentModel    string            `json:"current_model"`
	TargetModel     string            `json:"target_model"`
	Switching       *bool             `json:"switching"`
	AbacPolicyCount *int              `json:"abac_policy_count"`
	AclEntryCount   *int              `json:"acl_entry_count"`
	Notices         []string          `json:"notices"`
}

// BindAuthzModelRequest 是绑定/预检授权模型的请求体（server BindAuthzModelReq）。
type BindAuthzModelRequest struct {
	Model string `json:"model"` // rbac / abac / acl
}

// AbacPolicies GET /admv1/abac-policies（ABAC 策略分页；路径证据 server
// AbacPolicyController @RequestMapping("/admv1/abac-policies") + @GetMapping；
// 空间作用域筛选经 rest.PageQuery.Filter 传 space_uuid==...）。
func (n *AdminNamespace) AbacPolicies(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[AbacPolicyResponse], error) {
	var resp rest.PageResult[AbacPolicyResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/abac-policies", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AclEntries GET /admv1/acl-entries（ACL 条目分页；路径证据 server
// AclEntryController @RequestMapping("/admv1/acl-entries") + @GetMapping）。
func (n *AdminNamespace) AclEntries(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[AclEntryResponse], error) {
	var resp rest.PageResult[AclEntryResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/acl-entries", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RoleConflicts GET /admv1/role-conflicts（角色互斥约束分页；路径证据 server
// RoleConflictController @RequestMapping("/admv1/role-conflicts") + @GetMapping）。
func (n *AdminNamespace) RoleConflicts(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[RoleConflictResponse], error) {
	var resp rest.PageResult[RoleConflictResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/role-conflicts", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CheckAuthorization POST /admv1/authz/decisions（授权判定调试：以当前登录者
// 为主体对动作/资源做一次判定并返回解释；仅排查用，不作业务放行通道；路径证据
// server AuthzDecisionController @PostMapping("/decisions")）。
func (n *AdminNamespace) CheckAuthorization(ctx context.Context, req *AuthzDecisionCheckRequest) (*AuthorizationDecisionResponse, error) {
	var resp AuthorizationDecisionResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/authz/decisions", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AuthzModelBinding GET /admv1/spaces/{spaceUuid}/authz-model（查询空间生效的
// 授权模型；路径证据 server AuthzModelBindingController @GetMapping）。
func (n *AdminNamespace) AuthzModelBinding(ctx context.Context, spaceUUID string) (*AuthzModelBindingResponse, error) {
	var resp AuthzModelBindingResponse
	path := "/admv1/spaces/" + url.PathEscape(spaceUUID) + "/authz-model"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BindAuthzModel PUT /admv1/spaces/{spaceUuid}/authz-model（覆盖式绑定空间
// 授权模型，级联失效缓存；路径证据 server AuthzModelBindingController @PutMapping）。
func (n *AdminNamespace) BindAuthzModel(ctx context.Context, spaceUUID, model string) (*AuthzModelBindingResponse, error) {
	var resp AuthzModelBindingResponse
	path := "/admv1/spaces/" + url.PathEscape(spaceUUID) + "/authz-model"
	if err := n.c.Do(ctx, http.MethodPut, path, nil, &BindAuthzModelRequest{Model: model}, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// PreviewAuthzModelSwitch POST /admv1/spaces/{spaceUuid}/authz-model/preview
// （模型切换预检 dry-run：就绪度与语义变化提示，不落库；路径证据 server
// AuthzModelBindingController @PostMapping("/preview")）。
func (n *AdminNamespace) PreviewAuthzModelSwitch(ctx context.Context, spaceUUID, model string) (*AuthzModelBindingPreviewResponse, error) {
	var resp AuthzModelBindingPreviewResponse
	path := "/admv1/spaces/" + url.PathEscape(spaceUUID) + "/authz-model/preview"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, &BindAuthzModelRequest{Model: model}, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
