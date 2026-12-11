package authentication_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestFixtureDiscoveryResponse(t *testing.T) {
	var resp TenantDiscoveryResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/discovery/DiscoveryResponse.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !resp.Found || resp.Message != "message" {
		t.Errorf("discovery envelope drifted: %+v", resp)
	}
	if len(resp.Tenants) != 1 {
		t.Fatalf("tenants drifted: %+v", resp.Tenants)
	}
	// TenantLink 服务端无 @JsonProperty → 全局 SNAKE_CASE 键。
	if item := resp.Tenants[0]; item.TenantName != "tenantName" || item.ConsoleURL != "consoleUrl" || item.AuthURL != "authUrl" {
		t.Errorf("tenant link drifted: %+v", item)
	}
}

func TestDiscoveryNamespaceFlow(t *testing.T) {
	var mu sync.Mutex
	var method, bearer, body string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/public/tenant-discovery", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		method = r.Method
		bearer = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		mu.Unlock()
		// 服务端仅 @PostMapping——GET/其它方法必须 405。
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(wiretest.Load(t, "../testdata/wire/discovery/DiscoveryResponse.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// 预置令牌以证明发现端点无需认证（不得带 Bearer）。
	c.Tokens().Set("accessToken", "refreshToken")

	resp, err := NewAuthenticationClient(c.Client).Discovery.TenantDiscovery(context.Background(), "neo@acme.dev")
	if err != nil {
		t.Fatalf("tenant discovery: %v", err)
	}
	if !resp.Found || len(resp.Tenants) != 1 || resp.Tenants[0].ConsoleURL != "consoleUrl" {
		t.Fatalf("discovery shape: %+v", resp)
	}
	mu.Lock()
	defer mu.Unlock()
	if method != http.MethodPost {
		t.Fatalf("method = %s, want POST", method)
	}
	if bearer != "" {
		t.Fatalf("discovery must be unauthenticated, got %q", bearer)
	}
	if body != `{"identifier":"neo@acme.dev"}` {
		t.Fatalf("body drifted: %s", body)
	}
}
