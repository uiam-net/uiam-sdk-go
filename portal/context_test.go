package portal_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	. "github.com/uiam-net/uiam-sdk-go/portal"

	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestFixtureUserTenantResp(t *testing.T) {
	var resp UserTenantResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/context/UserTenantResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.UUID != "uuid" || resp.TenantCode != "tenantCode" || resp.TenantName != "tenantName" ||
		!resp.IsPrimary || resp.AccessLevel != "accessLevel" {
		t.Errorf("user tenant drifted: %+v", resp)
	}
}

func TestFixtureUserContextResp(t *testing.T) {
	var resp UserContextResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/context/UserContextResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Tenant.UUID != "uuid" || resp.Tenant.Code != "code" || resp.Tenant.Name != "name" {
		t.Errorf("tenant ref drifted: %+v", resp.Tenant)
	}
	if resp.Space.UUID != "uuid" || resp.Identity.Username != "username" {
		t.Errorf("space/identity ref drifted: %+v %+v", resp.Space, resp.Identity)
	}
	if resp.MembershipID != "membershipId" {
		t.Errorf("membership drifted: %+v", resp)
	}
}

func TestFixtureSwitchContextResult(t *testing.T) {
	var resp SwitchContextResult
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/context/SwitchContextResult.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.AccessToken != "accessToken" || resp.RefreshToken != "refreshToken" ||
		resp.TokenType != "tokenType" || resp.ExpiresIn != 1 {
		t.Errorf("switch token fields drifted: %+v", resp)
	}
	if resp.MembershipID != "membershipId" || resp.TenantID != "tenantId" || resp.SpaceID != "spaceId" {
		t.Errorf("switch context fields drifted: %+v", resp)
	}
}

func TestFixtureUserSpaceResp(t *testing.T) {
	var resp UserSpaceResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/context/UserSpaceResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.UUID != "uuid" || resp.Code != "spaceCode" || resp.Name != "spaceName" || !resp.IsPrimary {
		t.Errorf("user space drifted: %+v", resp)
	}
}

func TestContextNamespaceFlow(t *testing.T) {
	var mu sync.Mutex
	var switchBody, bearer string
	var switchCount int
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/user/tenants", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		raw := wiretest.Load(t, "../testdata/wire/context/UserTenantResp.json")
		_, _ = w.Write([]byte("[" + string(raw) + "]"))
	})
	mux.HandleFunc("/v1/user/tenants/", func(w http.ResponseWriter, r *http.Request) {
		// GET /v1/user/tenants/{tenantId}/spaces — 回放 UserSpaceResp fixture
		//（租户维度空间列表，选租户后选空间的路径）。
		mu.Lock()
		bearer = r.Header.Get("Authorization")
		mu.Unlock()
		if r.URL.Path != "/v1/user/tenants/tenantUuid/spaces" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		raw := wiretest.Load(t, "../testdata/wire/context/UserSpaceResp.json")
		_, _ = w.Write([]byte("[" + string(raw) + "]"))
	})
	mux.HandleFunc("/v1/user/spaces", func(w http.ResponseWriter, _ *http.Request) {
		// GET /v1/user/spaces 无 context/ 契约 fixture（服务端 core SpaceResp），
		// 手写最小 wire 形状（SNAKE_CASE 派生键）。
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"current_space":{"id":"sp-1","code":"main","name":"Main","tenant_id":"t-1",`+
			`"description":"d","status":1,"created_at":"2026-01-01T00:00:00","updated_at":"2026-01-02T00:00:00",`+
			`"type":"project","mode":"eiam","protection":"CUSTOM"},"spaces":[{"id":"sp-1","code":"main","name":"Main",`+
			`"tenant_id":"t-1","description":"d","status":1,"created_at":"2026-01-01T00:00:00",`+
			`"updated_at":"2026-01-02T00:00:00","type":"project","mode":"eiam","protection":"CUSTOM"}]}`)
	})
	mux.HandleFunc("/v1/user/context", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		bearer = r.Header.Get("Authorization")
		if r.Method == http.MethodPost {
			raw, _ := io.ReadAll(r.Body)
			switchBody = string(raw)
			switchCount++
			n := switchCount
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			if n == 1 {
				_, _ = w.Write(wiretest.Load(t, "../testdata/wire/context/SwitchContextResult.json"))
			} else {
				// 第二次切换：响应缺 refresh_token，验证 SDK 保留存量。
				_, _ = io.WriteString(w, `{"access_token":"accessToken","refresh_token":"","token_type":"Bearer",`+
					`"expires_in":1,"membership_id":"membershipId","tenant_id":"tenantId","space_id":"spaceId"}`)
			}
			return
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(wiretest.Load(t, "../testdata/wire/context/UserContextResp.json"))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	c, err := uiam.New(uiam.Config{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// 预置过期令牌，证明切换成功后会覆盖。
	c.Tokens().Set("stale-access", "stale-refresh")
	ctx := context.Background()
	cx := NewContextNamespace(c.Client)

	// 1) 租户列表。
	tenants, err := cx.Tenants(ctx)
	if err != nil || len(tenants) != 1 || tenants[0].TenantCode != "tenantCode" || !tenants[0].IsPrimary {
		t.Fatalf("tenants: %+v err=%v", tenants, err)
	}

	// 2) 空间列表（主空间优先 + 当前空间）。
	spaces, err := cx.Spaces(ctx)
	if err != nil || spaces.CurrentSpace == nil || spaces.CurrentSpace.Code != "main" || len(spaces.Spaces) != 1 {
		t.Fatalf("spaces: %+v err=%v", spaces, err)
	}
	if s := spaces.Spaces[0]; s.Mode != "eiam" || s.Protection != "CUSTOM" || s.UpdatedAt != "2026-01-02T00:00:00" {
		t.Fatalf("space item drifted: %+v", s)
	}

	// 2.5) 租户维度空间列表（path 为租户 uuid；fixture UserSpaceResp 回放）。
	tspaces, err := cx.TenantSpaces(ctx, "tenantUuid")
	if err != nil || len(tspaces) != 1 || tspaces[0].UUID != "uuid" ||
		tspaces[0].Code != "spaceCode" || !tspaces[0].IsPrimary {
		t.Fatalf("tenant spaces: %+v err=%v", tspaces, err)
	}

	// 3) 当前上下文。
	got, err := cx.GetContext(ctx)
	if err != nil || got.Tenant.Code != "code" || got.Identity.Username != "username" || got.MembershipID != "membershipId" {
		t.Fatalf("context: %+v err=%v", got, err)
	}

	// 4) 切换上下文：请求体 uuid、响应重签令牌自动落存储。
	res, err := cx.SwitchContext(ctx, &SwitchContextRequest{TenantID: "tenantId", SpaceID: "spaceId"})
	if err != nil || res.AccessToken != "accessToken" || res.MembershipID != "membershipId" {
		t.Fatalf("switch: %+v err=%v", res, err)
	}
	mu.Lock()
	body := switchBody
	mu.Unlock()
	if body != `{"tenant_id":"tenantId","space_id":"spaceId"}` {
		t.Fatalf("switch body drifted: %s", body)
	}
	if access, refresh := c.Tokens().Get(); access != "accessToken" || refresh != "refreshToken" {
		t.Fatalf("tokens after switch = (%q, %q)", access, refresh)
	}

	// 5) 响应缺 refresh_token 时保留存量（对齐 Kotlin ContextService）。
	res, err = cx.SwitchContext(ctx, &SwitchContextRequest{TenantID: "tenantId", SpaceID: "spaceId"})
	if err != nil {
		t.Fatalf("switch again: %v", err)
	}
	_ = res
	if access, refresh := c.Tokens().Get(); access != "accessToken" || refresh != "refreshToken" {
		t.Fatalf("refresh token must be kept, got (%q, %q)", access, refresh)
	}
	mu.Lock()
	defer mu.Unlock()
	if bearer != "Bearer accessToken" {
		t.Fatalf("bearer = %q", bearer)
	}
}
