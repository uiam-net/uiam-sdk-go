package authentication_test

import (
	. "github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"encoding/json"
	"testing"
)

// 认证域 DTO 的 wire fixtures 钉形（事实源 uiam-server contract/wire/auth 等）。
func TestFixtureLoginResp(t *testing.T) {
	var resp LoginResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/auth/LoginResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.AccessToken != "accessToken" || resp.RefreshToken != "refreshToken" || resp.ExpiresIn != 1 {
		t.Errorf("token fields drifted: %+v", resp.AuthTokenResponse)
	}
	if resp.User == nil || resp.User.UserID != "userId" || resp.User.TenantCode != "tenantCode" {
		t.Errorf("user drifted: %+v", resp.User)
	}
	if !resp.RequiresMfa || resp.MfaToken != "mfaToken" {
		t.Errorf("mfa pending drifted: %+v", resp)
	}
	if !resp.RequiresTenantSelection || resp.SelectionToken != "selectionToken" || len(resp.AvailableTenants) != 1 {
		t.Errorf("tenant pending drifted: %+v", resp)
	}
	if !resp.RequiresSpaceSelection || len(resp.AvailableSpaces) != 1 {
		t.Errorf("space pending drifted: %+v", resp)
	}
}

func TestFixtureAuthTokenResp(t *testing.T) {
	var resp AuthTokenResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/auth/AuthTokenResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.AccessToken != "accessToken" || resp.IDToken != "idToken" || resp.Scope != "scope" {
		t.Errorf("auth token drifted: %+v", resp)
	}
}

func TestFixtureCurrentUserResp(t *testing.T) {
	var resp CurrentUserResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/auth/CurrentUserResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.ID != "id" || resp.DisplayName != "displayName" || !resp.IsPlatformAdmin || resp.RoleLevel != 1 {
		t.Errorf("current user drifted: %+v", resp)
	}
}

func TestFixtureAvailableTenantsResp(t *testing.T) {
	var resp AvailableTenantsResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/auth/AvailableTenantsResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Identifier != "identifier" || resp.Count != 1 || len(resp.Tenants) != 1 || resp.Tenants[0].Code != "code" {
		t.Errorf("available tenants drifted: %+v", resp)
	}
}

func TestFixtureLoginOptionsResp(t *testing.T) {
	var resp LoginOptionsResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/auth/LoginOptionsResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.AppName != "appName" || !resp.PasskeyEnabled || !resp.QrEnabled || !resp.SelfSignupEnabled {
		t.Errorf("login options drifted: %+v", resp)
	}
	if len(resp.Connectors) != 1 || resp.Connectors[0].Type != "type" {
		t.Errorf("connectors drifted: %+v", resp.Connectors)
	}
}

func TestFixtureRegisterResp(t *testing.T) {
	var resp RegisterResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/register/RegisterResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.UserID != "userId" || resp.Username != "username" || resp.Message != "message" {
		t.Errorf("register drifted: %+v", resp)
	}
}

func TestFixturePasswordResetResp(t *testing.T) {
	var resp PasswordResetResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/password/PasswordResetResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !resp.Success || resp.Message != "message" {
		t.Errorf("password reset drifted: %+v", resp)
	}
}
