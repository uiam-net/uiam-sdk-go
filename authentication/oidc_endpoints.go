package authentication

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// OIDCTokenRequest holds the form parameters for an OIDC token grant.
// ClientAuthStyle defaults to "basic" with a secret, or may be "post".
// A public client sends only its client ID in the form. Endpoint may be a
// relative server path or a trusted absolute URL obtained from discovery.
type OIDCTokenRequest struct {
	GrantType       string `json:"grant_type,omitempty"`
	ClientID        string `json:"client_id,omitempty"`
	ClientSecret    string `json:"client_secret,omitempty"`
	ClientAuthStyle string `json:"client_auth_style,omitempty"`
	Endpoint        string `json:"endpoint,omitempty"`
	Code            string `json:"code,omitempty"`
	RedirectURI     string `json:"redirect_uri,omitempty"`
	CodeVerifier    string `json:"code_verifier,omitempty"`
	RefreshToken    string `json:"refresh_token,omitempty"`
	// Deprecated: The password grant is retired. Use authorization_code with PKCE (S256).
	Username string `json:"username,omitempty"`
	// Deprecated: The password grant is retired. Use authorization_code with PKCE (S256).
	Password string `json:"password,omitempty"`
	// Deprecated: The password grant is retired. Use authorization_code with PKCE (S256).
	TenantCode string `json:"tenant_code,omitempty"`
	Scope      string `json:"scope,omitempty"`
}

// Token exchanges a grant for tokens without replacing the caller's session.
func (n *OIDCClient) Token(ctx context.Context, req *OIDCTokenRequest) (*OIDCTokenResponse, error) {
	form := url.Values{"grant_type": {req.GrantType}}
	switch req.GrantType {
	case "authorization_code":
		form.Set("code", req.Code)
		form.Set("redirect_uri", req.RedirectURI)
		setIfPresent(form, "code_verifier", req.CodeVerifier)
	case "refresh_token":
		form.Set("refresh_token", req.RefreshToken)
		setIfPresent(form, "scope", req.Scope)
	case "password":
		return nil, fmt.Errorf("uiam: OAuth password grant retired. Use authorization_code with PKCE (S256)")
	case "client_credentials":
		setIfPresent(form, "scope", req.Scope)
	default:
		return nil, fmt.Errorf("uiam: unsupported OIDC grant type")
	}
	basicUser, basicPassword := clientAuth(form, req.ClientID, req.ClientSecret, req.ClientAuthStyle)
	endpoint := req.Endpoint
	if endpoint == "" {
		endpoint = "/oidc/token"
	}
	var resp OIDCTokenResponse
	if err := n.c.DoForm(ctx, endpoint, form, basicUser, basicPassword, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// OIDCTokenHintRequest is used by introspection and revocation. ClientAuthStyle
// and Endpoint have the same semantics as in OIDCTokenRequest.
type OIDCTokenHintRequest struct {
	Token           string `json:"token,omitempty"`
	TokenTypeHint   string `json:"token_type_hint,omitempty"`
	ClientID        string `json:"client_id,omitempty"`
	ClientSecret    string `json:"client_secret,omitempty"`
	ClientAuthStyle string `json:"client_auth_style,omitempty"`
	Endpoint        string `json:"endpoint,omitempty"`
}

// Introspect returns the token status and the provider's additional claims.
func (n *OIDCClient) Introspect(ctx context.Context, req *OIDCTokenHintRequest) (map[string]any, error) {
	var resp map[string]any
	if err := n.tokenHint(ctx, req, "/oidc/introspect", &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// Revoke revokes a token or refresh token.
func (n *OIDCClient) Revoke(ctx context.Context, req *OIDCTokenHintRequest) error {
	return n.tokenHint(ctx, req, "/oidc/revoke", nil)
}

func (n *OIDCClient) tokenHint(ctx context.Context, req *OIDCTokenHintRequest, endpoint string, out any) error {
	if req.Endpoint != "" {
		endpoint = req.Endpoint
	}
	form := url.Values{"token": {req.Token}}
	setIfPresent(form, "token_type_hint", req.TokenTypeHint)
	user, password := clientAuth(form, req.ClientID, req.ClientSecret, req.ClientAuthStyle)
	return n.c.DoForm(ctx, endpoint, form, user, password, out)
}

// UserInfo returns OIDC claims for the supplied access token.
func (n *OIDCClient) UserInfo(ctx context.Context, accessToken string) (map[string]any, error) {
	var claims map[string]any
	headers := map[string]string{"Authorization": "Bearer " + accessToken}
	if err := n.c.DoWithHeaders(ctx, http.MethodGet, "/oidc/userinfo", nil, headers, nil, &claims, false); err != nil {
		return nil, err
	}
	return claims, nil
}

// Discovery returns the issuer metadata, including any provider extensions.
func (n *OIDCClient) Discovery(ctx context.Context, issuer string) (map[string]any, error) {
	u, err := url.Parse(issuer)
	if err != nil || u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("uiam: expected an HTTP(S) OIDC issuer URL")
	}
	var doc map[string]any
	endpoint := strings.TrimRight(issuer, "/") + "/.well-known/openid-configuration"
	if err := n.c.Do(ctx, http.MethodGet, endpoint, nil, nil, &doc, false); err != nil {
		return nil, err
	}
	return doc, nil
}

// JWKS returns the public signing keys as JWK objects.
func (n *OIDCClient) JWKS(ctx context.Context) (*OIDCJWKSResponse, error) {
	var resp OIDCJWKSResponse
	if err := n.c.Do(ctx, http.MethodGet, "/oidc/jwks", nil, nil, &resp, false); err != nil {
		return nil, err
	}
	return &resp, nil
}

type OIDCJWKSResponse struct {
	Keys []map[string]any `json:"keys"`
}

// OIDCAuthorizeURLRequest supports either a trusted authorization endpoint or
// discovery from Issuer. S256 is enabled by default.
type OIDCAuthorizeURLRequest struct {
	ClientID              string `json:"client_id,omitempty"`
	RedirectURI           string `json:"redirect_uri,omitempty"`
	Issuer                string `json:"issuer,omitempty"`
	AuthorizationEndpoint string `json:"authorization_endpoint,omitempty"`
	Scope                 string `json:"scope,omitempty"`
	State                 string `json:"state,omitempty"`
	Nonce                 string `json:"nonce,omitempty"`
	Prompt                string `json:"prompt,omitempty"`
	LoginHint             string `json:"login_hint,omitempty"`
	DisablePKCE           bool   `json:"disable_pkce,omitempty"`
}

type OIDCAuthorizeURL struct {
	URL          string `json:"url"`
	State        string `json:"state"`
	CodeVerifier string `json:"code_verifier,omitempty"`
}

// BuildAuthorizeURL creates the authorization redirect and the callback state.
func (n *OIDCClient) BuildAuthorizeURL(ctx context.Context, req *OIDCAuthorizeURLRequest) (*OIDCAuthorizeURL, error) {
	endpoint := req.AuthorizationEndpoint
	if endpoint == "" {
		doc, err := n.Discovery(ctx, req.Issuer)
		if err != nil {
			return nil, err
		}
		endpoint, _ = doc["authorization_endpoint"].(string)
	}
	u, err := url.Parse(endpoint)
	if err != nil || u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, fmt.Errorf("uiam: expected an HTTP(S) authorization endpoint")
	}
	state := req.State
	if state == "" {
		state, err = randomURLString(24)
		if err != nil {
			return nil, err
		}
	}
	scope := req.Scope
	if scope == "" {
		scope = "openid"
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", req.ClientID)
	q.Set("redirect_uri", req.RedirectURI)
	q.Set("scope", scope)
	q.Set("state", state)
	setIfPresent(q, "nonce", req.Nonce)
	setIfPresent(q, "prompt", req.Prompt)
	setIfPresent(q, "login_hint", req.LoginHint)
	var verifier string
	if !req.DisablePKCE {
		verifier, err = randomURLString(32)
		if err != nil {
			return nil, err
		}
		digest := sha256.Sum256([]byte(verifier))
		q.Set("code_challenge", base64.RawURLEncoding.EncodeToString(digest[:]))
		q.Set("code_challenge_method", "S256")
	}
	u.RawQuery = q.Encode()
	return &OIDCAuthorizeURL{URL: u.String(), State: state, CodeVerifier: verifier}, nil
}

func randomURLString(size int) (string, error) {
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func clientAuth(form url.Values, id, secret, style string) (string, string) {
	if secret != "" && style != "post" {
		return id, secret
	}
	form.Set("client_id", id)
	setIfPresent(form, "client_secret", secret)
	return "", ""
}

func setIfPresent(values url.Values, field, value string) {
	if value != "" {
		values.Set(field, value)
	}
}
