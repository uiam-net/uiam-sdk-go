package management

import (
	"context"
	"net/http"
	"net/url"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

type DirectoryScope struct {
	TenantCode string
	SpaceUUID  string
}
type DirectoryClient struct{ c *rest.Client }

func (s DirectoryScope) headers() map[string]string {
	return map[string]string{"X-Tenant-Code": s.TenantCode, "X-Space-Id": s.SpaceUUID}
}

func (d *DirectoryClient) Members(ctx context.Context, scope DirectoryScope, query rest.PageQuery) (*rest.PageResult[DirectoryMemberResponse], error) {
	var resp rest.PageResult[DirectoryMemberResponse]
	if err := d.c.DoWithHeaders(ctx, http.MethodGet, "/v1/directory/members", query.Values(), scope.headers(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d *DirectoryClient) Member(ctx context.Context, scope DirectoryScope, uuid string) (*DirectoryMemberDetailResponse, error) {
	var resp DirectoryMemberDetailResponse
	if err := d.c.DoWithHeaders(ctx, http.MethodGet, "/v1/directory/members/"+url.PathEscape(uuid), nil, scope.headers(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d *DirectoryClient) Organizations(ctx context.Context, scope DirectoryScope, query rest.PageQuery) (*rest.PageResult[DirectoryOrganizationResponse], error) {
	var resp rest.PageResult[DirectoryOrganizationResponse]
	if err := d.c.DoWithHeaders(ctx, http.MethodGet, "/v1/directory/organizations", query.Values(), scope.headers(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d *DirectoryClient) Organization(ctx context.Context, scope DirectoryScope, uuid string) (*DirectoryOrganizationResponse, error) {
	var resp DirectoryOrganizationResponse
	if err := d.c.DoWithHeaders(ctx, http.MethodGet, "/v1/directory/organizations/"+url.PathEscape(uuid), nil, scope.headers(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d *DirectoryClient) Positions(ctx context.Context, scope DirectoryScope, query rest.PageQuery) (*rest.PageResult[DirectoryPositionResponse], error) {
	var resp rest.PageResult[DirectoryPositionResponse]
	if err := d.c.DoWithHeaders(ctx, http.MethodGet, "/v1/directory/positions", query.Values(), scope.headers(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
