package management

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ---- 组织（uiam-dept OrganizationController）----

// CreateOrganizationRequest 是 POST /admv1/organizations 的请求体
// （镜像 Kotlin CreateOrganizationRequest / server CreateOrgReq）。
type CreateOrganizationRequest struct {
	TenantID      string `json:"tenant_id"`
	ParentID      string `json:"parent_id,omitempty"` // 父组织 uuid（根节点不传）
	Type          string `json:"type"`                // company | department | team | position（R2 §六.5 枚举小写）
	Code          string `json:"code,omitempty"`      // 幂等反查键（可选）
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	LeaderID      string `json:"leader_id,omitempty"` // 负责人 uuid
	QuotaMaxUsers *int   `json:"quota_max_users,omitempty"`
	QuotaMaxDepts *int   `json:"quota_max_depts,omitempty"`
	SortOrder     *int   `json:"sort_order,omitempty"`
}

// UpdateOrganizationRequest 是 PUT /admv1/organizations/{id} 的请求体
// （镜像 Kotlin UpdateOrganizationRequest / server UpdateOrgReq）。
type UpdateOrganizationRequest struct {
	Name          string `json:"name,omitempty"`
	Description   string `json:"description,omitempty"`
	LeaderID      string `json:"leader_id,omitempty"`
	QuotaMaxUsers *int   `json:"quota_max_users,omitempty"`
	QuotaMaxDepts *int   `json:"quota_max_depts,omitempty"`
	SortOrder     *int   `json:"sort_order,omitempty"`
	Status        *int   `json:"status,omitempty"` // 1 = 启用, 0 = 禁用
}

// OrganizationResponse 是组织 create/update 响应（fixtures
// admin/OrganizationResp.json；uuid-only，幂等键是 code）。
type OrganizationResponse struct {
	ID            string `json:"id"`
	TenantID      string `json:"tenant_id"`
	ParentID      string `json:"parent_id"`
	Type          string `json:"type"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	LeaderID      string `json:"leader_id"`
	ParentPath    string `json:"parent_path"`
	TreePath      string `json:"tree_path"`
	Path          string `json:"path"`
	Level         *int   `json:"level"`
	SortOrder     *int   `json:"sort_order"`
	Status        *int   `json:"status"` // 1 = 启用, 0 = 禁用
	QuotaMaxUsers *int   `json:"quota_max_users"`
	QuotaMaxDepts *int   `json:"quota_max_depts"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
	IsRoot        bool   `json:"is_root"`
	IsActive      bool   `json:"is_active"`
	StatusEnum    string `json:"status_enum"` // active | disabled
}

// OrganizationTreeNode 是 GET /admv1/organizations/tree 的树节点（PageResult
// 信封 data；children 递归）。
type OrganizationTreeNode struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	Code        string                  `json:"code"`
	Type        string                  `json:"type"`
	Level       *int                    `json:"level"`
	ParentID    string                  `json:"parent_id"`
	SortOrder   *int                    `json:"sort_order"`
	Status      *int                    `json:"status"`
	Children    []*OrganizationTreeNode `json:"children"`
	HasChildren bool                    `json:"has_children"`
	LeaderID    string                  `json:"leader_id"`
}

// CreateOrganization POST /admv1/organizations（部门补建）。
func (n *OrganizationsClient) Create(ctx context.Context, req *CreateOrganizationRequest) (*OrganizationResponse, error) {
	var resp OrganizationResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/organizations", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateOrganization PUT /admv1/organizations/{id}（路径 id 为组织 uuid）。
func (n *OrganizationsClient) Update(ctx context.Context, id string, req *UpdateOrganizationRequest) (*OrganizationResponse, error) {
	var resp OrganizationResponse
	path := "/admv1/organizations/" + url.PathEscape(id)
	if err := n.c.Do(ctx, http.MethodPut, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// OrganizationTree GET /admv1/organizations/tree（完整组织架构树；PageResult
// 信封，data 为根节点数组）。tenantId 是必填 query（GetTreeQuery 构造绑定）：
// 系统管理员用它选租户，普通租户令牌下服务端忽略其值改用 JWT 租户——但参数
// 缺席即 400 bad_request（live 实证 2026-12-11）。
func (n *OrganizationsClient) Tree(ctx context.Context, tenantID string) (*rest.PageResult[OrganizationTreeNode], error) {
	q := url.Values{"tenantId": []string{tenantID}}
	var resp rest.PageResult[OrganizationTreeNode]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/organizations/tree", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteOrganization DELETE /admv1/organizations/{id}（软删除；tenant:organization:delete）。
func (n *OrganizationsClient) Delete(ctx context.Context, id string) (bool, error) {
	path := "/admv1/organizations/" + url.PathEscape(id)
	var resp bool
	if err := n.c.Do(ctx, http.MethodDelete, path, nil, nil, &resp, true); err != nil {
		return false, err
	}
	return resp, nil
}

// OrganizationMemberResponse describes a member assigned to an organization in the current space.
type OrganizationMemberResponse struct {
	ID            string `json:"id"`
	TenantID      string `json:"tenant_id"`
	SpaceID       string `json:"space_id"`
	Username      string `json:"username"`
	MemberType    string `json:"member_type"`
	Status        *int   `json:"status"`
	IsPrimary     *bool  `json:"is_primary"`
	ExternalID    string `json:"external_id"`
	IdentityID    string `json:"identity_id"`
	PositionName  string `json:"position_name"`
	PositionCode  string `json:"position_code"`
	DisplayName   string `json:"display_name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	AvatarURL     string `json:"avatar_url"`
	ContractStart string `json:"contract_start"`
	ContractEnd   string `json:"contract_end"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

func (n *OrganizationsClient) Get(ctx context.Context, id string) (*OrganizationResponse, error) {
	var response OrganizationResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/organizations/"+url.PathEscape(id), nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

// Ancestors returns the parents of an organization up to the root.
func (n *OrganizationsClient) Ancestors(ctx context.Context, id string) (*rest.PageResult[OrganizationResponse], error) {
	var response rest.PageResult[OrganizationResponse]
	path := "/admv1/organizations/" + url.PathEscape(id) + "/ancestors"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

// Move reparents a subtree. A nil targetParentID moves it to the root.
func (n *OrganizationsClient) Move(ctx context.Context, id string, targetParentID *string) (bool, error) {
	var response bool
	path := "/admv1/organizations/" + url.PathEscape(id) + "/move"
	body := struct {
		OrgID          string  `json:"org_id"`
		TargetParentID *string `json:"target_parent_id"`
	}{OrgID: id, TargetParentID: targetParentID}
	if err := n.c.Do(ctx, http.MethodPost, path, nil, body, &response, true); err != nil {
		return false, err
	}
	return response, nil
}

func (n *OrganizationsClient) Members(ctx context.Context, id string) (*rest.PageResult[OrganizationMemberResponse], error) {
	var response rest.PageResult[OrganizationMemberResponse]
	path := "/admv1/organizations/" + url.PathEscape(id) + "/members"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

func (n *OrganizationsClient) AddMember(ctx context.Context, id, membershipUUID string, primary bool) (bool, error) {
	var added bool
	path := "/admv1/organizations/" + url.PathEscape(id) + "/members/" + url.PathEscape(membershipUUID)
	err := n.c.Do(ctx, http.MethodPost, path, url.Values{"isPrimary": {strconv.FormatBool(primary)}}, nil, &added, true)
	return added, err
}

func (n *OrganizationsClient) RemoveMember(ctx context.Context, id, membershipUUID string) (bool, error) {
	var removed bool
	path := "/admv1/organizations/" + url.PathEscape(id) + "/members/" + url.PathEscape(membershipUUID)
	err := n.c.Do(ctx, http.MethodDelete, path, nil, nil, &removed, true)
	return removed, err
}

// MergeOrganizationRequest 是 POST /admv1/organizations/merge 的请求体（server MergeReq）。
type MergeOrganizationRequest struct {
	// 目标组织 uuid（保留）。
	TargetID string `json:"target_id"`
	// 源组织 uuid（子树改挂目标后被软删）。
	SourceID string `json:"source_id"`
}

// Merge 把源组织子树改挂到目标组织后软删源组织（成员关系不迁移）。
func (n *OrganizationsClient) Merge(ctx context.Context, req *MergeOrganizationRequest) (bool, error) {
	var merged bool
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/organizations/merge", nil, req, &merged, true); err != nil {
		return false, err
	}
	return merged, nil
}

// Split 按名字在与原组织同层级克隆 N 个新组织（不迁成员/角色/子树）。
func (n *OrganizationsClient) Split(ctx context.Context, id string, newNames []string) (*rest.PageResult[OrganizationResponse], error) {
	var response rest.PageResult[OrganizationResponse]
	path := "/admv1/organizations/" + url.PathEscape(id) + "/split"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, newNames, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

// MoveBefore 是同级排序契约钉子：服务端当前未实现，统一 501 not_implemented。
func (n *OrganizationsClient) MoveBefore(ctx context.Context, id, targetID string) (bool, error) {
	var moved bool
	path := "/admv1/organizations/" + url.PathEscape(id) + "/move-before"
	err := n.c.Do(ctx, http.MethodPost, path, url.Values{"targetId": {targetID}}, nil, &moved, true)
	return moved, err
}
