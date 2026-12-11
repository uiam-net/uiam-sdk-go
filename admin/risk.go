package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// ---- 成员风险画像（uiam-audit RiskProfileController / DepartureSignalController）----

// RiskSignalFactor 是画像信号因子。
type RiskSignalFactor struct {
	Code     string `json:"code"`
	Weight   int    `json:"weight"`
	Detail   string `json:"detail"`
	RaisedAt string `json:"raised_at"`
}

// RiskLabelResponse 是成员风险标签（fixtures admin/RiskLabelResp.json；
// source = RULE 规则自动 / MANUAL 人工；evidence 为任意 JSON，透传）。
type RiskLabelResponse struct {
	ID               string `json:"id"`
	MemberID         string `json:"member_id"`
	Username         string `json:"username"`
	LabelCode        string `json:"label_code"`
	LabelDescription string `json:"label_description"`
	Source           string `json:"source"`
	Reason           string `json:"reason"`
	Evidence         any    `json:"evidence"`
	Active           bool   `json:"active"`
	RaisedAt         string `json:"raised_at"`
	ClearedAt        string `json:"cleared_at"`
	ExpiresAt        string `json:"expires_at"`
	CreatedAt        string `json:"created_at"`
}

// RiskProfileResponse 是成员风险画像（fixtures admin/RiskProfileResp.json）。
type RiskProfileResponse struct {
	ID           string               `json:"id"`
	MemberID     string               `json:"member_id"`
	Username     string               `json:"username"`
	DisplayName  string               `json:"display_name"`
	CurrentScore int                  `json:"current_score"`
	RiskLevel    string               `json:"risk_level"` // LOW / MEDIUM / HIGH / CRITICAL
	Signals      []*RiskSignalFactor  `json:"signals"`
	Labels       []*RiskLabelResponse `json:"labels"`
	LastEventAt  string               `json:"last_event_at"`
	ComputedAt   string               `json:"computed_at"`
	CreatedAt    string               `json:"created_at"`
	UpdatedAt    string               `json:"updated_at"`
}

// RiskFactor 是风险解释因子。
type RiskFactor struct {
	Code   string `json:"code"`
	Label  string `json:"label"`
	Detail string `json:"detail"`
}

// RiskExplanationResponse 是 POST /admv1/risk-profiles/{uuid}/explanation 的
// 响应（fixtures admin/RiskExplanationResp.json；source = LLM / TEMPLATE）。
type RiskExplanationResponse struct {
	MemberID        string        `json:"member_id"`
	Username        string        `json:"username"`
	RiskLevel       string        `json:"risk_level"`
	CurrentScore    int           `json:"current_score"`
	Summary         string        `json:"summary"`
	Factors         []*RiskFactor `json:"factors"`
	Recommendations []string      `json:"recommendations"`
	Source          string        `json:"source"`
	Disclaimer      string        `json:"disclaimer"`
}

// DepartureSignalRequest 是登记/覆盖离职信号的请求体（server
// CreateDepartureSignalReq；last_working_date 为 ISO-8601 日期 yyyy-MM-dd）。
type DepartureSignalRequest struct {
	LastWorkingDate string `json:"last_working_date"`
	Source          string `json:"source,omitempty"` // MANUAL（默认）/ HR_CONNECTOR
	Note            string `json:"note,omitempty"`
}

// DepartureSignalResponse 是离职信号（fixtures admin/DepartureSignalResp.json；
// 每成员一条，PUT 为登记/覆盖语义，DELETE 软删撤销监控）。
type DepartureSignalResponse struct {
	ID              string `json:"id"`
	MemberID        string `json:"member_id"`
	Username        string `json:"username"`
	LastWorkingDate string `json:"last_working_date"`
	Source          string `json:"source"`
	Note            string `json:"note"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

// RiskProfiles GET /admv1/risk-profiles（成员风险画像分页，默认按 current_score
// 降序；路径证据 server RiskProfileController @GetMapping("/admv1/risk-profiles")）。
func (n *AdminNamespace) RiskProfiles(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[RiskProfileResponse], error) {
	var resp rest.PageResult[RiskProfileResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/risk-profiles", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RiskProfile GET /admv1/risk-profiles/{uuid}（画像详情，含生效信号与标签）。
func (n *AdminNamespace) RiskProfile(ctx context.Context, uuid string) (*RiskProfileResponse, error) {
	var resp RiskProfileResponse
	path := "/admv1/risk-profiles/" + url.PathEscape(uuid)
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RiskProfileLabels GET /admv1/risk-profiles/{uuid}/labels（成员当前生效风险
// 标签，裸数组）。
func (n *AdminNamespace) RiskProfileLabels(ctx context.Context, uuid string) ([]*RiskLabelResponse, error) {
	var resp []*RiskLabelResponse
	path := "/admv1/risk-profiles/" + url.PathEscape(uuid) + "/labels"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}

// ExplainRiskProfile POST /admv1/risk-profiles/{uuid}/explanation（AI 风险解释，
// 只读不落库；LLM 未配置时返回模板解释，source 字段区分）。
func (n *AdminNamespace) ExplainRiskProfile(ctx context.Context, uuid string) (*RiskExplanationResponse, error) {
	var resp RiskExplanationResponse
	path := "/admv1/risk-profiles/" + url.PathEscape(uuid) + "/explanation"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpsertDepartureSignal PUT /admv1/risk-profiles/{memberUuid}/departure-signal
// （登记/覆盖离职信号：开启离职监控窗口、挂 DEPARTING 标签；每成员一条）。
func (n *AdminNamespace) UpsertDepartureSignal(ctx context.Context, memberUUID string, req *DepartureSignalRequest) (*DepartureSignalResponse, error) {
	var resp DepartureSignalResponse
	path := "/admv1/risk-profiles/" + url.PathEscape(memberUUID) + "/departure-signal"
	if err := n.c.Do(ctx, http.MethodPut, path, nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DepartureSignal GET /admv1/risk-profiles/{memberUuid}/departure-signal（查询
// 离职信号）。
func (n *AdminNamespace) DepartureSignal(ctx context.Context, memberUUID string) (*DepartureSignalResponse, error) {
	var resp DepartureSignalResponse
	path := "/admv1/risk-profiles/" + url.PathEscape(memberUUID) + "/departure-signal"
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteDepartureSignal DELETE /admv1/risk-profiles/{memberUuid}/departure-signal
// （撤销监控：软删，窗口与 DEPARTING 标签随之自动摘除）。
func (n *AdminNamespace) DeleteDepartureSignal(ctx context.Context, memberUUID string) error {
	path := "/admv1/risk-profiles/" + url.PathEscape(memberUUID) + "/departure-signal"
	return n.c.Do(ctx, http.MethodDelete, path, nil, nil, nil, true)
}
