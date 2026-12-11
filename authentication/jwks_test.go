package authentication_test

import (
	. "github.com/uiam-net/uiam-sdk-go/authentication"

	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// signRS256 用给定密钥手工签发 RS256 JWT（测试专用，避免引第三方依赖）。
func signRS256(t *testing.T, key *rsa.PrivateKey, kid string, claims map[string]any) string {
	t.Helper()
	b64 := func(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": kid})
	payload, _ := json.Marshal(claims)
	signing := b64(header) + "." + b64(payload)
	digest := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return signing + "." + b64(sig)
}

func jwksServer(t *testing.T, keys map[string]*rsa.PublicKey, hits *int) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("appId") != "app-1" {
			t.Errorf("jwks must be fetched with appId, got %q", r.URL.RawQuery)
		}
		*hits++
		doc := map[string]any{"keys": []map[string]string{}}
		arr := doc["keys"].([]map[string]string)
		for kid, pub := range keys {
			arr = append(arr, map[string]string{
				"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256",
				"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
			})
		}
		doc["keys"] = arr
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(doc)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestJWKSVerifyRoundTrip(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	hits := 0
	srv := jwksServer(t, map[string]*rsa.PublicKey{"k1": &key.PublicKey}, &hits)
	v := NewJWTVerifier(JWKSURL(srv.URL, "app-1"), srv.Client())

	token := signRS256(t, key, "k1", map[string]any{
		"sub": "u1", "tenant_code": "acme", "exp": float64(time.Now().Add(time.Hour).Unix()),
	})
	claims, err := v.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if claims["sub"] != "u1" || claims["tenant_code"] != "acme" {
		t.Fatalf("claims: %+v", claims)
	}
	if hits != 1 {
		t.Fatalf("keys should be fetched once then cached, got %d", hits)
	}

	// 缓存命中：不再出网。
	if _, err := v.Verify(context.Background(), token); err != nil {
		t.Fatalf("verify cached: %v", err)
	}
	if hits != 1 {
		t.Fatalf("unexpected refetch, hits=%d", hits)
	}
}

func TestJWKSRejectsBadTokens(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	hits := 0
	srv := jwksServer(t, map[string]*rsa.PublicKey{"k1": &key.PublicKey}, &hits)
	v := NewJWTVerifier(JWKSURL(srv.URL, "app-1"), srv.Client())
	ctx := context.Background()

	// 过期（超出 60s 偏差）。
	expired := signRS256(t, key, "k1", map[string]any{"exp": float64(time.Now().Add(-10 * time.Minute).Unix())})
	if _, err := v.Verify(ctx, expired); err == nil {
		t.Fatal("expired token must fail")
	}
	// 篡改 payload（签名不匹配）。
	token := signRS256(t, key, "k1", map[string]any{"sub": "u1", "exp": float64(time.Now().Add(time.Hour).Unix())})
	tampered := token[:len(token)-6] + "XXXXXX"
	if _, err := v.Verify(ctx, tampered); err == nil {
		t.Fatal("tampered token must fail")
	}
	// 未知 kid：重拉一轮后仍无则拒。
	unknown := signRS256(t, other, "k-unknown", map[string]any{"exp": float64(time.Now().Add(time.Hour).Unix())})
	if _, err := v.Verify(ctx, unknown); err == nil {
		t.Fatal("unknown kid must fail")
	}
	if hits < 2 {
		t.Fatalf("unknown kid should trigger refetch, hits=%d", hits)
	}
}

func TestJWKSKidRotationRefetch(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	rotated, _ := rsa.GenerateKey(rand.Reader, 2048)
	hits := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth2/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		hits++
		pub := &key.PublicKey
		if hits >= 2 { // 第二次起服务端轮换到新 kid
			pub = &rotated.PublicKey
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "RSA", "kid": "k-rot", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	v := NewJWTVerifier(srv.URL+"/oauth2/jwks.json?appId=app-1", srv.Client())
	ctx := context.Background()

	// 第一把钥匙签的令牌：首次校验成功。
	old := signRS256(t, key, "k-rot", map[string]any{"exp": float64(time.Now().Add(time.Hour).Unix())})
	if _, err := v.Verify(ctx, old); err != nil {
		t.Fatalf("first key verify: %v", err)
	}
	// 服务端轮换后，同一 kid 指向新钥匙：缓存里的旧钥匙验不过 → 强制重拉 → 通过。
	fresh := signRS256(t, rotated, "k-rot", map[string]any{"exp": float64(time.Now().Add(time.Hour).Unix())})
	if _, err := v.Verify(ctx, fresh); err != nil {
		t.Fatalf("rotated key verify: %v", err)
	}
}
