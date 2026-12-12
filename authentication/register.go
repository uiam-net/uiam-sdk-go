package authentication

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// RegisterRequest 是 POST /v1/register 的请求体。
type RegisterRequest struct {
	TenantCode      string         `json:"tenant_code,omitempty"`
	Username        string         `json:"username"`
	Password        string         `json:"password"`
	ConfirmPassword string         `json:"confirm_password"`
	Email           string         `json:"email,omitempty"`
	Phone           string         `json:"phone,omitempty"`
	Nickname        string         `json:"nickname,omitempty"`
	Avatar          string         `json:"avatar,omitempty"`
	Captcha         string         `json:"captcha,omitempty"`
	CaptchaKey      string         `json:"captcha_key,omitempty"`
	CustomFields    map[string]any `json:"custom_fields,omitempty"`
}

// RegisterResponse 是注册结果。
type RegisterResponse struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Message  string `json:"message"`
}

// InvitationRegisterRequest registers a new member for the space in an invitation.
type InvitationRegisterRequest struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Email           string `json:"email,omitempty"`
	Phone           string `json:"phone,omitempty"`
	Nickname        string `json:"nickname,omitempty"`
}

// RegisterClient 自助注册（服务端 /v1/register）。
type RegisterClient struct {
	c *rest.Client
}

// NewRegisterClient 构造自助注册域（Client 装配时调用）。
func NewRegisterClient(c *rest.Client) *RegisterClient { return &RegisterClient{c: c} }

// Register POST /v1/register。
func (n *RegisterClient) Submit(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	var resp RegisterResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/register", nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RegisterByInvite POST /v1/invite/{code}.
func (n *RegisterClient) RegisterByInvite(ctx context.Context, code string, req *InvitationRegisterRequest) (*RegisterResponse, error) {
	var resp RegisterResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/invite/"+url.PathEscape(code), nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}
