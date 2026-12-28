package authentication

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
)

// UserAuthenticationClient 用户自助认证门面（UserClient.Authentication）：
// 只暴露用户本人认证能力——核心认证方法按白名单转发（Flow/
// AvailableTenants/Refresh/Me/SwitchTenant/
// Logout/ConsumeBridgeToken），新增 LogoutAll(ctx) 委托 LogoutAll(ctx, "")
// 缺省目标为本人；侧认证流程保留十个子客户端。
//
// 不暴露的能力走管理入口或完整组合根：程序换机器令牌（OIDC.ClientCredentials）、
// 管理员指定目标用户全端登出（LogoutAll(ctx, userID)）。AuthClient 以私有
// 字段持有并转发——不内嵌，避免带出管理能力方法集。
type UserAuthenticationClient struct {
	auth *AuthClient

	// 侧认证流程子客户端（命名与 AuthenticationClient 一致）。
	Discovery     *DiscoveryClient
	Register      *RegisterClient
	PasswordReset *PasswordResetClient
	Captcha       *CaptchaClient
	QrLogin       *QrLoginClient
	MagicLink     *MagicLinkClient
	Passkey       *PasskeyClient
	Connectors    *ConnectorsClient
	Authorize     *AuthorizeClient
	Flow          *FlowClient
}

// NewUserAuthenticationClient 构造用户自助认证门面（与业务子客户端共享
// 同一 rest 管线，令牌写入同一实例存储）。
func NewUserAuthenticationClient(c *rest.Client) *UserAuthenticationClient {
	return &UserAuthenticationClient{
		auth:          NewAuthClient(c),
		Discovery:     NewDiscoveryClient(c),
		Register:      NewRegisterClient(c),
		PasswordReset: NewPasswordResetClient(c),
		Captcha:       NewCaptchaClient(c),
		QrLogin:       NewQrLoginClient(c),
		MagicLink:     NewMagicLinkClient(c),
		Passkey:       NewPasskeyClient(c),
		Connectors:    NewConnectorsClient(c),
		Authorize:     NewAuthorizeClient(c),
		Flow:          NewFlowClient(c),
	}
}

// AvailableTenants GET /v1/auth/available-tenants?identifier=（跨租户账号的候选租户）。
func (c *UserAuthenticationClient) AvailableTenants(ctx context.Context, identifier string) (*AvailableTenantsResponse, error) {
	return c.auth.AvailableTenants(ctx, identifier)
}

// Refresh POST /v1/refresh。refreshToken 为空时取本实例 TokenStorage 存量。
func (c *UserAuthenticationClient) Refresh(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	return c.auth.Refresh(ctx, refreshToken)
}

// Me GET /v1/auth/me（当前登录用户）。
func (c *UserAuthenticationClient) Me(ctx context.Context) (*CurrentUserResponse, error) {
	return c.auth.Me(ctx)
}

// SwitchTenant POST /v1/token/switch-tenant（重签目标租户令牌并写回存储）。
func (c *UserAuthenticationClient) SwitchTenant(ctx context.Context, targetTenantCode string) (*LoginResponse, error) {
	return c.auth.SwitchTenant(ctx, targetTenantCode)
}

// Logout POST /v1/logout（吊销当前令牌；成功后清空本地令牌）。
func (c *UserAuthenticationClient) Logout(ctx context.Context) error {
	return c.auth.Logout(ctx)
}

// LogoutAll POST /v1/logout/all（全端登出，缺省目标 = 本人：委托
// LogoutAll(ctx, "")。指定目标用户的管理能力走管理入口或完整组合根）。
func (c *UserAuthenticationClient) LogoutAll(ctx context.Context) error {
	return c.auth.LogoutAll(ctx, "")
}

// ConsumeBridgeToken POST /v1/authn/bridge/consume（社交登录回跳后用一次性
// 桥接令牌换令牌）。
func (c *UserAuthenticationClient) ConsumeBridgeToken(ctx context.Context, bridgeToken string) (*AuthTokenResponse, error) {
	return c.auth.ConsumeBridgeToken(ctx, bridgeToken)
}
