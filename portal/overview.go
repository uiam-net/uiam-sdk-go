package portal

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
)

// ---- 用户门户概览 DTO（fixtures userportal/*.json）----

// PermissionResponse 是权限树节点（fixtures PermissionResp.json；children 可为 null）。
type PermissionResponse struct {
	ID            string                `json:"id"`
	TenantID      string                `json:"tenant_id"`
	SpaceID       string                `json:"space_id"`
	Code          string                `json:"code"`
	Name          string                `json:"name"`
	Type          string                `json:"type"`
	Category      string                `json:"category"`
	ParentID      string                `json:"parent_id"`
	Path          string                `json:"path"`
	Method        string                `json:"method"`
	Description   string                `json:"description"`
	SortOrder     int                   `json:"sort_order"`
	Status        int                   `json:"status"`
	IsSystem      bool                  `json:"is_system"`
	ChildrenCount int                   `json:"children_count"`
	Children      []*PermissionResponse `json:"children"`
	CreatedAt     string                `json:"created_at"`
}

// MenuResponse 是门户菜单项（fixtures UserResourcesResp.menus）。
type MenuResponse struct {
	ID       string `json:"id"`
	Type     int    `json:"type"`
	Label    string `json:"label"`
	LabelEn  string `json:"label_en"`
	Icon     string `json:"icon"`
	Router   string `json:"router"`
	State    int    `json:"state"`
	Order    int    `json:"order"`
	ParentID string `json:"parent_id"`
	Rule     string `json:"rule"`
}

// UserOverviewResponse 是 GET /v1/user/overview 的响应（fixtures UserOverviewResp.json）。
type UserOverviewResponse struct {
	AppCount int `json:"app_count"`
	Security struct {
		PasswordSet        bool `json:"password_set"`
		MfaEnabled         bool `json:"mfa_enabled"`
		ActiveSessionCount int  `json:"active_session_count"`
	} `json:"security"`
}

// UserResourcesResponse 是 GET /v1/user/resources 的响应（权限 + 菜单）。
type UserResourcesResponse struct {
	Permissions []*PermissionResponse `json:"permissions"`
	Menus       []*MenuResponse       `json:"menus"`
}

// OverviewNamespace 用户门户概览（服务端 /v1/user/**，需 JWT）。
type OverviewNamespace struct {
	c *rest.Client
}

// NewOverviewNamespace 构造概览/权限域（Client 装配时调用）。
func NewOverviewNamespace(c *rest.Client) *OverviewNamespace { return &OverviewNamespace{c: c} }

// Overview GET /v1/user/overview。
func (n *OverviewNamespace) Overview(ctx context.Context) (*UserOverviewResponse, error) {
	var resp UserOverviewResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/overview", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Resources GET /v1/user/resources（permissions + menus）。
func (n *OverviewNamespace) Resources(ctx context.Context) (*UserResourcesResponse, error) {
	var resp UserResourcesResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/resources", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Permissions GET /v1/user/permissions —— 当前登录用户的权限列表。
// wire 是 PageResult 信封 {data, pagination}（服务端 toPageAll；2026-12-11
// live 实证修正：此前误声明为裸数组）。
func (n *OverviewNamespace) Permissions(ctx context.Context) ([]*PermissionResponse, error) {
	var resp rest.PageResult[*PermissionResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/permissions", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp.Data, nil
}
