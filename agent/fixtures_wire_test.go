package agent_test

import (
	"bytes"
	"encoding/json"
	. "github.com/uiam-net/uiam-sdk-go/agent"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"testing"
)

// Agent 域 DTO 的 wire fixtures 钉形（事实源 uiam-server contract/wire/agent）。
func TestFixtureProgrammaticDecisionReq(t *testing.T) {
	const path = "../testdata/wire/agent/ProgrammaticDecisionReq.json"
	var req ProgrammaticDecisionRequest
	wiretest.UnmarshalStrict(t, path, &req)
	wiretest.AssertRoundTripKeys(t, path, req)
	if req.Context == nil || req.Context.EntryChannel != "entryChannel" ||
		req.Context.CallerJTI != "callerJti" ||
		req.Context.CallerActChain != "callerActChain" ||
		req.Context.CallerApiKeyUUID != "callerApiKeyUuid" {
		t.Errorf("programmatic decision context drifted: %+v", req.Context)
	}
}

func TestFixtureOutboundAuthorizeReq(t *testing.T) {
	const path = "../testdata/wire/agent/OutboundAuthorizeReq.json"
	var req OutboundAuthorizeRequest
	wiretest.UnmarshalStrict(t, path, &req)
	wiretest.AssertRoundTripKeys(t, path, req)
}

func TestFixtureToolProviderResp(t *testing.T) {
	const path = "../testdata/wire/agent/ToolProviderResp.json"
	var resp ToolProviderResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Code != "code" || !resp.RequireDPoP || resp.Status != 1 || resp.ToolCount != 1 {
		t.Errorf("tool provider resp drifted: %+v", resp)
	}
	if resp.PEPCredentials == nil || resp.PEPCredentials.ClientID != "clientId" || resp.PEPCredentials.ClientSecret != "clientSecret" {
		t.Errorf("tool provider pep_credentials drifted: %+v", resp.PEPCredentials)
	}
}

func TestFixtureToolProviderCreateReq(t *testing.T) {
	const path = "../testdata/wire/agent/ToolProviderCreateReq.json"
	var req ToolProviderCreateRequest
	wiretest.UnmarshalStrict(t, path, &req)
	wiretest.AssertRoundTripKeys(t, path, req)
	if req.Code != "code" || req.ResourceIndicator != "resourceIndicator" || !req.RequireDPoP || req.CreatePEPApplication == nil || !*req.CreatePEPApplication {
		t.Errorf("tool provider create req drifted: %+v", req)
	}
}

func TestFixtureToolProviderUpdateReq(t *testing.T) {
	const path = "../testdata/wire/agent/ToolProviderUpdateReq.json"
	var req ToolProviderUpdateRequest
	wiretest.UnmarshalStrict(t, path, &req)
	wiretest.AssertRoundTripKeys(t, path, req)
	if req.DisplayName != "displayName" || req.RequireDPoP == nil || !*req.RequireDPoP || req.Status == nil || *req.Status != 1 {
		t.Errorf("tool provider update req drifted: %+v", req)
	}
}

func TestFixtureToolProviderRotateSecretResp(t *testing.T) {
	const path = "../testdata/wire/agent/ToolProviderRotateSecretResp.json"
	var resp ToolProviderRotateSecretResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.ClientID != "clientId" || resp.ClientSecret != "clientSecret" || resp.SecretExposedAt != "2026-01-01T00:00:00Z" || resp.OldSecretExpiresAt != "2026-01-01T00:00:00Z" {
		t.Errorf("tool provider rotate secret resp drifted: %+v", resp)
	}
}

func TestFixtureToolProviderDiscoverResp(t *testing.T) {
	const path = "../testdata/wire/agent/ToolProviderDiscoverResp.json"
	var resp ToolProviderDiscoverResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if len(resp.Data) != 1 || resp.Data[0].Code != "code" || resp.Data[0].ToolCount != 1 {
		t.Errorf("tool provider discover resp drifted: %+v", resp)
	}
}

func TestFixtureOrgMembersResolveReq(t *testing.T) {
	const path = "../testdata/wire/agent/OrgMembersResolveReq.json"
	var req OrgMembersResolveRequest
	wiretest.UnmarshalStrict(t, path, &req)
	wiretest.AssertRoundTripKeys(t, path, req)
	if len(req.OrgUUIDs) != 1 || req.OrgUUIDs[0] != "orgUuids" {
		t.Errorf("org members resolve req drifted: %+v", req)
	}
}

func TestFixtureOrgMembersResolveResp(t *testing.T) {
	const path = "../testdata/wire/agent/OrgMembersResolveResp.json"
	var resp OrgMembersResolveResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if len(resp.IdentityUUIDs) != 1 || resp.IdentityUUIDs[0] != "identityUuids" ||
		len(resp.MembershipUUIDs) != 1 || resp.MembershipUUIDs[0] != "membershipUuids" {
		t.Errorf("org members resolve resp drifted: %+v", resp)
	}
}

func TestFixtureToolProviderManifestReq(t *testing.T) {
	const path = "../testdata/wire/agent/ToolProviderManifestReq.json"
	var req ToolProviderManifestRequest
	wiretest.UnmarshalStrict(t, path, &req)
	wiretest.AssertRoundTripKeys(t, path, req)
	if req.SchemaVersion != "schemaVersion" || req.SpaceCode != "spaceCode" || len(req.Permissions) != 1 || len(req.Tools) != 1 {
		t.Errorf("tool provider manifest req drifted: %+v", req)
	}
	if req.Tools[0].LocalName != "localName" || req.Tools[0].OutboundProviderCode != "outboundProviderCode" {
		t.Errorf("tool provider manifest tool drifted: %+v", req.Tools[0])
	}
}

func TestFixtureToolProviderManifestSyncResp(t *testing.T) {
	const path = "../testdata/wire/agent/ToolProviderManifestSyncResp.json"
	var resp ToolProviderManifestSyncResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.ProviderUUID != "providerUuid" || resp.ToolsCreated != 1 || resp.ToolsUpdated != 1 ||
		resp.ToolsMarkedStale != 1 || resp.PermissionsSynced != 1 || resp.ManifestHash != "manifestHash" {
		t.Errorf("tool provider manifest sync resp drifted: %+v", resp)
	}
}

func TestFixtureToolProviderToolResp(t *testing.T) {
	const path = "../testdata/wire/agent/ToolProviderToolResp.json"
	var resp ToolProviderToolResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Name != "name" || resp.LocalName != "localName" ||
		resp.RiskLevel != "riskLevel" || resp.SyncStatus != "syncStatus" || resp.Status != 1 {
		t.Errorf("tool provider tool resp drifted: %+v", resp)
	}
}

func TestManagedEmptyActionArgsRemainAnObject(t *testing.T) {
	ctx := &ProgrammaticDecisionContext{ExecutionUUID: "execution"}
	for _, req := range []any{
		ProgrammaticDecisionRequest{Context: ctx, ActionArgs: map[string]any{}},
		OutboundAuthorizeRequest{Context: ctx, ActionArgs: map[string]any{}},
	} {
		data, err := json.Marshal(req)
		if err != nil || !bytes.Contains(data, []byte(`"action_args":{}`)) {
			t.Fatalf("empty args lost: %s %v", data, err)
		}
	}
	for _, req := range []any{ProgrammaticDecisionRequest{}, OutboundAuthorizeRequest{}} {
		data, err := json.Marshal(req)
		if err != nil || bytes.Contains(data, []byte(`"action_args"`)) {
			t.Fatalf("legacy shape changed: %s %v", data, err)
		}
	}
}

func TestFixtureAgentInvocationDecisionReq(t *testing.T) {
	const path = "../testdata/wire/agent/AgentInvocationDecisionReq.json"
	var dto AgentInvocationDecisionRequest
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureAgentInvocationDecisionResp(t *testing.T) {
	const path = "../testdata/wire/agent/AgentInvocationDecisionResp.json"
	var dto AgentInvocationDecisionResponse
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureAgentInvocationOptionsResp(t *testing.T) {
	const path = "../testdata/wire/agent/AgentInvocationOptionsResp.json"
	var dto AgentInvocationOptionsResponse
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureAgentInvocationPolicyResp(t *testing.T) {
	const path = "../testdata/wire/agent/AgentInvocationPolicyResp.json"
	var dto AgentInvocationPolicyResponse
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureAgentInvocationPolicyUpdateReq(t *testing.T) {
	const path = "../testdata/wire/agent/AgentInvocationPolicyUpdateReq.json"
	var dto AgentInvocationPolicyUpdateRequest
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureBrokerAgentResp(t *testing.T) {
	const path = "../testdata/wire/agent/BrokerAgentResp.json"
	var dto BrokerAgentResponse
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureAgentApprovalNotification(t *testing.T) {
	const path = "../testdata/wire/agent/AgentApprovalNotification.json"
	var dto AgentApprovalNotification
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureAgentLifecycleNotification(t *testing.T) {
	const path = "../testdata/wire/agent/AgentLifecycleNotification.json"
	var dto AgentLifecycleNotification
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureAgentEventReceiptUpdateReq(t *testing.T) {
	const path = "../testdata/wire/agent/AgentEventReceiptUpdateReq.json"
	var dto AgentEventReceiptUpdateRequest
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureAgentEventReceiptResp(t *testing.T) {
	const path = "../testdata/wire/agent/AgentEventReceiptResp.json"
	var dto AgentEventReceiptResponse
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureBrokerMandateExchangeReq(t *testing.T) {
	const path = "../testdata/wire/agent/BrokerMandateExchangeReq.json"
	var dto BrokerMandateExchangeRequest
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}

func TestFixtureBrokerMandateExchangeResp(t *testing.T) {
	const path = "../testdata/wire/agent/BrokerMandateExchangeResp.json"
	var dto BrokerMandateExchangeResponse
	wiretest.UnmarshalStrict(t, path, &dto)
	wiretest.AssertRoundTripKeys(t, path, dto)
}
