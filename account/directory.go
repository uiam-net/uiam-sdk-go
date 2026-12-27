package account

import (
	"context"
	"net/http"

	"github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/rest"
)

type SelfDirectoryClient struct{ c *rest.Client }

func (d *SelfDirectoryClient) Me(ctx context.Context) (*management.DirectorySelfResponse, error) {
	var resp management.DirectorySelfResponse
	if err := d.c.Do(ctx, http.MethodGet, "/v1/directory/me", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
func NewSelfDirectoryClient(c *rest.Client) *SelfDirectoryClient { return &SelfDirectoryClient{c} }
