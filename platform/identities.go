package platform

import (
	"context"
	"net/http"
	"net/url"

	"github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// CreateIdentityRequest creates a natural-person identity in the current tenant.
type CreateIdentityRequest struct {
	Name         string `json:"name"`
	DisplayName  string `json:"display_name,omitempty"`
	PrimaryEmail string `json:"primary_email,omitempty"`
	PrimaryPhone string `json:"primary_phone,omitempty"`
	AvatarURL    string `json:"avatar_url,omitempty"`
	Source       string `json:"source,omitempty"`
	ExternalID   string `json:"external_id,omitempty"`
}

// UpdateIdentityRequest changes the supplied identity fields. Empty contact values clear them.
type UpdateIdentityRequest struct {
	Name         *string `json:"name,omitempty"`
	DisplayName  *string `json:"display_name,omitempty"`
	PrimaryEmail *string `json:"primary_email,omitempty"`
	PrimaryPhone *string `json:"primary_phone,omitempty"`
}

// IdentityResponse describes the identity record behind an account.
type IdentityResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	DisplayName  string `json:"display_name"`
	PrimaryEmail string `json:"primary_email"`
	PrimaryPhone string `json:"primary_phone"`
	AvatarURL    string `json:"avatar_url"`
	Status       *int   `json:"status"`
	Source       string `json:"source"`
	ExternalID   string `json:"external_id"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// IdentitiesClient manages natural-person identities and reads their accounts.
type IdentitiesClient struct{ c *rest.Client }

func (n *IdentitiesClient) Create(ctx context.Context, request *CreateIdentityRequest) (*IdentityResponse, error) {
	return n.request(ctx, http.MethodPost, "/sysv1/identities", request)
}

func (n *IdentitiesClient) Get(ctx context.Context, id string) (*IdentityResponse, error) {
	return n.request(ctx, http.MethodGet, "/sysv1/identities/"+url.PathEscape(id), nil)
}

func (n *IdentitiesClient) Update(ctx context.Context, id string, request *UpdateIdentityRequest) (*IdentityResponse, error) {
	return n.request(ctx, http.MethodPut, "/sysv1/identities/"+url.PathEscape(id), request)
}

func (n *IdentitiesClient) Disable(ctx context.Context, id string) (*IdentityResponse, error) {
	return n.request(ctx, http.MethodDelete, "/sysv1/identities/"+url.PathEscape(id), nil)
}

func (n *IdentitiesClient) Memberships(ctx context.Context, id string) (*rest.PageResult[management.OrganizationMemberResponse], error) {
	var response rest.PageResult[management.OrganizationMemberResponse]
	path := "/sysv1/identities/" + url.PathEscape(id) + "/memberships"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

func (n *IdentitiesClient) request(ctx context.Context, method, path string, body any) (*IdentityResponse, error) {
	var response IdentityResponse
	if err := n.c.Do(ctx, method, path, nil, body, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}
