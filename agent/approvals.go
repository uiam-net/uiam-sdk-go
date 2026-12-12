package agent

import (
	"context"
	"net/http"
	"net/url"

	"github.com/uiam-net/uiam-sdk-go/internal/wire"
)

// ---- HITL 动作审批（高危动作审批单 + 一次性 Mandate）----

// AgentActionApprovalResponse 镜像 AgentActionApprovalResp。
type AgentActionApprovalResponse struct {
	ID                       string `json:"id"`
	AgentUUID                string `json:"agent_uuid,omitempty"`
	RequesterMembershipUUID  string `json:"requester_membership_uuid"`
	OnBehalfOfMembershipUUID string `json:"on_behalf_of_membership_uuid,omitempty"`
	ToolName                 string `json:"tool_name"`
	ProviderCode             string `json:"provider_code,omitempty"`
	ActionArgsHash           string `json:"action_args_hash"`
	ActionArgsSummary        string `json:"action_args_summary,omitempty"`
	Reason                   string `json:"reason,omitempty"`
	Status                   string `json:"status"`
	ApproverMembershipUUID   string `json:"approver_membership_uuid,omitempty"`
	DecisionNote             string `json:"decision_note,omitempty"`
	MandateExpiresAt         string `json:"mandate_expires_at,omitempty"`
	DecidedAt                string `json:"decided_at,omitempty"`
	ConsumedAt               string `json:"consumed_at,omitempty"`
	ExpiresAt                string `json:"expires_at,omitempty"`
	CreatedAt                string `json:"created_at,omitempty"`
}

// AgentActionApprovalApproveResponse 镜像 AgentActionApprovalApproveResp。
type AgentActionApprovalApproveResponse struct {
	Approval         AgentActionApprovalResponse `json:"approval"`
	MandateToken     string                      `json:"mandate_token"`
	MandateExpiresAt string                      `json:"mandate_expires_at,omitempty"`
}

// ListMyApprovals GET /v1/user/agent-approvals：查询待我审批的高危动作列表。
func (n *ApprovalsClient) ListMyApprovals(ctx context.Context, status string) ([]AgentActionApprovalResponse, error) {
	var q url.Values
	if status != "" {
		q = url.Values{"status": []string{status}}
	}
	var resp wire.ListData[AgentActionApprovalResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/agent-approvals", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// ApproveMyAction POST /v1/user/agent-approvals/{approvalUUID}/approve：批准动作并签发一次性 Mandate。
func (n *ApprovalsClient) ApproveMyAction(ctx context.Context, approvalUUID, decisionNote string) (*AgentActionApprovalApproveResponse, error) {
	body := map[string]any{}
	if decisionNote != "" {
		body["decision_note"] = decisionNote
	}
	var resp AgentActionApprovalApproveResponse
	path := "/v1/user/agent-approvals/" + url.PathEscape(approvalUUID) + "/approve"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RejectMyAction POST /v1/user/agent-approvals/{approvalUUID}/reject：拒绝动作审批单。
func (n *ApprovalsClient) RejectMyAction(ctx context.Context, approvalUUID, decisionNote string) (*AgentActionApprovalResponse, error) {
	body := map[string]any{}
	if decisionNote != "" {
		body["decision_note"] = decisionNote
	}
	var resp AgentActionApprovalResponse
	path := "/v1/user/agent-approvals/" + url.PathEscape(approvalUUID) + "/reject"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
