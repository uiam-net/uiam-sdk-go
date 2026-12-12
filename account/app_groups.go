package account

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wire"
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
)

// UserAppGroupResponse 是用户可见应用分组（fixtures UserAppGroupResp.json；
// 服务端显式 @JsonProperty 锁 appCount camelCase，SNAKE_CASE 会派生 app_count）。
type UserAppGroupResponse struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
	Code string `json:"code"`
	// AppCount 是当前用户在该分组下可见的应用数。
	AppCount int `json:"appCount"`
}

// AppGroupsClient 用户门户应用分组（服务端 UserAppGroupController，
// 前缀 /v1/user/app-groups，需 JWT）。
type AppGroupsClient struct {
	c *rest.Client
}

// NewAppGroupsClient 构造应用分组域（集成员接入 Client 时调用）。
func NewAppGroupsClient(c *rest.Client) *AppGroupsClient { return &AppGroupsClient{c: c} }

// List GET /v1/user/app-groups（当前用户可见的应用分组及每组可见应用数，裸数组）。
func (n *AppGroupsClient) List(ctx context.Context) ([]*UserAppGroupResponse, error) {
	var resp wire.ListData[*UserAppGroupResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/app-groups", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}
