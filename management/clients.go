package management

import (
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// ---- 业务子客户端注册表：每个子客户端 = 一类管理资源，共享 rest 管线 ----

// OrganizationsClient 组织目录子客户端（组织 CRUD 与组织树）。
type OrganizationsClient struct{ c *rest.Client }

// NewOrganizationsClient 构造 OrganizationsClient。
func NewOrganizationsClient(c *rest.Client) *OrganizationsClient { return &OrganizationsClient{c: c} }

// UsersClient 用户目录子客户端（批导/列表/更新/密码重置/停启用）。
type UsersClient struct{ c *rest.Client }

// NewUsersClient 构造 UsersClient。
func NewUsersClient(c *rest.Client) *UsersClient { return &UsersClient{c: c} }

// SpacesClient 空间子客户端（列表/建空间）。
type SpacesClient struct{ c *rest.Client }

// NewSpacesClient 构造 SpacesClient。
func NewSpacesClient(c *rest.Client) *SpacesClient { return &SpacesClient{c: c} }

// RolesClient 角色子客户端（角色 CRUD/绑权限/绑用户/role-mining）。
type RolesClient struct{ c *rest.Client }

// NewRolesClient 构造 RolesClient。
func NewRolesClient(c *rest.Client) *RolesClient { return &RolesClient{c: c} }

// PermissionsClient 空间权限目录子客户端（批量登记/描述 AI/推荐/使用分析）。
type PermissionsClient struct{ c *rest.Client }

// NewPermissionsClient 构造 PermissionsClient。
func NewPermissionsClient(c *rest.Client) *PermissionsClient { return &PermissionsClient{c: c} }

// AuthzClient 授权策略子客户端（ABAC/ACL/角色互斥/authz 决策/模型绑定）。
type AuthzClient struct{ c *rest.Client }

// NewAuthzClient 构造 AuthzClient。
func NewAuthzClient(c *rest.Client) *AuthzClient { return &AuthzClient{c: c} }

// AccessRequestsClient 访问申请子客户端（列表/审批/拒绝）。
type AccessRequestsClient struct{ c *rest.Client }

// NewAccessRequestsClient 构造 AccessRequestsClient。
func NewAccessRequestsClient(c *rest.Client) *AccessRequestsClient {
	return &AccessRequestsClient{c: c}
}

// InsightsClient AI 治理洞察子客户端（标签建议/安全摘要/NL 查询/离职交接/行为基线）。
type InsightsClient struct{ c *rest.Client }

// NewInsightsClient 构造 InsightsClient。
func NewInsightsClient(c *rest.Client) *InsightsClient { return &InsightsClient{c: c} }

// RiskClient 成员风险画像子客户端（画像/解释/离职信号）。
type RiskClient struct{ c *rest.Client }

// NewRiskClient 构造 RiskClient。
func NewRiskClient(c *rest.Client) *RiskClient { return &RiskClient{c: c} }

// RegistrationTokensClient RFC 7591 注册令牌子客户端。
type RegistrationTokensClient struct{ c *rest.Client }

// NewRegistrationTokensClient 构造 RegistrationTokensClient。
func NewRegistrationTokensClient(c *rest.Client) *RegistrationTokensClient {
	return &RegistrationTokensClient{c: c}
}

// ApplicationsClient 应用子客户端（生命周期/角色替换/密钥/活跃令牌/模板）。
type ApplicationsClient struct{ c *rest.Client }

// NewApplicationsClient 构造 ApplicationsClient。
func NewApplicationsClient(c *rest.Client) *ApplicationsClient { return &ApplicationsClient{c: c} }

// WebhooksClient webhook 子客户端（建/开关/投递清单/删）。
type WebhooksClient struct{ c *rest.Client }

// NewWebhooksClient 构造 WebhooksClient。
func NewWebhooksClient(c *rest.Client) *WebhooksClient { return &WebhooksClient{c: c} }

// IdentitySourcesClient legacy ERP Sidecar 身份源管理面子客户端
// （CRUD/Sidecar 密钥轮换/主权切换/实体接管/同步任务）。
type IdentitySourcesClient struct{ c *rest.Client }

// NewIdentitySourcesClient 构造 IdentitySourcesClient。
func NewIdentitySourcesClient(c *rest.Client) *IdentitySourcesClient {
	return &IdentitySourcesClient{c: c}
}

// BridgeClient legacy ERP sidecar bridge 运行面子客户端（/v1/bridge/sources/*）。
type BridgeClient struct{ c *rest.Client }

// NewBridgeClient 构造 BridgeClient。
func NewBridgeClient(c *rest.Client) *BridgeClient { return &BridgeClient{c: c} }
