package account

import (
	"context"
	"net/http"
	"net/url"

	"github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// UserAccessRequest asks for a role for the current account.
type UserAccessRequest struct {
	RoleUUID      string `json:"role_uuid"`
	Justification string `json:"justification"`
}

type UserAccessRequestsClient struct{ client *rest.Client }

func NewUserAccessRequestsClient(client *rest.Client) *UserAccessRequestsClient {
	return &UserAccessRequestsClient{client: client}
}

const myAccessRequestsPath = "/v1/user/access-requests"

func (c *UserAccessRequestsClient) Create(ctx context.Context, req *UserAccessRequest) (*management.AccessRequestResponse, error) {
	var resp management.AccessRequestResponse
	if err := c.client.Do(ctx, http.MethodPost, myAccessRequestsPath, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *UserAccessRequestsClient) List(ctx context.Context, page rest.PageQuery) (*rest.PageResult[management.AccessRequestResponse], error) {
	var resp rest.PageResult[management.AccessRequestResponse]
	if err := c.client.Do(ctx, http.MethodGet, myAccessRequestsPath, page.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *UserAccessRequestsClient) Cancel(ctx context.Context, uuid string) (*management.AccessRequestResponse, error) {
	var resp management.AccessRequestResponse
	path := myAccessRequestsPath + "/" + url.PathEscape(uuid) + "/cancel"
	if err := c.client.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
