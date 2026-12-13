package account_test

import (
	. "github.com/uiam-net/uiam-sdk-go/account"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"encoding/json"
	"testing"
)

// 用户门户 DTO 的 wire fixtures 钉形（事实源 uiam-server contract/wire/userportal 等）。
func TestFixturePermissionResp(t *testing.T) {
	var resp PermissionResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/userportal/PermissionResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Code != "code" || resp.Path != "path" || resp.Method != "method" || !resp.IsSystem {
		t.Errorf("permission drifted: %+v", resp)
	}
	// 递归四层后最内层 children 为 null（nil 切片）。
	l2 := resp.Children[0]
	l3 := l2.Children[0]
	if len(resp.Children) != 1 || len(l2.Children) != 1 || len(l3.Children) != 1 || l3.Children[0].Children != nil {
		t.Errorf("permission tree recursion drifted")
	}
}

func TestFixtureUserOverviewResp(t *testing.T) {
	var resp UserOverviewResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/userportal/UserOverviewResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.AppCount != 1 || !resp.Security.PasswordSet || !resp.Security.MfaEnabled || resp.Security.ActiveSessionCount != 1 {
		t.Errorf("overview drifted: %+v", resp)
	}
}

func TestFixtureUserResourcesResp(t *testing.T) {
	var resp UserResourcesResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/userportal/UserResourcesResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Permissions) != 1 || len(resp.Menus) != 1 {
		t.Fatalf("resources counts drifted: %d perms, %d menus", len(resp.Permissions), len(resp.Menus))
	}
	if m := resp.Menus[0]; m.Label != "label" || m.Router != "router" || m.Order != 1 {
		t.Errorf("menu drifted: %+v", m)
	}
}

func TestFixtureUserSessionResp(t *testing.T) {
	var resp UserSessionResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/session/UserSessionResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.ID != "id" || resp.DeviceName != "deviceName" || !resp.IsCurrent || resp.LoginAt != "2026-01-01T00:00:00Z" {
		t.Errorf("session drifted: %+v", resp)
	}
}

func TestFixtureUserAgentResp(t *testing.T) {
	const path = "../testdata/wire/userportal/UserAgentResp.json"
	var resp UserAgentResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.AgentUUID != "agentUuid" || resp.Name != "name" ||
		resp.MembershipUUID != "membershipUuid" || resp.AutonomyLevel != "autonomyLevel" ||
		resp.HostingMode != "hostingMode" {
		t.Errorf("user agent drifted: %+v", resp)
	}
}

func TestFixtureApiKeyIntrospectResp(t *testing.T) {
	const path = "../testdata/wire/apikey/ApiKeyIntrospectResp.json"
	var resp ApiKeyIntrospectResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if !resp.Active || resp.KeyID != "keyId" || resp.MembershipID != "membershipId" ||
		resp.TenantCode != "tenantCode" || resp.IdentityUUID != "identityUuid" || resp.Status != "status" {
		t.Errorf("api key introspect resp drifted: %+v", resp)
	}
}
