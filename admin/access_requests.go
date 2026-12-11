package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// ---- 访问申请（access-request；管理面 /admv1）----

// RoleRef 是角色简引（uuid 键控；AccessRequest.role、RoleConflict.role_a/role_b
// 共用同一 wire 形状 {uuid,code,name}）。
type RoleRef struct {
	UUID string `json:"uuid"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// MemberRef 是成员简引（uuid 键控 + 用户名快照；AccessRequest.requester/approver、
// AclEntry.subject 共用同一 wire 形状 {uuid,username}）。
type MemberRef struct {
	UUID     string `json:"uuid"`
	Username string `json:"username"`
}

// AccessRequestResponse 是访问申请（fixtures admin/AccessRequestResp.json；
// status = PENDING/APPROVED/REJECTED/CANCELLED）。
type AccessRequestResponse struct {
	UUID          string     `json:"uuid"`
	Status        string     `json:"status"`
	Role          *RoleRef   `json:"role"`
	Requester     *MemberRef `json:"requester"`
	Justification string     `json:"justification"`
	Approver      *MemberRef `json:"approver"`
	DecisionNote  string     `json:"decision_note"`
	DecidedAt     string     `json:"decided_at"`
	CreatedAt     string     `json:"created_at"`
}

// AccessRequestDecisionRequest 是 approve/reject 的请求体（decisionNote 可空）。
type AccessRequestDecisionRequest struct {
	DecisionNote string `json:"decision_note,omitempty"`
}

// AccessRequests GET /admv1/access-requests（租户访问申请分页；status 可选
// PENDING/APPROVED/REJECTED/CANCELLED）。
func (n *AdminNamespace) AccessRequests(ctx context.Context, status string, pq rest.PageQuery) (*rest.PageResult[AccessRequestResponse], error) {
	q := mergeQuery(pq, [][2]string{{"status", status}})
	var resp rest.PageResult[AccessRequestResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/access-requests", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ApproveAccessRequest POST /admv1/access-requests/{uuid}/approve（批准并分配
// 角色；不能审批自己发起的申请）。
func (n *AdminNamespace) ApproveAccessRequest(ctx context.Context, uuid, decisionNote string) (*AccessRequestResponse, error) {
	return n.decideAccessRequest(ctx, "approve", uuid, decisionNote)
}

// RejectAccessRequest POST /admv1/access-requests/{uuid}/reject（拒绝，仅置态；
// 不能审批自己发起的申请）。
func (n *AdminNamespace) RejectAccessRequest(ctx context.Context, uuid, decisionNote string) (*AccessRequestResponse, error) {
	return n.decideAccessRequest(ctx, "reject", uuid, decisionNote)
}

func (n *AdminNamespace) decideAccessRequest(ctx context.Context, action, uuid, decisionNote string) (*AccessRequestResponse, error) {
	var resp AccessRequestResponse
	path := "/admv1/access-requests/" + url.PathEscape(uuid) + "/" + action
	var body any
	if decisionNote != "" {
		body = AccessRequestDecisionRequest{DecisionNote: decisionNote}
	}
	if err := n.c.Do(ctx, http.MethodPost, path, nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
