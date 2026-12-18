package management

import (
	"context"
	"net/http"
	"net/url"
)

// ---- AI 治理洞察：标签建议 / 安全摘要 / 告警调查 / 审计与身份 NL 查询 /
// Agent 工具调用解读 / 离职交接 / 行为基线 ----

// MemberTagOption 是标签可选项。
type MemberTagOption struct {
	UUID  string `json:"uuid"`
	Label string `json:"label"`
}

// MemberTagFieldSuggestion 是单字段的标签建议。
type MemberTagFieldSuggestion struct {
	FieldID   string             `json:"field_id"`
	FieldName string             `json:"field_name"`
	Options   []*MemberTagOption `json:"options"`
}

// MemberTagSuggestionResponse 是 POST /admv1/users/{id}/tag-suggestions 的
// 响应（fixtures admin/MemberTagSuggestionResp.json；只读，确认后由消费方自行处理）。
type MemberTagSuggestionResponse struct {
	MemberID   string                      `json:"member_id"`
	MemberName string                      `json:"member_name"`
	Tags       []*MemberTagFieldSuggestion `json:"tags"`
}

// AlertInvestigationResponse 是 POST /admv1/security-alerts/{id}/investigate
// 的响应（fixtures admin/AlertInvestigationResp.json；只读，处置走既有接口）。
type AlertInvestigationResponse struct {
	AlertID         string   `json:"alert_id"`
	AlertType       string   `json:"alert_type"`
	Severity        string   `json:"severity"`
	Username        string   `json:"username"`
	Summary         string   `json:"summary"`
	Recommendations []string `json:"recommendations"`
	Disclaimer      string   `json:"disclaimer"`
	Status          string   `json:"status"`
}

// SecurityDigestResponse 是 POST /admv1/security-digest 的响应（fixtures
// admin/SecurityDigestResp.json；确定性 metrics 与 LLM 叙述同屏）。
type SecurityDigestResponse struct {
	WindowDays     int      `json:"window_days"`
	GeneratedAt    string   `json:"generated_at"`
	Digest         string   `json:"digest"`
	FocusItems     []string `json:"focus_items"`
	AlertsTotal    int      `json:"alerts_total"`
	AlertsOpen     int      `json:"alerts_open"`
	FailedLogins   int      `json:"failed_logins"`
	AlertsCritical int      `json:"alerts_critical"`
	AlertsHigh     int      `json:"alerts_high"`
	AlertsMedium   int      `json:"alerts_medium"`
	AlertsLow      int      `json:"alerts_low"`
	Disclaimer     string   `json:"disclaimer"`
	Status         string   `json:"status"`
}

// AuditInterpretedQuery 是审计 NL 查询钳制后的结构化参数回显。
type AuditInterpretedQuery struct {
	AuditType string `json:"audit_type"`
	Action    string `json:"action"`
	Result    string `json:"result"`
	Module    string `json:"module"`
	Keyword   string `json:"keyword"`
	Username  string `json:"username"`
	HoursBack int    `json:"hours_back"`
	Limit     int    `json:"limit"`
}

// AuditLogBrief 是日志条目 Brief（uuid 键控，子集视图）。
type AuditLogBrief struct {
	UUID        string `json:"uuid"`
	CreatedAt   string `json:"created_at"`
	AuditType   string `json:"audit_type"`
	Action      string `json:"action"`
	Module      string `json:"module"`
	Username    string `json:"username"`
	Result      string `json:"result"`
	ClientIP    string `json:"client_ip"`
	Description string `json:"description"`
}

// AuditNaturalQueryResponse 是 POST /admv1/audit-logs/nl-query 的响应（fixtures
// admin/AuditNaturalQueryResp.json；LLM 仅翻译受限查询参数，结果行为真实审计查询）。
type AuditNaturalQueryResponse struct {
	Question    string                `json:"question"`
	Interpreted AuditInterpretedQuery `json:"interpreted"`
	Total       int64                 `json:"total"`
	Logs        []*AuditLogBrief      `json:"logs"`
	Disclaimer  string                `json:"disclaimer"`
	Status      string                `json:"status"`
}

// IdentityInterpretedQuery 是身份 NL 查询的意图与参数回显
// （GENERATED = 已执行；UNMAPPED = 无法映射）。
type IdentityInterpretedQuery struct {
	Intent    string `json:"intent"`
	Keyword   string `json:"keyword"`
	Days      *int   `json:"days"`
	LabelCode string `json:"label_code"`
	Limit     int    `json:"limit"`
}

// IdentityMemberBrief 是成员 Brief（last_login_at 仅 DORMANT_MEMBERS、
// labels 仅 RISK_LABEL_MEMBERS）。
type IdentityMemberBrief struct {
	UUID           string   `json:"uuid"`
	Username       string   `json:"username"`
	DisplayName    string   `json:"display_name"`
	MemberType     string   `json:"member_type"`
	Status         *int     `json:"status"`
	LastLoginAt    string   `json:"last_login_at"`
	LastActivityAt string   `json:"last_activity_at"`
	ActivityStatus string   `json:"activity_status"`
	Labels         []string `json:"labels"`
}

// IdentityNaturalQueryResponse 是 POST /admv1/identity/nl-query 的响应（fixtures
// admin/IdentityNaturalQueryResp.json；确定性 SQL 执行，零写入）。
type IdentityNaturalQueryResponse struct {
	TelemetryMissingCount *int64                   `json:"telemetry_missing_count"`
	Question              string                   `json:"question"`
	Interpreted           IdentityInterpretedQuery `json:"interpreted"`
	Total                 int64                    `json:"total"`
	Results               []*IdentityMemberBrief   `json:"results"`
	Disclaimer            string                   `json:"disclaimer"`
	Status                string                   `json:"status"`
}

// AgentToolCount 是工具调用计数。
type AgentToolCount struct {
	Tool  string `json:"tool"`
	Count int    `json:"count"`
}

// AgentToolCallBrief 是最近调用 Brief。
type AgentToolCallBrief struct {
	Tool         string `json:"tool"`
	Result       string `json:"result"`
	ErrorMessage string `json:"error_message"`
	OccurredAt   string `json:"occurred_at"`
	DurationMs   *int64 `json:"duration_ms"`
}

// AgentToolCallDigestResponse 是 POST /admv1/agents/{uuid}/tool-call-digest 的
// 响应（fixtures admin/AgentToolCallDigestResp.json；确定性聚合 + LLM 治理叙事）。
type AgentToolCallDigestResponse struct {
	AgentID         string                `json:"agent_id"`
	AgentName       string                `json:"agent_name"`
	ClientID        string                `json:"client_id"`
	WindowDays      int                   `json:"window_days"`
	TotalCalls      int64                 `json:"total_calls"`
	ConsideredCount int                   `json:"considered_count"`
	Truncated       bool                  `json:"truncated"`
	SuccessCount    int64                 `json:"success_count"`
	FailureCount    int64                 `json:"failure_count"`
	TopTools        []*AgentToolCount     `json:"top_tools"`
	RecentCalls     []*AgentToolCallBrief `json:"recent_calls"`
	Digest          string                `json:"digest"`
	RiskItems       []string              `json:"risk_items"`
	Disclaimer      string                `json:"disclaimer"`
	Status          string                `json:"status"`
}

// OffboardingApiKeyItem 是离职盘点中的 API Key 项。
type OffboardingApiKeyItem struct {
	Name   string `json:"name"`
	Prefix string `json:"prefix"`
	Status *int   `json:"status"`
}

// OffboardingDepartmentItem 是离职盘点中其领导的部门项。
type OffboardingDepartmentItem struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// OffboardingBindingItem 是离职盘点中的身份绑定项。
type OffboardingBindingItem struct {
	ConnectorType string `json:"connector_type"`
	AccountLabel  string `json:"account_label"`
}

type OffboardingSuccessor struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type OffboardingAgent struct {
	UUID             string                `json:"uuid"`
	Code             string                `json:"code"`
	Name             string                `json:"name"`
	LifecycleStatus  string                `json:"lifecycle_status"`
	Responsibilities []string              `json:"responsibilities"`
	Successor        *OffboardingSuccessor `json:"successor"`
}

type OffboardingApproval struct {
	UUID             string   `json:"uuid"`
	AgentUUID        *string  `json:"agent_uuid"`
	ToolName         string   `json:"tool_name"`
	ExpiresAt        string   `json:"expires_at"`
	Responsibilities []string `json:"responsibilities"`
}

// OffboardingChecklistResponse 是 POST
// /admv1/users/{uuid}/offboarding-checklist 的响应（fixtures
// admin/OffboardingChecklistResp.json；确定性资产盘点 + LLM 移交叙事）。
type OffboardingChecklistResponse struct {
	UserID            string                       `json:"user_id"`
	Username          string                       `json:"username"`
	DisplayName       string                       `json:"display_name"`
	Roles             []*PermissionCodeName        `json:"roles"`
	ApiKeys           []*OffboardingApiKeyItem     `json:"api_keys"`
	LedDepartments    []*OffboardingDepartmentItem `json:"led_departments"`
	IdentityBindings  []*OffboardingBindingItem    `json:"identity_bindings"`
	BindingsAvailable bool                         `json:"bindings_available"`
	Agents            []OffboardingAgent           `json:"agents"`
	PendingApprovals  []OffboardingApproval        `json:"pending_approvals"`
	Summary           string                       `json:"summary"`
	RiskItems         []string                     `json:"risk_items"`
	Disclaimer        string                       `json:"disclaimer"`
	Status            string                       `json:"status"`
}

// ActivityActionCount 是行为计数（action 维度）。
type ActivityActionCount struct {
	Action string `json:"action"`
	Count  int    `json:"count"`
}

// ActivityModuleCount 是行为计数（module 维度）。
type ActivityModuleCount struct {
	Module string `json:"module"`
	Count  int    `json:"count"`
}

// ActivityWindowStats 是观察窗行为统计。
type ActivityWindowStats struct {
	TotalActions    int64                  `json:"total_actions"`
	SuccessCount    int                    `json:"success_count"`
	FailureCount    int                    `json:"failure_count"`
	FailureRate     *float64               `json:"failure_rate"`
	DistinctModules int                    `json:"distinct_modules"`
	DistinctIPs     int                    `json:"distinct_ips"`
	OffHoursCount   int                    `json:"off_hours_count"`
	TopActions      []*ActivityActionCount `json:"top_actions"`
	TopModules      []*ActivityModuleCount `json:"top_modules"`
}

// UserActivityDigestResponse 是 POST /admv1/audit-logs/activity-digest 的响应
// （fixtures admin/UserActivityDigestResp.json；当前窗口 vs 自身历史基线）。
type UserActivityDigestResponse struct {
	UserID             string              `json:"user_id"`
	Username           string              `json:"username"`
	DisplayName        string              `json:"display_name"`
	BaselineDays       int                 `json:"baseline_days"`
	CurrentDays        int                 `json:"current_days"`
	Baseline           ActivityWindowStats `json:"baseline"`
	Current            ActivityWindowStats `json:"current"`
	CurrentConsidered  int                 `json:"current_considered"`
	CurrentTruncated   bool                `json:"current_truncated"`
	BaselineConsidered int                 `json:"baseline_considered"`
	BaselineTruncated  bool                `json:"baseline_truncated"`
	Findings           string              `json:"findings"`
	RiskItems          []string            `json:"risk_items"`
	Disclaimer         string              `json:"disclaimer"`
	Status             string              `json:"status"`
}

// SuggestMemberTags POST /admv1/users/{id}/tag-suggestions（员工标签 AI 建议，
// 只读；确认后走既有 PUT /admv1/users/{id}/attribute-values 回写）。
func (n *InsightsClient) MemberTags(ctx context.Context, memberID string) (*MemberTagSuggestionResponse, error) {
	var resp MemberTagSuggestionResponse
	path := "/admv1/users/" + url.PathEscape(memberID) + "/tag-suggestions"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// InvestigateSecurityAlert POST /admv1/security-alerts/{id}/investigate（告警
// LLM 调查摘要，只读；处置仍走既有处置接口）。
func (n *InsightsClient) Alert(ctx context.Context, alertID string) (*AlertInvestigationResponse, error) {
	var resp AlertInvestigationResponse
	path := "/admv1/security-alerts/" + url.PathEscape(alertID) + "/investigate"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GenerateSecurityDigest POST /admv1/security-digest（租户安全摘要，只读；
// days<=0 时不携带，服务端默认 7、钳 1-90）。
func (n *InsightsClient) SecurityDigest(ctx context.Context, days int) (*SecurityDigestResponse, error) {
	var resp SecurityDigestResponse
	var body any
	if days > 0 {
		body = map[string]int{"days": days}
	}
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/security-digest", nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AuditNaturalQuery POST /admv1/audit-logs/nl-query（审计日志自然语言查询，
// 只读；LLM 翻译受限查询参数，结果行为真实审计查询）。
func (n *InsightsClient) AuditNL(ctx context.Context, question string) (*AuditNaturalQueryResponse, error) {
	var resp AuditNaturalQueryResponse
	body := map[string]string{"question": question}
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/audit-logs/nl-query", nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// IdentityNaturalQuery POST /admv1/identity/nl-query（身份域自然语言查询，
// 只读；无法映射时 status=UNMAPPED）。
func (n *InsightsClient) IdentityNL(ctx context.Context, question string) (*IdentityNaturalQueryResponse, error) {
	var resp IdentityNaturalQueryResponse
	body := map[string]string{"question": question}
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/identity/nl-query", nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DigestAgentToolCalls POST /admv1/agents/{uuid}/tool-call-digest（Agent 工具
// 调用轨迹解读，只读；days<=0 时不携带，服务端默认 7、钳 1-90）。
func (n *InsightsClient) AgentToolCalls(ctx context.Context, agentUUID string, days int) (*AgentToolCallDigestResponse, error) {
	var resp AgentToolCallDigestResponse
	var body any
	if days > 0 {
		body = map[string]int{"days": days}
	}
	path := "/admv1/agents/" + url.PathEscape(agentUUID) + "/tool-call-digest"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GenerateOffboardingChecklist POST
// /admv1/users/{uuid}/offboarding-checklist（离职交接检查单，只读；处置仍走
// suspend 等既有端点）。
func (n *InsightsClient) Offboarding(ctx context.Context, userUUID string) (*OffboardingChecklistResponse, error) {
	var resp OffboardingChecklistResponse
	path := "/admv1/users/" + url.PathEscape(userUUID) + "/offboarding-checklist"
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GenerateUserActivityDigest POST /admv1/audit-logs/activity-digest（用户行为
// 基线解读，只读；baselineDays/currentDays<=0 时不携带）。
func (n *InsightsClient) ActivityDigest(ctx context.Context, userID string, baselineDays, currentDays int) (*UserActivityDigestResponse, error) {
	var resp UserActivityDigestResponse
	body := map[string]any{"user_id": userID}
	if baselineDays > 0 {
		body["baseline_days"] = baselineDays
	}
	if currentDays > 0 {
		body["current_days"] = currentDays
	}
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/audit-logs/activity-digest", nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
