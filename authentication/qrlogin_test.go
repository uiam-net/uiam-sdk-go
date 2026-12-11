package authentication_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// TestFixtureQrLoginSessionResp 把 QrLoginSessionResponse 钉死在
// fixtures qrlogin/QrLoginSessionResp.json（wire snake_case）。
func TestFixtureQrLoginSessionResp(t *testing.T) {
	var resp QrLoginSessionResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/qrlogin/QrLoginSessionResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.QrToken != "qrToken" || resp.QrContent != "qrContent" || resp.ExpiresIn != 1 {
		t.Errorf("qr session drifted: %+v", resp)
	}
	if resp.Token == nil || resp.Token.AccessToken != "accessToken" || resp.Token.RefreshToken != "refreshToken" {
		t.Errorf("qr session token drifted: %+v", resp.Token)
	}
	if resp.AppName != "appName" || resp.Status != "status" {
		t.Errorf("qr session misc drifted: %+v", resp)
	}
	// fixture 的 token 与顶层各带一份 flow 续接（服务端 2026-09-20 起挂载）。
	if resp.Flow == nil || resp.Flow.State != "PENDING" || resp.Token.Flow == nil || resp.Token.Flow.State != "PENDING" {
		t.Errorf("qr session flow continuation drifted: top=%+v token=%+v", resp.Flow, resp.Token.Flow)
	}
}

// newQrLoginFake 桩服务端 QrLoginController：create/deny 回放 fixture，
// poll 按 pollStates 序列改写 fixture 的 status/token 后回放，confirm/deny
// 记录收到的 Bearer。
func newQrLoginFake(t *testing.T) (*httptest.Server, *uiam.Client, map[string]any, *atomic.Int32) {
	t.Helper()
	captured := map[string]any{}
	var pollIdx atomic.Int32
	pollStates := []string{"PENDING", "CONFIRMED"}
	mux := http.NewServeMux()

	sessionFixture := func(status string, withToken bool) map[string]any {
		var m map[string]any
		if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/qrlogin/QrLoginSessionResp.json"), &m); err != nil {
			t.Fatalf("fixture: %v", err)
		}
		m["status"] = status
		if !withToken {
			m["token"] = nil
		}
		return m
	}
	writeMap := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}

	mux.HandleFunc("POST /v1/authn/qr/sessions", func(w http.ResponseWriter, r *http.Request) {
		captured["create_bearer"] = r.Header.Get("Authorization")
		writeMap(w, sessionFixture("PENDING", false))
	})
	mux.HandleFunc("GET /v1/authn/qr/sessions/qr-1", func(w http.ResponseWriter, r *http.Request) {
		i := int(pollIdx.Add(1)) - 1
		if i >= len(pollStates) {
			i = len(pollStates) - 1
		}
		writeMap(w, sessionFixture(pollStates[i], pollStates[i] == "CONFIRMED"))
	})
	mux.HandleFunc("POST /v1/authn/qr/sessions/qr-1/confirm", func(w http.ResponseWriter, r *http.Request) {
		captured["confirm_bearer"] = r.Header.Get("Authorization")
		writeMap(w, sessionFixture("SCANNED", false))
	})
	mux.HandleFunc("POST /v1/authn/qr/sessions/qr-1/deny", func(w http.ResponseWriter, r *http.Request) {
		captured["deny_bearer"] = r.Header.Get("Authorization")
		writeMap(w, sessionFixture("DENIED", false))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv, c, captured, &pollIdx
}

// TestQrLoginFlow 全流程：创建 → PENDING 轮询（不落令牌）→ 扫码端带 JWT
// confirm → CONFIRMED 轮询一次性领取 token 并自动写入 TokenStorage。
func TestQrLoginFlow(t *testing.T) {
	_, c, captured, _ := newQrLoginFake(t)
	qr := NewAuthenticationClient(c.Client).QrLogin
	ctx := context.Background()

	s, err := qr.CreateSession(ctx, &QrLoginSessionCreateRequest{TenantCode: "acme", AppName: "console"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if s.QrToken != "qrToken" || s.Status != "PENDING" || s.Token != nil {
		t.Fatalf("created session drifted: %+v", s)
	}
	if captured["create_bearer"] != "" {
		t.Fatalf("create must be anonymous, got %q", captured["create_bearer"])
	}

	pending, err := qr.PollSession(ctx, "qr-1")
	if err != nil || pending.Status != "PENDING" {
		t.Fatalf("pending poll: %+v err=%v", pending, err)
	}
	if access, _ := c.Tokens().Get(); access != "" {
		t.Fatalf("PENDING poll must not store tokens, got %q", access)
	}

	// 扫码端（已登录设备）确认需 JWT 登录态。
	c.Tokens().Set("scannerJWT", "")
	confirmedState, err := qr.ConfirmSession(ctx, "qr-1")
	if err != nil || confirmedState.Status != "SCANNED" {
		t.Fatalf("confirm: %+v err=%v", confirmedState, err)
	}
	if captured["confirm_bearer"] != "Bearer scannerJWT" {
		t.Fatalf("confirm without bearer: %q", captured["confirm_bearer"])
	}

	done, err := qr.PollSession(ctx, "qr-1")
	if err != nil || done.Status != "CONFIRMED" {
		t.Fatalf("confirmed poll: %+v err=%v", done, err)
	}
	if done.Token == nil || done.Token.AccessToken != "accessToken" {
		t.Fatalf("confirmed token drifted: %+v", done.Token)
	}
	if access, refresh := c.Tokens().Get(); access != "accessToken" || refresh != "refreshToken" {
		t.Fatalf("CONFIRMED poll did not store one-time token: %q/%q", access, refresh)
	}
}

// TestQrLoginDeny 拒绝路径：会话转 DENIED，令牌不落存储。
func TestQrLoginDeny(t *testing.T) {
	_, c, captured, _ := newQrLoginFake(t)
	ctx := context.Background()
	qr := NewAuthenticationClient(c.Client).QrLogin
	c.Tokens().Set("scannerJWT", "")
	denied, err := qr.DenySession(ctx, "qr-1")
	if err != nil || denied.Status != "DENIED" {
		t.Fatalf("deny: %+v err=%v", denied, err)
	}
	if captured["deny_bearer"] != "Bearer scannerJWT" {
		t.Fatalf("deny without bearer: %q", captured["deny_bearer"])
	}
	if access, _ := c.Tokens().Get(); access != "scannerJWT" {
		t.Fatalf("deny must not touch token storage, got %q", access)
	}
}
