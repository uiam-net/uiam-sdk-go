package authentication

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// 邮件魔法链接（服务端 MagicLinkController，前缀 /v1/magic-link）。
//
// 服务端全部参数走 @RequestParam：email / contextJson / token 以 query
// 参数随 POST 传递，不经 JSON body（对齐 TS/Kotlin 镜像）。

// MagicLinkRequestResponse 是 POST /v1/magic-link/request 的响应
// （fixtures magiclink/MagicLinkRequestResp.json）。token 是一次性明文
// token——服务端仅为管理/调试便利回显，生产部署应走邮件投递；
// expiresAt 为 ISO-8601 文本（如 2026-09-08T10:00:00Z）。
type MagicLinkRequestResponse struct {
	UUID      string `json:"uuid"`
	ExpiresAt string `json:"expires_at"`
	Token     string `json:"token"`
}

// MagicLinkVerifyResponse 是 POST /v1/magic-link/verify 的响应
// （fixtures magiclink/MagicLinkVerifyResp.json）；token 消耗型，二次校验失败。
// identityId 服务端可空（当前匿名建令牌不绑身份，恒 null）——用指针镜像保
// null/"" 语义不失真。
type MagicLinkVerifyResponse struct {
	Success    bool    `json:"success"`
	IdentityID *string `json:"identity_id"`
	Contact    string  `json:"contact"`
	Context    string  `json:"context"`
}

// MagicLinkClient 邮件魔法链接（免密登录）。
type MagicLinkClient struct {
	c *rest.Client
}

// NewMagicLinkClient 构造魔法链接 namespace（集成员装配进 Client）。
func NewMagicLinkClient(c *rest.Client) *MagicLinkClient {
	return &MagicLinkClient{c: c}
}

// Request POST /v1/magic-link/request?email=&contextJson= — 为邮箱签发
// 一次性登录 token（contextJSON 可选，缺省时省略参数）。
func (n *MagicLinkClient) Request(ctx context.Context, email, contextJSON string) (*MagicLinkRequestResponse, error) {
	q := url.Values{"email": []string{email}}
	if contextJSON != "" {
		q.Set("contextJson", contextJSON)
	}
	var resp MagicLinkRequestResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/magic-link/request", q, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Verify POST /v1/magic-link/verify?token= — 消耗一次性 token，回显身份。
func (n *MagicLinkClient) Verify(ctx context.Context, token string) (*MagicLinkVerifyResponse, error) {
	q := url.Values{"token": []string{token}}
	var resp MagicLinkVerifyResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/magic-link/verify", q, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}
