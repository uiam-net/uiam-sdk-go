package platform_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	. "github.com/uiam-net/uiam-sdk-go/platform"
	platform "github.com/uiam-net/uiam-sdk-go/platform"

	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

// 本文件把 provision 域 DTO 钉死在 wire fixtures 上（testdata/wire/provision/，
// 唯一事实源 uiam-server .../contract/wire/provision/），并用 httptest 桩走一遍
// 开通全流程（请求体形状 × 响应形状 × S2S 鉴权头）。

func TestFixtureTenantProvisionResp(t *testing.T) {
	var resp TenantProvisionResponse
	wiretest.Decode(t, "../testdata/wire/provision/TenantProvisionResp.json", &resp)
	if resp.Tenant.UUID != "uuid" || resp.Tenant.Code != "code" || resp.Tenant.Status != "status" {
		t.Errorf("tenant section drifted: %+v", resp.Tenant)
	}
	if len(resp.Spaces) != 1 || resp.Spaces[0].UUID != "uuid" || resp.Spaces[0].Mode != "mode" {
		t.Errorf("spaces section drifted: %+v", resp.Spaces)
	}
	if resp.Admin == nil || resp.Admin.MembershipUUID != "membershipUuid" || resp.Admin.Username != "username" {
		t.Errorf("admin section drifted: %+v", resp.Admin)
	}
	if len(resp.Roles) != 1 || resp.Roles[0].Code != "code" || resp.Roles[0].Status != "status" {
		t.Errorf("roles section drifted: %+v", resp.Roles)
	}
	if len(resp.Applications) != 1 || resp.Applications[0].ClientID != "clientId" ||
		resp.Applications[0].ClientSecret != "clientSecret" {
		t.Errorf("applications section drifted: %+v", resp.Applications)
	}
	if len(resp.Connectors) != 1 || resp.Connectors[0].SpaceCode != "spaceCode" ||
		resp.Connectors[0].Type != "type" {
		t.Errorf("connectors section drifted: %+v", resp.Connectors)
	}
	if len(resp.Permissions) != 1 || resp.Permissions[0].Code != "code" {
		t.Errorf("permissions section drifted: %+v", resp.Permissions)
	}
}

func TestFixtureAdminSection(t *testing.T) {
	var section ProvisionAdminSection
	wiretest.Decode(t, "../testdata/wire/provision/AdminSection.json", &section)
	if section.MembershipUUID != "membershipUuid" || section.Username != "username" || section.Status != "status" {
		t.Errorf("admin section drifted: %+v", section)
	}
}

type provisionFake struct {
	mu      sync.Mutex
	bodies  map[string]string
	bearers map[string]string
}

func newProvisionFake(t *testing.T) (*provisionFake, *httptest.Server, *uiam.Client) {
	t.Helper()
	f := &provisionFake{bodies: map[string]string{}, bearers: map[string]string{}}
	record := func(key, fixturePath string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatalf("read body: %v", err)
			}
			f.mu.Lock()
			f.bodies[key] = string(raw)
			if h := r.Header.Get("Authorization"); h != "" {
				f.bearers[key] = h
			}
			f.mu.Unlock()
			fixture, err := os.ReadFile(fixturePath)
			if err != nil {
				t.Fatalf("fixture %s: %v", fixturePath, err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(fixture)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /sysv1/tenants/provision", record("provision", "../testdata/wire/provision/TenantProvisionResp.json"))
	mux.HandleFunc("POST /sysv1/tenants/t-1/admin", record("bind-admin", "../testdata/wire/provision/AdminSection.json"))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("s2sToken", "") // system 租户 tenant_provisioner 机器 token
	return f, srv, c
}

func TestProvisionTenantFlow(t *testing.T) {
	f, _, c := newProvisionFake(t)
	provision := platform.NewPlatformClient(c.Client).Provision
	ctx := context.Background()

	quotaUsers, quotaSpaces := -1, -1
	enabled := true
	resp, err := provision.ProvisionTenant(ctx, &TenantProvisionRequest{
		Code: "acme", Name: "Acme Inc",
		QuotaUsers: &quotaUsers, QuotaSpaces: &quotaSpaces,
		Spaces: []*TenantProvisionSpaceSpec{
			{Code: "staff", Name: "员工空间", Mode: "eiam"},
			{Code: "portal", Name: "客户空间", Mode: "ciam"},
		},
		Admin: &TenantProvisionAdminSpec{Mode: "NEW", Username: "admin", Password: "s3cret", DisplayName: "企业管理员"},
		Roles: []*TenantProvisionRoleSpec{{Code: "employee", Name: "员工", Permissions: []string{"profile:read"}}},
		Applications: []*TenantProvisionApplicationSpec{{
			Code: "svc", Name: "Acme Service", AppType: "SERVICE",
			GrantTypes: []string{"client_credentials"}, DefaultSpaceCode: "staff",
		}},
		Connectors:  []*TenantProvisionConnectorSpec{{Type: "ldap", SpaceCode: "staff", Enabled: &enabled}},
		Permissions: []*TenantProvisionPermissionSpec{{Code: "profile:read", Name: "读取资料", Type: "api"}},
	})
	if err != nil {
		t.Fatalf("provision tenant: %v", err)
	}
	if resp.Tenant.Code != "code" || resp.Admin == nil || resp.Admin.MembershipUUID != "membershipUuid" {
		t.Fatalf("provision response drifted: %+v", resp)
	}
	if len(resp.Applications) != 1 || resp.Applications[0].ClientSecret != "clientSecret" {
		t.Fatalf("provision application secret drifted: %+v", resp.Applications)
	}
	if f.bearers["provision"] != "Bearer s2sToken" {
		t.Fatalf("provision must carry S2S bearer: %q", f.bearers["provision"])
	}

	// 请求体逐节形状（多词键 snake_case 锁定）。
	body := f.bodies["provision"]
	for _, want := range []string{
		`"code":"acme"`, `"quota_users":-1`, `"quota_spaces":-1`,
		`"admin":{"mode":"NEW"`, `"display_name":"企业管理员"`,
		`"app_type":"SERVICE"`, `"grant_types":["client_credentials"]`, `"default_space_code":"staff"`,
		`"space_code":"staff"`, `"permissions":[{"code":"profile:read"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("provision request body missing %s:\n%s", want, body)
		}
	}

	// LATER 模式后补绑管理员。
	admin, err := provision.BindAdmin(ctx, "t-1", &TenantProvisionAdminSpec{
		Mode: "NEW", Username: "admin2", Password: "s3cret2", Email: "admin2@acme.dev",
	})
	if err != nil || admin.MembershipUUID != "membershipUuid" || admin.Status != "status" {
		t.Fatalf("bind admin: %+v err=%v", admin, err)
	}
	if f.bearers["bind-admin"] != "Bearer s2sToken" {
		t.Fatalf("bind admin must carry S2S bearer: %q", f.bearers["bind-admin"])
	}
	if !strings.Contains(f.bodies["bind-admin"], `"username":"admin2"`) {
		t.Fatalf("bind admin body drifted: %s", f.bodies["bind-admin"])
	}

	// 响应能被 json.Marshal/Unmarshal 往返（分页/嵌套节无指针歧义）。
	round, err := json.Marshal(resp)
	if err != nil || !strings.Contains(string(round), `"membership_uuid":"membershipUuid"`) {
		t.Fatalf("provision resp marshal drifted: %s err=%v", round, err)
	}
}
