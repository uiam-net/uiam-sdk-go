package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ---- Webhook 订阅（服务端 WebhookController，双路径 /sysv1 与 /admv1；
// SDK 走 /admv1。全局 SNAKE_CASE：has_secret/content_type/timeout_ms 等）----

// SaveWebhookRequest 是 POST/PUT /admv1/webhooks 的请求体（镜像
// WebhookServiceImpl.SaveWebhookReq；events 为事件类型数组）。
type SaveWebhookRequest struct {
	Name        string            `json:"name"`
	URL         string            `json:"url"`
	Events      []string          `json:"events"`
	Secret      string            `json:"secret,omitempty"`
	Headers     map[string]string `json:"headers,omitempty"`
	ContentType string            `json:"content_type,omitempty"`
	TimeoutMs   *int              `json:"timeout_ms,omitempty"`
	MaxRetries  *int              `json:"max_retries,omitempty"`
	Enabled     *bool             `json:"enabled,omitempty"`
}

// WebhookResponse 是 webhook 订阅响应（secret 不回显，只有 has_secret）。
type WebhookResponse struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	URL             string `json:"url"`
	Events          string `json:"events"`
	HasSecret       bool   `json:"has_secret"`
	Headers         string `json:"headers"`
	ContentType     string `json:"content_type"`
	TimeoutMs       int    `json:"timeout_ms"`
	MaxRetries      int    `json:"max_retries"`
	LastTriggeredAt string `json:"last_triggered_at"`
	LastSuccessAt   string `json:"last_success_at"`
	Status          int    `json:"status"`
	UpdatedAt       string `json:"updated_at"`
}

// WebhookDeliveryResponse 是投递记录条目（status 为字符串 SUCCESS/FAILED/...）。
type WebhookDeliveryResponse struct {
	ID           string `json:"id"`
	Event        string `json:"event"`
	EventID      string `json:"event_id"`
	Attempt      int    `json:"attempt"`
	Status       string `json:"status"`
	HTTPStatus   *int   `json:"http_status"`
	ResponseBody string `json:"response_body"`
	ErrorMessage string `json:"error_message"`
	DurationMs   *int   `json:"duration_ms"`
	NextRetryAt  string `json:"next_retry_at"`
	CreatedAt    string `json:"created_at"`
}

// CreateWebhook POST /admv1/webhooks（201；system/tenant:webhook:create）。
func (n *AdminNamespace) CreateWebhook(ctx context.Context, req *SaveWebhookRequest) (*WebhookResponse, error) {
	var resp WebhookResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/webhooks", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Webhooks GET /admv1/webhooks（分页）。
func (n *AdminNamespace) Webhooks(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[WebhookResponse], error) {
	var resp rest.PageResult[WebhookResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/webhooks", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ToggleWebhook POST /admv1/webhooks/{id}/toggle?enabled=（启用/禁用订阅）。
func (n *AdminNamespace) ToggleWebhook(ctx context.Context, id string, enabled bool) (*WebhookResponse, error) {
	path := "/admv1/webhooks/" + url.PathEscape(id) + "/toggle"
	q := url.Values{"enabled": []string{strconv.FormatBool(enabled)}}
	var resp WebhookResponse
	if err := n.c.Do(ctx, http.MethodPost, path, q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// WebhookDeliveries GET /admv1/webhooks/{id}/deliveries（投递记录分页）。
func (n *AdminNamespace) WebhookDeliveries(ctx context.Context, id string, pq rest.PageQuery) (*rest.PageResult[WebhookDeliveryResponse], error) {
	path := "/admv1/webhooks/" + url.PathEscape(id) + "/deliveries"
	var resp rest.PageResult[WebhookDeliveryResponse]
	if err := n.c.Do(ctx, http.MethodGet, path, pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteWebhook DELETE /admv1/webhooks/{id}（204）。
func (n *AdminNamespace) DeleteWebhook(ctx context.Context, id string) error {
	path := "/admv1/webhooks/" + url.PathEscape(id)
	return n.c.Do(ctx, http.MethodDelete, path, nil, nil, nil, true)
}
