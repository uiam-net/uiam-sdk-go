package authentication_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/authentication"

	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

// 行为测试：client_credentials 走 Basic 认证 + form wire（grant_type/scope），
// 机器令牌不落 TokenStorage（防与会话令牌混存污染用户态）。
func TestOIDCClientCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/oidc/token" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("content-type = %q", ct)
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != "suite-provisioner" || pass != "one-time-secret" {
			t.Errorf("basic auth = %q/%q ok=%v", user, pass, ok)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		if got := r.PostForm.Get("grant_type"); got != "client_credentials" {
			t.Errorf("grant_type = %q", got)
		}
		if got := r.PostForm.Get("scope"); got != "openid" {
			t.Errorf("scope = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token": "machine-token", "token_type": "Bearer",
			"expires_in": 3600}`))
	}))
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("user-session-token", "refresh")

	resp, err := NewAuthenticationClient(c.Client).OIDC.ClientCredentials(context.Background(),
		&ClientCredentialsRequest{ClientID: "suite-provisioner", ClientSecret: "one-time-secret"})
	if err != nil {
		t.Fatalf("client credentials: %v", err)
	}
	if resp.AccessToken != "machine-token" || resp.TokenType != "Bearer" || resp.ExpiresIn != 3600 {
		t.Fatalf("token drifted: %+v", resp)
	}
	if access, _ := c.Tokens().Get(); access != "user-session-token" {
		t.Fatalf("machine token leaked into TokenStorage: %q", access)
	}
}

// 行为测试：invalid_client 的 RFC 6749 错误体归一到 APIError.Code
// （密钥错/应用不存在是验收链常见故障，Code 可判别）。
func TestOIDCClientCredentialsInvalidClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error": "invalid_client",
			"errors": {"client_id": "unknown client"}}`))
	}))
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = NewAuthenticationClient(c.Client).OIDC.ClientCredentials(context.Background(),
		&ClientCredentialsRequest{ClientID: "nope", ClientSecret: "nope"})
	if err == nil {
		t.Fatal("expected error for invalid_client")
	}
	var apiErr *rest.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T, want *rest.APIError", err)
	}
	if apiErr.HTTPStatus != http.StatusUnauthorized || apiErr.Code != "invalid_client" {
		t.Fatalf("apiErr = %+v", apiErr)
	}
}

// 基线：Basic 头确实按 RFC 7617 base64("user:pass") 编码（DoForm 与
// http.Request.SetBasicAuth 的端到端抽查，钉住 wire 细节防回归）。
func TestDoFormBasicAuthWire(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c.DoForm(context.Background(), "/x", nil, "u", "p", nil); err != nil {
		t.Fatalf("DoForm: %v", err)
	}
	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("u:p"))
	if got != want {
		t.Fatalf("authorization = %q, want %q", got, want)
	}
}

// 行为测试：authorization_code 走 Basic 认证 + form wire（grant_type/code/
// redirect_uri/code_verifier），令牌不落 TokenStorage（防与会话令牌混存）。
func TestOIDCAuthorizationCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/oidc/token" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != "web-app" || pass != "app-secret" {
			t.Errorf("basic auth = %q/%q ok=%v", user, pass, ok)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("parse form: %v", err)
		}
		for field, want := range map[string]string{
			"grant_type":    "authorization_code",
			"code":          "auth-code-1",
			"redirect_uri":  "https://app.example.com/callback",
			"code_verifier": "pkce-verifier-plain",
		} {
			if got := r.PostForm.Get(field); got != want {
				t.Errorf("%s = %q, want %q", field, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token": "authcode-token", "refresh_token": "authcode-refresh",
			"token_type": "Bearer", "expires_in": 3600, "scope": "openid profile"}`))
	}))
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("user-session-token", "refresh")

	resp, err := NewAuthenticationClient(c.Client).OIDC.AuthorizationCode(context.Background(),
		&AuthorizationCodeRequest{
			ClientID: "web-app", ClientSecret: "app-secret",
			Code: "auth-code-1", RedirectURI: "https://app.example.com/callback",
			CodeVerifier: "pkce-verifier-plain",
		})
	if err != nil {
		t.Fatalf("authorization code: %v", err)
	}
	if resp.AccessToken != "authcode-token" || resp.RefreshToken != "authcode-refresh" || resp.Scope != "openid profile" {
		t.Fatalf("token drifted: %+v", resp)
	}
	if access, _ := c.Tokens().Get(); access != "user-session-token" {
		t.Fatalf("exchanged token leaked into TokenStorage: %q", access)
	}
}

func TestOIDCRejectsPasswordGrantBeforeTransport(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("password grant reached the HTTP server")
	}))
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := NewAuthenticationClient(c.Client).OIDC.Token(context.Background(), &OIDCTokenRequest{
		GrantType: "password", Username: "alice", Password: "pw", TenantCode: "acme",
	})
	if resp != nil || err == nil || !strings.Contains(err.Error(), "authorization_code with PKCE") {
		t.Fatalf("expected local password grant rejection with migration guidance, got %v", err)
	}
}
