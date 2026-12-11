package agent

import (
	"context"
	"net/http"
	"net/url"
)

// ---- Workload Identity 联邦 + Ephemeral Sub-Agent 任务态短令牌 ----

// WorkloadTokenExchangeRequest 是 POST /oauth2/workload-token 的请求体。
type WorkloadTokenExchangeRequest struct {
	SubjectToken string `json:"subject_token"`
	AgentCode    string `json:"agent_code"`
	TenantCode   string `json:"tenant_code"`
	GrantType    string `json:"grant_type,omitempty"`
}

// WorkloadTokenExchangeResponse 镜像 WorkloadTokenExchangeResp。
type WorkloadTokenExchangeResponse struct {
	AccessToken     string `json:"access_token"`
	TokenType       string `json:"token_type"`
	ExpiresIn       int64  `json:"expires_in"`
	AgentID         string `json:"agent_id"`
	AgentCode       string `json:"agent_code"`
	AutonomyLevel   string `json:"autonomy_level"`
	WorkloadSubject string `json:"workload_subject"`
	WorkloadIssuer  string `json:"workload_issuer"`
}

// EphemeralSubTokenRequest 是 POST /v1/agents/sub-tokens 的请求体。
type EphemeralSubTokenRequest struct {
	ParentAgentUUID string   `json:"parent_agent_uuid"`
	TaskID          string   `json:"task_id"`
	SubAgentRole    string   `json:"sub_agent_role,omitempty"`
	RequestedScopes []string `json:"requested_scopes,omitempty"`
	TTLSeconds      int64    `json:"ttl_seconds,omitempty"`
}

// EphemeralSubTokenResponse 镜像 EphemeralSubTokenResp。
type EphemeralSubTokenResponse struct {
	SubToken        string   `json:"sub_token"`
	ParentAgentUUID string   `json:"parent_agent_uuid"`
	TaskID          string   `json:"task_id"`
	SubAgentRole    string   `json:"sub_agent_role"`
	GrantedScopes   []string `json:"granted_scopes"`
	DelegationMode  string   `json:"delegation_mode"`
	ExpiresIn       int64    `json:"expires_in"`
	ExpiresAt       string   `json:"expires_at,omitempty"`
}

// EphemeralSubTokenIntrospectResponse 镜像 EphemeralSubTokenIntrospectResp。
type EphemeralSubTokenIntrospectResponse struct {
	Active          bool     `json:"active"`
	Reason          string   `json:"reason,omitempty"`
	ParentAgentUUID string   `json:"parent_agent_uuid,omitempty"`
	TaskID          string   `json:"task_id,omitempty"`
	SubAgentRole    string   `json:"sub_agent_role,omitempty"`
	GrantedScopes   []string `json:"granted_scopes"`
	ExpiresAt       string   `json:"expires_at,omitempty"`
}

// ExchangeWorkloadToken POST /oauth2/workload-token：Workload Identity 联邦换票（匿名端点）。
func (n *AgentNamespace) ExchangeWorkloadToken(ctx context.Context, req *WorkloadTokenExchangeRequest) (*WorkloadTokenExchangeResponse, error) {
	payload := *req
	if payload.GrantType == "" {
		payload.GrantType = "urn:ietf:params:oauth:grant-type:token-exchange"
	}
	var resp WorkloadTokenExchangeResponse
	if err := n.c.Do(ctx, http.MethodPost, "/oauth2/workload-token", nil, &payload, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// IssueSubAgentToken POST /v1/agents/sub-tokens：签发 Ephemeral Sub-Agent 任务态短令牌。
func (n *AgentNamespace) IssueSubAgentToken(ctx context.Context, req *EphemeralSubTokenRequest) (*EphemeralSubTokenResponse, error) {
	var resp EphemeralSubTokenResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/agents/sub-tokens", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// IntrospectSubAgentToken POST /v1/agents/sub-tokens/introspect：校验 Ephemeral Sub-Agent 令牌。
func (n *AgentNamespace) IntrospectSubAgentToken(ctx context.Context, subToken string) (*EphemeralSubTokenIntrospectResponse, error) {
	var resp EphemeralSubTokenIntrospectResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/agents/sub-tokens/introspect", nil, map[string]string{"sub_token": subToken}, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RevokeSubAgentTask DELETE /v1/agents/sub-tokens/tasks/{taskID}：按 taskId 级联吊销整棵 Sub-Agent 树。
func (n *AgentNamespace) RevokeSubAgentTask(ctx context.Context, taskID string) error {
	return n.c.Do(ctx, http.MethodDelete, "/v1/agents/sub-tokens/tasks/"+url.PathEscape(taskID), nil, nil, nil, true)
}
