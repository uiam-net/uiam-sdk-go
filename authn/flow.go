package authn

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"fmt"
	"net/http"
	"net/url"
)

// 认证流程编排（服务端 FlowInstanceController，前缀 /v1/authn/flow-instances）。
//
// 状态机登录引擎：start() 创建会话拿到第一步（current_stage），按
// stage_type 渲染面板后 executeStage() 提交输入，循环直到 state 为
// COMPLETED（一次性令牌在 result）或 DENIED（denial_reason）；页面刷新 /
// 回跳用 Load() 恢复当前步骤。对齐 uiam-sdk-typescript FlowNamespace。

// FlowInstanceCreateRequest 是 POST /v1/authn/flow-instances 的请求体
// （全部可选：缺省时服务端按 client/租户解析默认 flow）。
type FlowInstanceCreateRequest struct {
	FlowSlug   string `json:"flow_slug,omitempty"`
	ClientID   string `json:"client_id,omitempty"`
	AppUUID    string `json:"app_uuid,omitempty"`
	TenantCode string `json:"tenant_code,omitempty"`
}

// StageExecuteRequest 是统一 execute 请求体：字段按当前 stage_type 校验，
// 无关注字段被服务端忽略。
type StageExecuteRequest struct {
	Identifier string `json:"identifier,omitempty"`
	Password   string `json:"password,omitempty"`
	TenantCode string `json:"tenant_code,omitempty"`
	Code       string `json:"code,omitempty"`
	FactorType string `json:"factor_type,omitempty"`
	Method     string `json:"method,omitempty"`
	FlowToken  string `json:"flow_token,omitempty"`
}

// FlowInstanceResponse 是 flow 会话状态
// （state: PENDING →（stages）→ COMPLETED / DENIED / EXPIRED）。
type FlowInstanceResponse struct {
	FlowToken      string                   `json:"flow_token"`
	State          string                   `json:"state"`
	Flow           FlowRefResponse          `json:"flow"`
	CurrentStage   *StageDescriptorResponse `json:"current_stage"`
	PassedEvidence []string                 `json:"passed_evidence"`
	Tenant         *FlowTenantRefResponse   `json:"tenant"`
	DenialReason   string                   `json:"denial_reason"`
	Result         *FlowTokenResultResponse `json:"result"`
}

// FlowRefResponse 是 flow 定义引用（FlowInstanceResponse.Flow）。
type FlowRefResponse struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Designation string `json:"designation"`
}

// FlowTenantRefResponse 是 {uuid,code,name} 租户候选
// （FlowInstanceResponse.Tenant / StagePayloadResponse.Tenants）。
type FlowTenantRefResponse struct {
	UUID string `json:"uuid"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// StageDescriptorResponse 是当前步骤描述（按 StageType 映射面板组件）。
type StageDescriptorResponse struct {
	BindingUUID string               `json:"binding_uuid"`
	StageType   string               `json:"stage_type"`
	Title       string               `json:"title"`
	Payload     StagePayloadResponse `json:"payload"`
}

// StagePayloadResponse 是各 stage_type 的渲染输入（引擎可增量加键，字段均可空）。
type StagePayloadResponse struct {
	ShowTenantCode    bool                     `json:"show_tenant_code"`
	MethodOptions     []*MethodOptionResponse  `json:"method_options"`
	FactorTypes       []string                 `json:"factor_types"`
	MaskDest          string                   `json:"mask_dest"`
	Tenants           []*FlowTenantRefResponse `json:"tenants"`
	Launch            *StageLaunchResponse     `json:"launch"`
	SpaceID           string                   `json:"space_id"`
	SelfSignupEnabled bool                     `json:"self_signup_enabled"`
	TenantLocked      bool                     `json:"tenant_locked"`
}

// MethodOptionResponse 是 METHOD_CHOOSER 入口项（ConnectorType 仅社交类 method 携带）。
type MethodOptionResponse struct {
	Type          string `json:"type"`
	Label         string `json:"label"`
	ConnectorType string `json:"connector_type"`
}

// StageLaunchResponse 是社交/扫码/Passkey 的启动信息（对齐 auth-url 响应形状）。
type StageLaunchResponse struct {
	Mode    string            `json:"mode"`
	AuthURL string            `json:"auth_url"`
	SDKURL  string            `json:"sdk_url"`
	State   string            `json:"state"`
	Params  map[string]string `json:"params"`
}

// FlowTokenResultResponse 是 state=COMPLETED 时一次性下发的令牌载荷
// （字段语义与老登录响应逐一等价）。
type FlowTokenResultResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int64     `json:"expires_in"`
	User         *UserInfo `json:"user"`
}

// FlowNamespace 认证流程编排（服务端 /v1/authn/flow-instances）。
//
// 路由匿名可访问——flow_token 即会话凭证，无 JWT；最终 token 在
// state=COMPLETED 的 result 中一次性下发，本命名空间**不隐式写入**
// TokenStorage（与 Kotlin/TS 镜像一致），需要持久化时由使用方调用
// client.Tokens().Set(instance.Result.AccessToken, ...)。
type FlowNamespace struct {
	c *rest.Client
}

// NewFlowNamespace 构造认证流程编排 namespace（集成员装配进 Client）。
func NewFlowNamespace(c *rest.Client) *FlowNamespace {
	return &FlowNamespace{c: c}
}

// Start POST /v1/authn/flow-instances — 创建会话（flow 解析 + 策略评估）
// 并获取第一步（PENDING）。req 为 nil 时按空对象创建（服务端解析默认 flow）。
func (n *FlowNamespace) Start(ctx context.Context, req *FlowInstanceCreateRequest) (*FlowInstanceResponse, error) {
	if req == nil {
		req = &FlowInstanceCreateRequest{}
	}
	var resp FlowInstanceResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/authn/flow-instances", nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Load GET /v1/authn/flow-instances/{flowToken} — 断点续登：页面刷新 /
// 回跳后恢复当前步骤（已完成会话返回 COMPLETED）。
func (n *FlowNamespace) Load(ctx context.Context, flowToken string) (*FlowInstanceResponse, error) {
	path := fmt.Sprintf("/v1/authn/flow-instances/%s", url.PathEscape(flowToken))
	var resp FlowInstanceResponse
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ExecuteStage POST /v1/authn/flow-instances/{flowToken}/stages/{bindingUUID} —
// 提交当前步骤输入；推进或完成（token 一次性下发）。
func (n *FlowNamespace) ExecuteStage(ctx context.Context, flowToken, bindingUUID string, req *StageExecuteRequest) (*FlowInstanceResponse, error) {
	path := fmt.Sprintf("/v1/authn/flow-instances/%s/stages/%s", url.PathEscape(flowToken), url.PathEscape(bindingUUID))
	var resp FlowInstanceResponse
	if err := n.c.Do(ctx, http.MethodPost, path, nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}
