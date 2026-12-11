package platform_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/platform"
	platform "github.com/uiam-net/uiam-sdk-go/platform"

	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

// 行为测试：GET /sysv1/system/status 公开端点（无 Authorization 头），
// wire 为服务端 SystemInitStatusResp snake_case 形状。
func TestSystemStatus(t *testing.T) {
	var mu sync.Mutex
	var method, rawPath, bearer string
	mux := http.NewServeMux()
	mux.HandleFunc("/sysv1/system/status", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		method, rawPath, bearer = r.Method, r.URL.Path, r.Header.Get("Authorization")
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"initialized": false}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	status, err := platform.NewPlatformClient(c.Client).System.Status(context.Background())
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Initialized {
		t.Fatalf("initialized = true, want false")
	}
	mu.Lock()
	defer mu.Unlock()
	if method != http.MethodGet || rawPath != "/sysv1/system/status" {
		t.Fatalf("request = %s %s", method, rawPath)
	}
	if bearer != "" {
		t.Fatalf("status probe must be anonymous, got Authorization %q", bearer)
	}
}

// 行为测试：POST /sysv1/system/init 携带服务端 SystemInitReq 的 snake_case
// 请求体，响应映射 SystemInitResp 全字段。
func TestSystemInit(t *testing.T) {
	var mu sync.Mutex
	var gotBody map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("/sysv1/system/init", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		mu.Lock()
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"system_tenant_id": "t-sys", "admin_user_id": "u-1",
			"system_admin_role_id": "r-1", "initial_config": {"k": "v"},
			"initialized_at": "2026-12-11T00:00:00Z",
			"default_space_id": "sp-1", "default_application_id": "app-1"}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	resp, err := platform.NewPlatformClient(c.Client).System.Init(context.Background(), &SystemInitRequest{
		AdminUsername: "suite_admin",
		AdminPassword: "super-secret",
		AdminEmail:    "suite@invalid",
	})
	if err != nil {
		t.Fatalf("init: %v", err)
	}
	if resp.SystemTenantID != "t-sys" || resp.AdminUserID != "u-1" ||
		resp.SystemAdminRoleID != "r-1" || resp.DefaultSpaceID != "sp-1" ||
		resp.DefaultApplicationID != "app-1" || resp.InitializedAt == "" ||
		len(resp.InitialConfig) != 1 {
		t.Fatalf("init resp drifted: %+v", resp)
	}
	mu.Lock()
	defer mu.Unlock()
	for key, want := range map[string]any{
		"admin_username": "suite_admin",
		"admin_password": "super-secret",
		"admin_email":    "suite@invalid",
		"force":          false,
	} {
		if gotBody[key] != want {
			t.Fatalf("request body[%q] = %v, want %v", key, gotBody[key], want)
		}
	}
	if _, ok := gotBody["admin_name"]; ok {
		t.Fatalf("admin_name must be omitted when empty, got %v", gotBody["admin_name"])
	}
}

// 行为测试：已初始化系统的 409 归一为 ErrSystemAlreadyInitialized
// （幂等引导据此把 409 视为终态而非故障）。
func TestSystemInitConflictNormalized(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/sysv1/system/init", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"type": "/errors/resource-already-exists",
			"title": "Conflict", "status": 409,
			"code": "resource_already_exists", "detail": "系统已初始化"}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = platform.NewPlatformClient(c.Client).System.Init(context.Background(), &SystemInitRequest{
		AdminUsername: "suite_admin", AdminPassword: "super-secret", AdminEmail: "s@invalid",
	})
	if !errors.Is(err, ErrSystemAlreadyInitialized) {
		t.Fatalf("err = %v, want ErrSystemAlreadyInitialized", err)
	}
	// 归一不吞原始 APIError（审计/诊断仍可取 HTTP 细节）。
	var apiErr *rest.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("normalized error must wrap *rest.APIError, got %T", err)
	}
	if apiErr.HTTPStatus != http.StatusConflict || !strings.Contains(apiErr.Code, "already") {
		t.Fatalf("apiErr = %+v", apiErr)
	}
}
