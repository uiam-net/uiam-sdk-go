package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// ---- 统一策略决策 + Programmatic PDP + 托管数字员工 broker ----

// UnifiedDecisionRequest 是 POST /v1/authz/decision 的入参。
type UnifiedDecisionRequest struct {
	ToolName       string         `json:"tool_name,omitempty"`
	ActionArgs     map[string]any `json:"action_args,omitempty"`
	Resource       string         `json:"resource,omitempty"`
	OriginalPath   string         `json:"-"`
	OriginalMethod string         `json:"-"`
	MandateToken   string         `json:"-"`
	BizRef         string         `json:"-"`
	DPoPProof      string         `json:"-"`
}

// UnifiedDecisionResponse 是 POST /v1/authz/decision 的响应。
type UnifiedDecisionResponse struct {
	Allowed         bool           `json:"allowed"`
	DecisionID      string         `json:"decision_id,omitempty"`
	Reason          string         `json:"reason,omitempty"`
	Remediation     string         `json:"remediation,omitempty"`
	RemediationData map[string]any `json:"remediation_data,omitempty"`
	Obligations     map[string]any `json:"obligations,omitempty"`
}

// ProgrammaticToolDescriptor Programmatic PDP 工具描述。
type ProgrammaticToolDescriptor struct {
	Version    int    `json:"version,omitempty"`
	Name       string `json:"name"`
	UUID       string `json:"uuid,omitempty"`
	Category   string `json:"category,omitempty"`
	RiskLevel  string `json:"risk_level,omitempty"`
	TargetHost string `json:"target_host,omitempty"`
}

// ProgrammaticResourceDescriptor Programmatic PDP 资源描述。
type ProgrammaticResourceDescriptor struct {
	Type           string         `json:"type,omitempty"`
	UUID           string         `json:"uuid,omitempty"`
	Classification string         `json:"classification,omitempty"`
	Attributes     map[string]any `json:"attributes,omitempty"`
}

// ProgrammaticDecisionContext Programmatic PDP 调用上下文。
type ProgrammaticDecisionContext struct {
	ExecutionUUID    string `json:"execution_uuid,omitempty"`
	RunUUID          string `json:"run_uuid,omitempty"`
	TraceID          string `json:"trace_id,omitempty"`
	BizRef           string `json:"biz_ref,omitempty"`
	CallID           string `json:"call_id,omitempty"`
	SessionUUID      string `json:"session_uuid,omitempty"`
	DelegationMode   string `json:"delegation_mode,omitempty"`
	EntryChannel     string `json:"entry_channel,omitempty"`
	CallerClientID   string `json:"caller_client_id,omitempty"`
	ClientTrustLevel string `json:"client_trust_level,omitempty"`
	InteractionMode  string `json:"interaction_mode,omitempty"`
	CallerJTI        string `json:"caller_jti,omitempty"`
	CallerActChain   string `json:"caller_act_chain,omitempty"`
	CallerApiKeyUUID string `json:"caller_api_key_uuid,omitempty"`
}

// ProgrammaticDecisionRequest POST /v1/authz/decisions 请求体。
type ProgrammaticDecisionRequest struct {
	AgentUUID             string                          `json:"agent_uuid,omitempty"`
	SubjectMembershipUUID string                          `json:"subject_membership_uuid,omitempty"`
	Action                string                          `json:"action,omitempty"`
	Tool                  ProgrammaticToolDescriptor      `json:"tool"`
	ActionArgs            map[string]any                  `json:"action_args,omitempty"`
	Resource              *ProgrammaticResourceDescriptor `json:"resource,omitempty"`
	Context               *ProgrammaticDecisionContext    `json:"context,omitempty"`
	MandateToken          string                          `json:"mandate_token,omitempty"`
}

// MarshalJSON 保留受管无参调用显式传入的空对象。Go 1.22 的 omitempty 会丢弃空 map。
func (r ProgrammaticDecisionRequest) MarshalJSON() ([]byte, error) {
	type wire ProgrammaticDecisionRequest
	if r.Context != nil && r.Context.ExecutionUUID != "" && r.ActionArgs != nil && len(r.ActionArgs) == 0 {
		return json.Marshal(struct {
			wire
			Args map[string]any `json:"action_args"`
		}{wire(r), r.ActionArgs})
	}
	return json.Marshal(wire(r))
}

// ProgrammaticRemediation 机器可执行补救指引。
type ProgrammaticRemediation struct {
	Type              string `json:"type"`
	ApprovalID        string `json:"approval_id,omitempty"`
	ApprovalURL       string `json:"approval_url,omitempty"`
	ApproverRouting   string `json:"approver_routing,omitempty"`
	SodEnforced       *bool  `json:"sod_enforced,omitempty"`
	ArgsSha256        string `json:"args_sha256,omitempty"`
	ConsentURL        string `json:"consent_url,omitempty"`
	ProviderCode      string `json:"provider_code,omitempty"`
	RetryAfterSeconds *int64 `json:"retry_after_seconds,omitempty"`
}

// ProgrammaticDecisionResponse POST /v1/authz/decisions 响应体。
type ProgrammaticDecisionResponse struct {
	DecisionID             string                   `json:"decision_id"`
	Allowed                bool                     `json:"allowed"`
	Decision               string                   `json:"decision"`
	ReasonCode             string                   `json:"reason_code,omitempty"`
	ReasonMessage          string                   `json:"reason_message,omitempty"`
	EffectiveAutonomyLevel string                   `json:"effective_autonomy_level,omitempty"`
	Obligations            map[string]any           `json:"obligations,omitempty"`
	Remediation            *ProgrammaticRemediation `json:"remediation,omitempty"`
	EvaluatedLayers        []string                 `json:"evaluated_layers,omitempty"`
}

// BrokerAgentUpsertRequest PUT /v1/broker/agents/{externalAgentId} 请求体。
type BrokerAgentUpsertRequest struct {
	DisplayName         string         `json:"display_name"`
	Description         string         `json:"description,omitempty"`
	AgentCode           string         `json:"agent_code,omitempty"`
	ExternalAgentSystem string         `json:"external_agent_system,omitempty"`
	TemplateUUID        string         `json:"template_uuid,omitempty"`
	TemplateCode        string         `json:"template_code,omitempty"`
	SpaceUUID           string         `json:"space_uuid,omitempty"`
	OwnerUserUUID       string         `json:"owner_user_uuid,omitempty"`
	OwnerTeamUUID       string         `json:"owner_team_uuid,omitempty"`
	AutonomyLevel       string         `json:"autonomy_level,omitempty"`
	AllowDelegation     *bool          `json:"allow_delegation,omitempty"`
	MaxDelegationDepth  *int           `json:"max_delegation_depth,omitempty"`
	BoundaryOverride    map[string]any `json:"boundary_override,omitempty"`
	MaxTokenTTLOverride *int           `json:"max_token_ttl_override,omitempty"`
}

type InvocationRoleRef struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type InvocationClientRef struct {
	ClientID string `json:"client_id"`
	Name     string `json:"name"`
}

type AgentInvocationDecisionRequest struct {
	RequestUUID           string `json:"request_uuid"`
	AgentUUID             string `json:"agent_uuid"`
	ExecutionMode         string `json:"execution_mode"`
	EntryChannel          string `json:"entry_channel"`
	TraceID               string `json:"trace_id"`
	SubjectMembershipUUID string `json:"subject_membership_uuid,omitempty"`
	RunUUID               string `json:"run_uuid,omitempty"`
	SessionUUID           string `json:"session_uuid,omitempty"`
	Deadline              string `json:"deadline,omitempty"`
}

type AgentInvocationDecisionResponse struct {
	DecisionID        string `json:"decision_id"`
	Decision          string `json:"decision"`
	AgentUUID         string `json:"agent_uuid"`
	ExecutionMode     string `json:"execution_mode"`
	PolicyRevision    int64  `json:"policy_revision"`
	LifecycleRevision int64  `json:"lifecycle_revision"`
	ExecutionUUID     string `json:"execution_uuid,omitempty"`
	ExpiresAt         string `json:"expires_at,omitempty"`
	ReasonCode        string `json:"reason_code,omitempty"`
}

type AgentInvocationOptionsResponse struct {
	Roles   []InvocationRoleRef   `json:"roles"`
	Clients []InvocationClientRef `json:"clients"`
}

type AgentInvocationPolicyResponse struct {
	AgentUUID           string   `json:"agent_uuid"`
	Revision            int64    `json:"revision"`
	InvokeRoleUUIDs     []string `json:"invoke_role_uuids"`
	DelegateRoleUUIDs   []string `json:"delegate_role_uuids"`
	AutonomousClientIDs []string `json:"autonomous_client_ids"`
	ExecutorClientIDs   []string `json:"executor_client_ids"`
}

type AgentInvocationPolicyUpdateRequest struct {
	Revision            int64    `json:"revision"`
	InvokeRoleUUIDs     []string `json:"invoke_role_uuids"`
	DelegateRoleUUIDs   []string `json:"delegate_role_uuids"`
	AutonomousClientIDs []string `json:"autonomous_client_ids"`
	ExecutorClientIDs   []string `json:"executor_client_ids"`
}

// BrokerAgentResponse 托管型数字员工响应。
type BrokerAgentResponse struct {
	PolicyRevision      int64  `json:"policy_revision"`
	LifecycleRevision   int64  `json:"lifecycle_revision"`
	AgentUUID           string `json:"agent_uuid"`
	ExternalAgentID     string `json:"external_agent_id"`
	ExternalAgentSystem string `json:"external_agent_system,omitempty"`
	AgentCode           string `json:"agent_code,omitempty"`
	DisplayName         string `json:"display_name,omitempty"`
	Description         string `json:"description,omitempty"`
	HostingMode         string `json:"hosting_mode"`
	LifecycleStatus     string `json:"lifecycle_status"`
	AutonomyLevel       string `json:"autonomy_level"`
	AllowDelegation     bool   `json:"allow_delegation"`
	MaxDelegationDepth  *int   `json:"max_delegation_depth,omitempty"`
	SpaceUUID           string `json:"space_uuid,omitempty"`
	TemplateUUID        string `json:"template_uuid,omitempty"`
	MembershipUUID      string `json:"membership_uuid,omitempty"`
	OwnerUserUUID       string `json:"owner_user_uuid,omitempty"`
	OwnerTeamUUID       string `json:"owner_team_uuid,omitempty"`
	Created             bool   `json:"created"`
	UpdatedAt           string `json:"updated_at,omitempty"`
}

// BrokerAgentRetireResponse 托管型数字员工退役响应。
type BrokerAgentRetireResponse struct {
	AgentUUID       string `json:"agent_uuid"`
	ExternalAgentID string `json:"external_agent_id"`
	LifecycleStatus string `json:"lifecycle_status"`
	Retired         bool   `json:"retired"`
}

// BrokerMandateExchangeResponse POST /v1/broker/mandates/exchange 响应体。
type BrokerMandateExchangeResponse struct {
	ApprovalID       string `json:"approval_id"`
	MandateToken     string `json:"mandate_token"`
	MandateExpiresAt string `json:"mandate_expires_at"`
	ToolName         string `json:"tool_name"`
	ActionArgsHash   string `json:"action_args_hash"`
}

// Decide POST /v1/decisions：统一策略决策（Envoy ext_authz / MCP JSON-RPC 模式）。
func (n *DecisionsClient) Decide(ctx context.Context, req *UnifiedDecisionRequest) (*UnifiedDecisionResponse, error) {
	headers := map[string]string{}
	if req.OriginalPath != "" {
		headers["x-envoy-original-path"] = req.OriginalPath
	} else {
		headers["x-envoy-original-path"] = "/mcp"
	}
	if req.OriginalMethod != "" {
		headers["x-envoy-original-method"] = req.OriginalMethod
	} else {
		headers["x-envoy-original-method"] = http.MethodPost
	}
	if req.Resource != "" {
		headers["x-uiam-resource"] = req.Resource
	}
	if req.MandateToken != "" {
		headers["X-Execution-Mandate"] = req.MandateToken
	}
	if req.BizRef != "" {
		headers["X-Biz-Ref"] = req.BizRef
	}
	if req.DPoPProof != "" {
		headers["DPoP"] = req.DPoPProof
	}
	var payload any
	if req.ToolName != "" {
		args := req.ActionArgs
		if args == nil {
			args = map[string]any{}
		}
		payload = map[string]any{
			"jsonrpc": "2.0",
			"id":      "1",
			"method":  "tools/call",
			"params": map[string]any{
				"name":      req.ToolName,
				"arguments": args,
			},
		}
	}
	var resp UnifiedDecisionResponse
	if err := n.c.DoWithHeaders(ctx, http.MethodPost, "/v1/decisions", nil, headers, payload, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (n *DecisionsClient) Invocation(ctx context.Context, req *AgentInvocationDecisionRequest) (*AgentInvocationDecisionResponse, error) {
	var resp AgentInvocationDecisionResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/authz/agent-invocation-decisions", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DecideProgrammatic POST /v1/authz/decisions：Programmatic PDP 分层策略裁决。
func (n *DecisionsClient) Programmatic(ctx context.Context, req *ProgrammaticDecisionRequest) (*ProgrammaticDecisionResponse, error) {
	var resp ProgrammaticDecisionResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/authz/decisions", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpsertHostedAgent PUT /v1/broker/agents/{externalAgentId}：幂等登记/更新托管型数字员工。
func (n *BrokerClient) Upsert(ctx context.Context, externalAgentID string, req *BrokerAgentUpsertRequest) (*BrokerAgentResponse, error) {
	var resp BrokerAgentResponse
	path := "/v1/broker/agents/" + url.PathEscape(externalAgentID)
	if err := n.c.Do(ctx, http.MethodPut, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetHostedAgent GET /v1/broker/agents/{externalAgentId}：按外部 ID 查询托管型数字员工。
func (n *BrokerClient) Get(ctx context.Context, externalAgentID string) (*BrokerAgentResponse, error) {
	var resp BrokerAgentResponse
	path := "/v1/broker/agents/" + url.PathEscape(externalAgentID)
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RetireHostedAgent POST /v1/broker/agents/{externalAgentId}/retire：退役归档托管型数字员工。
func (n *BrokerClient) Retire(ctx context.Context, externalAgentID string) (*BrokerAgentRetireResponse, error) {
	var resp BrokerAgentRetireResponse
	path := "/v1/broker/agents/" + url.PathEscape(externalAgentID) + "/retire"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ExchangeMandateCode POST /v1/broker/mandates/exchange：凭审批回调换取码原子领取一次性 Mandate。
func (n *BrokerClient) ExchangeMandate(ctx context.Context, code string) (*BrokerMandateExchangeResponse, error) {
	var resp BrokerMandateExchangeResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/broker/mandates/exchange", nil, map[string]string{"code": code}, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

type AgentApprovalData struct {
	TenantUUID          string `json:"tenant_uuid"`
	SpaceUUID           string `json:"space_uuid"`
	AgentUUID           string `json:"agent_uuid"`
	BrokerClientID      string `json:"broker_client_id"`
	ExecutionUUID       string `json:"execution_uuid"`
	CallID              string `json:"call_id"`
	ApprovalID          string `json:"approval_id"`
	Status              string `json:"status"`
	ToolName            string `json:"tool_name"`
	ProviderCode        string `json:"provider_code"`
	ActionArgsHash      string `json:"action_args_hash"`
	MandateExchangeCode string `json:"mandate_exchange_code,omitempty"`
}

type AgentApprovalNotification struct {
	EventUUID  string            `json:"event_uuid"`
	Event      string            `json:"event"`
	OccurredAt string            `json:"occurred_at"`
	Data       AgentApprovalData `json:"data"`
}

type AgentLifecycleData struct {
	TenantUUID        string `json:"tenant_uuid"`
	SpaceUUID         string `json:"space_uuid"`
	AgentUUID         string `json:"agent_uuid"`
	BrokerClientID    string `json:"broker_client_id"`
	ExternalAgentID   string `json:"external_agent_id,omitempty"`
	LifecycleRevision int64  `json:"lifecycle_revision"`
	LifecycleStatus   string `json:"lifecycle_status"`
	AutonomyLevel     string `json:"autonomy_level"`
}

type AgentLifecycleNotification struct {
	EventUUID  string             `json:"event_uuid"`
	Event      string             `json:"event"`
	OccurredAt string             `json:"occurred_at"`
	Data       AgentLifecycleData `json:"data"`
}

type AgentEventReceiptUpdateRequest struct {
	AgentUUID         string `json:"agent_uuid"`
	LifecycleRevision int64  `json:"lifecycle_revision"`
	State             string `json:"state"`
	AffectedRuns      int64  `json:"affected_runs"`
	AffectedSessions  int64  `json:"affected_sessions"`
	ProcessedAt       string `json:"processed_at"`
	ReasonCode        string `json:"reason_code,omitempty"`
}

type AgentEventReceiptResponse struct {
	EventUUID         string `json:"event_uuid"`
	AgentUUID         string `json:"agent_uuid"`
	LifecycleRevision int64  `json:"lifecycle_revision"`
	State             string `json:"state"`
	AffectedRuns      int64  `json:"affected_runs"`
	AffectedSessions  int64  `json:"affected_sessions"`
	ProcessedAt       string `json:"processed_at"`
	ReasonCode        string `json:"reason_code,omitempty"`
}

type BrokerMandateExchangeRequest struct {
	Code string `json:"code"`
}

func (n *BrokerClient) AcknowledgeAgentEvent(ctx context.Context, eventUUID string, req *AgentEventReceiptUpdateRequest) (*AgentEventReceiptResponse, error) {
	var resp AgentEventReceiptResponse
	path := "/v1/broker/agent-event-receipts/" + url.PathEscape(eventUUID)
	if err := n.c.Do(ctx, http.MethodPut, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
