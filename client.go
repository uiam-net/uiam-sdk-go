// Package uiam 是 UIAM 的官方 Go 客户端 SDK，与 uiam-sdk-kotlin /
// uiam-sdk-typescript 平级：同一套消费端 wire 契约（snake_case），同一套
// 防漂移纪律（testdata/wire 形状钉死测试，fixtures 唯一事实源在
// uiam-server 的 contract/wire 目录）。仅依赖标准库。
//
// 组织方式（对齐 Authing 范式：受众顶层客户端 + 业务子客户端）——两条正交
// 轴各归其位：
//
//	受众轴（面）＝ Client 上的顶层字段：Authentication（认证）/ Account
//	（用户自助）/ Management（管理）/ Platform（平台）/ Agent（机器）；
//	业务轴（资源）＝ 面客户端上的子客户端：Management.Users、
//	Management.Roles、Agent.ToolProviders…；方法挂子客户端。
//
//	client.Management.Users.BatchImport(...)
//	client.Account.Profile.ChangePassword(...)
//	client.Agent.ToolProviders.Create(...)
//
// 本包是组合根——Client 内嵌 *rest.Client（统一请求管线与令牌保管，导出
// 方法被提升可直接调用，如 Do 可作原始调用兜底、Tokens 读写令牌）。
package uiam

import (
	"fmt"
	"strings"

	"github.com/uiam-net/uiam-sdk-go/account"
	"github.com/uiam-net/uiam-sdk-go/agent"
	"github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/platform"
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// Config 是 SDK 客户端配置（rest.Config 的别名：BaseURL、HTTPClient、
// TokenStorage、DefaultHeader）。
type Config = rest.Config

// Client 是 UIAM SDK 入口：内嵌 *rest.Client（令牌保管与请求管线），五个
// 受众面客户端按服务端 API 面挂载。
type Client struct {
	*rest.Client

	// Authentication 认证面（/v1 认证：登录/刷新/登出/OIDC 机器令牌/
	// 本地 JWKS 验签/验证码/扫码/魔法链接/Passkey/连接器/注册/密码重置/
	// 授权与同意/认证流程编排）。核心登录方法平铺，侧流程挂子客户端。
	Authentication *authentication.AuthenticationClient

	// Account 用户自助面（/v1/user：概览/会话/资料 MFA/上下文切换/
	// 应用/API Key/登录历史）。
	Account *account.AccountClient

	// Management 管理面（/admv1：组织/用户/空间/角色/权限/授权策略/
	// 访问申请/AI 洞察/风险画像/注册令牌/应用/webhook/身份源/桥接）。
	Management *management.ManagementClient

	// Platform 平台面（/sysv1：系统初始化与状态、租户开通编排）。
	Platform *platform.PlatformClient

	// Agent 机器面（策略决策/托管登记/出站授权/RAG 过滤/HITL 审批/
	// Workload 联邦/Sub-Agent 短令牌/数字员工管理/UTIS 工具提供方）。
	Agent *agent.AgentClient
}

// New 构造客户端并装配全部受众面。
func New(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, fmt.Errorf("uiam: BaseURL is required")
	}
	rc := rest.New(cfg)
	return &Client{
		Client:         rc,
		Authentication: authentication.NewAuthenticationClient(rc),
		Account:        account.NewAccountClient(rc),
		Management:     management.NewManagementClient(rc),
		Platform:       platform.NewPlatformClient(rc),
		Agent:          agent.NewAgentClient(rc),
	}, nil
}
