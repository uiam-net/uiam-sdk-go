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
	"os"
	"sync"
	"testing"
)

// newProfileStub 回放 /v1/user/profile/** 的 wire fixtures（无契约类的字面 Map
// 端点用手写 JSON），并记录收到的 Bearer 与路径，供全流程用例断言。
func newProfileStub(t *testing.T) (*httptest.Server, *uiam.Client, *profileSpy) {
	t.Helper()
	spy := &profileSpy{mu: sync.Mutex{}, bearers: map[string]string{}, paths: map[string]string{}, bodies: map[string]string{}}
	raw := func(name string) []byte {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read fixture %s: %v", name, err)
		}
		return b
	}
	writeRaw := func(w http.ResponseWriter, b []byte) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}
	writeMap := func(w http.ResponseWriter, m map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(m)
	}

	mux := http.NewServeMux()
	spy.handle(mux, "GET", "/v1/user/profile", func(w http.ResponseWriter, r *http.Request) {
		writeRaw(w, raw("../testdata/wire/profile/ProfileResp.json"))
	})
	spy.handle(mux, "PUT", "/v1/user/profile", func(w http.ResponseWriter, r *http.Request) {
		writeRaw(w, raw("../testdata/wire/profile/ProfileResp.json"))
	})
	spy.handle(mux, "PUT", "/v1/user/profile/password", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	spy.handle(mux, "GET", "/v1/user/profile/mfa", func(w http.ResponseWriter, _ *http.Request) {
		writeMap(w, map[string]any{"mfa_enabled": true})
	})
	spy.handle(mux, "GET", "/v1/user/profile/mfa/factors", func(w http.ResponseWriter, _ *http.Request) {
		writeRaw(w, append([]byte("["), append(raw("../testdata/wire/profile/MfaFactorResp.json"), ']')...))
	})
	spy.handle(mux, "POST", "/v1/user/profile/mfa/totp/setup", func(w http.ResponseWriter, _ *http.Request) {
		writeRaw(w, raw("../testdata/wire/profile/TotpSetupResp.json"))
	})
	spy.handle(mux, "POST", "/v1/user/profile/mfa/totp/activate", func(w http.ResponseWriter, _ *http.Request) {
		writeMap(w, map[string]any{"activated": true})
	})
	spy.handle(mux, "POST", "/v1/user/profile/mfa/sms/send", func(w http.ResponseWriter, _ *http.Request) {
		// 服务端 Map 字面键为 camelCase（命名策略不改写 Map 键）。
		writeMap(w, map[string]any{"success": true, "expiresIn": 300, "errorMessage": ""})
	})
	spy.handle(mux, "POST", "/v1/user/profile/mfa/sms/activate", func(w http.ResponseWriter, _ *http.Request) {
		writeMap(w, map[string]any{"activated": true})
	})
	spy.handle(mux, "POST", "/v1/user/profile/mfa/backup-codes/generate", func(w http.ResponseWriter, _ *http.Request) {
		writeMap(w, map[string]any{"codes": []string{"bc-1", "bc-2"}, "remaining": 2})
	})
	spy.handle(mux, "GET", "/v1/user/profile/mfa/backup-codes/count", func(w http.ResponseWriter, _ *http.Request) {
		writeMap(w, map[string]any{"remaining": 2})
	})
	spy.handle(mux, "DELETE", "/v1/user/profile/mfa/factor-1", func(w http.ResponseWriter, _ *http.Request) {
		writeMap(w, map[string]any{"removed": true})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("accessToken", "refreshToken")
	return srv, c, spy
}

// profileSpy 记录每个端点的 Bearer、实际方法/路径与请求体。
type profileSpy struct {
	mu      sync.Mutex
	bearers map[string]string
	paths   map[string]string
	bodies  map[string]string
}

func (s *profileSpy) handle(mux *http.ServeMux, method, path string, h http.HandlerFunc) {
	// 方法前缀注册：同一路径的 GET/PUT（/v1/user/profile）在 Go 1.22+ ServeMux
	// 下必须带方法消歧；方法不匹配由 mux 直接 405。
	mux.HandleFunc(method+" "+path, func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		if b := r.Header.Get("Authorization"); b != "" {
			s.bearers[path] = b
		}
		s.paths[path] = r.Method
		if r.Body != nil {
			raw, _ := io.ReadAll(r.Body)
			s.bodies[path] = string(raw)
		}
		s.mu.Unlock()
		h(w, r)
	})
}

func TestFixtureProfileResp(t *testing.T) {
	var resp ProfileResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/profile/ProfileResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.ID != "id" || resp.TenantID != "tenantId" || resp.SpaceID != "spaceId" || resp.Username != "username" {
		t.Errorf("profile identity drifted: %+v", resp)
	}
	if resp.DisplayName != "displayName" || resp.Email != "email" || resp.Phone != "phone" || resp.AvatarURL != "avatarUrl" || resp.MemberType != "memberType" {
		t.Errorf("profile display fields drifted: %+v", resp)
	}
	if resp.Status != 1 || !resp.HasPassword || !resp.MfaEnabled || resp.CreatedAt != "2026-01-01T00:00:00" {
		t.Errorf("profile flags drifted: %+v", resp)
	}
}

func TestFixtureMfaFactorResp(t *testing.T) {
	var resp MfaFactorResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/profile/MfaFactorResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.CredentialID != "credentialId" || resp.Type != "type" ||
		resp.CreatedAt != "2026-01-01T00:00:00Z" || resp.LastUsedAt != "2026-01-01T00:00:00Z" {
		t.Errorf("mfa factor drifted: %+v", resp)
	}
}

func TestFixtureTotpSetupResp(t *testing.T) {
	var resp TotpSetupResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/profile/TotpSetupResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.CredentialID != "credentialId" || resp.Secret != "secret" ||
		resp.QRCodeURL != "qrCodeUrl" || resp.Issuer != "issuer" || resp.Account != "account" {
		t.Errorf("totp setup drifted: %+v", resp)
	}
}

func TestProfileNamespaceFlow(t *testing.T) {
	_, c, spy := newProfileStub(t)
	ctx := context.Background()
	p := NewAccountClient(c.Client).Profile

	// 1) 读资料（fixture 回放钉形状）。
	got, err := p.Get(ctx)
	if err != nil || got.Username != "username" || !got.MfaEnabled {
		t.Fatalf("get profile: %+v err=%v", got, err)
	}

	// 2) 改资料 → 改密码（请求体形状断言；改密成功服务端吊销全部令牌）。
	if _, err := p.Update(ctx, &ProfileUpdateRequest{DisplayName: "Neo", AvatarURL: "https://a/b.png"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if body := spy.bodies["/v1/user/profile"]; body != `{"display_name":"Neo","avatar_url":"https://a/b.png"}` {
		t.Fatalf("update body drifted: %s", body)
	}
	if err := p.ChangePassword(ctx, &PasswordChangeRequest{OldPassword: "old", NewPassword: "new"}); err != nil {
		t.Fatalf("change password: %v", err)
	}
	if body := spy.bodies["/v1/user/profile/password"]; body != `{"old_password":"old","new_password":"new"}` {
		t.Fatalf("password body drifted: %s", body)
	}

	// 3) MFA 状态 → 因子清单。
	st, err := p.MfaStatus(ctx)
	if err != nil || !st.MfaEnabled {
		t.Fatalf("mfa status: %+v err=%v", st, err)
	}
	factors, err := p.MfaFactors(ctx)
	if err != nil || len(factors) != 1 || factors[0].CredentialID != "credentialId" || factors[0].Type != "type" {
		t.Fatalf("mfa factors: %+v err=%v", factors, err)
	}

	// 4) TOTP 两步流：setup 拿 credential_id/secret → activate 绑定。
	setup, err := p.TotpSetup(ctx)
	if err != nil || setup.CredentialID != "credentialId" || setup.Secret != "secret" {
		t.Fatalf("totp setup: %+v err=%v", setup, err)
	}
	act, err := p.TotpActivate(ctx, &MfaTotpActivateRequest{CredentialID: setup.CredentialID, Code: "123456"})
	if err != nil || !act.Activated {
		t.Fatalf("totp activate: %+v err=%v", act, err)
	}
	if body := spy.bodies["/v1/user/profile/mfa/totp/activate"]; body != `{"credential_id":"credentialId","code":"123456"}` {
		t.Fatalf("totp activate body drifted: %s", body)
	}

	// 5) SMS 两步流：send → activate。
	sms, err := p.SmsSend(ctx, &MfaSmsSendRequest{Phone: "+8613800000000"})
	if err != nil || !sms.Success || sms.ExpiresIn != 300 {
		t.Fatalf("sms send: %+v err=%v", sms, err)
	}
	smsAct, err := p.SmsActivate(ctx, &MfaSmsActivateRequest{Phone: "+8613800000000", Code: "654321"})
	if err != nil || !smsAct.Activated {
		t.Fatalf("sms activate: %+v err=%v", smsAct, err)
	}

	// 6) 备份码：generate（明文仅此一次）→ count。
	bc, err := p.GenerateBackupCodes(ctx)
	if err != nil || len(bc.Codes) != 2 || bc.Remaining != 2 {
		t.Fatalf("backup codes: %+v err=%v", bc, err)
	}
	cnt, err := p.BackupCodeCount(ctx)
	if err != nil || cnt.Remaining != 2 {
		t.Fatalf("backup count: %+v err=%v", cnt, err)
	}

	// 7) 删除因子：DELETE /v1/user/profile/mfa/{factorId}（路径来自 TS BASE 拼接）。
	rm, err := p.DisableFactor(ctx, "factor-1")
	if err != nil || !rm.Removed {
		t.Fatalf("disable factor: %+v err=%v", rm, err)
	}
	if m := spy.paths["/v1/user/profile/mfa/factor-1"]; m != http.MethodDelete {
		t.Fatalf("disable factor method = %s, want DELETE", m)
	}

	// 8) 全部 12 个端点都必须带 Bearer。
	for _, path := range []string{
		"/v1/user/profile", "/v1/user/profile/password", "/v1/user/profile/mfa",
		"/v1/user/profile/mfa/factors", "/v1/user/profile/mfa/totp/setup",
		"/v1/user/profile/mfa/totp/activate", "/v1/user/profile/mfa/sms/send",
		"/v1/user/profile/mfa/sms/activate", "/v1/user/profile/mfa/backup-codes/generate",
		"/v1/user/profile/mfa/backup-codes/count", "/v1/user/profile/mfa/factor-1",
	} {
		if got := spy.bearers[path]; got != "Bearer accessToken" {
			t.Fatalf("%s bearer = %q", path, got)
		}
	}
}
