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

// newCaptchaFake 桩服务端 CaptchaController：回放 wire fixtures 钉形状，
// 并回显收到的 query / body 供断言。
func newCaptchaFake(t *testing.T) (*httptest.Server, *uiam.Client, map[string]any) {
	t.Helper()
	captured := map[string]any{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/captcha", func(w http.ResponseWriter, r *http.Request) {
		captured["query"] = r.URL.Query()
		writeRawJSON(w, wiretest.Load(t, "../testdata/wire/captcha/CaptchaResp.json"))
	})
	mux.HandleFunc("POST /v1/captcha/refresh", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		captured["refresh_body"] = body
		writeRawJSON(w, wiretest.Load(t, "../testdata/wire/captcha/CaptchaResp.json"))
	})
	mux.HandleFunc("POST /v1/captcha/verify", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		captured["verify_body"] = body
		w.WriteHeader(http.StatusNoContent)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv, c, captured
}

func writeRawJSON(w http.ResponseWriter, raw []byte) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}

// TestCaptchaFlow 全流程：generate（query 参数 captchaId）→ refresh（body
// snake）→ verify（body snake）；响应字段钉死在 fixtures captcha/CaptchaResp.json。
func TestCaptchaFlow(t *testing.T) {
	_, c, captured := newCaptchaFake(t)
	captcha := NewAuthenticationClient(c.Client).Captcha
	ctx := context.Background()

	// 自定义 captchaId 走 query（camel 键名，服务端 CaptchaGenerateQuery 绑定）。
	gen, err := captcha.Generate(ctx, "cap-1")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	q := captured["query"].(url.Values)
	if q.Get("captchaId") != "cap-1" {
		t.Fatalf("generate query captchaId: %v", q)
	}
	pinCaptcha(t, gen)

	// 省略 captchaId 时参数缺席（服务端缺省 "default"）。
	if _, err := captcha.Generate(ctx, ""); err != nil {
		t.Fatalf("generate default: %v", err)
	}
	if got := captured["query"].(url.Values).Get("captchaId"); got != "" {
		t.Fatalf("default generate must omit captchaId, got %q", got)
	}

	ref, err := captcha.Refresh(ctx, &RefreshCaptchaRequest{CaptchaID: "cap-1"})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if body := captured["refresh_body"].(map[string]any); body["captcha_id"] != "cap-1" {
		t.Fatalf("refresh body drifted: %v", body)
	}
	pinCaptcha(t, ref)

	if err := captcha.Verify(ctx, &VerifyCaptchaRequest{CaptchaID: "cap-1", Code: "1234"}); err != nil {
		t.Fatalf("verify: %v", err)
	}
	body := captured["verify_body"].(map[string]any)
	if body["captcha_id"] != "cap-1" || body["code"] != "1234" {
		t.Fatalf("verify body drifted: %v", body)
	}
}

func pinCaptcha(t *testing.T, r *CaptchaResponse) {
	t.Helper()
	if r.CaptchaID != "captchaId" || r.Image != "image" || r.ExpireIn != 1 {
		t.Fatalf("captcha resp drifted (fixtures captcha/CaptchaResp.json): %+v", r)
	}
}
