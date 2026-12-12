package account

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wire"
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// ---- 个人资料与 MFA 自助 DTO（服务端 ProfileController，前缀 /v1/user/profile；
// 对齐 fixtures profile/*.json 与 TS profile.ts / Kotlin ProfileService）----

// ProfileResponse 是 GET/PUT /v1/user/profile 的响应（fixtures ProfileResp.json）。
type ProfileResponse struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	SpaceID     string `json:"space_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	AvatarURL   string `json:"avatar_url"`
	MemberType  string `json:"member_type"`
	Status      int    `json:"status"`
	HasPassword bool   `json:"has_password"`
	MfaEnabled  bool   `json:"mfa_enabled"`
	CreatedAt   string `json:"created_at"`
}

// ProfileUpdateRequest 是 PUT /v1/user/profile 的请求体（仅展示类字段可改）。
type ProfileUpdateRequest struct {
	DisplayName string `json:"display_name,omitempty"`
	AvatarURL   string `json:"avatar_url,omitempty"`
}

// PasswordChangeRequest 是 PUT /v1/user/profile/password 的请求体。
// 服务端 PasswordChangeReq 仅 old_password/new_password 两字段
// （TS SDK 多出的 confirm_password 服务端不收，Go 侧从 Kotlin/服务端形状）。
type PasswordChangeRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// MfaStatusResponse 是 GET /v1/user/profile/mfa 的响应（服务端字面 Map，键 mfa_enabled）。
type MfaStatusResponse struct {
	MfaEnabled bool `json:"mfa_enabled"`
}

// MfaFactorResponse 是已启用且已验证的 MFA 因子（fixtures MfaFactorResp.json；
// GET /v1/user/profile/mfa/factors 条目）。
type MfaFactorResponse struct {
	CredentialID string `json:"credential_id"`
	// Type 是因子类型：TOTP / SMS / EMAIL。
	Type       string `json:"type"`
	CreatedAt  string `json:"created_at"`
	LastUsedAt string `json:"last_used_at"`
}

// TotpSetupResponse 是 POST /v1/user/profile/mfa/totp/setup 的响应
// （fixtures TotpSetupResp.json；secret 仅此一次下发）。
type TotpSetupResponse struct {
	CredentialID string `json:"credential_id"`
	Secret       string `json:"secret"`
	QRCodeURL    string `json:"qr_code_url"`
	Issuer       string `json:"issuer"`
	Account      string `json:"account"`
}

// MfaTotpActivateRequest 是 POST .../mfa/totp/activate 的请求体。
type MfaTotpActivateRequest struct {
	CredentialID string `json:"credential_id"`
	Code         string `json:"code"`
}

// MfaSmsSendRequest 是 POST .../mfa/sms/send 的请求体。
type MfaSmsSendRequest struct {
	Phone string `json:"phone"`
}

// MfaSmsActivateRequest 是 POST .../mfa/sms/activate 的请求体。
type MfaSmsActivateRequest struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

// ActivationResponse 是 totp/sms activate 的响应（服务端字面 Map，键 activated）。
type ActivationResponse struct {
	Activated bool `json:"activated"`
}

// SmsSendResponse 是 sms/send 的响应（服务端 Map 字面键为 camelCase，映射恒等）。
type SmsSendResponse struct {
	Success      bool   `json:"success"`
	ExpiresIn    int64  `json:"expiresIn"`
	ErrorMessage string `json:"errorMessage"`
}

// BackupCodesResponse 是 POST .../mfa/backup-codes/generate 的响应；
// codes 明文仅本次返回（库中只存哈希）。
type BackupCodesResponse struct {
	Codes     []string `json:"codes"`
	Remaining int      `json:"remaining"`
}

// BackupCodeCountResponse 是 GET .../mfa/backup-codes/count 的响应（字面 Map，键 remaining）。
type BackupCodeCountResponse struct {
	Remaining int `json:"remaining"`
}

// FactorRemoveResponse 是 DELETE .../mfa/{factorId} 的响应（字面 Map，键 removed）。
type FactorRemoveResponse struct {
	Removed bool `json:"removed"`
}

// ProfileClient 个人资料与 MFA 自助（服务端 ProfileController，前缀
// /v1/user/profile，需 JWT）。子路径清单对齐 TS profile.ts 的 BASE 拼接。
type ProfileClient struct {
	c *rest.Client
}

// NewProfileClient 构造个人资料域（集成员接入 Client 时调用）。
func NewProfileClient(c *rest.Client) *ProfileClient { return &ProfileClient{c: c} }

// Get GET /v1/user/profile（当前用户资料）。
func (n *ProfileClient) Get(ctx context.Context) (*ProfileResponse, error) {
	var resp ProfileResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/profile", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Update PUT /v1/user/profile（更新展示类字段；返回更新后的完整资料）。
func (n *ProfileClient) Update(ctx context.Context, req *ProfileUpdateRequest) (*ProfileResponse, error) {
	var resp ProfileResponse
	if err := n.c.Do(ctx, http.MethodPut, "/v1/user/profile", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ChangePassword PUT /v1/user/profile/password（旧密码校验通过后改密；
// 服务端成功后吊销全部令牌）。
func (n *ProfileClient) ChangePassword(ctx context.Context, req *PasswordChangeRequest) error {
	return n.c.Do(ctx, http.MethodPut, "/v1/user/profile/password", nil, req, nil, true)
}

// MfaStatus GET /v1/user/profile/mfa（是否启用 MFA）。
func (n *ProfileClient) MfaStatus(ctx context.Context) (*MfaStatusResponse, error) {
	var resp MfaStatusResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/profile/mfa", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MfaFactors GET /v1/user/profile/mfa/factors（已启用且已验证的因子清单，裸数组）。
func (n *ProfileClient) MfaFactors(ctx context.Context) ([]*MfaFactorResponse, error) {
	var resp wire.ListData[*MfaFactorResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/profile/mfa/factors", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// TotpSetup POST /v1/user/profile/mfa/totp/setup（生成 secret + otpauth URL，
// 返回待激活的 credential_id）。
func (n *ProfileClient) TotpSetup(ctx context.Context) (*TotpSetupResponse, error) {
	var resp TotpSetupResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/profile/mfa/totp/setup", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// TotpActivate POST /v1/user/profile/mfa/totp/activate（验证器 6 位 code 完成绑定）。
func (n *ProfileClient) TotpActivate(ctx context.Context, req *MfaTotpActivateRequest) (*ActivationResponse, error) {
	var resp ActivationResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/profile/mfa/totp/activate", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SmsSend POST /v1/user/profile/mfa/sms/send（向指定手机号发送验证码）。
func (n *ProfileClient) SmsSend(ctx context.Context, req *MfaSmsSendRequest) (*SmsSendResponse, error) {
	var resp SmsSendResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/profile/mfa/sms/send", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SmsActivate POST /v1/user/profile/mfa/sms/activate（用收到的验证码绑定 SMS 因子）。
func (n *ProfileClient) SmsActivate(ctx context.Context, req *MfaSmsActivateRequest) (*ActivationResponse, error) {
	var resp ActivationResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/profile/mfa/sms/activate", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GenerateBackupCodes POST /v1/user/profile/mfa/backup-codes/generate
// （全量替换备份码；明文仅本次返回）。
func (n *ProfileClient) GenerateBackupCodes(ctx context.Context) (*BackupCodesResponse, error) {
	var resp BackupCodesResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/user/profile/mfa/backup-codes/generate", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BackupCodeCount GET /v1/user/profile/mfa/backup-codes/count（剩余未用备份码数）。
func (n *ProfileClient) BackupCodeCount(ctx context.Context) (*BackupCodeCountResponse, error) {
	var resp BackupCodeCountResponse
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/profile/mfa/backup-codes/count", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DisableFactor DELETE /v1/user/profile/mfa/{factorId}（软删除指定 MFA 因子；
// 子路径对齐 TS profile.ts 的 `${BASE}/mfa/${factorId}`）。
func (n *ProfileClient) DisableFactor(ctx context.Context, factorID string) (*FactorRemoveResponse, error) {
	resp := FactorRemoveResponse{Removed: true}
	path := "/v1/user/profile/mfa/" + url.PathEscape(factorID)
	if err := n.c.Do(ctx, http.MethodDelete, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
