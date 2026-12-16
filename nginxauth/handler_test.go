package nginxauth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/rest"
	"testing"
	"time"
)

const origin = "https://site.example"

func TestSite(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	sign := func(c map[string]any) string {
		payload, _ := json.Marshal(c)
		body := encode([]byte(`{"kid":"k","alg":"RS256"}`)) + "." + encode(payload)
		digest := sha256.Sum256([]byte(body))
		sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		if err != nil {
			panic(err)
		}
		return body + "." + encode(sig)
	}
	var checks atomic.Int32
	var challenge atomic.Value
	var mode atomic.Value
	mode.Store("")
	issuer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := "https://" + r.Host
		send := json.NewEncoder(w).Encode
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			send(map[string]string{"issuer": base, "authorization_endpoint": base + "/authorize", "token_endpoint": base + "/token", "jwks_uri": base + "/keys", "introspection_endpoint": base + "/check", "end_session_endpoint": base + "/end"})
		case "/keys":
			send(map[string]any{"keys": []any{map[string]string{"kid": "k", "kty": "RSA", "n": encode(key.N.Bytes()), "e": "AQAB"}}})
		case "/token", "/check":
			id, secret, _ := r.BasicAuth()
			if id != "app" || secret != "secret" {
				t.Error("wrong client")
			}
			if r.URL.Path == "/check" {
				checks.Add(1)
				if r.FormValue("token") != "access" {
					t.Error("wrong token")
				}
				if mode.Load() == "offline" {
					w.WriteHeader(500)
					return
				}
				clientID := "app"
				if mode.Load() == "other client" {
					clientID = "unrelated"
				}
				send(map[string]any{"active": mode.Load() != "inactive", "client_id": clientID, "scope": "openid", "token_type": "Bearer", "exp": time.Now().Unix() + 600})
				return
			}
			digest := sha256.Sum256([]byte(r.FormValue("code_verifier")))
			q := challenge.Load().(url.Values)
			if encode(digest[:]) != q.Get("code_challenge") || q.Get("code_challenge_method") != "S256" {
				t.Error("PKCE")
			}
			now := time.Now().Unix()
			nonce := q.Get("nonce")
			if mode.Load() == "bad nonce" {
				nonce = "invalid"
			}
			send(map[string]any{"access_token": "access", "expires_in": 600, "refresh_token": "server-only", "id_token": sign(map[string]any{"iss": base, "sub": r.FormValue("code"), "aud": []string{"app"}, "iat": now, "exp": now + 600, "nonce": nonce})})
		default:
			w.WriteHeader(404)
		}
	}))
	defer issuer.Close()
	cfg := Config{Origin: origin, Issuer: issuer.URL, ClientID: "app", ClientSecret: "secret", Transport: issuer.Client().Transport, CacheTTL: 30 * time.Second}
	h, err := New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path string, c *http.Cookie, from, body string, want int) *http.Response {
		t.Helper()
		r := httptest.NewRequest(method, origin+"/_uiam/"+path, strings.NewReader(body))
		if c != nil {
			r.AddCookie(c)
		}
		if from != "" {
			r.Header.Set("Origin", from)
		}
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s got %d want %d", path, w.Code, want)
		}
		return w.Result()
	}
	login := func(sub string) *http.Cookie {
		res := request("GET", "login?return_to=%2Fprivate", nil, "", "", 303)
		u, _ := res.Location()
		challenge.Store(u.Query())
		c := res.Cookies()[0]
		request("GET", "callback?code=x&state=fake", c, "", "", 400)
		path := "callback?code=" + sub + "&state=" + u.Query().Get("state")
		if mode.Load() == "bad nonce" {
			request("GET", path, c, "", "", 401)
			return nil
		}
		res = request("GET", path, c, "", "", 303)
		request("GET", path, c, "", "", 400)
		if res.Header.Get("Location") != origin+"/private" {
			t.Fatal("lost return URI")
		}
		for _, v := range res.Cookies() {
			if v.Name == sessionCookie && v.HttpOnly && v.Secure && v.SameSite == http.SameSiteLaxMode {
				if v.MaxAge != 28800 {
					t.Error("cookie TTL")
				}
				return v
			}
		}
		t.Fatal("missing secure cookie")
		return nil
	}
	status := func(c *http.Cookie, want int) { t.Helper(); request("GET", "session", c, "", "", want) }
	status(nil, 401)
	mode.Store("bad nonce")
	login("alice")
	mode.Store("")
	a, b, other := login("alice"), login("alice"), login("bob")
	status(a, 200)
	if checks.Load() != 3 {
		t.Fatal("expected cached result")
	}
	claims := map[string]any{"iss": issuer.URL, "sub": "alice", "aud": "app", "iat": time.Now().Unix(), "jti": "unique", "events": map[string]any{"http://schemas.openid.net/event/backchannel-logout": map[string]any{}}}
	notify := func(token string, want int) {
		t.Helper()
		request("POST", "backchannel-logout", nil, "", "logout_token="+token, want)
	}
	good := sign(claims)
	notify(good+"bad", 400)
	for k, v := range map[string]any{"iss": "other", "aud": "other", "sub": "", "nonce": "forbidden", "events": nil, "jti": "", "iat": 1, "exp": 1} {
		old, exists := claims[k]
		claims[k] = v
		notify(sign(claims), 400)
		if exists {
			claims[k] = old
		} else {
			delete(claims, k)
		}
	}
	status(a, 200)
	notify(good, 200)
	status(a, 401)
	status(b, 401)
	status(other, 200)
	fresh := login("alice")
	notify(good, 200)
	status(fresh, 200)
	request("GET", "logout", fresh, "", "", 405)
	request("POST", "logout", fresh, "https://other.example", "", 403)
	request("POST", "logout", fresh, "", "", 403)
	status(fresh, 200)
	result := request("POST", "logout", fresh, origin, "", 303)
	if !strings.HasPrefix(result.Header.Get("Location"), issuer.URL+"/end?id_token_hint=") {
		t.Fatal("logout target")
	}
	status(fresh, 401)

	cfg.CacheTTL = 0
	h, err = New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	a = login("alice")
	b = login("bob")
	mode.Store("other client")
	status(b, 401)
	mode.Store("offline")
	status(a, 503)
	mode.Store("inactive")
	status(a, 401)
	mode.Store("")
	status(a, 401)
}

func TestUnsafeTargets(t *testing.T) {
	for _, s := range []string{"//other", "/%2fother", "https://other", "/\\other", "/_uiam/login", ""} {
		if target(s) != "/" {
			t.Error(s)
		}
	}
}

func TestRotation(t *testing.T) {
	var count atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			if r.FormValue("grant_type") != "refresh_token" {
				t.Error("grant")
			}
			switch count.Add(1) {
			case 1:
				if r.FormValue("refresh_token") != "first" {
					t.Error("initial refresh token")
				}
			case 2:
				if r.FormValue("refresh_token") != "rotated" {
					t.Error("stale refresh token")
				}
			case 3:
				if r.FormValue("refresh_token") != "rotated" {
					t.Error("lost refresh token")
				}
				w.WriteHeader(400)
				return
			default:
				t.Error("unexpected refresh")
			}
			tokens := map[string]any{"access_token": "new", "expires_in": 300}
			if count.Load() == 1 {
				tokens["refresh_token"] = "rotated"
			}
			json.NewEncoder(w).Encode(tokens)
		case "/check":
			if r.FormValue("token") != "new" {
				t.Error("wrong access token")
			}
			json.NewEncoder(w).Encode(map[string]any{"active": true, "client_id": "app"})
		}
	}))
	defer provider.Close()
	now := time.Now()
	s := &session{refresh: "first", expires: now.Add(time.Hour), idleUntil: now.Add(time.Minute), validUntil: now.Add(time.Minute)}
	h := handler{cfg: Config{ClientID: "app", ClientSecret: "secret", CacheTTL: 30 * time.Second, IdleTTL: 30 * time.Minute}, oidc: authentication.NewOIDCClient(rest.New(rest.Config{BaseURL: provider.URL})), token: "/token", introspect: "/check", sessions: map[string]*session{"sid": s}}
	check := func(active bool, want int) {
		r := httptest.NewRequest("GET", origin+"/_uiam/session", nil)
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "sid"})
		if active {
			r.Header.Set("X-UIAM-Activity", "1")
		}
		w := httptest.NewRecorder()
		h.status(w, r)
		if w.Code != want || strings.Contains(w.Body.String(), "rotated") || strings.Contains(w.Body.String(), "new") {
			t.Errorf("unexpected session result %d", w.Code)
		}
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); check(false, 200) }()
	}
	wg.Wait()
	if count.Load() != 1 || !s.idleUntil.Equal(now.Add(time.Minute)) {
		t.Fatal("probes extended idle or repeated refresh")
	}
	s.accessExpiry = now
	check(true, 200)
	if count.Load() != 2 || !s.idleUntil.After(now.Add(29*time.Minute)) || !s.expires.Equal(now.Add(time.Hour)) {
		t.Fatal("activity should extend idle only")
	}
	s.accessExpiry = now
	check(true, 401)
	check(true, 401)
	if count.Load() != 3 {
		t.Fatal("refresh rejection must remove session")
	}
	for _, expired := range []*session{
		{expires: now, idleUntil: now.Add(time.Hour), refresh: "first"},
		{expires: now.Add(time.Hour), idleUntil: now, refresh: "first"},
		{expires: now.Add(time.Hour), idleUntil: now.Add(time.Hour)},
	} {
		h.sessions["sid"] = expired
		check(true, 401)
	}
}
