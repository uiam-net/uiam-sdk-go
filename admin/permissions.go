package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ---- 空间权限目录 + 权限描述 AI / 推荐 / 使用分析
// （uiam-authz TenantPermissionController 等）----

// SpacePermissionItem 是批量登记的单条权限定义（服务端 PermissionCreateReq
// 子集；幂等键 = code，Type：menu|button|api|data，缺省 api）。
type SpacePermissionItem struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
}

// batchImportRequest 是 POST /admv1/spaces/permissions/batch 的包键形态
// （R3 §1.1：{"items": [...]}）。
type batchImportRequest struct {
	Items []SpacePermissionItem `json:"items"`
}

// BatchImportPermissionsResult 是 POST /admv1/spaces/permissions/batch 的响应
// （服务端 PermissionBatchImportResp：逐条结果，单条失败不阻断其余）。
type BatchImportPermissionsResult struct {
	Total   int                   `json:"total"`
	Created int                   `json:"created"`
	Existed int                   `json:"existed"`
	Failed  int                   `json:"failed"`
	Items   []BatchImportItemResp `json:"items"`
}

// BatchImportItemResp 是单条登记结果（status：CREATED / EXISTED / FAILED）。
type BatchImportItemResp struct {
	Code         string `json:"code"`
	Status       string `json:"status"`
	PermissionID string `json:"permission_id"`
}

// PermissionDescriptionGenerateRequest 是 POST
// /admv1/spaces/permissions/descriptions/generate 的请求体。
type PermissionDescriptionGenerateRequest struct {
	Type     string `json:"type,omitempty"`      // menu/button/api/data，空 = 不过滤
	MaxCount int    `json:"max_count,omitempty"` // 服务端钳 1..200
}

// PermissionDescriptionSuggestionItem 是单条生成建议（GENERATED/FAILED）。
type PermissionDescriptionSuggestionItem struct {
	PermissionID         string `json:"permission_id"`
	Code                 string `json:"code"`
	Name                 string `json:"name"`
	SuggestedDescription string `json:"suggested_description"`
	Status               string `json:"status"`
	Message              string `json:"message"`
}

// PermissionDescriptionSuggestionResponse 是描述生成建议（fixtures
// admin/PermissionDescriptionSuggestionResp.json；只读不落库）。
type PermissionDescriptionSuggestionResponse struct {
	Total     int                                    `json:"total"`
	Generated int                                    `json:"generated"`
	Failed    int                                    `json:"failed"`
	Items     []*PermissionDescriptionSuggestionItem `json:"items"`
}

// PermissionDescriptionApplyItem 是待回写的确认建议。
type PermissionDescriptionApplyItem struct {
	PermissionID string `json:"permission_id"`
	Description  string `json:"description"`
}

// PermissionDescriptionApplyRequest 是 POST
// /admv1/spaces/permissions/descriptions/apply 的请求体。
type PermissionDescriptionApplyRequest struct {
	Items []*PermissionDescriptionApplyItem `json:"items"`
}

// PermissionDescriptionApplyItemResult 是逐条应用结果（FAILED 不是异常）。
type PermissionDescriptionApplyItemResult struct {
	PermissionID string `json:"permission_id"`
	Code         string `json:"code"`
	Status       string `json:"status"`
	Message      string `json:"message"`
}

// PermissionDescriptionApplyResponse 是描述回写结果（fixtures
// admin/PermissionDescriptionApplyResp.json）。
type PermissionDescriptionApplyResponse struct {
	Total   int                                     `json:"total"`
	Updated int                                     `json:"updated"`
	Failed  int                                     `json:"failed"`
	Items   []*PermissionDescriptionApplyItemResult `json:"items"`
}

// PermissionExplainRequest 是 POST /admv1/permissions/explain 的请求体
// （user_id = 成员 uuid）。
type PermissionExplainRequest struct {
	UserID string `json:"user_id"`
}

// PermissionExplainResponse 是用户权限 AI 解释（fixtures
// admin/PermissionExplainResp.json；系统当前配置描述，非授权决策）。
type PermissionExplainResponse struct {
	UserID      string `json:"user_id"`
	UserName    string `json:"user_name"`
	Explanation string `json:"explanation"`
	Disclaimer  string `json:"disclaimer"`
}

// AgentToolDescriptionSuggestionItem 是单条 MCP 工具描述建议。
type AgentToolDescriptionSuggestionItem struct {
	ToolID               string `json:"tool_id"`
	Name                 string `json:"name"`
	DisplayName          string `json:"display_name"`
	SuggestedDescription string `json:"suggested_description"`
	Status               string `json:"status"`
	Message              string `json:"message"`
}

// AgentToolDescriptionSuggestionResponse 是 POST
// /admv1/agent-tools/descriptions/generate 的响应（fixtures
// admin/AgentToolDescriptionSuggestionResp.json）。
type AgentToolDescriptionSuggestionResponse struct {
	Total     int                                   `json:"total"`
	Generated int                                   `json:"generated"`
	Failed    int                                   `json:"failed"`
	Items     []*AgentToolDescriptionSuggestionItem `json:"items"`
}

// PermissionBrief 是推荐结果中的权限简报（uuid 键控）。
type PermissionBrief struct {
	UUID string `json:"uuid"`
	Code string `json:"code"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// PermissionRecommendationItem 是单条推荐（权限 + 理由）。
type PermissionRecommendationItem struct {
	Permission *PermissionBrief `json:"permission"`
	Reason     string           `json:"reason"`
}

// PermissionRecommendationResponse 是 POST /admv1/permissions/recommendations
// 的响应（fixtures admin/PermissionRecommendationResp.json；保存走既有赋权接口）。
type PermissionRecommendationResponse struct {
	Requirement     string                          `json:"requirement"`
	Summary         string                          `json:"summary"`
	Recommendations []*PermissionRecommendationItem `json:"recommendations"`
	ConsideredCount int                             `json:"considered_count"`
	Truncated       bool                            `json:"truncated"`
	Disclaimer      string                          `json:"disclaimer"`
	Status          string                          `json:"status"`
}

// PermissionUsageAnalysisResponse 是权限使用分析行（fixtures
// admin/PermissionUsageAnalysisResp.json；ACTIVE/DORMANT/NEVER_USED）。
type PermissionUsageAnalysisResponse struct {
	PermissionUUID    string `json:"permission_uuid"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Type              string `json:"type"`
	Category          string `json:"category"`
	Method            string `json:"method"`
	Path              string `json:"path"`
	RoleCount         int    `json:"role_count"`
	TotalUseCount     int64  `json:"total_use_count"`
	MemberCount       int    `json:"member_count"`
	ActiveMemberCount int    `json:"active_member_count"`
	LastUsedAt        string `json:"last_used_at"`
	UsageStatus       string `json:"usage_status"`
}

// PermissionUsageSummaryResponse 是 GET /admv1/permission-usage/summary 的响应
// （fixtures admin/PermissionUsageSummaryResp.json）。
type PermissionUsageSummaryResponse struct {
	WindowDays                int `json:"window_days"`
	BoundPermissionCount      int `json:"bound_permission_count"`
	ActiveCount               int `json:"active_count"`
	DormantCount              int `json:"dormant_count"`
	NeverUsedCount            int `json:"never_used_count"`
	UnattributedEndpointCount int `json:"unattributed_endpoint_count"`
}

// BatchImportPermissions POST /admv1/spaces/permissions/batch（外部系统权限目录
// 批量登记进当前空间——宿主预配产品权限目录的标准通道，幂等键 code）。
// 守卫码 tenant:permission:create。
func (n *AdminNamespace) BatchImportPermissions(ctx context.Context, spaceUUID string,
	items []SpacePermissionItem) (*BatchImportPermissionsResult, error) {
	var resp BatchImportPermissionsResult
	if err := n.c.DoWithHeaders(ctx, http.MethodPost, "/admv1/spaces/permissions/batch", nil,
		map[string]string{"X-Space-Id": spaceUUID},
		&batchImportRequest{Items: items}, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GeneratePermissionDescriptions POST
// /admv1/spaces/permissions/descriptions/generate（批量生成中文描述建议；只读，
// 必带 X-Space-Id；未配置服务端 uiam.ai.llm 时报 AI_NOT_CONFIGURED HTTP 400）。
func (n *AdminNamespace) GeneratePermissionDescriptions(ctx context.Context, req *PermissionDescriptionGenerateRequest) (*PermissionDescriptionSuggestionResponse, error) {
	var resp PermissionDescriptionSuggestionResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/spaces/permissions/descriptions/generate", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ApplyPermissionDescriptions POST
// /admv1/spaces/permissions/descriptions/apply（把确认过的建议批量写回；
// HTTP 200 但条目 status=FAILED 不是异常）。
func (n *AdminNamespace) ApplyPermissionDescriptions(ctx context.Context, req *PermissionDescriptionApplyRequest) (*PermissionDescriptionApplyResponse, error) {
	var resp PermissionDescriptionApplyResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/spaces/permissions/descriptions/apply", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ExplainUserPermissions POST /admv1/permissions/explain（用户权限 AI 解释，
// 只读不落库）。
func (n *AdminNamespace) ExplainUserPermissions(ctx context.Context, req *PermissionExplainRequest) (*PermissionExplainResponse, error) {
	var resp PermissionExplainResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/permissions/explain", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RecommendPermissions POST /admv1/permissions/recommendations（权限集推荐，
// 只读；保存仍走赋权接口）。
func (n *AdminNamespace) RecommendPermissions(ctx context.Context, requirement string) (*PermissionRecommendationResponse, error) {
	var resp PermissionRecommendationResponse
	body := map[string]string{"requirement": requirement}
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/permissions/recommendations", nil, body, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GenerateAgentToolDescriptions POST /admv1/agent-tools/descriptions/generate
// （MCP 工具描述批量建议，只读；请求体为空对象）。
func (n *AdminNamespace) GenerateAgentToolDescriptions(ctx context.Context) (*AgentToolDescriptionSuggestionResponse, error) {
	var resp AgentToolDescriptionSuggestionResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/agent-tools/descriptions/generate", nil, &struct{}{}, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// PermissionUsageAnalysis GET /admv1/permission-usage/analysis（权限使用分析，
// 只读；days 服务端默认 30、钳 1..365，status 可选筛选，排序固定僵尸优先）。
func (n *AdminNamespace) PermissionUsageAnalysis(ctx context.Context, days int, status string, pq rest.PageQuery) (*rest.PageResult[PermissionUsageAnalysisResponse], error) {
	q := mergeQuery(pq, [][2]string{{"days", itoa(days)}, {"status", status}})
	var resp rest.PageResult[PermissionUsageAnalysisResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/permission-usage/analysis", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// PermissionUsageSummary GET /admv1/permission-usage/summary（权限使用汇总，
// 只读；状态计数 + 未归因端点数）。
func (n *AdminNamespace) PermissionUsageSummary(ctx context.Context, days int) (*PermissionUsageSummaryResponse, error) {
	q := url.Values{}
	if days > 0 {
		q.Set("days", strconv.Itoa(days))
	}
	var resp PermissionUsageSummaryResponse
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/permission-usage/summary", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
