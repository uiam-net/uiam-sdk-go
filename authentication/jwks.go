package authentication

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

// JWKSURL 拼出应用级取钥地址：{base}/oauth2/jwks.json?appId={appId}。
func JWKSURL(baseURL, appId string) string {
	return strings.TrimRight(baseURL, "/") + "/oauth2/jwks.json?appId=" + appId
}

// JWTVerifier 在本地用 JWKS 公钥校验 UIAM 签发的 RS256 JWT（不出网每请求）。
// kid → *rsa.PublicKey 进程内缓存；遇到未知 kid 时重新拉取一轮（容忍服务端
// 轮换），仍无则报错。exp 校验带 60s 时钟偏差。
type JWTVerifier struct {
	jwksURL string
	client  *http.Client

	mu   sync.Mutex
	keys map[string]*rsa.PublicKey
}

func NewJWTVerifier(jwksURL string, client *http.Client) *JWTVerifier {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &JWTVerifier{jwksURL: jwksURL, client: client, keys: map[string]*rsa.PublicKey{}}
}

// Verify 校验令牌签名与 exp，返回 payload claims（数字时间为 json.Number）。
func (v *JWTVerifier) Verify(ctx context.Context, token string) (map[string]any, error) {
	claims, err := v.verify(ctx, token, true)
	if err != nil {
		return nil, err
	}
	return claims, nil
}

// VerifySignature 只验签名不校验 exp（内部任务消费已签发令牌时用）。
func (v *JWTVerifier) VerifySignature(ctx context.Context, token string) (map[string]any, error) {
	return v.verify(ctx, token, false)
}

func (v *JWTVerifier) verify(ctx context.Context, token string, checkExp bool) (map[string]any, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("uiam: malformed JWT")
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	headerRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("uiam: bad JWT header: %w", err)
	}
	if err := json.Unmarshal(headerRaw, &header); err != nil {
		return nil, fmt.Errorf("uiam: bad JWT header: %w", err)
	}
	if header.Alg != "RS256" {
		return nil, fmt.Errorf("uiam: unsupported alg %q (only RS256)", header.Alg)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("uiam: bad JWT signature: %w", err)
	}
	signing := parts[0] + "." + parts[1]

	key := v.key(ctx, header.Kid)
	if key == nil {
		return nil, fmt.Errorf("uiam: unknown kid %q after JWKS refresh", header.Kid)
	}
	digest := sha256.Sum256([]byte(signing))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], sig); err != nil {
		// 同 kid 轮换兜底：缓存里可能是被换掉的旧钥匙，强制重拉一轮再验一次。
		if ferr := v.fetchKeys(ctx); ferr == nil {
			v.mu.Lock()
			fresh := v.keys[header.Kid]
			v.mu.Unlock()
			if fresh != nil && rsa.VerifyPKCS1v15(fresh, crypto.SHA256, digest[:], sig) == nil {
				err = nil
			}
		}
		if err != nil {
			return nil, fmt.Errorf("uiam: invalid signature: %w", err)
		}
	}

	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("uiam: bad JWT payload: %w", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(payloadRaw, &claims); err != nil {
		return nil, fmt.Errorf("uiam: bad JWT payload: %w", err)
	}
	if checkExp {
		if exp, ok := numberClaim(claims, "exp"); ok {
			if time.Now().Add(60*time.Second).Unix() > int64(exp) {
				return nil, fmt.Errorf("uiam: token expired")
			}
		}
	}
	return claims, nil
}

func numberClaim(claims map[string]any, key string) (float64, bool) {
	v, ok := claims[key]
	if !ok {
		return 0, false
	}
	switch n := v.(type) {
	case float64:
		return n, true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}

func (v *JWTVerifier) key(ctx context.Context, kid string) *rsa.PublicKey {
	v.mu.Lock()
	key := v.keys[kid]
	v.mu.Unlock()
	if key != nil {
		return key
	}
	if err := v.fetchKeys(ctx); err != nil {
		return nil
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.keys[kid]
}

func (v *JWTVerifier) fetchKeys(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("uiam: jwks fetch: http %d", resp.StatusCode)
	}
	var doc struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return err
	}
	fresh := map[string]*rsa.PublicKey{}
	for _, k := range doc.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		n, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			continue
		}
		e, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil || len(e) < 1 || len(e) > 8 {
			continue
		}
		exp := 0
		for _, b := range e {
			exp = exp<<8 | int(b)
		}
		if exp < 3 || exp%2 == 0 {
			continue
		}
		fresh[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: exp}
	}
	v.mu.Lock()
	v.keys = fresh
	v.mu.Unlock()
	return nil
}
