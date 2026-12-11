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

func TestFixtureUserApplicationResp(t *testing.T) {
	var resp UserApplicationResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/userportal/UserApplicationResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	// 服务端显式 @JsonProperty 锁 camelCase wire（clientId/logoUri/homeUri/launchUrl）。
	if resp.ID != "id" || resp.ClientID != "clientId" || resp.Name != "name" ||
		resp.LogoURI != "logoUri" || resp.HomeURI != "homeUri" || resp.Type != "type" {
		t.Errorf("application identity drifted: %+v", resp)
	}
	if resp.Protocol != "protocol" || resp.Status != 1 {
		t.Errorf("application protocol/status drifted: %+v", resp)
	}
	if resp.Visibility.Source != "source" || resp.Visibility.ExpiresAt != "expiresAt" || resp.Visibility.Reason != "reason" {
		t.Errorf("visibility drifted: %+v", resp.Visibility)
	}
	if !resp.Sso.Launchable || resp.Sso.LaunchURL != "launchUrl" {
		t.Errorf("sso drifted: %+v", resp.Sso)
	}
}

func TestFixtureApplicationLaunchResp(t *testing.T) {
	var resp ApplicationLaunchResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/userportal/ApplicationLaunchResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	// launch 响应是 SNAKE_CASE wire（launch_url/action_url）。
	if resp.Binding != "binding" || resp.LaunchURL != "launchUrl" {
		t.Errorf("launch binding/url drifted: %+v", resp)
	}
	if resp.Post == nil || resp.Post.ActionURL != "actionUrl" || resp.Post.Fields["sample_key"] != "sample_value" {
		t.Errorf("launch post form drifted: %+v", resp.Post)
	}
}

func TestApplicationsNamespaceFlow(t *testing.T) {
	var mu sync.Mutex
	var listQuery, launchPath, launchMethod, launchBearer string
	mux := http.NewServeMux()

	envelope := map[string]any{}
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/userportal/UserApplicationResp.json"), &envelope); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	mux.HandleFunc("/v1/user/applications", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		listQuery = r.URL.RawQuery
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		// 分页信封：data 单元素回放 fixture。
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       []any{envelope},
			"pagination": map[string]any{"total": 1, "size": 5, "page": 2, "pages": 1},
		})
	})
	mux.HandleFunc("/v1/user/applications/", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		launchPath, launchMethod = r.URL.Path, r.Method
		launchBearer = r.Header.Get("Authorization")
		mu.Unlock()
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(wiretest.Load(t, "../testdata/wire/userportal/ApplicationLaunchResp.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("accessToken", "refreshToken")
	ctx := context.Background()
	apps := NewAccountClient(c.Client).Applications

	// 1) 列表：query 参数名按服务端绑定为 camelCase（groupId/pageNum/pageSize/limit）。
	page, err := apps.List(ctx, ApplicationListQuery{GroupID: "g1", Keyword: "con", PageNum: 2, PageSize: 5})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(page.Data) != 1 || page.Data[0].ClientID != "clientId" || !page.Data[0].Sso.Launchable {
		t.Fatalf("list data drifted: %+v", page.Data)
	}
	if page.Pagination == nil || page.Pagination.Total != 1 || page.Pagination.Page != 2 || page.Pagination.Size != 5 {
		t.Fatalf("list pagination drifted: %+v", page.Pagination)
	}
	mu.Lock()
	q := listQuery
	mu.Unlock()
	if q != "groupId=g1&keyword=con&pageNum=2&pageSize=5" {
		t.Fatalf("list query = %s", q)
	}

	// 2) limit 模式（Dashboard 常用应用）。
	if _, err := apps.List(ctx, ApplicationListQuery{Limit: 3}); err != nil {
		t.Fatalf("list limit: %v", err)
	}
	mu.Lock()
	q = listQuery
	mu.Unlock()
	if q != "limit=3&pageNum=1&pageSize=20" {
		t.Fatalf("limit-mode query = %s", q)
	}

	// 3) launch：POST /v1/user/applications/{id}/launch（GET 形态已弃用）。
	launch, err := apps.Launch(ctx, "123")
	if err != nil || launch.Binding != "binding" || launch.Post == nil || launch.Post.ActionURL != "actionUrl" {
		t.Fatalf("launch: %+v err=%v", launch, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if launchPath != "/v1/user/applications/123/launch" || launchMethod != http.MethodPost {
		t.Fatalf("launch request = %s %s", launchMethod, launchPath)
	}
	if launchBearer != "Bearer accessToken" {
		t.Fatalf("launch bearer = %q", launchBearer)
	}
}
