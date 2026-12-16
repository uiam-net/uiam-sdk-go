// Package nginxauth implements the authentication endpoints for Nginx auth_request.
// One handler serves one HTTPS site and confidential UIAM client in one process.
package nginxauth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/rest"
)

const (
	sessionCookie = "__Host-uiam"
	flowCookie    = "__Host-uiam-flow"
	flowLifetime  = 5 * time.Minute
)

type Config struct {
	Issuer, Origin, ClientID, ClientSecret string
	// CacheTTL bounds successful introspection reuse. Zero checks every request.
	CacheTTL time.Duration
	// Zero uses the maximum (8h absolute, 30m idle).
	AbsoluteTTL, IdleTTL time.Duration
	// Transport optionally supplies a custom TLS trust configuration.
	Transport http.RoundTripper
}

type flow struct {
	state, verifier, nonce, target string
	expires                        time.Time
}

type identity struct {
	Subject string `json:"sub"`
	Name    string `json:"name,omitempty"`
}

type session struct {
	user                     identity
	access, idToken, refresh string
	accessExpiry             time.Time
	idleUntil                time.Time // protected by handler.mu
	expires                  time.Time
	check                    sync.Mutex
	validUntil               time.Time
}

type handler struct {
	cfg                                      Config
	oidc                                     *authentication.OIDCClient
	verifier                                 *authentication.JWTVerifier
	authorize, token, introspect, endSession string

	mu        sync.Mutex
	flows     map[string]flow
	sessions  map[string]*session
	replay    map[string]time.Time
	nextSweep time.Time
}

func https(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == ""
}

// New discovers endpoints and returns a handler to mount under /_uiam/.
func New(ctx context.Context, c Config) (http.Handler, error) {
	if !https(c.Issuer) || !https(c.Origin) || strings.ContainsAny(strings.TrimPrefix(c.Origin, "https://"), "/?#") || c.ClientID == "" || c.ClientSecret == "" || c.CacheTTL < 0 || c.CacheTTL > 30*time.Second {
		return nil, errors.New("nginxauth: require HTTPS issuer and site origin (no trailing slash), confidential client and cache TTL within 0–30s")
	}
	if c.AbsoluteTTL == 0 {
		c.AbsoluteTTL = 8 * time.Hour
	}
	if c.IdleTTL == 0 {
		c.IdleTTL = 30 * time.Minute
	}
	if c.AbsoluteTTL < time.Second || c.AbsoluteTTL > 8*time.Hour || c.IdleTTL < time.Second || c.IdleTTL > 30*time.Minute {
		return nil, errors.New("nginxauth: absolute TTL must be 1s–8h and idle TTL 1s–30m")
	}
	client := &http.Client{Transport: c.Transport, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	oidc := authentication.NewOIDCClient(rest.New(rest.Config{BaseURL: c.Issuer, HTTPClient: client}))
	doc, err := oidc.Discovery(ctx, c.Issuer)
	if err != nil {
		return nil, err
	}
	if doc["issuer"] != c.Issuer {
		return nil, errors.New("nginxauth: unexpected discovery issuer")
	}
	endpoints := map[string]string{}
	for _, key := range []string{"authorization_endpoint", "token_endpoint", "introspection_endpoint", "jwks_uri", "end_session_endpoint"} {
		value, _ := doc[key].(string)
		if !https(value) {
			return nil, errors.New("nginxauth: missing or insecure " + key)
		}
		endpoints[key] = value
	}
	h := &handler{cfg: c, oidc: oidc, verifier: authentication.NewJWTVerifier(endpoints["jwks_uri"], client),
		authorize: endpoints["authorization_endpoint"], token: endpoints["token_endpoint"], introspect: endpoints["introspection_endpoint"], endSession: endpoints["end_session_endpoint"],
		flows: map[string]flow{}, sessions: map[string]*session{}, replay: map[string]time.Time{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /_uiam/login", h.login)
	mux.HandleFunc("GET /_uiam/callback", h.callback)
	mux.HandleFunc("GET /_uiam/session", h.status)
	mux.HandleFunc("POST /_uiam/logout", h.logout)
	mux.HandleFunc("POST /_uiam/backchannel-logout", h.backchannel)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		h.sweep(time.Now())
		mux.ServeHTTP(w, r)
	}), nil
}

func (h *handler) sweep(now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if now.Before(h.nextSweep) {
		return
	}
	h.nextSweep = now.Add(time.Minute)
	for k, f := range h.flows {
		if !now.Before(f.expires) {
			delete(h.flows, k)
		}
	}
	for k, s := range h.sessions {
		if s.expired(now) {
			delete(h.sessions, k)
		}
	}
	for k, t := range h.replay {
		if !now.Before(t) {
			delete(h.replay, k)
		}
	}
}

func randomID() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func cookie(r *http.Request, key string) string {
	c, err := r.Cookie(key)
	if err != nil {
		return ""
	}
	return c.Value
}
func setCookie(w http.ResponseWriter, key, value string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: key, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: seconds})
}

func target(raw string) string {
	u, err := url.ParseRequestURI(raw)
	if err != nil || len(raw) > 4096 || !strings.HasPrefix(raw, "/") || strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, "\\") || strings.HasPrefix(u.Path, "/_uiam/") {
		return "/"
	}
	return raw
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	dest := r.Header.Get("X-Original-URI")
	if dest == "" {
		dest = r.URL.Query().Get("return_to")
	}
	nonce := randomID()
	a, err := h.oidc.BuildAuthorizeURL(r.Context(), &authentication.OIDCAuthorizeURLRequest{
		ClientID: h.cfg.ClientID, RedirectURI: h.cfg.Origin + "/_uiam/callback", AuthorizationEndpoint: h.authorize, Nonce: nonce,
	})
	if err != nil {
		w.WriteHeader(500)
		return
	}
	key := randomID()
	h.mu.Lock()
	delete(h.flows, cookie(r, flowCookie))
	if len(h.flows) >= 4096 {
		h.mu.Unlock()
		w.WriteHeader(503)
		return
	}
	h.flows[key] = flow{a.State, a.CodeVerifier, nonce, target(dest), time.Now().Add(flowLifetime)}
	h.mu.Unlock()
	setCookie(w, flowCookie, key, int(flowLifetime.Seconds()))
	http.Redirect(w, r, a.URL, 303)
}

func (h *handler) callback(w http.ResponseWriter, r *http.Request) {
	key := cookie(r, flowCookie)
	q := r.URL.Query()
	h.mu.Lock()
	f, ok := h.flows[key]
	if !ok || q.Get("state") != f.state || !time.Now().Before(f.expires) || q.Get("code") == "" || q.Has("error") {
		h.mu.Unlock()
		w.WriteHeader(400)
		return
	}
	delete(h.flows, key)
	h.mu.Unlock()
	setCookie(w, flowCookie, "", -1)
	now := time.Now()
	tokens, err := h.oidc.Token(r.Context(), &authentication.OIDCTokenRequest{
		GrantType: "authorization_code", Endpoint: h.token, ClientID: h.cfg.ClientID, ClientSecret: h.cfg.ClientSecret,
		Code: q.Get("code"), CodeVerifier: f.verifier, RedirectURI: h.cfg.Origin + "/_uiam/callback",
	})
	if err != nil || tokens.AccessToken == "" || tokens.ExpiresIn <= 0 {
		w.WriteHeader(502)
		return
	}
	claims, ok := h.claims(r.Context(), tokens.IDToken)
	exp, _ := claims["exp"].(float64)
	if !ok || claims["nonce"] != f.nonce || exp <= float64(time.Now().Unix()) {
		w.WriteHeader(401)
		return
	}
	user := identity{}
	user.Subject, _ = claims["sub"].(string)
	user.Name, _ = claims["name"].(string)
	lifetime := int64(h.cfg.AbsoluteTTL / time.Second)
	if tokens.RefreshToken == "" {
		lifetime = min(lifetime, tokens.ExpiresIn)
	}
	s := &session{user: user, idToken: tokens.IDToken, expires: now.Add(time.Duration(lifetime) * time.Second), idleUntil: now.Add(h.cfg.IdleTTL)}
	s.update(tokens, now)
	if status := h.validate(r.Context(), s); status != 200 {
		w.WriteHeader(status)
		return
	}
	sid := randomID()
	h.mu.Lock()
	delete(h.sessions, cookie(r, sessionCookie))
	h.sessions[sid] = s
	h.mu.Unlock()
	setCookie(w, sessionCookie, sid, int(lifetime))
	http.Redirect(w, r, h.cfg.Origin+f.target, 303)
}

func (s *session) expired(now time.Time) bool {
	return !now.Before(s.expires) || !now.Before(s.idleUntil)
}

func (s *session) update(tokens *authentication.OIDCTokenResponse, now time.Time) {
	s.access = tokens.AccessToken
	s.accessExpiry = now.Add(time.Duration(min(tokens.ExpiresIn, 28800)) * time.Second)
	if tokens.RefreshToken != "" {
		s.refresh = tokens.RefreshToken
	}
	s.validUntil = time.Time{}
}

// Caller serializes refresh and validation for the entire session. Never
// retry a possibly consumed refresh token after a failed exchange.
func (h *handler) validate(ctx context.Context, s *session) int {
	now := time.Now()
	if s.expired(now) {
		return 401
	}
	if !now.Before(s.accessExpiry) {
		if s.refresh == "" {
			return 401
		}
		tokens, err := h.oidc.Token(context.WithoutCancel(ctx), &authentication.OIDCTokenRequest{
			GrantType: "refresh_token", Endpoint: h.token, ClientID: h.cfg.ClientID, ClientSecret: h.cfg.ClientSecret, RefreshToken: s.refresh,
		})
		if err != nil || tokens.AccessToken == "" || tokens.ExpiresIn <= 0 {
			return 401
		}
		if tokens.IDToken != "" {
			c, ok := h.claims(ctx, tokens.IDToken)
			exp, _ := c["exp"].(float64)
			if !ok || c["sub"] != s.user.Subject || exp <= float64(time.Now().Unix()) {
				return 401
			}
			h.mu.Lock()
			s.idToken = tokens.IDToken
			h.mu.Unlock()
		}
		s.update(tokens, now)
	}
	if now.Before(s.validUntil) {
		return 200
	}
	result, err := h.oidc.Introspect(ctx, &authentication.OIDCTokenHintRequest{
		Endpoint: h.introspect, Token: s.access, TokenTypeHint: "access_token", ClientID: h.cfg.ClientID, ClientSecret: h.cfg.ClientSecret,
	})
	if err != nil {
		return 503
	}
	if result["active"] != true || result["client_id"] != h.cfg.ClientID {
		return 401
	}
	until := now.Add(h.cfg.CacheTTL)
	if value, present := result["exp"]; present {
		exp, _ := value.(float64)
		end := time.Unix(int64(exp), 0)
		if !time.Now().Before(end) {
			return 401
		}
		if end.Before(s.accessExpiry) {
			s.accessExpiry = end
		}
	}
	if !time.Now().Before(s.accessExpiry) {
		return 401
	}
	s.validUntil = until
	return 200
}

func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	sid := cookie(r, sessionCookie)
	h.mu.Lock()
	s := h.sessions[sid]
	h.mu.Unlock()
	if s == nil {
		w.WriteHeader(401)
		return
	}
	s.check.Lock()
	defer s.check.Unlock()
	h.mu.Lock()
	current := h.sessions[sid] == s
	h.mu.Unlock()
	if !current {
		w.WriteHeader(401)
		return
	}
	status := h.validate(r.Context(), s)
	// A concurrent logout wins even if introspection was in flight.
	h.mu.Lock()
	now := time.Now()
	if h.sessions[sid] != s || s.expired(now) {
		status = 401
	}
	if status == 200 && r.Header.Get("X-UIAM-Activity") == "1" {
		s.idleUntil = now.Add(h.cfg.IdleTTL)
	}
	if status == 401 {
		delete(h.sessions, sid)
	}
	h.mu.Unlock()
	if status != 200 {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.user)
}

func (h *handler) logout(w http.ResponseWriter, r *http.Request) {
	if origins := r.Header.Values("Origin"); len(origins) != 1 || origins[0] != h.cfg.Origin {
		w.WriteHeader(403)
		return
	}
	sid := cookie(r, sessionCookie)
	h.mu.Lock()
	s := h.sessions[sid]
	var hint string
	if s != nil {
		hint = s.idToken
	}
	delete(h.sessions, sid)
	delete(h.flows, cookie(r, flowCookie))
	h.mu.Unlock()
	setCookie(w, sessionCookie, "", -1)
	setCookie(w, flowCookie, "", -1)
	if s == nil {
		w.WriteHeader(204)
		return
	}
	u, _ := url.Parse(h.endSession)
	q := u.Query()
	q.Set("id_token_hint", hint)
	u.RawQuery = q.Encode()
	http.Redirect(w, r, u.String(), 303)
}
