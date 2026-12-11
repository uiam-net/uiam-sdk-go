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

// ---- fixtures 钉形状：passkey 混合 wire 方言（响应键大多锁 camel，
// 唯 authenticator_selection 收 snake 键）----

func TestFixtureWebAuthnRegistrationResp(t *testing.T) {
	var resp WebAuthnRegistrationResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/passkey/WebAuthnRegistrationResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Challenge != "challenge" || resp.RPID != "rpId" || resp.RPName != "rpName" || resp.Timeout != 1 {
		t.Errorf("registration resp header drifted: %+v", resp)
	}
	if resp.User == nil || resp.User.ID != "id" || resp.User.DisplayName != "displayName" {
		t.Errorf("registration user drifted: %+v", resp.User)
	}
	if resp.UserVerification != "userVerification" || resp.Attestation != "attestation" {
		t.Errorf("registration options drifted: %+v", resp)
	}
	if len(resp.ExcludeCredentials) != 1 || resp.ExcludeCredentials[0].ID != "id" || resp.ExcludeCredentials[0].Type != "type" {
		t.Errorf("excludeCredentials drifted: %+v", resp.ExcludeCredentials)
	}
	// 服务端唯一 snake 键：authenticator_selection。
	if resp.AuthenticatorSelection == nil ||
		resp.AuthenticatorSelection.AuthenticatorAttachment != "authenticatorAttachment" ||
		!resp.AuthenticatorSelection.RequireUserVerification ||
		resp.AuthenticatorSelection.ResidentKey != "residentKey" {
		t.Errorf("authenticator_selection drifted: %+v", resp.AuthenticatorSelection)
	}
	if resp.Extensions["sample_key"] != "sample_value" {
		t.Errorf("extensions drifted: %+v", resp.Extensions)
	}
}

func TestFixtureWebAuthnLoginResp(t *testing.T) {
	var resp WebAuthnLoginResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/passkey/WebAuthnLoginResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Challenge != "challenge" || resp.RPID != "rpId" || resp.Timeout != 1 || resp.UserVerification != "userVerification" {
		t.Errorf("login resp header drifted: %+v", resp)
	}
	if len(resp.AllowCredentials) != 1 || resp.AllowCredentials[0].ID != "id" {
		t.Errorf("allowCredentials drifted: %+v", resp.AllowCredentials)
	}
	if resp.User == nil || resp.User.Name != "name" || resp.User.Icon != "icon" {
		t.Errorf("login user drifted: %+v", resp.User)
	}
	// 服务端 WebAuthnLoginResp.token 为 String（access token），非嵌套令牌对象。
	if resp.Token != "token" || !resp.Success {
		t.Errorf("login token/success drifted: %+v", resp)
	}
}

func TestFixtureWebAuthnCredentialResp(t *testing.T) {
	var cred WebAuthnCredentialResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/passkey/WebAuthnCredentialResp.json"), &cred); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if cred.CredentialID != "credentialId" || cred.Type != "type" || cred.DisplayName != "displayName" {
		t.Errorf("credential core drifted: %+v", cred)
	}
	if len(cred.Transports) != 1 || cred.Transports[0] != "transports" || cred.AttestationType != "attestationType" || cred.AAGUID != "aaguid" {
		t.Errorf("credential meta drifted: %+v", cred)
	}
	if !cred.IsDiscoverable || !cred.IsBackup || !cred.IsBackupEligible {
		t.Errorf("credential flags drifted: %+v", cred)
	}
	if cred.LastUsedAt != "2026-01-01T00:00:00Z" || cred.CreatedAt != "2026-01-01T00:00:00Z" || cred.IconURL != "iconUrl" {
		t.Errorf("credential timestamps drifted: %+v", cred)
	}
}

// ---- httptest 桩：请求方言 + 断言/注册全流程 ----

// newPasskeyFake 桩服务端 WebAuthnController；body 键捕获进 captured 供
// 方言断言（options 请求 snake 键 / result 请求 camel 键）。
func newPasskeyFake(t *testing.T) (*httptest.Server, *uiam.Client, map[string]any) {
	t.Helper()
	captured := map[string]any{}
	captureBody := func(name string, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		captured[name] = body
		captured[name+"_query"] = r.URL.Query()
		captured[name+"_bearer"] = r.Header.Get("Authorization")
	}
	writeFixture := func(w http.ResponseWriter, name string) {
		writeRawJSON(w, wiretest.Load(t, "../testdata/wire/passkey/"+name))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/authn/passkey/attestation/options", func(w http.ResponseWriter, r *http.Request) {
		captureBody("attestation_options", r)
		writeFixture(w, "WebAuthnRegistrationResp.json")
	})
	mux.HandleFunc("POST /v1/authn/passkey/attestation/result", func(w http.ResponseWriter, r *http.Request) {
		captureBody("attestation_result", r)
		writeRawJSON(w, []byte("true"))
	})
	mux.HandleFunc("POST /v1/authn/passkey/assertion/options", func(w http.ResponseWriter, r *http.Request) {
		captureBody("assertion_options", r)
		// options 阶段不带 token/success：从 fixture 剥离后回放。
		var m map[string]any
		if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/passkey/WebAuthnLoginResp.json"), &m); err != nil {
			t.Fatalf("fixture: %v", err)
		}
		delete(m, "token")
		m["success"] = false
		writeRawJSON(w, mustJSON(t, m))
	})
	mux.HandleFunc("POST /v1/authn/passkey/assertion/result", func(w http.ResponseWriter, r *http.Request) {
		captureBody("assertion_result", r)
		writeFixture(w, "WebAuthnLoginResp.json")
	})
	mux.HandleFunc("GET /v1/authn/passkey/credentials", func(w http.ResponseWriter, r *http.Request) {
		captured["credentials_bearer"] = r.Header.Get("Authorization")
		writeRawJSON(w, []byte("["+string(wiretest.Load(t, "../testdata/wire/passkey/WebAuthnCredentialResp.json"))+"]"))
	})
	mux.HandleFunc("DELETE /v1/authn/passkey/credentials/cred-1", func(w http.ResponseWriter, r *http.Request) {
		captured["delete_bearer"] = r.Header.Get("Authorization")
		writeRawJSON(w, []byte("true"))
	})
	mux.HandleFunc("PUT /v1/authn/passkey/credentials/cred-1", func(w http.ResponseWriter, r *http.Request) {
		captureBody("update", r)
		writeRawJSON(w, []byte("true"))
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv, c, captured
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return raw
}

// bodyHasKey 断言捕获的请求体含/不含指定 wire 键（方言钉死）。
func bodyHasKey(t *testing.T, body map[string]any, key string, want bool) {
	t.Helper()
	_, has := body[key]
	if has != want {
		t.Fatalf("request body key %q present=%v, want %v: %v", key, has, want, body)
	}
}

// TestPasskeyAssertionFlow 全流程：assertion/options（请求键 user_identifier
// snake）→ assertion/result（请求键锁定 camel；fixture 回放 token 自动入存储
// 且保留存量 refresh）→ credentials 列表（camel wire 键）。
func TestPasskeyAssertionFlow(t *testing.T) {
	_, c, captured := newPasskeyFake(t)
	ctx := context.Background()
	pk := NewAuthenticationClient(c.Client).Passkey

	opts, err := pk.AssertionOptions(ctx, &WebAuthnAssertionOptionsRequest{UserIdentifier: "user-1"})
	if err != nil {
		t.Fatalf("assertion options: %v", err)
	}
	body := captured["assertion_options"].(map[string]any)
	bodyHasKey(t, body, "user_identifier", true) // 服务端锁定 snake 键
	bodyHasKey(t, body, "userIdentifier", false) // camel 键不得出现
	if body["user_identifier"] != "user-1" {
		t.Fatalf("user_identifier value drifted: %v", body)
	}
	if opts.Challenge != "challenge" || opts.RPID != "rpId" || len(opts.AllowCredentials) != 1 {
		t.Fatalf("assertion options drifted: %+v", opts)
	}

	// 预置存量 refresh token：断言响应只带 access token，SDK 应保留存量 refresh。
	c.Tokens().Set("old-access", "prev-refresh")
	result, err := pk.AssertionResult(ctx, &WebAuthnLoginRequest{
		UserIdentifier:    "user-1",
		CredentialID:      "cred-1",
		ClientDataJSON:    "e30",
		AuthenticatorData: "authData",
		Signature:         "sig",
		UserHandle:        "uh",
	})
	if err != nil {
		t.Fatalf("assertion result: %v", err)
	}
	rbody := captured["assertion_result"].(map[string]any)
	for _, key := range []string{"userIdentifier", "credentialId", "clientDataJSON", "authenticatorData", "signature", "userHandle"} {
		bodyHasKey(t, rbody, key, true) // 请求键锁定 camel（WebAuthn 浏览器惯例）
	}
	bodyHasKey(t, rbody, "user_identifier", false)
	if result.Token != "token" || !result.Success {
		t.Fatalf("assertion result drifted: %+v", result)
	}
	if access, refresh := c.Tokens().Get(); access != "token" || refresh != "prev-refresh" {
		t.Fatalf("token storage drifted: %q/%q", access, refresh)
	}

	creds, err := pk.ListCredentials(ctx)
	if err != nil {
		t.Fatalf("list credentials: %v", err)
	}
	if len(creds) != 1 || creds[0].CredentialID != "credentialId" || creds[0].IconURL != "iconUrl" {
		t.Fatalf("credentials drifted: %+v", creds)
	}
	if captured["credentials_bearer"] != "Bearer token" {
		t.Fatalf("credentials without bearer: %q", captured["credentials_bearer"])
	}
}

// TestPasskeyAttestationFlow 注册流程：attestation/options 请求键为
// display_name（snake，服务端未注解走全局策略），result 请求键锁定 camel。
func TestPasskeyAttestationFlow(t *testing.T) {
	_, c, captured := newPasskeyFake(t)
	ctx := context.Background()
	c.Tokens().Set("jwt-1", "")
	pk := NewAuthenticationClient(c.Client).Passkey

	reg, err := pk.AttestationOptions(ctx, &WebAuthnAttestationOptionsRequest{DisplayName: "Laptop"})
	if err != nil {
		t.Fatalf("attestation options: %v", err)
	}
	body := captured["attestation_options"].(map[string]any)
	bodyHasKey(t, body, "display_name", true)
	bodyHasKey(t, body, "displayName", false)
	if body["display_name"] != "Laptop" {
		t.Fatalf("display_name value drifted: %v", body)
	}
	// 响应钉在 fixtures passkey/WebAuthnRegistrationResp.json（含 snake 的
	// authenticator_selection 键）。
	if reg.AuthenticatorSelection == nil || reg.AuthenticatorSelection.ResidentKey != "residentKey" {
		t.Fatalf("attestation options resp drifted: %+v", reg)
	}
	if captured["attestation_options_bearer"] != "Bearer jwt-1" {
		t.Fatalf("attestation options without bearer: %q", captured["attestation_options_bearer"])
	}

	ok, err := pk.AttestationResult(ctx, &WebAuthnRegistrationRequest{
		DisplayName:       "Laptop",
		ClientDataJSON:    "e30",
		AttestationObject: "o",
		Transports:        []string{"internal"},
	})
	if err != nil || !ok {
		t.Fatalf("attestation result: %v err=%v", ok, err)
	}
	rbody := captured["attestation_result"].(map[string]any)
	for _, key := range []string{"displayName", "clientDataJSON", "attestationObject"} {
		bodyHasKey(t, rbody, key, true)
	}
	bodyHasKey(t, rbody, "display_name", false)
}

// TestPasskeyCredentialManagement：delete 走路径段、update 的 displayName 走
// query 参数（服务端 ModelAttribute 绑定，无 JSON body）。
func TestPasskeyCredentialManagement(t *testing.T) {
	_, c, captured := newPasskeyFake(t)
	ctx := context.Background()
	c.Tokens().Set("jwt-1", "")
	pk := NewAuthenticationClient(c.Client).Passkey

	if ok, err := pk.DeleteCredential(ctx, "cred-1"); err != nil || !ok {
		t.Fatalf("delete: %v err=%v", ok, err)
	}
	if captured["delete_bearer"] != "Bearer jwt-1" {
		t.Fatalf("delete without bearer: %q", captured["delete_bearer"])
	}

	if ok, err := pk.UpdateCredential(ctx, "cred-1", "My Laptop"); err != nil || !ok {
		t.Fatalf("update: %v err=%v", ok, err)
	}
	if q := captured["update_query"].(url.Values); q.Get("displayName") != "My Laptop" {
		t.Fatalf("update displayName query drifted: %v", q)
	}
	body := captured["update"].(map[string]any)
	if len(body) != 0 {
		t.Fatalf("update must not send JSON body (server binds query), got %v", body)
	}
}
