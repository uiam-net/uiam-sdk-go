package authentication_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/authentication"

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// authorize 域 wire 形状。contract/wire 快照源（uiam-server/.../contract/wire/）
// 尚无 authorize 目录；本文件按服务端 AuthorizeController.kt + AuthorizeReq /
// AuthorizeParamsResp / AuthorizeResp 的逐字段 @JsonProperty 手写同形 JSON
// （snake_case），以「unmarshal 断言钉形状 + httptest 回放全流程」替代 fixture 回放。
const authorizeParamsValidWire = `{
  "valid" : true,
  "app_name" : "appName",
  "app_type" : "appType",
  "space_id" : "spaceId",
  "requires_consent" : false,
  "scopes" : [ {
    "name" : "openid",
    "display_name" : "displayName",
    "description" : "description"
  } ],
  "error" : null,
  "approved_scopes" : [ "openid" ]
}`

const authorizeParamsInvalidWire = `{
  "valid" : false,
  "requires_consent" : true,
  "scopes" : [ ],
  "error" : "应用不存在: unknown"
}`

const authorizeRespWire = `{
  "redirect_url" : "https://app.example.com/cb?code=code123&state=state1"
}`

const consentApprovedWire = `{ "success" : true, "status" : "approved" }`

const consentDeniedWire = `{ "success" : false, "status" : "denied", "redirect_url" : "https://app.example.com/cb?error=access_denied" }`

// newAuthorizeStub 回放上述 wire 形状；请求体/查询串以 wire 键为断言对象，
// 键漂移（camelCase 等）直接 400，令 SDK 返回 APIError 使用例红。
func newAuthorizeStub(t *testing.T) (*httptest.Server, *uiam.Client, *map[string]string) {
	t.Helper()
	bearers := map[string]string{}
	decodeBody := func(r *http.Request) map[string]any {
		var m map[string]any
		_ = json.NewDecoder(r.Body).Decode(&m)
		return m
	}
	fail := func(w http.ResponseWriter, why string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"type": "/errors/bad_request", "title": "bad_request", "status": 400, "detail": why, "code": "bad_request", "timestamp": "2026-10-31T00:00:00Z", "debug": ""})
	}
	serve := func(w http.ResponseWriter, wire string) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(wire))
	}
	has := func(m map[string]any, key string) bool { _, ok := m[key]; return ok }

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/auth/authorize/params", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("client_id") == "" || r.URL.Query().Get("redirect_uri") == "" {
			fail(w, "params query drifted")
			return
		}
		if h := r.Header.Get("Authorization"); h != "" {
			if r.URL.Query().Get("scope") != "openid profile" {
				fail(w, "params scope query drifted")
				return
			}
			bearers["params"] = h
			serve(w, authorizeParamsValidWire)
			return
		}
		serve(w, authorizeParamsInvalidWire)
	})
	mux.HandleFunc("/v1/auth/authorize", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			fail(w, "authorize must be POST")
			return
		}
		bearers["authorize"] = r.Header.Get("Authorization")
		m := decodeBody(r)
		for _, key := range []string{"client_id", "redirect_uri", "scope", "state", "code_challenge", "code_challenge_method", "nonce", "resource"} {
			if !has(m, key) {
				fail(w, "authorize body key drifted: "+key)
				return
			}
		}
		serve(w, authorizeRespWire)
	})
	mux.HandleFunc("/v1/auth/consent", func(w http.ResponseWriter, r *http.Request) {
		bearers["consent"] = r.Header.Get("Authorization")
		m := decodeBody(r)
		if !has(m, "client_id") || !has(m, "action") {
			fail(w, "consent body keys drifted")
			return
		}
		if m["action"] == "approve" {
			serve(w, consentApprovedWire)
			return
		}
		if !has(m, "redirect_uri") {
			fail(w, "consent deny redirect_uri drifted")
			return
		}
		serve(w, consentDeniedWire)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv, c, &bearers
}

// TestAuthorizeWireShapePinning 把 DTO 逐字段钉在上面的 wire 形状上
// （fixture 缺位期间的形状守卫；键漂移 → 字段零值 → 断言红）。
func TestAuthorizeWireShapePinning(t *testing.T) {
	var params AuthorizeParamsResponse
	if err := json.Unmarshal([]byte(authorizeParamsValidWire), &params); err != nil {
		t.Fatalf("unmarshal params: %v", err)
	}
	if !params.Valid || params.AppName != "appName" || params.AppType != "appType" ||
		params.SpaceID != "spaceId" || params.RequiresConsent || params.Error != "" {
		t.Fatalf("params drifted: %+v", params)
	}
	if len(params.Scopes) != 1 || params.Scopes[0].Name != "openid" ||
		params.Scopes[0].DisplayName != "displayName" || params.Scopes[0].Description != "description" {
		t.Errorf("scopes drifted: %+v", params.Scopes)
	}

	var invalid AuthorizeParamsResponse
	if err := json.Unmarshal([]byte(authorizeParamsInvalidWire), &invalid); err != nil {
		t.Fatalf("unmarshal invalid: %v", err)
	}
	if invalid.Valid || !invalid.RequiresConsent || invalid.Error != "应用不存在: unknown" || len(invalid.Scopes) != 0 {
		t.Fatalf("invalid params drifted: %+v", invalid)
	}

	var authz AuthorizeResponse
	if err := json.Unmarshal([]byte(authorizeRespWire), &authz); err != nil {
		t.Fatalf("unmarshal authorize: %v", err)
	}
	if authz.RedirectURL != "https://app.example.com/cb?code=code123&state=state1" {
		t.Fatalf("authorize drifted: %+v", authz)
	}

	var approved ConsentResponse
	if err := json.Unmarshal([]byte(consentApprovedWire), &approved); err != nil {
		t.Fatalf("unmarshal consent: %v", err)
	}
	if !approved.Success {
		t.Fatalf("consent drifted: %+v", approved)
	}
	var denied ConsentResponse
	_ = json.Unmarshal([]byte(consentDeniedWire), &denied)
	if denied.Success {
		t.Fatalf("consent deny drifted: %+v", denied)
	}
}

// TestAuthorizeConsentFlow 全流程：params（匿名→invalid+error）→ consent approve
// → params（带 Bearer→valid）→ authorize 换 redirect_url → consent deny。
func TestAuthorizeConsentFlow(t *testing.T) {
	_, c, bearers := newAuthorizeStub(t)
	ctx := context.Background()
	n := NewAuthorizeClient(c.Client)

	// 未登录：params 返回 invalid + error（SDK 无 token 不带 Authorization 头）。
	invalid, err := n.AuthorizeParams(ctx, &AuthorizeParamsRequest{ClientID: "unknown", RedirectURI: "https://app.example.com/cb"})
	if err != nil {
		t.Fatalf("params anonymous: %v", err)
	}
	if invalid.Valid || invalid.Error == "" {
		t.Fatalf("anonymous params: %+v", invalid)
	}

	c.Tokens().Set("accessToken", "refreshToken")

	approved, err := n.Consent(ctx, &ConsentRequest{ClientID: "spa", Action: "approve", Scope: "openid profile", State: "state1"})
	if err != nil || !approved.Success {
		t.Fatalf("consent approve: %+v err=%v", approved, err)
	}
	if (*bearers)["consent"] != "Bearer accessToken" {
		t.Fatalf("consent without bearer: %q", (*bearers)["consent"])
	}

	params, err := n.AuthorizeParams(ctx, &AuthorizeParamsRequest{ClientID: "spa", RedirectURI: "https://app.example.com/cb", Scope: "openid profile"})
	if err != nil {
		t.Fatalf("params: %v", err)
	}
	if !params.Valid || params.RequiresConsent || params.Scopes[0].Name != "openid" || len(params.ApprovedScopes) != 1 || params.ApprovedScopes[0] != "openid" {
		t.Fatalf("valid params: %+v", params)
	}
	if (*bearers)["params"] != "Bearer accessToken" {
		t.Fatalf("params without bearer: %q", (*bearers)["params"])
	}

	authz, err := n.Authorize(ctx, &AuthorizeRequest{
		ClientID:            "spa",
		RedirectURI:         "https://app.example.com/cb",
		Scope:               "openid profile",
		State:               "state1",
		CodeChallenge:       "codeChallenge",
		CodeChallengeMethod: "S256",
		Nonce:               "nonce1",
		Resource:            "https://api.example.com",
	})
	if err != nil {
		t.Fatalf("authorize: %v", err)
	}
	if authz.RedirectURL != "https://app.example.com/cb?code=code123&state=state1" {
		t.Fatalf("redirect url drifted: %+v", authz)
	}
	if (*bearers)["authorize"] != "Bearer accessToken" {
		t.Fatalf("authorize without bearer: %q", (*bearers)["authorize"])
	}

	denied, err := n.Consent(ctx, &ConsentRequest{ClientID: "spa", Action: "deny", RedirectURI: "https://app.example.com/cb"})
	if err != nil || denied.Success || denied.Status != "denied" || denied.RedirectURL == "" {
		t.Fatalf("consent deny: %+v err=%v", denied, err)
	}
}
