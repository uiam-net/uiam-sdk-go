package account

import (
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// Client 用户自助面客户端（/v1/user/**）：业务子客户端按资源分组——
// Overview / Sessions / Profile / Context / Applications / AppGroups /
// ApiKeys / Security。用法形如 client.Account.Profile.ChangePassword()。
type AccountClient struct {
	Directory      *SelfDirectoryClient
	Overview       *OverviewClient
	Sessions       *SessionsClient
	Profile        *ProfileClient
	Context        *ContextClient
	Applications   *ApplicationsClient
	AppGroups      *AppGroupsClient
	ApiKeys        *ApiKeysClient
	Security       *SecurityClient
	AccessRequests *UserAccessRequestsClient
}

// NewClient 构造用户自助面客户端（由组合根挂载）。
func NewAccountClient(c *rest.Client) *AccountClient {
	return &AccountClient{
		Directory:      &SelfDirectoryClient{c},
		Overview:       NewOverviewClient(c),
		Sessions:       NewSessionsClient(c),
		Profile:        NewProfileClient(c),
		Context:        NewContextClient(c),
		Applications:   NewApplicationsClient(c),
		AppGroups:      NewAppGroupsClient(c),
		ApiKeys:        NewApiKeysClient(c),
		Security:       NewSecurityClient(c),
		AccessRequests: NewUserAccessRequestsClient(c),
	}
}
