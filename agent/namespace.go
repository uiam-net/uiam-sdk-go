// Package agent 装载 UIAM 的 Agent-first IAM 能力域：统一策略决策（Envoy
// ext_authz / MCP JSON-RPC / Programmatic PDP）、托管数字员工登记（broker）、
// 2B 出站授权与 3LO 连接（outbound）、RAG 授权过滤、HITL 动作审批（mandate）、
// Workload Identity 联邦换票、Ephemeral Sub-Agent 任务态短令牌，以及 A2A
// Agent Card 与数字员工管理面（/admv1/agents/**）。
//
// DTO 逐字段镜像服务端消费端 wire 契约（snake_case），形状由 testdata/wire
// fixtures 测试钉死（唯一事实源在 uiam-server 的 contract/wire）。
package agent

import (
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// AgentNamespace Agent-first IAM 能力域客户端。
type AgentNamespace struct {
	c *rest.Client
}

// NewAgentNamespace 构造 AgentNamespace。
func NewAgentNamespace(c *rest.Client) *AgentNamespace {
	return &AgentNamespace{c: c}
}
