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

// TestFixtureMagicLinkResps 把魔法链接两个响应钉死在
// fixtures magiclink/MagicLinkRequestResp.json + MagicLinkVerifyResp.json。
func TestFixtureMagicLinkResps(t *testing.T) {
	var req MagicLinkRequestResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/magiclink/MagicLinkRequestResp.json"), &req); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if req.UUID != "uuid" || req.ExpiresAt != "2026-01-01T00:00:00Z" || req.Token != "token" {
		t.Errorf("magic link request drifted: %+v", req)
	}

	var verify MagicLinkVerifyResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/magiclink/MagicLinkVerifyResp.json"), &verify); err != nil {
		t.Fatalf("unmarshal verify: %v", err)
	}
	if !verify.Success || verify.IdentityID == nil || *verify.IdentityID != "identityId" || verify.Contact != "contact" || verify.Context != "context" {
		t.Errorf("magic link verify drifted: %+v", verify)
	}
}

// TestMagicLinkFlow 全流程：request（email + contextJson 均 query 参数）
// → verify（token query 参数）；参数名 camel 系（@RequestParam，不经 JSON 策略）。
func TestMagicLinkFlow(t *testing.T) {
	captured := map[string]any{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/magic-link/request", func(w http.ResponseWriter, r *http.Request) {
		captured["query"] = r.URL.Query()
		writeRawJSON(w, wiretest.Load(t, "../testdata/wire/magiclink/MagicLinkRequestResp.json"))
	})
	mux.HandleFunc("POST /v1/magic-link/verify", func(w http.ResponseWriter, r *http.Request) {
		captured["verify_query"] = r.URL.Query()
		writeRawJSON(w, wiretest.Load(t, "../testdata/wire/magiclink/MagicLinkVerifyResp.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()
	ml := NewAuthenticationClient(c.Client).MagicLink

	link, err := ml.Request(ctx, "neo@acme.dev", `{"origin":"portal"}`)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if link.UUID != "uuid" || link.ExpiresAt != "2026-01-01T00:00:00Z" || link.Token != "token" {
		t.Fatalf("request resp drifted: %+v", link)
	}
	q := captured["query"].(url.Values)
	if q.Get("email") != "neo@acme.dev" || q.Get("contextJson") != `{"origin":"portal"}` {
		t.Fatalf("request query drifted: %v", q)
	}

	if _, err := ml.Request(ctx, "neo@acme.dev", ""); err != nil {
		t.Fatalf("request without context: %v", err)
	}
	if got := captured["query"].(url.Values).Get("contextJson"); got != "" {
		t.Fatalf("empty contextJson must be omitted, got %q", got)
	}

	verified, err := ml.Verify(ctx, "token")
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !verified.Success || verified.IdentityID == nil || *verified.IdentityID != "identityId" || verified.Contact != "contact" || verified.Context != "context" {
		t.Fatalf("verify resp drifted: %+v", verified)
	}
	if vq := captured["verify_query"].(url.Values); vq.Get("token") != "token" {
		t.Fatalf("verify query drifted: %v", vq)
	}
}
