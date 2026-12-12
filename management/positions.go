package management

import (
	"context"
	"net/http"
	"net/url"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

// PositionAccountCreateRequest 是 POST /admv1/spaces/{spaceId}/position-accounts 的请求体（server PositionAccountCreateReq）。
type PositionAccountCreateRequest struct {
	Username     string `json:"username"`
	PositionName string `json:"position_name"`
	PositionCode string `json:"position_code,omitempty"`
	DisplayName  string `json:"display_name,omitempty"`
	// 持有人 Identity UUID。
	IdentityID string `json:"identity_id"`
	Password   string `json:"password,omitempty"`
}

// PositionTransferRequest 是 POST .../{membershipId}/transfer 的请求体（server PositionTransferReq）。
type PositionTransferRequest struct {
	ToIdentityID   string `json:"to_identity_id"`
	TransferReason string `json:"transfer_reason,omitempty"`
}

// AccountTransferResponse 是 GET .../{membershipId}/transfer-history 条目（server AccountTransferResp）。
type AccountTransferResponse struct {
	ID               string  `json:"id"`
	MembershipID     string  `json:"membership_id"`
	FromIdentityID   string  `json:"from_identity_id"`
	ToIdentityID     string  `json:"to_identity_id"`
	FromIdentityName string  `json:"from_identity_name"`
	ToIdentityName   string  `json:"to_identity_name"`
	TransferReason   string  `json:"transfer_reason"`
	OperatedBy       string  `json:"operated_by"`
	CreatedAt        *string `json:"created_at"`
}

// PositionsClient 岗位账号子客户端：岗位以"岗位账号 membership"形态挂在
// identity 上，Transfer 把 membership 换绑到另一 identity（守卫码
// tenant:position_account:create|transfer，租户管理面 /admv1）。
type PositionsClient struct{ c *rest.Client }

// NewPositionsClient 构造岗位账号域（Client 装配时调用）。
func NewPositionsClient(c *rest.Client) *PositionsClient { return &PositionsClient{c: c} }

func (n *PositionsClient) base(spaceID string) string {
	return "/admv1/spaces/" + url.PathEscape(spaceID) + "/position-accounts"
}

// CreatePositionAccount POST /admv1/spaces/{spaceId}/position-accounts（建 membership 并绑定 identity）。
func (n *PositionsClient) Create(ctx context.Context, spaceID string, req *PositionAccountCreateRequest) (*OrganizationMemberResponse, error) {
	var response OrganizationMemberResponse
	if err := n.c.Do(ctx, http.MethodPost, n.base(spaceID), nil, req, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}

// TransferPositionAccount POST .../{membershipId}/transfer（岗位持有人换绑）。
func (n *PositionsClient) Transfer(ctx context.Context, spaceID, membershipID string, req *PositionTransferRequest) error {
	path := n.base(spaceID) + "/" + url.PathEscape(membershipID) + "/transfer"
	return n.c.Do(ctx, http.MethodPost, path, nil, req, nil, true)
}

// TransferHistory GET .../{membershipId}/transfer-history。
func (n *PositionsClient) TransferHistory(ctx context.Context, spaceID, membershipID string) (*rest.PageResult[AccountTransferResponse], error) {
	var response rest.PageResult[AccountTransferResponse]
	path := n.base(spaceID) + "/" + url.PathEscape(membershipID) + "/transfer-history"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &response, true); err != nil {
		return nil, err
	}
	return &response, nil
}
