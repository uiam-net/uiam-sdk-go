package management

import (
	"context"
	"net/http"
	"net/url"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

// CreateInvitationRequest creates an invitation for the given space or the current space.
type CreateInvitationRequest struct {
	SpaceID    string `json:"space_id,omitempty"`
	MemberType string `json:"member_type,omitempty"`
	Email      string `json:"email,omitempty"`
	MaxUses    *int   `json:"max_uses,omitempty"`
	ExpiresAt  string `json:"expires_at,omitempty"`
}

// InvitationResponse describes a space invitation and its usage.
type InvitationResponse struct {
	ID         string `json:"id"`
	SpaceID    string `json:"space_id"`
	TenantID   string `json:"tenant_id"`
	Code       string `json:"code"`
	MemberType string `json:"member_type"`
	Email      string `json:"email"`
	MaxUses    int    `json:"max_uses"`
	UsedCount  int    `json:"used_count"`
	Status     int    `json:"status"`
	ExpiresAt  string `json:"expires_at"`
	CreatedBy  string `json:"created_by"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// InvitationsClient manages invitations scoped to a space.
type InvitationsClient struct{ c *rest.Client }

func (n *InvitationsClient) Create(ctx context.Context, request *CreateInvitationRequest) (*InvitationResponse, error) {
	var response InvitationResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/invitations", nil, request, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

func (n *InvitationsClient) List(ctx context.Context, spaceID string) (*rest.PageResult[InvitationResponse], error) {
	var query url.Values
	if spaceID != "" {
		query = url.Values{"space_id": {spaceID}}
	}
	var response rest.PageResult[InvitationResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/invitations", query, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

func (n *InvitationsClient) Disable(ctx context.Context, id string) (*InvitationResponse, error) {
	var response InvitationResponse
	path := "/admv1/invitations/" + url.PathEscape(id)
	if err := n.c.Do(ctx, http.MethodDelete, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}
