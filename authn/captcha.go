package authn

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// 图形验证码（服务端 CaptchaController，前缀 /v1/captcha）。
//
// wire snake_case（对齐 fixtures captcha/CaptchaResp.json）；generate 的
// captchaId 走 query string（服务端 CaptchaGenerateQuery，query 参数名
// camelCase，不经 JSON 策略），refresh/verify 走 JSON body。

// CaptchaResponse 是验证码数据（fixtures captcha/CaptchaResp.json）。
type CaptchaResponse struct {
	CaptchaID string `json:"captcha_id"`
	// Image 是 base64 图片。
	Image    string `json:"image"`
	ExpireIn int64  `json:"expire_in"`
}

// RefreshCaptchaRequest 是 POST /v1/captcha/refresh 的请求体
// （服务端缺省 "default"）。
type RefreshCaptchaRequest struct {
	CaptchaID string `json:"captcha_id"`
}

// VerifyCaptchaRequest 是 POST /v1/captcha/verify 的请求体。
type VerifyCaptchaRequest struct {
	CaptchaID string `json:"captcha_id"`
	Code      string `json:"code"`
}

// CaptchaNamespace 图形验证码（生成 / 刷新 / 校验，均匿名可调）。
type CaptchaNamespace struct {
	c *rest.Client
}

// NewCaptchaNamespace 构造验证码 namespace（集成员装配进 Client）。
func NewCaptchaNamespace(c *rest.Client) *CaptchaNamespace {
	return &CaptchaNamespace{c: c}
}

// Generate POST /v1/captcha?captchaId=（R3 §1.2：生成有副作用，GET
// /v1/captcha/generate 是弃用的兼容别名）。captchaID 为空时省略参数，
// 服务端按 "default" 处理。
func (n *CaptchaNamespace) Generate(ctx context.Context, captchaID string) (*CaptchaResponse, error) {
	q := url.Values{}
	if captchaID != "" {
		q.Set("captchaId", captchaID)
	}
	var resp CaptchaResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/captcha", q, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Refresh POST /v1/captcha/refresh（刷新指定 ID 的验证码）。
func (n *CaptchaNamespace) Refresh(ctx context.Context, req *RefreshCaptchaRequest) (*CaptchaResponse, error) {
	var resp CaptchaResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/captcha/refresh", nil, req, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Verify POST /v1/captcha/verify（校验用户输入；失败由服务端以非 2xx 报错）。
func (n *CaptchaNamespace) Verify(ctx context.Context, req *VerifyCaptchaRequest) error {
	return n.c.Do(ctx, http.MethodPost, "/v1/captcha/verify", nil, req, nil, false)
}
