package management

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"net/url"
	"strconv"
)

// Client 管理面客户端（/admv1/**）：业务子客户端按资源分组——Organizations
// / Users / Spaces / Roles / Permissions / Authz / AccessRequests / Insights
// / Risk / RegistrationTokens / Applications / Webhooks / IdentitySources /
// Bridge。用法形如 client.Management.Users.BatchImport()、
// client.Management.Roles.AssignPermissions()。
//
// 鉴权 = per-tenant SERVICE 应用的 client_credentials 机器 token（签发即绑定
// 租户），或具备管理权限的人类会话；空间上下文按 API 要求经
// Config.DefaultHeader 携带 X-Space-Id。
type ManagementClient struct {
	Directory          *DirectoryClient
	Organizations      *OrganizationsClient
	Users              *UsersClient
	Spaces             *SpacesClient
	Roles              *RolesClient
	Permissions        *PermissionsClient
	Authz              *AuthzClient
	AccessRequests     *AccessRequestsClient
	Insights           *InsightsClient
	Risk               *RiskClient
	RegistrationTokens *RegistrationTokensClient
	Applications       *ApplicationsClient
	Webhooks           *WebhooksClient
	IdentitySources    *IdentitySourcesClient
	Bridge             *BridgeClient
	Invitations        *InvitationsClient
	UserGroups         *UserGroupsClient
	Positions          *PositionsClient
}

// NewClient 构造管理面客户端（由组合根挂载）。
func NewManagementClient(c *rest.Client) *ManagementClient {
	return &ManagementClient{
		Directory:          &DirectoryClient{c},
		Organizations:      NewOrganizationsClient(c),
		Users:              NewUsersClient(c),
		Spaces:             NewSpacesClient(c),
		Roles:              NewRolesClient(c),
		Permissions:        NewPermissionsClient(c),
		Authz:              NewAuthzClient(c),
		AccessRequests:     NewAccessRequestsClient(c),
		Insights:           NewInsightsClient(c),
		Risk:               NewRiskClient(c),
		RegistrationTokens: NewRegistrationTokensClient(c),
		Applications:       NewApplicationsClient(c),
		Webhooks:           NewWebhooksClient(c),
		IdentitySources:    NewIdentitySourcesClient(c),
		Bridge:             NewBridgeClient(c),
		Invitations:        &InvitationsClient{c: c},
		UserGroups:         NewUserGroupsClient(c),
		Positions:          NewPositionsClient(c),
	}
}

// mergeQuery 把零散参数并入标准分页参数（days/status 等端点专属筛选）。
func mergeQuery(p rest.PageQuery, extra [][2]string) url.Values {
	q := p.Values()
	for _, kv := range extra {
		if kv[1] != "" {
			q.Set(kv[0], kv[1])
		}
	}
	return q
}

// itoa 是 days 类可选查询参数的格式化；0 = 不携带。
func itoa(v int) string {
	if v <= 0 {
		return ""
	}
	return strconv.Itoa(v)
}
