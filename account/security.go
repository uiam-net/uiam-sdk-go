package account

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wire"
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
	"strconv"
)

// UserLoginHistoryResponse 是登录尝试记录（fixtures UserLoginHistoryResp.json）。
type UserLoginHistoryResponse struct {
	AttemptTime   string `json:"attempt_time"`
	IPAddress     string `json:"ip_address"`
	UserAgent     string `json:"user_agent"`
	Success       bool   `json:"success"`
	FailureReason string `json:"failure_reason"`
	LoginType     string `json:"login_type"`
}

// SecurityClient 用户门户安全页（服务端 UserLoginHistoryController，
// 前缀 /v1/user/security，需 JWT）。
type SecurityClient struct {
	c *rest.Client
}

// NewSecurityClient 构造安全域（集成员接入 Client 时调用）。
func NewSecurityClient(c *rest.Client) *SecurityClient { return &SecurityClient{c: c} }

// LoginHistory GET /v1/user/security/login-history?limit=（当前用户最近登录尝试；
// 服务端不分页——单 limit 参数（默认 20，钳制 1..100），返回裸数组而非分页信封）。
func (n *SecurityClient) LoginHistory(ctx context.Context, limit int) ([]*UserLoginHistoryResponse, error) {
	if limit < 1 {
		limit = 20
	}
	q := url.Values{"limit": []string{strconv.Itoa(limit)}}
	var resp wire.ListData[*UserLoginHistoryResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/security/login-history", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}
