package platform

import (
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// Client 平台面客户端（/sysv1/**）：System = 系统初始化与状态；
// Provision = 租户开通编排。用法形如 client.Platform.System.Init()、
// client.Platform.Provision.CreateTenant()。
type PlatformClient struct {
	System     *SystemClient
	Provision  *ProvisionClient
	Identities *IdentitiesClient
}

// NewClient 构造平台面客户端（由组合根挂载）。
func NewPlatformClient(c *rest.Client) *PlatformClient {
	return &PlatformClient{
		System:     NewSystemClient(c),
		Provision:  NewProvisionClient(c),
		Identities: &IdentitiesClient{c: c},
	}
}
