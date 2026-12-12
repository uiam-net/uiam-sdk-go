// Package rest 提供 UIAM SDK 的 RESTful 基础类：统一请求管线（Client.Do）、
// 标准错误模型（APIError/TransportError）、分页信封（PageResult/Pagination）、
// 列表查询标准参数（PageQuery）与 RSQL Filter DSL（Filter）。本包不含任何
// IAM 领域能力，仅依赖标准库；iam 包的各能力域持有 *Client 复用管线。
package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config 是 REST 基础客户端配置。
type Config struct {
	// BaseURL 是 UIAM 服务地址（如 https://uiam.example.com），不带尾斜杠。
	BaseURL string
	// HTTPClient 自定义 *http.Client；nil 时用 30s 超时的默认客户端。
	HTTPClient *http.Client
	// TokenStorage 令牌保管；nil 时用进程内内存实现。
	TokenStorage TokenStorage
	// DefaultHeader 每个请求都携带的额外头（如 X-Tenant-Code、X-App-Id）。
	DefaultHeader map[string]string
}

// Client 是 REST 基础客户端：持有服务地址、HTTP 客户端、令牌保管器与默认
// 头，对外提供统一请求管线 Do 与令牌访问器 Tokens。
type Client struct {
	baseURL string
	http    *http.Client
	tokens  TokenStorage
	headers map[string]string
}

// New 构造基础客户端并应用缺省值（30s 超时 HTTP 客户端、内存令牌保管、
// 去除 BaseURL 尾斜杠）。
func New(cfg Config) *Client {
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	ts := cfg.TokenStorage
	if ts == nil {
		ts = NewMemoryTokenStorage()
	}
	return &Client{
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		http:    hc,
		tokens:  ts,
		headers: cfg.DefaultHeader,
	}
}

// Tokens 暴露令牌保管器（读取当前令牌 / 外部注入）。
func (c *Client) Tokens() TokenStorage { return c.tokens }

// Do 是统一请求管线：序列化 body → 附默认头与 Bearer → 发送 →
// 2xx 解码到 out（out 为 nil 时忽略 body）→ 非 2xx 解析 APIError →
// 网络层失败包 TransportError。query 为 nil 时不带查询串；auth 为 true
// 且 TokenStorage 持有访问令牌时自动附 Authorization: Bearer。
// 除域 namespace 内部装配外，也可作为消费方原始调用的兜底出口。
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body, out any, auth bool) error {
	return c.DoWithHeaders(ctx, method, path, query, nil, body, out, auth)
}

// DoWithHeaders 与 Do 相同，但允许为单次请求附带额外 HTTP 头（如 X-Execution-Mandate、DPoP）。
func (c *Client) DoWithHeaders(ctx context.Context, method, path string, query url.Values, extraHeaders map[string]string, body, out any, auth bool) error {
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return &TransportError{Op: "marshal request", Err: err}
		}
		payload = bytes.NewReader(raw)
	}
	u := c.endpoint(path)
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, payload)
	if err != nil {
		return &TransportError{Op: "build request", Err: err}
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	for k, v := range extraHeaders {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	if auth {
		if token, _ := c.tokens.Get(); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return &TransportError{Op: "do request", Err: err}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return &TransportError{Op: "read response", Err: err}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, raw)
	}
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return &TransportError{Op: "decode response", Err: fmt.Errorf("empty body for %s %s", method, path)}
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return &TransportError{Op: "decode response", Err: err}
	}
	return nil
}

// DoForm POST application/x-www-form-urlencoded（OAuth2/OIDC 端点 wire：
// /oidc/token 系 RFC 6749 表单端点，不是 JSON）。basicUser/basicPass 非空时
// 附带 HTTP Basic 客户端认证（client_secret_basic）；端点本身匿名（auth=false
// 语义——不读 TokenStorage，避免机器令牌与会话令牌混用）。错误与响应解码
// 与 Do 同管线。
func (c *Client) DoForm(ctx context.Context, path string, form url.Values,
	basicUser, basicPassword string, out any) error {
	return c.DoFormWithHeaders(ctx, path, form, basicUser, basicPassword, nil, out)
}

// DoFormWithHeaders is DoForm with request-specific headers, such as the tenant
// selection header required by the UIAM password grant.
func (c *Client) DoFormWithHeaders(ctx context.Context, path string, form url.Values,
	basicUser, basicPassword string, extraHeaders map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(path),
		strings.NewReader(form.Encode()))
	if err != nil {
		return &TransportError{Op: "build request", Err: err}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	for k, v := range extraHeaders {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	if basicUser != "" || basicPassword != "" {
		req.SetBasicAuth(basicUser, basicPassword)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return &TransportError{Op: "do request", Err: err}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return &TransportError{Op: "read response", Err: err}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, raw)
	}
	if out == nil {
		return nil
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return &TransportError{Op: "decode response", Err: fmt.Errorf("empty body for POST %s", path)}
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return &TransportError{Op: "decode response", Err: err}
	}
	return nil
}

func (c *Client) endpoint(path string) string {
	if strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://") {
		return path
	}
	return c.baseURL + path
}
