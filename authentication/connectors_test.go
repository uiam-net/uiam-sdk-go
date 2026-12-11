package authentication_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// TestFixtureConnectorListItem 把 ConnectorListItem 钉死在
// fixtures connector/ConnectorListItem.json（data class → 全局 SNAKE_CASE，
// display_name 收 snake 键）。
func TestFixtureConnectorListItem(t *testing.T) {
	var item ConnectorListItem
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/connector/ConnectorListItem.json"), &item); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if item.Type != "type" || item.DisplayName != "displayName" || item.Icon != "icon" || !item.Enabled {
		t.Errorf("connector list item drifted: %+v", item)
	}
}

// TestConnectorsListAndIdentities 全流程：公开连接器目录（query snake：
// space_id/type）→ 已登录用户的社交身份列表（服务端 List<Map> 字面 camel 键；
// 该形状无上游 fixture，桩内按服务端 ConnectorController.listIdentities 的
// mapOf 字面键内联）。
func TestConnectorsListAndIdentities(t *testing.T) {
	captured := map[string]any{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/connectors", func(w http.ResponseWriter, r *http.Request) {
		captured["list_query"] = r.URL.Query()
		captured["list_bearer"] = r.Header.Get("Authorization")
		writeRawJSON(w, []byte("["+string(wiretest.Load(t, "../testdata/wire/connector/ConnectorListItem.json"))+"]"))
	})
	mux.HandleFunc("GET /v1/connectors/identities", func(w http.ResponseWriter, r *http.Request) {
		captured["identities_query"] = r.URL.Query()
		captured["identities_bearer"] = r.Header.Get("Authorization")
		writeRawJSON(w, []byte(`[{"connectorType":"wechat","providerUserId":"oX-123","nickname":"Neo","avatar":"https://cdn/avatar.png","createdAt":"2026-01-01T00:00:00Z"}]`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()
	conn := NewAuthenticationClient(c.Client).Connectors

	// 目录面匿名可调。
	items, err := conn.List(ctx, "space-1", "wechat")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 1 || items[0].Type != "type" || items[0].DisplayName != "displayName" || !items[0].Enabled {
		t.Fatalf("list items drifted: %+v", items)
	}
	if q := captured["list_query"].(url.Values); q.Get("space_id") != "space-1" || q.Get("type") != "wechat" {
		t.Fatalf("list query drifted: %v", q)
	}
	if captured["list_bearer"] != "" {
		t.Fatalf("list must be anonymous, got %q", captured["list_bearer"])
	}

	// 身份列表需登录态，user_id 必填（服务端 @RequestParam("user_id")）。
	c.Tokens().Set("jwt-1", "")
	ids, err := conn.Identities(ctx, "user-1")
	if err != nil {
		t.Fatalf("identities: %v", err)
	}
	if len(ids) != 1 || ids[0].ConnectorType != "wechat" || ids[0].ProviderUserID != "oX-123" ||
		ids[0].Nickname != "Neo" || ids[0].Avatar != "https://cdn/avatar.png" || ids[0].CreatedAt != "2026-01-01T00:00:00Z" {
		t.Fatalf("identities drifted: %+v", ids)
	}
	if q := captured["identities_query"].(url.Values); q.Get("user_id") != "user-1" {
		t.Fatalf("identities query drifted: %v", q)
	}
	if captured["identities_bearer"] != "Bearer jwt-1" {
		t.Fatalf("identities without bearer: %q", captured["identities_bearer"])
	}
}
