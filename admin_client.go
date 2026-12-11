package uiam

import (
	"github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/platform"
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// AdminClient 是管理入口：租户管理与平台运维，获授权的程序化接入同入口。
// 两类管理域在调用点显式区分——Tenant（/admv1 租户内管理）与 Platform
// （/sysv1 平台运维）；Authentication 沿用完整认证面（管理员会话登录，
// OIDC.ClientCredentials 换机器令牌——换取结果由调用方显式装入本实例
// 令牌存储，见 Tokens）。
//
// 用法：admin.Tenant.Users.BatchImport(...)、admin.Platform.Provision.CreateTenant(...)。
//
// 不同身份（不同租户/平台凭证）用不同实例构造，即使同为 AdminClient；
// 请求管线私有持有，令牌经 Tokens() 读写，默认存储按实例隔离。
type AdminClient struct {
	// Authentication 完整认证面（含 OIDC 机器令牌与指定目标登出等管理能力）。
	Authentication *authentication.AuthenticationClient

	// Tenant 租户管理面（/admv1：组织/用户/空间/角色/权限/授权/应用/…）。
	Tenant *management.ManagementClient

	// Platform 平台运维面（/sysv1：系统引导与租户开通）。
	Platform *platform.PlatformClient

	rc *rest.Client
}

// NewAdminClient 构造管理客户端。
func NewAdminClient(cfg Config) (*AdminClient, error) {
	rc, err := newRootClient(cfg)
	if err != nil {
		return nil, err
	}
	return &AdminClient{
		Authentication: authentication.NewAuthenticationClient(rc),
		Tenant:         management.NewManagementClient(rc),
		Platform:       platform.NewPlatformClient(rc),
		rc:             rc,
	}, nil
}

// Tokens 暴露本实例令牌保管器（管理员会话登录自动写入；机器令牌由调用方
// 显式装入；亦可外部注入/读取）。
func (c *AdminClient) Tokens() rest.TokenStorage { return c.rc.Tokens() }
