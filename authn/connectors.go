package authn

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/url"
)

// 社交登录连接器（服务端 ConnectorController，前缀 /v1/connectors）。
// 本域覆盖公开目录面：空间启用的连接器列表 + 用户社交身份列表。
//
// query 参数名为 snake（space_id / user_id / type），query 不经 JSON 策略。
// 列表项由服务端 data class 承载（全局 SNAKE_CASE 策略 → display_name，
// 对齐 fixtures connector/ConnectorListItem.json）；identities 是服务端
// List<Map> 字面键返回（camelCase wire：connectorType/providerUserId/…）。

// ConnectorListItem 是 GET /v1/connectors 项（fixtures connector/ConnectorListItem.json）。
type ConnectorListItem struct {
	Type        string `json:"type"`
	DisplayName string `json:"display_name"`
	Icon        string `json:"icon"`
	Enabled     bool   `json:"enabled"`
}

// ConnectorIdentity 是 GET /v1/connectors/identities 项
// （服务端 List<Map<String,Any?>> 字面 camel 键；对齐 TS SocialIdentity /
// Kotlin ConnectorIdentityResponse 镜像）。
type ConnectorIdentity struct {
	ConnectorType  string `json:"connectorType"`
	ProviderUserID string `json:"providerUserId"`
	Nickname       string `json:"nickname"`
	Avatar         string `json:"avatar"`
	CreatedAt      string `json:"createdAt"`
}

// ConnectorsNamespace 社交登录连接器目录面。
type ConnectorsNamespace struct {
	c *rest.Client
}

// NewConnectorsNamespace 构造连接器 namespace（集成员装配进 Client）。
func NewConnectorsNamespace(c *rest.Client) *ConnectorsNamespace {
	return &ConnectorsNamespace{c: c}
}

// List GET /v1/connectors?space_id=&type= — 空间启用的连接器列表
// （公开；space_id 缺省时服务端按登录上下文解析）。参数为空时省略。
func (n *ConnectorsNamespace) List(ctx context.Context, spaceID, connectorType string) ([]*ConnectorListItem, error) {
	q := url.Values{}
	if spaceID != "" {
		q.Set("space_id", spaceID)
	}
	if connectorType != "" {
		q.Set("type", connectorType)
	}
	var resp []*ConnectorListItem
	if err := n.c.Do(ctx, http.MethodGet, "/v1/connectors", q, nil, &resp, false); err != nil {
		return nil, err
	}
	return resp, nil
}

// Identities GET /v1/connectors/identities?user_id= — 用户已绑定的社交身份
// 列表（需登录态；服务端要求 user_id 必填）。
func (n *ConnectorsNamespace) Identities(ctx context.Context, userID string) ([]*ConnectorIdentity, error) {
	q := url.Values{"user_id": []string{userID}}
	var resp []*ConnectorIdentity
	if err := n.c.Do(ctx, http.MethodGet, "/v1/connectors/identities", q, nil, &resp, true); err != nil {
		return nil, err
	}
	return resp, nil
}
