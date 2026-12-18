package agent

import (
	"context"
	"net/http"
	"net/url"
)

// ---- 数字员工登记与管理面（A2A Agent Card / /admv1/agents/**）----

// AgentAicRef 镜像 agent/AgentResp.json 中的 aic 子对象。
type AgentAicRef struct {
	AIC    string `json:"aic"`
	Status string `json:"status"`
}

// AgentTemplateRef 镜像 agent/AgentResp.json 中的 template 子对象。
type AgentTemplateRef struct {
	UUID    string `json:"uuid"`
	Code    string `json:"code"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

// AgentOwnerTeamRef 镜像 agent/AgentResp.json 中的 owner.team。
type AgentOwnerTeamRef struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// AgentOwnerUserRef 镜像 agent/AgentResp.json 中的 owner.user。
type AgentOwnerUserRef struct {
	UUID     string `json:"uuid"`
	Username string `json:"username"`
}

// AgentOwnerRef 镜像 agent/AgentResp.json 中的 owner。
type AgentOwnerRef struct {
	Team *AgentOwnerTeamRef `json:"team,omitempty"`
	User *AgentOwnerUserRef `json:"user,omitempty"`
}

// AgentExternalRef 镜像 agent/AgentResp.json 中的 external_agent。
type AgentExternalRef struct {
	System string `json:"system"`
	ID     string `json:"id"`
}

// AgentResponse 镜像服务端 AgentResp（agent/AgentResp.json）。
type AgentResponse struct {
	ID                          string            `json:"id"`
	AgentCode                   string            `json:"agent_code"`
	DisplayName                 string            `json:"display_name"`
	Description                 string            `json:"description,omitempty"`
	LifecycleStatus             string            `json:"lifecycle_status"`
	AIC                         *AgentAicRef      `json:"aic,omitempty"`
	Template                    *AgentTemplateRef `json:"template,omitempty"`
	ApplicationID               string            `json:"application_id,omitempty"`
	HostingMode                 string            `json:"hosting_mode,omitempty"`
	Owner                       *AgentOwnerRef    `json:"owner,omitempty"`
	AllowDelegation             bool              `json:"allow_delegation"`
	MaxDelegationDepth          int               `json:"max_delegation_depth"`
	ExternalAgent               *AgentExternalRef `json:"external_agent,omitempty"`
	Source                      string            `json:"source,omitempty"`
	LastReviewedAt              string            `json:"last_reviewed_at,omitempty"`
	CreatedAt                   string            `json:"created_at,omitempty"`
	TenantID                    string            `json:"tenant_id,omitempty"`
	SpaceID                     string            `json:"space_id,omitempty"`
	AutonomyLevel               string            `json:"autonomy_level"`
	EffectiveBoundary           map[string]any    `json:"effective_boundary,omitempty"`
	EffectiveMaxTokenTTLSeconds int               `json:"effective_max_token_ttl_seconds"`
}

// AgentInstantiateResponse 镜像 AgentInstantiateResp。
type AgentInstantiateResponse struct {
	Agent        AgentResponse `json:"agent"`
	ClientID     string        `json:"client_id"`
	ClientSecret string        `json:"client_secret,omitempty"`
}

// AgentCredentialResponse 镜像 AgentCredentialResp。
type AgentCredentialResponse struct {
	ClientID                string `json:"client_id"`
	ClientSecret            string `json:"client_secret,omitempty"`
	SecretExposedAt         string `json:"secret_exposed_at,omitempty"`
	GracePeriodHours        int    `json:"grace_period_hours,omitempty"`
	PreviousSecretExpiresAt string `json:"previous_secret_expires_at,omitempty"`
}

// AgentTemplateResponse 镜像 AgentTemplateResp。
type AgentTemplateResponse struct {
	ID                   string              `json:"id"`
	Code                 string              `json:"code"`
	Name                 string              `json:"name"`
	Version              string              `json:"version"`
	DisplayName          string              `json:"display_name,omitempty"`
	Description          string              `json:"description,omitempty"`
	Scopes               []string            `json:"scopes"`
	Boundary             map[string]any      `json:"boundary,omitempty"`
	AllowDelegation      bool                `json:"allow_delegation"`
	MaxTokenTTLSeconds   int                 `json:"max_token_ttl_seconds"`
	MaxSessionTTLSeconds int                 `json:"max_session_ttl_seconds"`
	MaxDelegationDepth   int                 `json:"max_delegation_depth"`
	RiskLevel            string              `json:"risk_level,omitempty"`
	DefaultAutonomyLevel string              `json:"default_autonomy_level,omitempty"`
	Status               int                 `json:"status"`
	RolesCount           int                 `json:"roles_count"`
	Roles                []InvocationRoleRef `json:"roles"`
	CreatedAt            string              `json:"created_at,omitempty"`
	TenantID             string              `json:"tenant_id,omitempty"`
}

// AgentToolResponse 镜像 AgentToolResp。
type AgentToolResponse struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	DisplayName        string `json:"display_name,omitempty"`
	Description        string `json:"description,omitempty"`
	InputSchema        string `json:"input_schema,omitempty"`
	HandlerType        string `json:"handler_type"`
	RequiredPermission string `json:"required_permission,omitempty"`
	Status             int    `json:"status"`
}

// AgentRiskInterventionResponse 镜像 AgentRiskInterventionResp。
type AgentRiskInterventionResponse struct {
	AgentID                 string `json:"agent_id"`
	RiskLevel               string `json:"risk_level"`
	ActionTaken             string `json:"action_taken"`
	PreviousAutonomyLevel   string `json:"previous_autonomy_level"`
	CurrentAutonomyLevel    string `json:"current_autonomy_level"`
	PreviousLifecycleStatus string `json:"previous_lifecycle_status"`
	CurrentLifecycleStatus  string `json:"current_lifecycle_status"`
	CaepSignaled            bool   `json:"caep_signaled"`
}

// AgentLeastPrivilegeResponse 镜像 AgentLeastPrivilegeResp。
type AgentLeastPrivilegeResponse struct {
	AgentID                  string   `json:"agent_id"`
	AgentCode                string   `json:"agent_code"`
	CurrentAutonomyLevel     string   `json:"current_autonomy_level"`
	RecommendedAutonomyLevel string   `json:"recommended_autonomy_level"`
	UnusedPermissions        []string `json:"unused_permissions"`
	Summary                  string   `json:"summary"`
}

// GetAgentCard GET /.well-known/agent-card.json：获取 A2A Agent Card（匿名端点）。
func (n *RegistryClient) Card(ctx context.Context, tenantCode, agentCode string) (map[string]any, error) {
	q := url.Values{
		"tenant_code": []string{tenantCode},
		"agent_code":  []string{agentCode},
	}
	var resp map[string]any
	if err := n.c.Do(ctx, http.MethodGet, "/.well-known/agent-card.json", q, nil, &resp, false); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetAgent GET /admv1/agents/{agentUUID}：管理面查询数字员工详情。
func (n *RegistryClient) Get(ctx context.Context, agentUUID string) (*AgentResponse, error) {
	var resp AgentResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/agents/"+url.PathEscape(agentUUID), nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SuspendAgent POST /admv1/agents/{agentUUID}/suspend：紧急熔断数字员工。
func (n *RegistryClient) Suspend(ctx context.Context, agentUUID, reason string) (*AgentResponse, error) {
	body := map[string]any{}
	if reason != "" {
		body["reason"] = reason
	}
	var resp AgentResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/agents/"+url.PathEscape(agentUUID)+"/suspend", nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateAgentAutonomy PUT /admv1/agents/{agentUUID}/autonomy：调整数字员工自主度分级。
func (n *RegistryClient) UpdateAutonomy(ctx context.Context, agentUUID, autonomyLevel, reason string) (*AgentResponse, error) {
	body := map[string]any{"autonomy_level": autonomyLevel}
	if reason != "" {
		body["reason"] = reason
	}
	var resp AgentResponse
	if err := n.c.Do(ctx, http.MethodPut, "/admv1/agents/"+url.PathEscape(agentUUID)+"/autonomy", nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAgentLeastPrivilege GET /admv1/agents/{agentUUID}/least-privilege-recommendations：获取最小权限收敛建议。
func (n *RegistryClient) LeastPrivilege(ctx context.Context, agentUUID string) (*AgentLeastPrivilegeResponse, error) {
	var resp AgentLeastPrivilegeResponse
	path := "/admv1/agents/" + url.PathEscape(agentUUID) + "/least-privilege-recommendations"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AgentInstantiateRequest instantiates a template visible to the current tenant.
type AgentInstantiateRequest struct {
	TemplateUUID        string         `json:"template_uuid,omitempty"`
	TemplateCode        string         `json:"template_code,omitempty"`
	TemplateVersion     string         `json:"template_version,omitempty"`
	AgentCode           string         `json:"agent_code,omitempty"`
	DisplayName         string         `json:"display_name,omitempty"`
	Description         string         `json:"description,omitempty"`
	OwnerTeamUUID       string         `json:"owner_team_uuid,omitempty"`
	OwnerUserUUID       string         `json:"owner_user_uuid"`
	AIC                 string         `json:"aic,omitempty"`
	ExternalAgentSystem string         `json:"external_agent_system,omitempty"`
	ExternalAgentID     string         `json:"external_agent_id,omitempty"`
	SpaceID             string         `json:"space_id,omitempty"`
	AutonomyLevel       string         `json:"autonomy_level,omitempty"`
	BoundaryOverride    map[string]any `json:"boundary_override,omitempty"`
	MaxTokenTTLOverride *int           `json:"max_token_ttl_override,omitempty"`
}

func (n *RegistryClient) Instantiate(ctx context.Context, req *AgentInstantiateRequest) (*AgentInstantiateResponse, error) {
	var resp AgentInstantiateResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/agents", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (n *RegistryClient) Activate(ctx context.Context, uuid string) (*AgentResponse, error) {
	return n.transition(ctx, uuid, "activate")
}

func (n *RegistryClient) Retire(ctx context.Context, uuid string) (*AgentResponse, error) {
	return n.transition(ctx, uuid, "retire")
}

func (n *RegistryClient) transition(ctx context.Context, uuid, action string) (*AgentResponse, error) {
	var resp AgentResponse
	path := "/admv1/agents/" + url.PathEscape(uuid) + "/" + action
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (n *RegistryClient) RotateCredentials(ctx context.Context, uuid string, gracePeriodHours *int) (*AgentCredentialResponse, error) {
	var resp AgentCredentialResponse
	var body any
	if gracePeriodHours != nil {
		body = map[string]int{"grace_period_hours": *gracePeriodHours}
	}
	path := "/admv1/agents/" + url.PathEscape(uuid) + "/rotate-credentials"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (n *RegistryClient) InvocationOptions(ctx context.Context, uuid string) (*AgentInvocationOptionsResponse, error) {
	var resp AgentInvocationOptionsResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/agent-invocation-policies/"+url.PathEscape(uuid)+"/options", nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (n *RegistryClient) UpdateInvocationPolicy(ctx context.Context, uuid string, req *AgentInvocationPolicyUpdateRequest) (*AgentInvocationPolicyResponse, error) {
	var resp AgentInvocationPolicyResponse
	if err := n.c.Do(ctx, http.MethodPut, "/admv1/agent-invocation-policies/"+url.PathEscape(uuid), nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (n *RegistryClient) InvocationPolicy(ctx context.Context, uuid string) (*AgentInvocationPolicyResponse, error) {
	var resp AgentInvocationPolicyResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/agent-invocation-policies/"+url.PathEscape(uuid), nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
