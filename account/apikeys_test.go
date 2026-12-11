package account_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/account"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestFixtureCreateApiKeyResp(t *testing.T) {
	var resp CreateApiKeyResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/apikey/CreateApiKeyResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.ID != "id" || resp.Name != "name" || resp.Key != "key" || resp.Prefix != "prefix" || resp.Preview != "preview" {
		t.Errorf("create api key drifted: %+v", resp)
	}
	if resp.ExpiresAt != "2026-01-01T00:00:00Z" || resp.CreatedAt != "2026-01-01T00:00:00Z" || resp.Warning != "warning" {
		t.Errorf("create api key meta drifted: %+v", resp)
	}
}

func TestFixtureApiKeyItemResp(t *testing.T) {
	var resp ApiKeyItemResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/apikey/ApiKeyItemResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.ID != "id" || resp.Name != "name" || resp.Prefix != "prefix" || resp.Preview != "preview" || resp.Status != 1 {
		t.Errorf("api key item identity drifted: %+v", resp)
	}
	if resp.RoleScope != "roleScope" || len(resp.RoleIDs) != 1 || resp.RoleIDs[0] != "roleIds" {
		t.Errorf("api key item roles drifted: %+v", resp)
	}
	if resp.LastUsedAt != "2026-01-01T00:00:00Z" || resp.ExpiresAt != "2026-01-01T00:00:00Z" || resp.CreatedAt != "2026-01-01T00:00:00Z" {
		t.Errorf("api key item timestamps drifted: %+v", resp)
	}
}

func TestApiKeysNamespaceFlow(t *testing.T) {
	var mu sync.Mutex
	var createBody, listQuery, bearer string
	itemEnvelope := map[string]any{}
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/apikey/ApiKeyItemResp.json"), &itemEnvelope); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/user/apikeys", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		bearer = r.Header.Get("Authorization")
		if r.Method == http.MethodPost {
			raw, _ := io.ReadAll(r.Body)
			createBody = string(raw)
			mu.Unlock()
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/apikey/CreateApiKeyResp.json"))
			return
		}
		listQuery = r.URL.RawQuery
		mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       []any{itemEnvelope},
			"pagination": map[string]any{"total": 1, "size": 10, "page": 2, "pages": 1},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("accessToken", "refreshToken")
	ctx := context.Background()
	keys := NewApiKeysClient(c.Client)

	// 1) 创建：POST 返回一次性明文 key。
	created, err := keys.Create(ctx, &CreateApiKeyRequest{Name: "ci-key", RoleScope: "custom", RoleID: "role-1"})
	if err != nil || created.Key != "key" || created.Warning != "warning" {
		t.Fatalf("create: %+v err=%v", created, err)
	}
	mu.Lock()
	body := createBody
	mu.Unlock()
	if body != `{"name":"ci-key","role_scope":"custom","role_id":"role-1"}` {
		t.Fatalf("create body drifted: %s", body)
	}

	// 2) 列表：RSQL filter/sort + 标准 page/size（q 为服务端拒绝的保留参数，SDK 不发）。
	page, err := keys.List(ctx, ApiKeyListQuery{Filter: `name=="prod"`, Sort: "-created_at", Page: 2, Size: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(page.Data) != 1 || page.Data[0].Status != 1 || page.Data[0].RoleScope != "roleScope" {
		t.Fatalf("list item drifted: %+v", page.Data)
	}
	if page.Pagination == nil || page.Pagination.Total != 1 || page.Pagination.Page != 2 {
		t.Fatalf("list pagination drifted: %+v", page.Pagination)
	}
	mu.Lock()
	defer mu.Unlock()
	if bearer != "Bearer accessToken" {
		t.Fatalf("bearer = %q", bearer)
	}
	if listQuery != `filter=name%3D%3D%22prod%22&page=2&size=10&sort=-created_at` {
		t.Fatalf("list query = %s", listQuery)
	}
}

func TestApiKeysIntrospectFlow(t *testing.T) {
	var gotToken, gotBody, gotAuth string
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/api-keys/introspect", func(w http.ResponseWriter, r *http.Request) {
		gotToken = r.Header.Get("X-Introspect-Token")
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		_, _ = w.Write(wiretest.Load(t, "../testdata/wire/apikey/ApiKeyIntrospectResp.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("should-not-be-sent", "")
	resp, err := c.Account.ApiKeys.Introspect(context.Background(), "sk-live-123", "tok-xyz")
	if err != nil {
		t.Fatalf("Introspect: %v", err)
	}
	if gotToken != "tok-xyz" || gotAuth != "" {
		t.Fatalf("unexpected headers: X-Introspect-Token=%q Authorization=%q", gotToken, gotAuth)
	}
	if gotBody != `{"api_key":"sk-live-123"}` {
		t.Fatalf("unexpected body: %s", gotBody)
	}
	if !resp.Active || resp.IdentityUUID != "identityUuid" || resp.Status != "status" {
		t.Fatalf("unexpected resp: %+v", resp)
	}
}
