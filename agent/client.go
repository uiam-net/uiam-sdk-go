// Package agent 装载 UIAM 的 Agent-first 机器面：策略决策（Envoy/MCP/
// Programmatic PDP）、托管数字员工 broker、出站授权与 3LO、RAG 授权过滤、
// HITL 动作审批、Workload Identity 联邦、Ephemeral Sub-Agent 短令牌、
// 数字员工管理面与 UTIS 工具提供方。
//
// 业务子客户端分组：client.Agent.Decisions.Programmatic(...)、
// client.Agent.ToolProviders.Create(...) 等。DTO 逐字段镜像服务端消费端
// wire 契约（snake_case），形状由 testdata/wire fixtures 测试钉死。
package agent

import (
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// Client 机器面客户端：业务子客户端按域分组。
type AgentClient struct {
	Decisions     *DecisionsClient
	Broker        *BrokerClient
	Outbound      *OutboundClient
	Rag           *RagClient
	Approvals     *ApprovalsClient
	Workload      *WorkloadClient
	SubTokens     *SubTokensClient
	Registry      *RegistryClient
	ToolProviders *ToolProvidersClient
}

// NewClient 构造机器面客户端（由组合根挂载）。
func NewAgentClient(c *rest.Client) *AgentClient {
	return &AgentClient{
		Decisions:     NewDecisionsClient(c),
		Broker:        NewBrokerClient(c),
		Outbound:      NewOutboundClient(c),
		Rag:           NewRagClient(c),
		Approvals:     NewApprovalsClient(c),
		Workload:      NewWorkloadClient(c),
		SubTokens:     NewSubTokensClient(c),
		Registry:      NewRegistryClient(c),
		ToolProviders: NewToolProvidersClient(c),
	}
}
