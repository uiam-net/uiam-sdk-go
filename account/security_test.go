package account_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/account"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestFixtureUserLoginHistoryResp(t *testing.T) {
	var resp UserLoginHistoryResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/userportal/UserLoginHistoryResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.AttemptTime != "2026-01-01T00:00:00Z" || resp.IPAddress != "ipAddress" ||
		resp.UserAgent != "userAgent" || !resp.Success ||
		resp.FailureReason != "failureReason" || resp.LoginType != "loginType" {
		t.Errorf("login history drifted: %+v", resp)
	}
}

func TestSecurityNamespaceFlow(t *testing.T) {
	var mu sync.Mutex
	queries := map[string][]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		queries["limit"] = r.URL.Query()["limit"]
		queries["bearer"] = []string{r.Header.Get("Authorization")}
		queries["method"] = []string{r.Method}
		mu.Unlock()
		if r.URL.Path != "/v1/user/security/login-history" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// 裸数组（非分页信封）：单元素回放 fixture。
		raw := wiretest.Load(t, "../testdata/wire/userportal/UserLoginHistoryResp.json")
		_, _ = w.Write([]byte("[" + string(raw) + "]"))
	}))
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("accessToken", "refreshToken")

	ctx := context.Background()
	// 显式 limit。
	got, err := NewAccountClient(c.Client).Security.LoginHistory(ctx, 5)
	if err != nil {
		t.Fatalf("login history: %v", err)
	}
	if len(got) != 1 || !got[0].Success || got[0].LoginType != "loginType" {
		t.Fatalf("login history shape: %+v", got)
	}
	mu.Lock()
	limit, bearer, method := queries["limit"], queries["bearer"][0], queries["method"][0]
	mu.Unlock()
	if len(limit) != 1 || limit[0] != "5" {
		t.Fatalf("limit query = %v, want [5]", limit)
	}
	if bearer != "Bearer accessToken" {
		t.Fatalf("bearer = %q", bearer)
	}
	if method != http.MethodGet {
		t.Fatalf("method = %s", method)
	}

	// limit<=0 回落服务端默认 20（Kotlin 同款默认）。
	if _, err := NewAccountClient(c.Client).Security.LoginHistory(ctx, 0); err != nil {
		t.Fatalf("login history default: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(queries["limit"]) != 1 || queries["limit"][0] != "20" {
		t.Fatalf("default limit query = %v, want [20]", queries["limit"])
	}
}
