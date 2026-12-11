package uiam

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// fakeUIAM 镜像服务端关键端点；LoginResp/权限等直接回放 wire fixtures，
// 使本测试同时钉住「SDK 消费路径 × wire 形状」。
type fakeUIAM struct {
	mu      sync.Mutex
	served  map[string]int
	bearers map[string]string
}

func newFake(t *testing.T) (*fakeUIAM, *httptest.Server, *Client) {
	t.Helper()
	f := &fakeUIAM{served: map[string]int{}, bearers: map[string]string{}}
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	fixture := func(name string) map[string]any {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("fixture %s: %v", name, err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("fixture %s: %v", name, err)
		}
		return m
	}

	mux.HandleFunc("/v1/login", func(w http.ResponseWriter, r *http.Request) {
		f.hit("login", r)
		var req authentication.LoginRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch req.Identifier {
		case "pending-mfa":
			writeJSON(w, 200, map[string]any{"access_token": "", "requires_mfa": true, "mfa_token": "m1"})
		case "pending-tenant":
			writeJSON(w, 200, map[string]any{"access_token": "", "requires_tenant_selection": true, "selection_token": "s1", "available_tenants": []map[string]any{{"id": "t1", "code": "acme", "name": "Acme"}}})
		default:
			writeJSON(w, 200, fixture("testdata/wire/auth/LoginResp.json"))
		}
	})
	mux.HandleFunc("/v1/auth/mfa/verify", func(w http.ResponseWriter, r *http.Request) {
		f.hit("mfa-verify", r)
		var req authentication.MfaVerifyRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.MfaToken != "m1" || req.Code != "123456" {
			writeJSON(w, 401, map[string]any{"type": "/errors/mfa_code_mismatch", "title": "mfa_code_mismatch", "status": 401, "detail": "mfa code mismatch", "instance": "/v1/auth/mfa/verify", "code": "mfa_code_mismatch", "timestamp": "2026-10-31T00:00:00Z", "trace_id": "tr-1", "debug": ""})
			return
		}
		writeJSON(w, 200, fixture("testdata/wire/auth/LoginResp.json"))
	})
	mux.HandleFunc("/v1/login/select-tenant", func(w http.ResponseWriter, r *http.Request) {
		f.hit("select-tenant", r)
		writeJSON(w, 200, fixture("testdata/wire/auth/LoginResp.json"))
	})
	mux.HandleFunc("/v1/auth/me", func(w http.ResponseWriter, r *http.Request) {
		f.hit("me", r)
		writeJSON(w, 200, fixture("testdata/wire/auth/CurrentUserResp.json"))
	})
	mux.HandleFunc("/v1/refresh", func(w http.ResponseWriter, r *http.Request) {
		f.hit("refresh", r)
		var req map[string]string
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req["refresh_token"] != "refreshToken" {
			writeJSON(w, 401, map[string]any{"type": "/errors/unauthorized", "title": "unauthorized", "status": 401, "detail": "bad refresh token", "instance": "/v1/refresh", "code": "unauthorized", "timestamp": "2026-10-31T00:00:00Z", "debug": ""})
			return
		}
		writeJSON(w, 200, fixture("testdata/wire/auth/LoginResp.json"))
	})
	mux.HandleFunc("/v1/token/switch-tenant", func(w http.ResponseWriter, r *http.Request) {
		f.hit("switch-tenant", r)
		writeJSON(w, 200, fixture("testdata/wire/auth/LoginResp.json"))
	})
	mux.HandleFunc("/v1/logout", func(w http.ResponseWriter, r *http.Request) {
		f.hit("logout", r)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/v1/user/permissions", func(w http.ResponseWriter, r *http.Request) {
		f.hit("permissions", r)
		raw, _ := os.ReadFile("testdata/wire/userportal/PermissionResp.json")
		var node map[string]any
		_ = json.Unmarshal(raw, &node)
		// PageResult 信封（live 实证 2026-12-11：服务端 toPageAll）
		writeJSON(w, 200, map[string]any{
			"data":       []map[string]any{node},
			"pagination": map[string]any{"total": 1, "size": 20, "page": 1, "pages": 1},
		})
	})
	mux.HandleFunc("/v1/user/sessions", func(w http.ResponseWriter, r *http.Request) {
		f.hit("sessions", r)
		writeJSON(w, 200, map[string]any{
			"data":       []map[string]any{{"id": "s1", "is_current": true}},
			"pagination": map[string]any{"total": 1, "size": 20, "page": 1, "pages": 1},
		})
	})
	mux.HandleFunc("/v1/user/sessions/", func(w http.ResponseWriter, r *http.Request) {
		// DELETE /v1/user/sessions/{sessionId}（吊销单个会话，无响应体）。
		f.hit("session-revoke", r)
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/user/sessions/s-1" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/v1/register", func(w http.ResponseWriter, r *http.Request) {
		f.hit("register", r)
		writeJSON(w, 200, map[string]any{"user_id": "u1", "username": "neo", "message": "created"})
	})
	mux.HandleFunc("/v1/user/password/reset/request", func(w http.ResponseWriter, r *http.Request) {
		f.hit("pw-reset", r)
		writeJSON(w, 200, map[string]any{"success": true})
	})
	mux.HandleFunc("/err/legacy", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 400, map[string]any{"code": 40001, "message": "legacy shape", "http_status": "BAD_REQUEST", "business_exception": true})
	})
	mux.HandleFunc("/err/raw", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "<html>bad gateway</html>")
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := New(Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return f, srv, c
}

func (f *fakeUIAM) hit(name string, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.served[name]++
	if h := r.Header.Get("Authorization"); h != "" {
		f.bearers[name] = h
	}
}

func TestLoginFlowStoresTokensAndSendsBearer(t *testing.T) {
	f, _, c := newFake(t)
	ctx := context.Background()

	resp, err := c.Authentication.Login(ctx, &authentication.LoginRequest{Identifier: "neo", Password: "pw"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if resp.User == nil || resp.User.UserID != "userId" {
		t.Fatalf("login resp user: %+v", resp.User)
	}
	if access, _ := c.Tokens().Get(); access != "accessToken" {
		t.Fatalf("tokens not stored: %q", access)
	}

	me, err := c.Authentication.Me(ctx)
	if err != nil {
		t.Fatalf("me: %v", err)
	}
	if me.Username != "username" {
		t.Fatalf("me: %+v", me)
	}
	if f.bearers["me"] != "Bearer accessToken" {
		t.Fatalf("me without bearer: %q", f.bearers["me"])
	}
}

func TestPendingMfaFlow(t *testing.T) {
	_, _, c := newFake(t)
	ctx := context.Background()

	resp, err := c.Authentication.Login(ctx, &authentication.LoginRequest{Identifier: "pending-mfa", Password: "pw"})
	if err != nil || !resp.RequiresMfa || resp.MfaToken != "m1" {
		t.Fatalf("pending mfa login: %+v err=%v", resp, err)
	}
	if access, _ := c.Tokens().Get(); access != "" {
		t.Fatalf("pending response must not store tokens, got %q", access)
	}
	if _, err := c.Authentication.VerifyMFA(ctx, &authentication.MfaVerifyRequest{MfaToken: "m1", Code: "000000"}); err == nil {
		t.Fatal("wrong mfa code should fail")
	}
	ok, err := c.Authentication.VerifyMFA(ctx, &authentication.MfaVerifyRequest{MfaToken: "m1", Code: "123456"})
	if err != nil || ok.AccessToken != "accessToken" {
		t.Fatalf("mfa verify: %+v err=%v", ok, err)
	}
	if access, _ := c.Tokens().Get(); access != "accessToken" {
		t.Fatalf("mfa tokens not stored")
	}
}

func TestPendingTenantSelectionFlow(t *testing.T) {
	_, _, c := newFake(t)
	ctx := context.Background()

	resp, err := c.Authentication.Login(ctx, &authentication.LoginRequest{Identifier: "pending-tenant", Password: "pw"})
	if err != nil || !resp.RequiresTenantSelection || len(resp.AvailableTenants) != 1 {
		t.Fatalf("pending tenant login: %+v err=%v", resp, err)
	}
	done, err := c.Authentication.SelectTenant(ctx, &authentication.SelectTenantRequest{TenantCode: "acme", SelectionToken: "s1"})
	if err != nil || done.AccessToken != "accessToken" {
		t.Fatalf("select tenant: %+v err=%v", done, err)
	}
}

func TestRefreshUsesStoredToken(t *testing.T) {
	_, _, c := newFake(t)
	ctx := context.Background()
	if _, err := c.Authentication.Refresh(ctx, ""); err == nil {
		t.Fatal("refresh without any token should error")
	}
	if _, err := c.Authentication.Login(ctx, &authentication.LoginRequest{Identifier: "neo", Password: "pw"}); err != nil {
		t.Fatalf("login: %v", err)
	}
	resp, err := c.Authentication.Refresh(ctx, "")
	if err != nil || resp.AccessToken != "accessToken" {
		t.Fatalf("refresh: %+v err=%v", resp, err)
	}
}

func TestLogoutClearsTokens(t *testing.T) {
	f, _, c := newFake(t)
	ctx := context.Background()
	if _, err := c.Authentication.Login(ctx, &authentication.LoginRequest{Identifier: "neo", Password: "pw"}); err != nil {
		t.Fatalf("login: %v", err)
	}
	if err := c.Authentication.Logout(ctx); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if access, _ := c.Tokens().Get(); access != "" {
		t.Fatalf("tokens not cleared")
	}
	if f.bearers["logout"] != "Bearer accessToken" {
		t.Fatalf("logout must carry bearer, got %q", f.bearers["logout"])
	}
}

func TestPermissionsPageEnvelope(t *testing.T) {
	_, _, c := newFake(t)
	ctx := context.Background()
	perms, err := c.Account.Overview.Permissions(ctx)
	if err != nil {
		t.Fatalf("permissions: %v", err)
	}
	if len(perms) != 1 || perms[0].Code != "code" || len(perms[0].Children) != 1 {
		t.Fatalf("permissions shape: %+v", perms)
	}
}

func TestSessionsPageEnvelope(t *testing.T) {
	_, _, c := newFake(t)
	ctx := context.Background()
	page, err := c.Account.Sessions.List(ctx, 1, 20)
	if err != nil {
		t.Fatalf("sessions: %v", err)
	}
	if len(page.Data) != 1 || !page.Data[0].IsCurrent || page.Pagination.Total != 1 || page.Pagination.Page != 1 {
		t.Fatalf("page envelope: %+v", page)
	}
}

func TestSessionsRevokeSingle(t *testing.T) {
	f, _, c := newFake(t)
	c.Tokens().Set("acc-1", "ref-1")
	ctx := context.Background()
	if err := c.Account.Sessions.Revoke(ctx, "s-1"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if f.bearers["session-revoke"] != "Bearer acc-1" {
		t.Fatalf("revoke must carry bearer: %q", f.bearers["session-revoke"])
	}
}

func TestRegisterAndPasswordReset(t *testing.T) {
	_, _, c := newFake(t)
	ctx := context.Background()
	reg, err := c.Authentication.Register.Submit(ctx, &authentication.RegisterRequest{Username: "neo", Password: "pw123", ConfirmPassword: "pw123"})
	if err != nil || reg.UserID != "u1" {
		t.Fatalf("register: %+v err=%v", reg, err)
	}
	pr, err := c.Authentication.PasswordReset.Request(ctx, &authentication.PasswordResetRequest{Account: "neo@acme.dev"})
	if err != nil || !pr.Success {
		t.Fatalf("password reset: %+v err=%v", pr, err)
	}
}

func TestAPIErrorShapes(t *testing.T) {
	_, _, c := newFake(t)
	ctx := context.Background()
	var out map[string]any

	// problem+json 形状：code 为 snake_case 字符串，Msg 取 detail
	var apiErr *rest.APIError
	_, err := c.Authentication.VerifyMFA(ctx, &authentication.MfaVerifyRequest{MfaToken: "m1", Code: "000000"})
	if !errors.As(err, &apiErr) || apiErr.HTTPStatus != 401 || apiErr.Code != "mfa_code_mismatch" || apiErr.TraceID != "tr-1" || apiErr.Msg != "mfa code mismatch" {
		t.Fatalf("problem error shape: %+v", err)
	}

	// 退役旧信封 {code:int, message}：R6 起不识别 → Code 空串、Msg 回退原文
	err = c.Do(ctx, http.MethodGet, "/err/legacy", nil, nil, &out, false)
	if !errors.As(err, &apiErr) || apiErr.HTTPStatus != 400 || apiErr.Code != "" || !strings.Contains(apiErr.Msg, "legacy shape") {
		t.Fatalf("retired envelope must not be recognized: %+v", err)
	}

	// 非 JSON body：保 HTTPStatus，不 panic
	err = c.Do(ctx, http.MethodGet, "/err/raw", nil, nil, &out, false)
	if !errors.As(err, &apiErr) || apiErr.HTTPStatus != 502 {
		t.Fatalf("raw body error: %+v", err)
	}
}
