package uiam_test

// 双入口验收（架构评审稿 §四「实现和验收」）：
//   - 构造与入口：外部导入路径构造、空 BaseURL 报错、公开面反射核对
//     （用户入口只含用户资源与所列认证能力）；
//   - 凭证与作用域：同一 HTTP stub 回放用户登录→会话、管理操作租户、
//     平台开通，核对路径/凭证/默认头互不串用、LogoutAll 仅本人、
//     机器令牌显式装入、默认存储隔离与注入存储共享。

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	uiam "github.com/uiam-net/uiam-sdk-go"
	"github.com/uiam-net/uiam-sdk-go/account"
	"github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/platform"
	"github.com/uiam-net/uiam-sdk-go/rest"
)

// ---- 构造与入口 ----

func TestDualEntryRequiresBaseURL(t *testing.T) {
	if _, err := uiam.NewUserClient(uiam.Config{}); err == nil {
		t.Fatal("NewUserClient: 空 BaseURL 应报错")
	}
	if _, err := uiam.NewAdminClient(uiam.Config{BaseURL: "   "}); err == nil {
		t.Fatal("NewAdminClient: 空白 BaseURL 应报错")
	}
}

func exportedFields(typ reflect.Type) []string {
	names := make([]string, 0, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		if f := typ.Field(i); f.PkgPath == "" {
			names = append(names, f.Name)
		}
	}
	return names
}

func assertNameSet(t *testing.T, label string, got, want []string) {
	t.Helper()
	gset := map[string]bool{}
	for _, n := range got {
		gset[n] = true
	}
	wset := map[string]bool{}
	for _, n := range want {
		wset[n] = true
	}
	if len(gset) != len(wset) {
		t.Fatalf("%s 公开面 = %v，want %v", label, got, want)
	}
	for n := range wset {
		if !gset[n] {
			t.Fatalf("%s 缺少 %s（公开面 = %v）", label, n, got)
		}
	}
}

func TestDualEntrySurfaceShape(t *testing.T) {
	const base = "https://uiam.example.com"
	u, err := uiam.NewUserClient(uiam.Config{BaseURL: base})
	if err != nil {
		t.Fatal(err)
	}
	a, err := uiam.NewAdminClient(uiam.Config{BaseURL: base})
	if err != nil {
		t.Fatal(err)
	}

	// UserClient：认证门面 + 十个自助子客户端，方法仅 Tokens（无原始调用出口）。
	assertNameSet(t, "UserClient 字段", exportedFields(reflect.TypeOf(*u)),
		[]string{"Authentication", "Overview", "Sessions", "Profile", "Context",
			"Applications", "AppGroups", "ApiKeys", "Security", "AccessRequests", "Directory"})
	if got := reflect.TypeOf(u).NumMethod(); got != 1 {
		t.Fatalf("UserClient 导出方法数 = %d，want 1（Tokens）", got)
	}

	// 用户认证门面：7 个方法（6 转发 + LogoutAll(ctx)），无 OIDC 子客户端。
	ua := reflect.TypeOf(u.Authentication)
	if got := ua.NumMethod(); got != 7 {
		t.Fatalf("UserAuthenticationClient 方法数 = %d，want 7", got)
	}
	assertNameSet(t, "UserAuthenticationClient 字段", exportedFields(ua.Elem()),
		[]string{"Discovery", "Register", "PasswordReset", "Captcha", "QrLogin",
			"MagicLink", "Passkey", "Connectors", "Authorize", "Flow"})
	if m, ok := ua.MethodByName("LogoutAll"); !ok || m.Type.NumIn() != 2 {
		t.Fatalf("用户 LogoutAll 必须单参（仅本人），got ok=%v numIn 判定失败", ok)
	}

	// AdminClient：Authentication（含 OIDC）+ Tenant + Platform。
	assertNameSet(t, "AdminClient 字段", exportedFields(reflect.TypeOf(*a)),
		[]string{"Authentication", "Tenant", "Platform"})
	if got := reflect.TypeOf(a).NumMethod(); got != 1 {
		t.Fatalf("AdminClient 导出方法数 = %d，want 1（Tokens）", got)
	}
	if _, ok := reflect.TypeOf(a.Authentication).Elem().FieldByName("OIDC"); !ok {
		t.Fatal("AdminClient.Authentication 必须含 OIDC（机器令牌入口）")
	}
}

// ---- 凭证与作用域（httptest 回放） ----

type captured struct {
	method, path, authz, tenantID, late, basicUser, basicPass string
	body                                                      []byte
}

func newStub(t *testing.T, handler func(r *http.Request) (int, string)) (*httptest.Server, *[]captured) {
	t.Helper()
	recs := &[]captured{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		if r.Body != nil {
			buf := make([]byte, 4096)
			n, _ := r.Body.Read(buf)
			body = buf[:n]
		}
		bu, bp, _ := r.BasicAuth()
		*recs = append(*recs, captured{
			method: r.Method, path: r.URL.Path,
			authz:     r.Header.Get("Authorization"),
			tenantID:  r.Header.Get("X-Tenant-Id"),
			late:      r.Header.Get("X-Late"),
			basicUser: bu, basicPass: bp, body: body,
		})
		status, out := handler(r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(out))
	}))
	t.Cleanup(srv.Close)
	return srv, recs
}

func lastByPath(t *testing.T, recs *[]captured, path string) captured {
	t.Helper()
	for i := len(*recs) - 1; i >= 0; i-- {
		if (*recs)[i].path == path {
			return (*recs)[i]
		}
	}
	t.Fatalf("stub 未捕获 %s", path)
	return captured{}
}

func TestUserFlowLoginSessionsLogoutAll(t *testing.T) {
	srv, recs := newStub(t, func(r *http.Request) (int, string) {
		switch r.URL.Path {
		case "/v1/authn/flow-instances/ft/stages/id":
			return 200, `{"state":"COMPLETED","result":{"access_token":"user-tok-1","refresh_token":"user-ref-1","token_type":"Bearer","expires_in":3600,"user":{"user_id":"u-1","username":"erin"}}}`
		case "/v1/user/sessions":
			return 200, `{"data":[],"pagination":{"total":0,"size":20,"page":1,"pages":0}}`
		case "/v1/logout/all":
			return 200, `{}`
		default:
			return 404, `{}`
		}
	})
	u, err := uiam.NewUserClient(uiam.Config{
		BaseURL:       srv.URL,
		DefaultHeader: map[string]string{"X-Tenant-Id": "t-user"},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// 登录：匿名请求（不带 Bearer），令牌自动落入本实例存储。
	login, err := u.Authentication.Flow.ExecuteStage(ctx, "ft", "id", &authentication.StageExecuteRequest{Identifier: "erin", Password: "pw"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if login.Result.AccessToken != "user-tok-1" {
		t.Fatalf("login access_token = %q", login.Result.AccessToken)
	}
	if rec := lastByPath(t, recs, "/v1/authn/flow-instances/ft/stages/id"); rec.authz != "" {
		t.Fatalf("登录请求不应带 Bearer，got %q", rec.authz)
	}
	if tok, _ := u.Tokens().Get(); tok != "user-tok-1" {
		t.Fatalf("登录后实例存储 = %q，want user-tok-1", tok)
	}

	// 会话：自动附 Bearer + 本实例默认头。
	if _, err := u.Sessions.List(ctx, 1, 20); err != nil {
		t.Fatalf("sessions: %v", err)
	}
	rec := lastByPath(t, recs, "/v1/user/sessions")
	if rec.authz != "Bearer user-tok-1" || rec.tenantID != "t-user" {
		t.Fatalf("sessions 头不符：authz=%q tenant=%q", rec.authz, rec.tenantID)
	}

	// LogoutAll(ctx)：仅本人——请求体不得携带 user_id；成功后清空存储。
	if err := u.Authentication.LogoutAll(ctx); err != nil {
		t.Fatalf("logout-all: %v", err)
	}
	rec = lastByPath(t, recs, "/v1/logout/all")
	var body map[string]any
	if err := json.Unmarshal(rec.body, &body); err != nil {
		t.Fatalf("logout-all body 解码: %v", err)
	}
	if _, has := body["user_id"]; has {
		t.Fatalf("用户入口 LogoutAll 不得指定目标，body=%s", rec.body)
	}
	if tok, _ := u.Tokens().Get(); tok != "" {
		t.Fatalf("logout-all 后存储应清空，got %q", tok)
	}
}

func TestAdminTenantPlatformAndMachineToken(t *testing.T) {
	srv, recs := newStub(t, func(r *http.Request) (int, string) {
		switch r.URL.Path {
		case "/admv1/users/batch", "/sysv1/tenants/provision":
			return 200, `{}`
		case "/oidc/token":
			return 200, `{"access_token":"mach-tok","token_type":"Bearer","expires_in":1800}`
		default:
			return 404, `{}`
		}
	})
	headers := map[string]string{"X-Tenant-Id": "t-acme"}
	admin, err := uiam.NewAdminClient(uiam.Config{BaseURL: srv.URL, DefaultHeader: headers})
	if err != nil {
		t.Fatal(err)
	}
	headers["X-Late"] = "leak" // 构造后改原 map 不得泄漏进实例（DefaultHeader 复制）
	ctx := context.Background()

	// 租户管理：管理员令牌 + 实例默认头。
	admin.Tokens().Set("adm-tok", "")
	if _, err := admin.Tenant.Users.BatchImport(ctx, &management.BatchImportUsersRequest{
		Users: []management.BatchImportUserRequest{{Username: "erin", ExternalID: "ext-1"}},
	}); err != nil {
		t.Fatalf("batch import: %v", err)
	}
	rec := lastByPath(t, recs, "/admv1/users/batch")
	if rec.authz != "Bearer adm-tok" || rec.tenantID != "t-acme" {
		t.Fatalf("batch 头不符：authz=%q tenant=%q", rec.authz, rec.tenantID)
	}
	if rec.late != "" {
		t.Fatalf("DefaultHeader 未复制，构造后变更已泄漏：X-Late=%q", rec.late)
	}

	// 机器令牌：client_credentials 直返，不自动写入实例存储。
	tok, err := admin.Authentication.OIDC.ClientCredentials(ctx, &authentication.ClientCredentialsRequest{
		ClientID: "svc-app", ClientSecret: "svc-sec",
	})
	if err != nil {
		t.Fatalf("client_credentials: %v", err)
	}
	if tok.AccessToken != "mach-tok" {
		t.Fatalf("machine token = %q", tok.AccessToken)
	}
	o := lastByPath(t, recs, "/oidc/token")
	if o.basicUser != "svc-app" || o.basicPass != "svc-sec" {
		t.Fatalf("oidc basic = %q/%q", o.basicUser, o.basicPass)
	}
	if cur, _ := admin.Tokens().Get(); cur != "adm-tok" {
		t.Fatalf("机器令牌不得自动落存储，当前 = %q", cur)
	}

	// 调用方显式装入后，平台开通携带机器令牌。
	admin.Tokens().Set(tok.AccessToken, "")
	if _, err := admin.Platform.Provision.CreateTenant(ctx, &platform.TenantProvisionRequest{
		Code: "demo9", Name: "Demo",
	}); err != nil {
		t.Fatalf("provision: %v", err)
	}
	rec = lastByPath(t, recs, "/sysv1/tenants/provision")
	if rec.authz != "Bearer mach-tok" {
		t.Fatalf("provision authz = %q，want Bearer mach-tok", rec.authz)
	}
}

func TestTokenStorageIsolationAndInjection(t *testing.T) {
	const base = "https://uiam.example.com"
	ctx := context.Background()

	// 默认存储按实例隔离。
	u1, err := uiam.NewUserClient(uiam.Config{BaseURL: base})
	if err != nil {
		t.Fatal(err)
	}
	u2, err := uiam.NewUserClient(uiam.Config{BaseURL: base})
	if err != nil {
		t.Fatal(err)
	}
	a1, err := uiam.NewAdminClient(uiam.Config{BaseURL: base})
	if err != nil {
		t.Fatal(err)
	}
	a2, err := uiam.NewAdminClient(uiam.Config{BaseURL: base})
	if err != nil {
		t.Fatal(err)
	}
	u1.Tokens().Set("tok-u1", "")
	if tok, _ := u2.Tokens().Get(); tok != "" {
		t.Fatalf("用户实例默认存储应隔离，got %q", tok)
	}
	a1.Tokens().Set("tok-a1", "")
	if tok, _ := a2.Tokens().Get(); tok != "" {
		t.Fatalf("管理实例默认存储应隔离，got %q", tok)
	}

	// 注入存储：使用调用方对象（实例间有意共享即共同管理）。
	shared := rest.NewMemoryTokenStorage()
	u3, err := uiam.NewUserClient(uiam.Config{BaseURL: base, TokenStorage: shared})
	if err != nil {
		t.Fatal(err)
	}
	if u3.Tokens() != rest.TokenStorage(shared) {
		t.Fatal("注入的 TokenStorage 应原样使用")
	}
	u3.Tokens().Set("tok-shared", "")
	if got, _ := shared.Get(); got != "tok-shared" {
		t.Fatalf("注入存储未生效，got %q", got)
	}

	// 注入存储下登录同样写入该对象（共享管线）。
	srv, _ := newStub(t, func(r *http.Request) (int, string) {
		if r.URL.Path == "/v1/authn/flow-instances/ft/stages/id" {
			return 200, `{"state":"COMPLETED","result":{"access_token":"tok-via-injected","token_type":"Bearer","expires_in":60}}`
		}
		return 404, `{}`
	})
	u4, err := uiam.NewUserClient(uiam.Config{BaseURL: srv.URL, TokenStorage: shared})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u4.Authentication.Flow.ExecuteStage(ctx, "ft", "id", &authentication.StageExecuteRequest{Identifier: "erin", Password: "pw"}); err != nil {
		t.Fatalf("login: %v", err)
	}
	if got, _ := shared.Get(); got != "tok-via-injected" {
		t.Fatalf("登录应写入注入存储，got %q", got)
	}

	// 自助面 DTO 引用可用性（迁移示例同款）：account 查询参数构造。
	_ = account.ApplicationListQuery{Page: 1, Size: 20}
}
