package account_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/account"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestFixtureUserAppGroupResp(t *testing.T) {
	var resp UserAppGroupResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/userportal/UserAppGroupResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.UUID != "uuid" || resp.Name != "name" || resp.Code != "code" {
		t.Errorf("app group identity drifted: %+v", resp)
	}
	// 服务端显式 @JsonProperty 锁 appCount camelCase——tag 漂成 app_count 则此处归零变红。
	if resp.AppCount != 1 {
		t.Errorf("appCount drifted: %+v", resp)
	}
}

func TestAppGroupsNamespaceFlow(t *testing.T) {
	var mu sync.Mutex
	var method, bearer string
	var rawPath string
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/user/app-groups", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		method, bearer, rawPath = r.Method, r.Header.Get("Authorization"), r.URL.Path
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		// 裸数组（非分页信封），单元素回放 fixture。
		raw := wiretest.Load(t, "../testdata/wire/userportal/UserAppGroupResp.json")
		_, _ = w.Write([]byte("[" + string(raw) + "]"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("accessToken", "refreshToken")

	groups, err := NewAccountClient(c.Client).AppGroups.List(context.Background())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(groups) != 1 || groups[0].UUID != "uuid" || groups[0].AppCount != 1 {
		t.Fatalf("app groups shape: %+v", groups)
	}
	mu.Lock()
	defer mu.Unlock()
	if method != http.MethodGet || rawPath != "/v1/user/app-groups" {
		t.Fatalf("request = %s %s", method, rawPath)
	}
	if bearer != "Bearer accessToken" {
		t.Fatalf("bearer = %q", bearer)
	}
}
