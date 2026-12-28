package uiam

import (
	"github.com/uiam-net/uiam-sdk-go/account"
	"github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/rest"

	"fmt"
	"strings"
)

// newRootClient 双入口共享的构造规则：按 New 的纪律校验 BaseURL；复制
// DefaultHeader 使各实例持有独立请求头（租户/空间头互不串用）；HTTPClient
// 可与调用方共享。令牌存储按实例隔离（未注入时各自新建内存实现）。
func newRootClient(cfg Config) (*rest.Client, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, fmt.Errorf("uiam: BaseURL is required")
	}
	if cfg.DefaultHeader != nil {
		h := make(map[string]string, len(cfg.DefaultHeader))
		for k, v := range cfg.DefaultHeader {
			h[k] = v
		}
		cfg.DefaultHeader = h
	}
	return rest.New(cfg), nil
}

// UserClient 是用户自助入口：当前登录用户视角的最小能力面——认证门面
// （白名单方法，见 authentication.UserAuthenticationClient）+ 九个自助
// 子客户端。程序换机器令牌、管理员操作等场景用 AdminClient 或组合根 New。
//
// 用法：user.Sessions.List(...)、user.Profile.ChangePassword(...)、
// user.Authentication.Flow.Start(...)。
//
// 请求管线以私有字段持有（能力发现靠类型，原始调用走组合根或 rest 包），
// 令牌经 Tokens() 读写；默认令牌存储按实例隔离。
type UserClient struct {
	// Authentication 用户自助认证门面（无机器令牌与指定目标登出能力）。
	Authentication *authentication.UserAuthenticationClient

	// Overview 总览；Sessions 在线会话；Profile 资料/MFA；Context 租户与
	// 空间上下文；Applications 可见应用；AppGroups 应用分组；ApiKeys 个人
	// API Key；Security 登录历史。
	Overview       *account.OverviewClient
	Sessions       *account.SessionsClient
	Profile        *account.ProfileClient
	Context        *account.ContextClient
	Directory      *account.SelfDirectoryClient
	Applications   *account.ApplicationsClient
	AppGroups      *account.AppGroupsClient
	ApiKeys        *account.ApiKeysClient
	Security       *account.SecurityClient
	AccessRequests *account.UserAccessRequestsClient

	rc *rest.Client
}

// NewUserClient 构造用户自助客户端。
func NewUserClient(cfg Config) (*UserClient, error) {
	rc, err := newRootClient(cfg)
	if err != nil {
		return nil, err
	}
	return &UserClient{
		Authentication: authentication.NewUserAuthenticationClient(rc),
		Overview:       account.NewOverviewClient(rc),
		Sessions:       account.NewSessionsClient(rc),
		Profile:        account.NewProfileClient(rc),
		Context:        account.NewContextClient(rc),
		Directory:      account.NewSelfDirectoryClient(rc),
		Applications:   account.NewApplicationsClient(rc),
		AppGroups:      account.NewAppGroupsClient(rc),
		ApiKeys:        account.NewApiKeysClient(rc),
		Security:       account.NewSecurityClient(rc),
		AccessRequests: account.NewUserAccessRequestsClient(rc),
		rc:             rc,
	}, nil
}

// Tokens 暴露本实例令牌保管器（登录签发自动写入；亦可外部注入/读取）。
func (c *UserClient) Tokens() rest.TokenStorage { return c.rc.Tokens() }
