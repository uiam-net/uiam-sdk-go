package authentication

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
)

// PasswordResetRequest 是 POST /v1/user/password/reset/request 的请求体。
type PasswordResetRequest struct {
	TenantCode string `json:"tenant_code,omitempty"`
	Account    string `json:"account"`
	Captcha    string `json:"captcha,omitempty"`
	CaptchaKey string `json:"captcha_key,omitempty"`
}

// PasswordResetConfirmRequest 是 POST /v1/user/password/reset/confirm 的请求体。
type PasswordResetConfirmRequest struct {
	TenantCode       string `json:"tenant_code,omitempty"`
	Account          string `json:"account"`
	VerificationCode string `json:"verification_code"`
	NewPassword      string `json:"new_password"`
	ConfirmPassword  string `json:"confirm_password"`
}

// PasswordResetResponse 是重置流程的结果。
type PasswordResetResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

// PasswordResetClient 找回密码（服务端 /v1/user/password/reset/**）。
type PasswordResetClient struct {
	c *rest.Client
}

// NewPasswordResetClient 构造找回密码域（Client 装配时调用）。
func NewPasswordResetClient(c *rest.Client) *PasswordResetClient {
	return &PasswordResetClient{c: c}
}

// Request POST /v1/user/password/reset/request（发送验证码到账号渠道）。
func (n *PasswordResetClient) Request(ctx context.Context, req *PasswordResetRequest) (*PasswordResetResponse, error) {
	var resp PasswordResetResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/password/reset/request", nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Confirm POST /v1/user/password/reset/confirm（验证码 + 新密码落定）。
func (n *PasswordResetClient) Confirm(ctx context.Context, req *PasswordResetConfirmRequest) (*PasswordResetResponse, error) {
	var resp PasswordResetResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/password/reset/confirm", nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// OneTimePasswordChangeRequest 是 POST /v1/user/password/one-time/change 的请求体
// （匿名可调；server OneTimePasswordChangeReq）。
type OneTimePasswordChangeRequest struct {
	TenantCode      string `json:"tenant_code,omitempty"`
	Identifier      string `json:"identifier"`
	OneTimePassword string `json:"one_time_password"`
	NewPassword     string `json:"new_password"`
}

// ChangeWithOneTimePassword POST /v1/user/password/one-time/change（HR 一次性密码改密，204）。
func (n *PasswordResetClient) ChangeWithOneTimePassword(ctx context.Context, req *OneTimePasswordChangeRequest) error {
	return n.c.Do(ctx, http.MethodPost, "/v1/user/password/one-time/change", nil, req, nil, false)
}
