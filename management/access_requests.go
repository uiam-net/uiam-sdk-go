package management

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
// status = PENDING/APPROVED/REJECTED/CANCELLED）。target_* 携带 JIT 目标侧
// 信息：target_subject_type（USER/AGENT）、target_membership_uuid（null 表示
// 与 requester 相同）、target_member 获权成员快照；expires_at/revoked_at 为
// JIT 临时授权生命周期（expires_at null 表示永久）。
type AccessRequestResponse struct {
	UUID                 string           `json:"uuid"`
	Status               string           `json:"status"`
	Role                 *RoleRef         `json:"role"`
	Requester            *MemberRef       `json:"requester"`
	Justification        string           `json:"justification"`
	Approver             *MemberRef       `json:"approver"`
	DecisionNote         string           `json:"decision_note"`
	DecidedAt            string           `json:"decided_at"`
	CreatedAt            string           `json:"created_at"`
	TargetSubjectType    string           `json:"target_subject_type"`
	TargetMembershipUUID string           `json:"target_membership_uuid"`
	TargetMember         *TargetMemberRef `json:"target_member"`
	ExpiresAt            string           `json:"expires_at"`
	RevokedAt            string           `json:"revoked_at"`
}

// TargetMemberRef 是获权成员快照（W4：申请时点展示性冗余，主体人/数字员工
// 共用；旧数据快照列未采集时仅 uuid 兜底——四字段均可空，omitempty 跟随）。
type TargetMemberRef struct {
	UUID        string `json:"uuid,omitempty"`
	Username    string `json:"username,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	DeptName    string `json:"dept_name,omitempty"`
}

// AccessRequestDecisionRequest 是 approve/reject 的请求体（decisionNote 可空）。
type AccessRequestDecisionRequest struct {
	DecisionNote string `json:"decision_note,omitempty"`
}

// AccessRequests GET /admv1/access-requests（租户访问申请分页；status 可选
// PENDING/APPROVED/REJECTED/CANCELLED）。
func (n *AccessRequestsClient) List(ctx context.Context, status string, pq rest.PageQuery) (*rest.PageResult[AccessRequestResponse], error) {
	q := mergeQuery(pq, [][2]string{{"status", status}})
	var resp rest.PageResult[AccessRequestResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/access-requests", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ApproveAccessRequest POST /admv1/access-requests/{uuid}/approve（批准并分配
// 角色；不能审批自己发起的申请）。
func (n *AccessRequestsClient) Approve(ctx context.Context, uuid, decisionNote string) (*AccessRequestResponse, error) {
	return n.decideAccessRequest(ctx, "approve", uuid, decisionNote)
}

// RejectAccessRequest POST /admv1/access-requests/{uuid}/reject（拒绝，仅置态；
// 不能审批自己发起的申请）。
func (n *AccessRequestsClient) Reject(ctx context.Context, uuid, decisionNote string) (*AccessRequestResponse, error) {
	return n.decideAccessRequest(ctx, "reject", uuid, decisionNote)
}

func (n *AccessRequestsClient) decideAccessRequest(ctx context.Context, action, uuid, decisionNote string) (*AccessRequestResponse, error) {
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
