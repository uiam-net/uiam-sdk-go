package portal

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
	"strconv"
)

// UserSessionResponse 是在线会话项（fixtures UserSessionResp.json）。
type UserSessionResponse struct {
	ID           string `json:"id"`
	IP           string `json:"ip"`
	Location     string `json:"location"`
	UserAgent    string `json:"user_agent"`
	DeviceName   string `json:"device_name"`
	LoginAt      string `json:"login_at"` // ISO-8601（R2 §六.4/B6；此前为 epoch 毫秒）
	LastActiveAt string `json:"last_active_at"`
	IsCurrent    bool   `json:"is_current"`
}

// SessionsNamespace 在线会话管理（服务端 /v1/user/sessions，需 JWT）。
type SessionsNamespace struct {
	c *rest.Client
}

// NewSessionsNamespace 构造在线会话域（Client 装配时调用）。
func NewSessionsNamespace(c *rest.Client) *SessionsNamespace { return &SessionsNamespace{c: c} }

// List GET /v1/user/sessions?current=&size=（分页信封；服务端绑定名为
// current，1-based 页码）。
func (n *SessionsNamespace) List(ctx context.Context, page, size int64) (*rest.PageResult[UserSessionResponse], error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	q := url.Values{"current": []string{strconv.FormatInt(page, 10)}, "size": []string{strconv.FormatInt(size, 10)}}
	var resp rest.PageResult[UserSessionResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/v1/user/sessions", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Revoke DELETE /v1/user/sessions/{sessionId}（吊销单个在线会话；
// 服务端 SessionManagementController removeSession，无响应体）。
func (n *SessionsNamespace) Revoke(ctx context.Context, sessionID string) error {
	path := "/v1/user/sessions/" + url.PathEscape(sessionID)
	return n.c.Do(ctx, http.MethodDelete, path, nil, nil, nil, true)
}

// RevokeAll DELETE /v1/user/sessions（吊销全部在线会话；等价全端登出）。
func (n *SessionsNamespace) RevokeAll(ctx context.Context) error {
	return n.c.Do(ctx, http.MethodDelete, "/v1/user/sessions", nil, nil, nil, true)
}
