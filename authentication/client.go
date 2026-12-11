package authentication

import (
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// Client 认证面客户端：核心登录流程平铺（Login/VerifyMFA/SelectTenant/
// Refresh/Logout/LogoutAll/Me…内嵌自 AuthClient），侧认证流程挂业务子客户端
// （Register/PasswordReset/Captcha/QrLogin/MagicLink/Passkey/Connectors/
// Authorize/Flow/Discovery/OIDC）。对齐 Authing 范式：受众顶层客户端 +
// 业务子客户端。
type AuthenticationClient struct {
	*AuthClient

	OIDC          *OIDCClient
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

// NewClient 构造认证面客户端（由组合根挂载）。
func NewAuthenticationClient(c *rest.Client) *AuthenticationClient {
	return &AuthenticationClient{
		AuthClient:    NewAuthClient(c),
		OIDC:          NewOIDCClient(c),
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
