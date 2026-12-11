package authn

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// 扫码登录（服务端 QrLoginController，前缀 /v1/authn/qr/sessions）。
//
// 展示端 CreateSession + PollSession 轮询；确认端（已登录设备）Confirm/Deny。
// 轮询到 status=CONFIRMED 且携带一次性 token 时自动写入 TokenStorage
// （对齐 TS SDK pollSession 行为）。wire snake_case
// （对齐 fixtures qrlogin/QrLoginSessionResp.json）。

// QrLoginSessionCreateRequest 是 POST /v1/authn/qr/sessions 的请求体，
// 全部可选（服务端把整个 body 视为可缺省）。tenantCode 置定时确认账号
// 必须同租户；缺省时确认采纳扫码方租户。
type QrLoginSessionCreateRequest struct {
	TenantCode string `json:"tenant_code,omitempty"`
	AppName    string `json:"app_name,omitempty"`
}

// QrLoginSessionResponse 是扫码会话状态（fixtures qrlogin/QrLoginSessionResp.json）。
//
// 状态机：PENDING → CONFIRMED（token 一次性领取，随后 CONSUMED）/ DENIED。
// token 仅首个 CONFIRMED 轮询响应携带；PENDING/DENIED/CONSUMED 为 null。
// flow 是认证 flow 会话 continuation（可选，nil=旧行为）：携带 flow_token
// 创建的会话在 CONFIRMED 轮询挂载推进后的 flow 会话；flow 为 PENDING/DENIED
// 时服务端硬置 token 为 null，最终 token 由 flow 会话 COMPLETED 响应下发。
type QrLoginSessionResponse struct {
	QrToken   string                `json:"qr_token"`
	QrContent string                `json:"qr_content"`
	ExpiresIn int64                 `json:"expires_in"`
	Status    string                `json:"status"`
	Token     *AuthTokenResponse    `json:"token"`
	AppName   string                `json:"app_name"`
	Flow      *FlowInstanceResponse `json:"flow"`
}

// QrLoginNamespace 扫码登录。
type QrLoginNamespace struct {
	c *rest.Client
}

// NewQrLoginNamespace 构造扫码登录 namespace（集成员装配进 Client）。
func NewQrLoginNamespace(c *rest.Client) *QrLoginNamespace {
	return &QrLoginNamespace{c: c}
}

// CreateSession POST /v1/authn/qr/sessions — 创建会话并取二维码内容
// （req 为 nil 时按空对象创建）。
func (n *QrLoginNamespace) CreateSession(ctx context.Context, req *QrLoginSessionCreateRequest) (*QrLoginSessionResponse, error) {
	if req == nil {
		req = &QrLoginSessionCreateRequest{}
	}
	var resp QrLoginSessionResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/authn/qr/sessions", nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// PollSession GET /v1/authn/qr/sessions/{qrToken} — 轮询；CONFIRMED 且携带
// 一次性 token 时自动写入 TokenStorage。
func (n *QrLoginNamespace) PollSession(ctx context.Context, qrToken string) (*QrLoginSessionResponse, error) {
	path := "/v1/authn/qr/sessions/" + url.PathEscape(qrToken)
	var resp QrLoginSessionResponse
	if err := n.c.Do(ctx, http.MethodGet, path, nil, nil, &resp, false); err != nil {
		return nil, err
	}
	if resp.Status == "CONFIRMED" && resp.Token != nil && resp.Token.AccessToken != "" {
		n.c.Tokens().Set(resp.Token.AccessToken, resp.Token.RefreshToken)
	}
	return &resp, nil
}

// ConfirmSession POST /v1/authn/qr/sessions/{qrToken}/confirm — 移动端扫码
// 确认（需 JWT 登录态，自动附 Bearer）；服务端返回确认后的会话状态。
func (n *QrLoginNamespace) ConfirmSession(ctx context.Context, qrToken string) (*QrLoginSessionResponse, error) {
	path := "/v1/authn/qr/sessions/" + url.PathEscape(qrToken) + "/confirm"
	var resp QrLoginSessionResponse
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DenySession POST /v1/authn/qr/sessions/{qrToken}/deny — 移动端扫码拒绝
// （需 JWT 登录态，自动附 Bearer）；会话转 DENIED。
func (n *QrLoginNamespace) DenySession(ctx context.Context, qrToken string) (*QrLoginSessionResponse, error) {
	path := "/v1/authn/qr/sessions/" + url.PathEscape(qrToken) + "/deny"
	var resp QrLoginSessionResponse
	if err := n.c.Do(ctx, http.MethodPost, path, nil, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
