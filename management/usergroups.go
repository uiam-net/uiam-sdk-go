package management

import (
	"context"
	"net/http"
	"net/url"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

// CreateUserGroupRequest 是 POST /v1/user-groups 的请求体（server CreateUserGroupReq，snake_case wire）。
type CreateUserGroupRequest struct {
	TenantID    string `json:"tenant_id,omitempty"`
	SpaceID     string `json:"space_id,omitempty"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// system | custom（默认 custom）。
	Type   string `json:"type,omitempty"`
	Status *int   `json:"status,omitempty"`
}

// UserGroupResponse 是用户组 create/get 响应（server UserGroupResp）。
type UserGroupResponse struct {
	ID          string  `json:"id"`
	TenantID    string  `json:"tenant_id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Type        string  `json:"type"`
	MemberCount int     `json:"member_count"`
	RoleCount   int     `json:"role_count"`
	CreatedAt   *string `json:"created_at"`
}

// UserGroupMemberResponse 是 GET /v1/user-groups/{id}/members 条目（server UserGroupMemberResp）。
type UserGroupMemberResponse struct {
	ID              string  `json:"id"`
	UserGroupID     string  `json:"user_group_id"`
	UserID          string  `json:"user_id"`
	UserName        string  `json:"user_name"`
	UserDisplayName string  `json:"user_display_name"`
	IsLeader        *bool   `json:"is_leader"`
	JoinedAt        *string `json:"joined_at"`
}

// GroupRoleItemResponse 是 GET /admv1/user-groups/{id}/roles 条目（server GroupRoleItemResp；空间级角色才有 space_id）。
type GroupRoleItemResponse struct {
	RoleID  string `json:"role_id"`
	SpaceID string `json:"space_id"`
}

type groupMembersRequest struct {
	UserIDs  []string `json:"user_ids"`
	IsLeader bool     `json:"is_leader,omitempty"`
}

type groupRolesRequest struct {
	RoleIDs []string `json:"role_ids"`
	SpaceID string   `json:"space_id,omitempty"`
}

// UserGroupsClient 用户组子客户端：读面（Create/Get/Members）走租户面
// /v1/user-groups，成员与角色写面走租户管理面 /admv1/user-groups（守卫码
// tenant:user_group:update|delete）。
type UserGroupsClient struct{ c *rest.Client }

// NewUserGroupsClient 构造用户组域（Client 装配时调用）。
func NewUserGroupsClient(c *rest.Client) *UserGroupsClient { return &UserGroupsClient{c: c} }

// CreateUserGroup POST /v1/user-groups。
func (n *UserGroupsClient) Create(ctx context.Context, req *CreateUserGroupRequest) (*UserGroupResponse, error) {
	var response UserGroupResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user-groups", nil, req, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

// GetUserGroup GET /v1/user-groups/{id}。
func (n *UserGroupsClient) Get(ctx context.Context, id string) (*UserGroupResponse, error) {
	var response UserGroupResponse
	path := "/v1/user-groups/" + url.PathEscape(id)
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

// ListGroupMembers GET /v1/user-groups/{id}/members。
func (n *UserGroupsClient) ListMembers(ctx context.Context, id string) (*rest.PageResult[UserGroupMemberResponse], error) {
	var response rest.PageResult[UserGroupMemberResponse]
	path := "/v1/user-groups/" + url.PathEscape(id) + "/members"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

// AddUsers POST /admv1/user-groups/{id}/users（守卫码 tenant:user_group:update）。
func (n *UserGroupsClient) AddUsers(ctx context.Context, id string, userIds []string, isLeader bool) error {
	path := "/admv1/user-groups/" + url.PathEscape(id) + "/users"
	return n.c.Do(ctx, http.MethodPost, path, nil, &groupMembersRequest{UserIDs: userIds, IsLeader: isLeader}, nil, true)
}

// RemoveUsers DELETE /admv1/user-groups/{id}/users（守卫码 tenant:user_group:delete）。
func (n *UserGroupsClient) RemoveUsers(ctx context.Context, id string, userIds []string) error {
	path := "/admv1/user-groups/" + url.PathEscape(id) + "/users"
	return n.c.Do(ctx, http.MethodDelete, path, nil, &groupMembersRequest{UserIDs: userIds}, nil, true)
}

// AssignRoles POST /admv1/user-groups/{id}/roles（spaceID 传空间级角色上下文）。
func (n *UserGroupsClient) AssignRoles(ctx context.Context, id string, roleIds []string, spaceID string) error {
	path := "/admv1/user-groups/" + url.PathEscape(id) + "/roles"
	return n.c.Do(ctx, http.MethodPost, path, nil, &groupRolesRequest{RoleIDs: roleIds, SpaceID: spaceID}, nil, true)
}

// ListRoles GET /admv1/user-groups/{id}/roles。
func (n *UserGroupsClient) ListRoles(ctx context.Context, id string) (*rest.PageResult[GroupRoleItemResponse], error) {
	var response rest.PageResult[GroupRoleItemResponse]
	path := "/admv1/user-groups/" + url.PathEscape(id) + "/roles"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

// RemoveRoles DELETE /admv1/user-groups/{id}/roles。
func (n *UserGroupsClient) RemoveRoles(ctx context.Context, id string, roleIds []string, spaceID string) error {
	path := "/admv1/user-groups/" + url.PathEscape(id) + "/roles"
	return n.c.Do(ctx, http.MethodDelete, path, nil, &groupRolesRequest{RoleIDs: roleIds, SpaceID: spaceID}, nil, true)
}

// DeleteUserGroup DELETE /admv1/user-groups/{id}（守卫码 tenant:user_group:delete）。
func (n *UserGroupsClient) Delete(ctx context.Context, id string) error {
	path := "/admv1/user-groups/" + url.PathEscape(id)
	return n.c.Do(ctx, http.MethodDelete, path, nil, nil, nil, true)
}
