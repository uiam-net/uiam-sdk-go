// Package uiam 是 UIAM 的官方 Go 客户端 SDK，与 uiam-sdk-kotlin /
// uiam-sdk-typescript 平级：同一套消费端 wire 契约（snake_case），同一套
// 防漂移纪律（testdata/wire 形状钉死测试，fixtures 唯一事实源在
// uiam-server 的 contract/wire 目录）。仅依赖标准库。
//
// 目录即分层（v0.6.0 起按服务端 API 能力面分包）：
//   - rest/    RESTful 基础：统一请求管线 Client.Do、标准错误模型
//     APIError/TransportError、分页信封 PageResult、列表查询标准参数
//     PageQuery、RSQL Filter DSL；
//   - authn/   /v1 认证域：登录/刷新/登出、机器令牌（OIDC client_credentials）、
//     本地 JWKS 验签、验证码、扫码/魔法链接/Passkey/社交连接器、公共注册、
//     密码重置、授权与同意、认证流程编排；
//   - portal/  /v1/user 用户门户：概览、会话管理、资料与 MFA、租户/空间
//     上下文切换、应用门户、个人 API Key、登录历史；
//   - admin/   /admv1 管理面：目录同步（组织/用户/空间/角色/权限）、应用与
//     模板、多模型权限（RBAC/ABAC/ACL）、风险画像、AI 治理洞察、访问申请、
//     身份源与桥接、webhook、UTIS 工具提供方、RFC 7591 注册令牌；
//   - system/  /sysv1 平台面：系统初始化与状态、租户开通（provision）；
//   - agent/   Agent-first 面：统一策略决策、托管数字员工 broker、出站授权、
//     RAG 过滤、HITL 审批、Workload Identity、Ephemeral Sub-Agent。
//
// 本包是组合根——Client 内嵌 *rest.Client 并按域挂载 namespace。后续新增
// 能力按同一原则归目录：新 API 面另立域包，RESTful 标准进 rest/。
package uiam

import (
	"fmt"
	"strings"

	"github.com/uiam-net/uiam-sdk-go/admin"
	"github.com/uiam-net/uiam-sdk-go/agent"
	"github.com/uiam-net/uiam-sdk-go/authn"
	"github.com/uiam-net/uiam-sdk-go/portal"
	"github.com/uiam-net/uiam-sdk-go/rest"
	"github.com/uiam-net/uiam-sdk-go/system"
)

// Config 是 SDK 客户端配置（rest.Config 的别名：BaseURL、HTTPClient、
// TokenStorage、DefaultHeader）。
type Config = rest.Config

// Client 是 UIAM SDK 入口：内嵌 *rest.Client（统一请求管线与令牌保管，
// 导出方法被提升可直接调用，如 Do 可作原始调用兜底、Tokens 读写令牌），
// 各能力域以 namespace 形式挂载，与 uiam-sdk-kotlin /
// uiam-sdk-typescript 的服务拆分一致。
type Client struct {
	*rest.Client

	Auth           *authn.AuthNamespace
	Authorize      *authn.AuthorizeNamespace
	Flow           *authn.FlowNamespace
	Sessions       *portal.SessionsNamespace
	Register       *authn.RegisterNamespace
	PasswordReset  *authn.PasswordResetNamespace
	Captcha        *authn.CaptchaNamespace
	QrLogin        *authn.QrLoginNamespace
	MagicLink      *authn.MagicLinkNamespace
	Passkey        *authn.PasskeyNamespace
	Connectors     *authn.ConnectorsNamespace
	Profile        *portal.ProfileNamespace
	Security       *portal.SecurityNamespace
	Applications   *portal.ApplicationsNamespace
	AppGroups      *portal.AppGroupsNamespace
	ApiKeys        *portal.ApiKeysNamespace
	Context        *portal.ContextNamespace
	Discovery      *authn.DiscoveryNamespace
	Overview       *portal.OverviewNamespace
	Admin          *admin.AdminNamespace
	Provision      *system.ProvisionNamespace
	Agent          *agent.AgentNamespace
	IdentitySource *admin.IdentitySourceNamespace
	Bridge         *admin.BridgeNamespace
	System         *system.SystemNamespace
	OIDC           *authn.OIDCNamespace
}

// New 构造客户端并装配全部 namespace。
func New(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, fmt.Errorf("uiam: BaseURL is required")
	}
	rc := rest.New(cfg)
	c := &Client{Client: rc}
	c.Auth = authn.NewAuthNamespace(rc)
	c.Sessions = portal.NewSessionsNamespace(rc)
	c.Register = authn.NewRegisterNamespace(rc)
	c.PasswordReset = authn.NewPasswordResetNamespace(rc)
	c.Authorize = authn.NewAuthorizeNamespace(rc)
	c.Flow = authn.NewFlowNamespace(rc)
	c.Captcha = authn.NewCaptchaNamespace(rc)
	c.QrLogin = authn.NewQrLoginNamespace(rc)
	c.MagicLink = authn.NewMagicLinkNamespace(rc)
	c.Passkey = authn.NewPasskeyNamespace(rc)
	c.Connectors = authn.NewConnectorsNamespace(rc)
	c.Profile = portal.NewProfileNamespace(rc)
	c.Security = portal.NewSecurityNamespace(rc)
	c.Applications = portal.NewApplicationsNamespace(rc)
	c.AppGroups = portal.NewAppGroupsNamespace(rc)
	c.ApiKeys = portal.NewApiKeysNamespace(rc)
	c.Context = portal.NewContextNamespace(rc)
	c.Discovery = authn.NewDiscoveryNamespace(rc)
	c.Overview = portal.NewOverviewNamespace(rc)
	c.Admin = admin.NewAdminNamespace(rc)
	c.Provision = system.NewProvisionNamespace(rc)
	c.Agent = agent.NewAgentNamespace(rc)
	c.IdentitySource = admin.NewIdentitySourceNamespace(rc)
	c.Bridge = admin.NewBridgeNamespace(rc)
	c.System = system.NewSystemNamespace(rc)
	c.OIDC = authn.NewOIDCNamespace(rc)
	return c, nil
}
