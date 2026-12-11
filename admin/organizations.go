package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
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
func (n *AdminNamespace) CreateOrganization(ctx context.Context, req *CreateOrganizationRequest) (*OrganizationResponse, error) {
	var resp OrganizationResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/organizations", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateOrganization PUT /admv1/organizations/{id}（路径 id 为组织 uuid）。
func (n *AdminNamespace) UpdateOrganization(ctx context.Context, id string, req *UpdateOrganizationRequest) (*OrganizationResponse, error) {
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
func (n *AdminNamespace) OrganizationTree(ctx context.Context, tenantID string) (*rest.PageResult[OrganizationTreeNode], error) {
	q := url.Values{"tenantId": []string{tenantID}}
	var resp rest.PageResult[OrganizationTreeNode]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/organizations/tree", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteOrganization DELETE /admv1/organizations/{id}（软删除；tenant:organization:delete）。
func (n *AdminNamespace) DeleteOrganization(ctx context.Context, id string) (bool, error) {
	path := "/admv1/organizations/" + url.PathEscape(id)
	var resp bool
	if err := n.c.Do(ctx, http.MethodDelete, path, nil, nil, &resp, true); err != nil {
		return false, err
	}
	return resp, nil
}
