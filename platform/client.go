package platform

import (
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// Client 平台面客户端（/sysv1/**）：System = 系统初始化与状态；
// Provision = 租户开通编排；Installations = 企业安装与操作者范围绑定。
// 用法形如 client.Platform.System.Status()、client.Platform.Provision.CreateTenant()、
// client.Platform.Installations.BindOperator(...)。
type PlatformClient struct {
	System        *SystemClient
	Provision     *ProvisionClient
	Identities    *IdentitiesClient
	Installations *InstallationsClient
}

// NewClient 构造平台面客户端（由组合根挂载）。
func NewPlatformClient(c *rest.Client) *PlatformClient {
	return &PlatformClient{
		System:        NewSystemClient(c),
		Provision:     NewProvisionClient(c),
		Identities:    &IdentitiesClient{c: c},
		Installations: NewInstallationsClient(c),
	}
}
