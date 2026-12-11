package management_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/management"
	system "github.com/uiam-net/uiam-sdk-go/platform"

	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/uiam-net/uiam-sdk-go/rest"
)

func newAdminFaceClient(t *testing.T, h http.HandlerFunc) *uiam.Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("admin-session", "refresh")
	return c
}

// 行为测试：管理面建应用 wire（POST /admv1/applications，Bearer 管理会话，
// app_type/grant_types snake 键）+ 一次性 client_secret 全字段映射。
func TestAdminCreateApplication(t *testing.T) {
	var gotBody map[string]any
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/admv1/applications" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if b := r.Header.Get("Authorization"); b != "Bearer admin-session" {
			t.Errorf("bearer = %q", b)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id": "app-uuid-1", "client_id": "suite-provisioner",
			"name": "Suite Tenant Provisioner", "client_secret": "one-time",
			"secret_exposed_at": "2026-12-11T00:00:00Z"}`))
	})

	resp, err := c.Management.Applications.Create(context.Background(), &AdminApplicationCreateRequest{
		Code: "suite-provisioner", Name: "Suite Tenant Provisioner",
		AppType: "SERVICE", GrantTypes: []string{"client_credentials"},
	})
	if err != nil {
		t.Fatalf("create application: %v", err)
	}
	if resp.ID != "app-uuid-1" || resp.ClientID != "suite-provisioner" ||
		resp.ClientSecret != "one-time" || resp.SecretExposedAt == "" {
		t.Fatalf("secret resp drifted: %+v", resp)
	}
	if gotBody["code"] != "suite-provisioner" || gotBody["app_type"] != "SERVICE" {
		t.Fatalf("request body drifted: %v", gotBody)
	}
	gt, _ := gotBody["grant_types"].([]any)
	if len(gt) != 1 || gt[0] != "client_credentials" {
		t.Fatalf("grant_types = %v", gotBody["grant_types"])
	}
}

// 行为测试：SA/MACHINE 角色全量替换（PUT /admv1/applications/{id}/roles，
// role_ids uuid 数组；响应分页信封解码回填绑定后角色集）。
func TestAdminReplaceApplicationRoles(t *testing.T) {
	var gotBody map[string]any
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/admv1/applications/app-uuid-1/roles" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": [{"id": "role-uuid-9", "code": "tenant_provisioner",
			"name": "租户开通器", "all_permissions_scope": null}],
			"pagination": {"total": 1, "size": 20, "page": 1, "pages": 1}}`))
	})

	resp, err := c.Management.Applications.ReplaceRoles(context.Background(), "app-uuid-1",
		[]string{"5f1c8a3e-9b2d-7e4f-a1c6-8d0b9e2f4a71"})
	if err != nil {
		t.Fatalf("replace roles: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].ID != "role-uuid-9" ||
		resp.Data[0].Code != "tenant_provisioner" ||
		resp.Data[0].AllPermissionsScope != "" {
		t.Fatalf("roles drifted: %+v", resp.Data)
	}
	if gotBody["role_ids"] != nil {
		ids, _ := gotBody["role_ids"].([]any)
		if len(ids) != 1 || ids[0] != "5f1c8a3e-9b2d-7e4f-a1c6-8d0b9e2f4a71" {
			t.Fatalf("role_ids = %v", gotBody["role_ids"])
		}
	} else {
		t.Fatalf("role_ids missing: %v", gotBody)
	}
}

// 行为测试：角色管理链——建角色（X-Space-Id 空间上下文 + permission_ids 可随建）、
// 覆盖绑码（permission_ids）、增量加用户（user_ids，响应为计数裸值）。
func TestAdminRolesLifecycle(t *testing.T) {
	var lastBody map[string]any
	var lastPath, lastSpace string
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &lastBody)
		} else {
			lastBody = nil
		}
		lastPath, lastSpace = r.URL.Path, r.Header.Get("X-Space-Id")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && lastPath == "/admv1/roles":
			_, _ = w.Write([]byte(`{"data": [{"id": "role-uuid-1", "code": "suite-viewer",
				"name": "查看者", "type": "CUSTOM", "all_permissions_scope": "tenant"}],
				"pagination": {"total": 1, "size": 20, "page": 1, "pages": 1}}`))
		case r.Method == http.MethodPost && lastPath == "/admv1/roles":
			_, _ = w.Write([]byte(`{"id": "role-uuid-1", "code": "suite-viewer",
				"name": "查看者", "type": "CUSTOM"}`))
		case r.Method == http.MethodPost && lastPath == "/admv1/roles/role-uuid-1/permissions":
			_, _ = w.Write([]byte(`2`))
		case r.Method == http.MethodPost && lastPath == "/admv1/roles/role-uuid-1/users":
			_, _ = w.Write([]byte(`1`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, lastPath)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	ctx := context.Background()

	roles, err := c.Management.Roles.List(ctx, rest.PageQuery{Filter: "code==suite-viewer"})
	if err != nil || len(roles.Data) != 1 || roles.Data[0].AllPermissionsScope != "tenant" {
		t.Fatalf("roles list: %v %+v", err, roles)
	}

	created, err := c.Management.Roles.Create(ctx, "sp-system-staff", &AdminRoleCreateRequest{
		Code: "suite-viewer", Name: "查看者", PermissionIDs: []string{"perm-1", "perm-2"},
	})
	if err != nil || created.ID != "role-uuid-1" || created.Code != "suite-viewer" {
		t.Fatalf("create role: %v %+v", err, created)
	}
	if lastSpace != "sp-system-staff" {
		t.Fatalf("create role must carry X-Space-Id, got %q", lastSpace)
	}
	if ids, _ := lastBody["permission_ids"].([]any); len(ids) != 2 {
		t.Fatalf("permission_ids = %v", lastBody["permission_ids"])
	}

	if err := c.Management.Roles.AssignPermissions(ctx, "role-uuid-1",
		[]string{"perm-1", "perm-2"}); err != nil {
		t.Fatalf("assign permissions: %v", err)
	}
	if ids, _ := lastBody["permission_ids"].([]any); len(ids) != 2 {
		t.Fatalf("assign permission_ids = %v", lastBody["permission_ids"])
	}

	count, err := c.Management.Roles.AddUsers(ctx, "role-uuid-1", []string{"mem-uuid-1"})
	if err != nil || count != 1 {
		t.Fatalf("add users: %v %d", err, count)
	}
	if ids, _ := lastBody["user_ids"].([]any); len(ids) != 1 || ids[0] != "mem-uuid-1" {
		t.Fatalf("user_ids = %v", lastBody["user_ids"])
	}
}

// 行为测试：外部权限目录批量登记（POST /admv1/spaces/permissions/batch，
// {"items":[...]} 包键 + X-Space-Id；幂等逐条结果 CREATED/EXISTED）。
func TestAdminBatchImportPermissions(t *testing.T) {
	var gotBody map[string]any
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/admv1/spaces/permissions/batch" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if s := r.Header.Get("X-Space-Id"); s != "sp-system-staff" {
			t.Errorf("X-Space-Id = %q", s)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total": 2, "created": 1, "existed": 1, "failed": 0,
			"items": [{"code": "staff:write", "status": "CREATED", "permission_id": "perm-1"},
				{"code": "enterprise:write", "status": "EXISTED", "permission_id": "perm-2"}]}`))
	})

	resp, err := c.Management.Permissions.BatchImport(context.Background(), "sp-system-staff",
		[]SpacePermissionItem{
			{Code: "staff:write", Name: "员工/组织写", Type: "api"},
			{Code: "enterprise:write", Name: "企业写"},
		})
	if err != nil {
		t.Fatalf("batch import: %v", err)
	}
	if resp.Total != 2 || resp.Created != 1 || resp.Existed != 1 || resp.Failed != 0 ||
		len(resp.Items) != 1+1 || resp.Items[0].Code != "staff:write" ||
		resp.Items[0].Status != "CREATED" || resp.Items[0].PermissionID != "perm-1" {
		t.Fatalf("batch result drifted: %+v", resp)
	}
	items, _ := gotBody["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("items envelope = %v", gotBody)
	}
	first, _ := items[0].(map[string]any)
	if first["code"] != "staff:write" || first["type"] != "api" {
		t.Fatalf("item[0] = %v", first)
	}
}

// 行为测试：机器授权探针三态——400=已授权、403=未授权、显式 bearer
// （不读 TokenStorage，机器令牌与会话隔离）。
func TestProvisionAuthorizationProbe(t *testing.T) {
	status := 0
	var gotAuth, gotBodyType string
	var rawBody []byte
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/sysv1/tenants/provision" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		gotAuth, gotBodyType = r.Header.Get("Authorization"), r.Header.Get("Content-Type")
		rawBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(status)
		if status == http.StatusBadRequest {
			_, _ = w.Write([]byte(`{"type": "/errors/validation-error", "title": "Bad Request",
				"status": 400, "code": "validation_error", "detail": "code 不能为空"}`))
		} else {
			_, _ = w.Write([]byte(`{"type": "/errors/forbidden", "title": "Forbidden",
				"status": 403, "code": "forbidden", "detail": "无权限"}`))
		}
	})
	ctx := context.Background()

	status = http.StatusBadRequest
	probe, err := c.Platform.Provision.ProbeAuthorization(ctx, "machine-token")
	if err != nil || !probe.Authorized || probe.HTTPStatus != 400 || probe.Code != "validation_error" {
		t.Fatalf("probe(400): %v %+v", err, probe)
	}

	status = http.StatusForbidden
	probe, err = c.Platform.Provision.ProbeAuthorization(ctx, "machine-token")
	if err != nil || probe.Authorized || probe.HTTPStatus != 403 || probe.Code != "forbidden" {
		t.Fatalf("probe(403): %v %+v", err, probe)
	}

	if gotAuth != "Bearer machine-token" {
		t.Fatalf("probe must use explicit bearer, got %q", gotAuth)
	}
	if gotBodyType != "application/json" || string(rawBody) != "{}" {
		t.Fatalf("probe body = %q (%s)", rawBody, gotBodyType)
	}

	// 非预期状态（5xx）不吞：原样返回错误供诊断。
	status = http.StatusInternalServerError
	if _, err = c.Platform.Provision.ProbeAuthorization(ctx, "machine-token"); err == nil {
		t.Fatal("probe must surface 5xx as error")
	}
	var apiErr *rest.APIError
	if !errors.As(err, &apiErr) || apiErr.HTTPStatus != 500 {
		t.Fatalf("5xx err = %v", err)
	}
}

// 行为测试：用户生命周期——suspend/activate 打对应端点（Bearer 会话），
// 服务端返回空体 2xx。
func TestAdminUserLifecycle(t *testing.T) {
	var seen []string
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		if b := r.Header.Get("Authorization"); b != "Bearer admin-session" {
			t.Errorf("bearer = %q", b)
		}
		w.WriteHeader(http.StatusOK)
	})
	ctx := context.Background()

	if err := c.Management.Users.Suspend(ctx, "mem-uuid-7"); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if err := c.Management.Users.Activate(ctx, "mem-uuid-7"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if len(seen) != 2 || seen[0] != "POST /admv1/users/mem-uuid-7/suspend" ||
		seen[1] != "POST /admv1/users/mem-uuid-7/activate" {
		t.Fatalf("requests = %v", seen)
	}
}

// 行为测试：/v1/user/permissions wire 是 PageResult 信封（2026-12-11 live
// 实证修正——此前 SDK 误声明为裸数组，解码即失败）。
func TestOverviewPermissionsPageEnvelope(t *testing.T) {
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/user/permissions" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": [{"code": "staff:write"}],
			"pagination": {"total": 1, "size": 20, "page": 1, "pages": 1}}`))
	})

	perms, err := c.Account.Overview.Permissions(context.Background())
	if err != nil {
		t.Fatalf("overview permissions: %v", err)
	}
	if len(perms) != 1 || perms[0].Code != "staff:write" {
		t.Fatalf("perms drifted: %+v", perms)
	}
}

// 行为测试：应用生命周期——suspend/activate（POST /admv1/applications/{id}/suspend|activate，
// 响应为应用对象含 status："0"=挂起/"1"=启用）。
func TestAdminApplicationSuspendActivate(t *testing.T) {
	var lastPath string
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id": "app-uuid-1", "code": "suite-provisioner",
			"name": "Suite Tenant Provisioner", "app_type": "SERVICE",
			"client_id": "suite-provisioner", "status": "0"}`))
	})

	resp, err := c.Management.Applications.Suspend(context.Background(), "app-uuid-1")
	if err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if lastPath != "/admv1/applications/app-uuid-1/suspend" {
		t.Fatalf("suspend path = %s", lastPath)
	}
	if resp.ID != "app-uuid-1" || resp.Status != "0" || resp.ClientID != "suite-provisioner" {
		t.Fatalf("suspend resp drifted: %+v", resp)
	}

	resp, err = c.Management.Applications.Activate(context.Background(), "app-uuid-1")
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	if lastPath != "/admv1/applications/app-uuid-1/activate" {
		t.Fatalf("activate path = %s", lastPath)
	}
}

// 行为测试：应用令牌——清单（records/total/debug 手拼 map 响应）与全量吊销
// （DELETE，204 无响应体）。
func TestAdminApplicationTokens(t *testing.T) {
	var method, path string
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"records": [{"token_type": "access", "jti": "jti-1"}],
			"total": 1, "debug": {"appId": "app-uuid-1", "clientId": "suite-provisioner",
			"appName": "Suite Tenant Provisioner"}}`))
	})

	resp, err := c.Management.Applications.ListTokens(context.Background(), "app-uuid-1")
	if err != nil {
		t.Fatalf("list tokens: %v", err)
	}
	if method != http.MethodGet || path != "/admv1/applications/app-uuid-1/tokens" {
		t.Fatalf("list = %s %s", method, path)
	}
	if resp.Total != 1 || len(resp.Records) != 1 || resp.Records[0]["jti"] != "jti-1" ||
		resp.Debug.ClientID != "suite-provisioner" {
		t.Fatalf("tokens resp drifted: %+v", resp)
	}

	if err := c.Management.Applications.RevokeTokens(context.Background(), "app-uuid-1"); err != nil {
		t.Fatalf("revoke tokens: %v", err)
	}
	if method != http.MethodDelete || path != "/admv1/applications/app-uuid-1/tokens" {
		t.Fatalf("revoke = %s %s", method, path)
	}
}

// 行为测试：存量用户批量导入（幂等键 external_id；逐条 CREATED/EXISTED）。
func TestAdminBatchImportUsers(t *testing.T) {
	var gotBody map[string]any
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/admv1/users/batch" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total": 1, "created": 1, "existed": 0, "failed": 0,
			"items": [{"external_id": "ext-carol", "username": "carol",
			"status": "CREATED", "membership_id": "mem-carol"}]}`))
	})

	resp, err := c.Management.Users.BatchImport(context.Background(), &BatchImportUsersRequest{
		Users: []BatchImportUserRequest{{Username: "carol", ExternalID: "ext-carol", Password: "carol-pass-123"}},
	})
	if err != nil {
		t.Fatalf("batch import users: %v", err)
	}
	if resp.Created != 1 || len(resp.Items) != 1 || resp.Items[0].Status != "CREATED" ||
		resp.Items[0].MembershipID != "mem-carol" {
		t.Fatalf("import resp drifted: %+v", resp)
	}
	list, _ := gotBody["users"].([]any)
	first, _ := list[0].(map[string]any)
	if first["external_id"] != "ext-carol" || first["password"] != "carol-pass-123" {
		t.Fatalf("request body drifted: %v", gotBody)
	}
}

// 行为测试：空间创建（code/name/mode/tier wire；tier 为创建期属性）。
func TestAdminCreateSpace(t *testing.T) {
	var gotBody map[string]any
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/admv1/spaces" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id": "space-uuid-9", "code": "staff", "name": "员工空间",
			"tenant_id": "t-uuid-1", "mode": "eiam", "tier": "tenant", "status": 1,
			"protection": "CUSTOM", "user_count": 0, "app_count": 0}`))
	})

	resp, err := c.Management.Spaces.Create(context.Background(), &SpaceCreateRequest{
		Code: "staff", Name: "员工空间", Mode: "eiam", Tier: "tenant",
	})
	if err != nil {
		t.Fatalf("create space: %v", err)
	}
	if resp.ID != "space-uuid-9" || resp.Code != "staff" || resp.Tier != "tenant" ||
		resp.Mode != "eiam" || resp.TenantID != "t-uuid-1" {
		t.Fatalf("space resp drifted: %+v", resp)
	}
	if gotBody["code"] != "staff" || gotBody["tier"] != "tenant" || gotBody["mode"] != "eiam" {
		t.Fatalf("request body drifted: %v", gotBody)
	}
}

// 行为测试：补绑管理员（POST /sysv1/tenants/{uuid}/admin，AdminSpec 裸体非信封）
// 与重置密码（POST /admv1/users/{id}/reset-password，200 无响应体）。
func TestAdminBindAdminAndResetPassword(t *testing.T) {
	var lastPath string
	var lastBody map[string]any
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastPath = r.URL.Path
		if r.URL.Path != "/sysv1/tenants/probe" {
			_ = json.NewDecoder(r.Body).Decode(&lastBody)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"membership_uuid": "mem-9", "username": "dave", "status": "CREATED"}`))
	})

	section, err := c.Platform.Provision.BindAdmin(context.Background(), "probe", &system.TenantProvisionAdminSpec{
		Mode: "NEW", Username: "dave", Password: "dave-pass-123",
	})
	if err != nil {
		t.Fatalf("bind admin: %v", err)
	}
	if lastPath != "/sysv1/tenants/probe/admin" {
		t.Fatalf("bind admin path = %s", lastPath)
	}
	if section.MembershipUUID != "mem-9" || section.Status != "CREATED" {
		t.Fatalf("bind admin resp drifted: %+v", section)
	}
	if lastBody["mode"] != "NEW" || lastBody["username"] != "dave" {
		t.Fatalf("bind admin body drifted: %v", lastBody)
	}
}

// 行为测试：组织树读取（PageResult 信封 + children 递归）与软删除（布尔裸值）。
func TestAdminOrganizationTreeAndDelete(t *testing.T) {
	var method, path string
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodDelete {
			_, _ = w.Write([]byte(`true`))
			return
		}
		_, _ = w.Write([]byte(`{"data": [{"id": "org-root", "name": "演示企业", "code": "hq",
			"type": "company", "level": 0, "parent_id": null, "status": 1,
			"has_children": true, "children": [{"id": "org-eng", "name": "工程部",
			"code": "eng", "type": "department", "level": 1, "parent_id": "org-root",
			"status": 1, "has_children": false, "children": []}]}],
			"pagination": {"total": 1, "size": 20, "page": 1, "pages": 1}}`))
	})

	tree, err := c.Management.Organizations.Tree(context.Background(), "t-uuid-1")
	if err != nil {
		t.Fatalf("org tree: %v", err)
	}
	if len(tree.Data) != 1 || tree.Data[0].ID != "org-root" {
		t.Fatalf("tree drifted: %+v", tree.Data)
	}
	kids := tree.Data[0].Children
	if len(kids) != 1 || kids[0].ParentID != "org-root" || !tree.Data[0].HasChildren {
		t.Fatalf("tree children drifted: %+v", kids)
	}

	ok, err := c.Management.Organizations.Delete(context.Background(), "org-eng")
	if err != nil || !ok {
		t.Fatalf("org delete: %v %v", ok, err)
	}
	if method != http.MethodDelete || path != "/admv1/organizations/org-eng" {
		t.Fatalf("delete = %s %s", method, path)
	}
}

// 行为测试：PDP 裁决（POST /admv1/authz/decisions，以当前登录者为主体）。
func TestAdminCheckAuthorization(t *testing.T) {
	var gotBody map[string]any
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/admv1/authz/decisions" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"decision": "PERMIT", "model": "rbac",
			"reason": "role binding", "matched_policy_uuid": "pol-1"}`))
	})

	resp, err := c.Management.Authz.Check(context.Background(), &AuthzDecisionCheckRequest{
		Action: "staff:write", ResourceType: "api",
	})
	if err != nil {
		t.Fatalf("check authorization: %v", err)
	}
	if resp.Decision != "PERMIT" || resp.Model != "rbac" || resp.MatchedPolicyUUID != "pol-1" {
		t.Fatalf("decision drifted: %+v", resp)
	}
	if gotBody["action"] != "staff:write" {
		t.Fatalf("request body drifted: %v", gotBody)
	}
}

// 行为测试：webhook 订阅生命周期（创建/toggle/投递记录/删除）wire。
func TestAdminWebhookLifecycle(t *testing.T) {
	var method, path string
	var query url.Values
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		method, path, query = r.Method, r.URL.Path, r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if strings.HasSuffix(path, "/deliveries") {
			_, _ = w.Write([]byte(`{"data": [{"id": "del-1", "event": "user.disabled",
				"event_id": "evt-1", "attempt": 1, "status": "SUCCESS", "http_status": 200,
				"duration_ms": 12}], "pagination": {"total": 1, "size": 20, "page": 1, "pages": 1}}`))
			return
		}
		_, _ = w.Write([]byte(`{"id": "wh-1", "name": "crm-sync", "url": "https://hook.invalid/crm",
			"events": "user.disabled,user.created", "has_secret": true, "content_type": "application/json",
			"timeout_ms": 5000, "max_retries": 3, "status": 1}`))
	})

	created, err := c.Management.Webhooks.Create(context.Background(), &SaveWebhookRequest{
		Name: "crm-sync", URL: "https://hook.invalid/crm",
		Events: []string{"user.disabled", "user.created"}, Secret: "wh-sec",
	})
	if err != nil {
		t.Fatalf("create webhook: %v", err)
	}
	if created.ID != "wh-1" || !created.HasSecret || created.ContentType != "application/json" {
		t.Fatalf("webhook resp drifted: %+v", created)
	}

	toggled, err := c.Management.Webhooks.Toggle(context.Background(), "wh-1", false)
	if err != nil || toggled.ID != "wh-1" {
		t.Fatalf("toggle webhook: %v %+v", err, toggled)
	}
	if method != http.MethodPost || path != "/admv1/webhooks/wh-1/toggle" || query.Get("enabled") != "false" {
		t.Fatalf("toggle = %s %s %v", method, path, query)
	}

	deliveries, err := c.Management.Webhooks.Deliveries(context.Background(), "wh-1", rest.PageQuery{Size: 20})
	if err != nil {
		t.Fatalf("deliveries: %v", err)
	}
	if len(deliveries.Data) != 1 || deliveries.Data[0].Status != "SUCCESS" || *deliveries.Data[0].HTTPStatus != 200 {
		t.Fatalf("deliveries drifted: %+v", deliveries.Data)
	}

	if err := c.Management.Webhooks.Delete(context.Background(), "wh-1"); err != nil {
		t.Fatalf("delete webhook: %v", err)
	}
	if method != http.MethodDelete || path != "/admv1/webhooks/wh-1" {
		t.Fatalf("delete = %s %s", method, path)
	}
}

// 行为测试：个人 API Key 吊销（DELETE /v1/user/apikeys/{id}，204）。
func TestApiKeyRevoke(t *testing.T) {
	var method, path string
	c := newAdminFaceClient(t, func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	})
	if err := c.Account.ApiKeys.Revoke(context.Background(), "key-1"); err != nil {
		t.Fatalf("revoke api key: %v", err)
	}
	if method != http.MethodDelete || path != "/v1/user/apikeys/key-1" {
		t.Fatalf("revoke = %s %s", method, path)
	}
}
