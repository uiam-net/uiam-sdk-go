package agent

import (
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// ---- 机器面子客户端注册表：决策/托管登记/出站/RAG/审批/联邦/短令牌/管理面 ----

// DecisionsClient 策略决策子客户端（统一决策 Decide + Programmatic PDP）。
type DecisionsClient struct{ c *rest.Client }

// NewDecisionsClient 构造 DecisionsClient。
func NewDecisionsClient(c *rest.Client) *DecisionsClient { return &DecisionsClient{c: c} }

// BrokerClient 托管数字员工 broker 子客户端（幂等登记/查询/退役/Mandate 换取）。
type BrokerClient struct{ c *rest.Client }

// NewBrokerClient 构造 BrokerClient。
func NewBrokerClient(c *rest.Client) *BrokerClient { return &BrokerClient{c: c} }

// OutboundClient 出站授权子客户端（2B 取票 + 用户侧 3LO 连接）。
type OutboundClient struct{ c *rest.Client }

// NewOutboundClient 构造 OutboundClient。
func NewOutboundClient(c *rest.Client) *OutboundClient { return &OutboundClient{c: c} }

// RagClient RAG 授权过滤子客户端（Pre-filter 下推 + Post-filter 精筛）。
type RagClient struct{ c *rest.Client }

// NewRagClient 构造 RagClient。
func NewRagClient(c *rest.Client) *RagClient { return &RagClient{c: c} }

// ApprovalsClient HITL 动作审批子客户端（审批单/Mandate）。
type ApprovalsClient struct{ c *rest.Client }

// NewApprovalsClient 构造 ApprovalsClient。
func NewApprovalsClient(c *rest.Client) *ApprovalsClient { return &ApprovalsClient{c: c} }

// WorkloadClient Workload Identity 联邦换票子客户端。
type WorkloadClient struct{ c *rest.Client }

// NewWorkloadClient 构造 WorkloadClient。
func NewWorkloadClient(c *rest.Client) *WorkloadClient { return &WorkloadClient{c: c} }

// SubTokensClient Ephemeral Sub-Agent 任务态短令牌子客户端。
type SubTokensClient struct{ c *rest.Client }

// NewSubTokensClient 构造 SubTokensClient。
func NewSubTokensClient(c *rest.Client) *SubTokensClient { return &SubTokensClient{c: c} }

// RegistryClient 数字员工登记与管理面子客户端（Agent Card/详情/熔断/自主度）。
type RegistryClient struct{ c *rest.Client }

// NewRegistryClient 构造 RegistryClient。
func NewRegistryClient(c *rest.Client) *RegistryClient { return &RegistryClient{c: c} }

// ToolProvidersClient UTIS 工具提供方子客户端（登记/轮换/发现/清单同步）。
type ToolProvidersClient struct{ c *rest.Client }

// NewToolProvidersClient 构造 ToolProvidersClient。
func NewToolProvidersClient(c *rest.Client) *ToolProvidersClient { return &ToolProvidersClient{c: c} }
