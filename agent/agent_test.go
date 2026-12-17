package agent_test

import (
	. "github.com/uiam-net/uiam-sdk-go/agent"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	admin "github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAgentWireFixturesStrictDecode(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		target func() any
	}{
		{"AdminUserResp", "../testdata/wire/admin/UserResp.json", func() any { return new(admin.AdminUserListItemResponse) }},
		{"AgentResp", "../testdata/wire/agent/AgentResp.json", func() any { return new(AgentResponse) }},
		{"AgentInstantiateResp", "../testdata/wire/agent/AgentInstantiateResp.json", func() any { return new(AgentInstantiateResponse) }},
		{"AgentCredentialResp", "../testdata/wire/agent/AgentCredentialResp.json", func() any { return new(AgentCredentialResponse) }},
		{"AgentTemplateResp", "../testdata/wire/agent/AgentTemplateResp.json", func() any { return new(AgentTemplateResponse) }},
		{"AgentToolResp", "../testdata/wire/agent/AgentToolResp.json", func() any { return new(AgentToolResponse) }},
		{"AgentRiskInterventionResp", "../testdata/wire/agent/AgentRiskInterventionResp.json", func() any { return new(AgentRiskInterventionResponse) }},
		{"AgentLeastPrivilegeResp", "../testdata/wire/agent/AgentLeastPrivilegeResp.json", func() any { return new(AgentLeastPrivilegeResponse) }},
		{"OutboundProviderResp", "../testdata/wire/agent/OutboundProviderResp.json", func() any { return new(OutboundProviderResponse) }},
		{"OutboundGrantResp", "../testdata/wire/agent/OutboundGrantResp.json", func() any { return new(OutboundGrantResponse) }},
		{"OutboundOAuthStartResp", "../testdata/wire/agent/OutboundOAuthStartResp.json", func() any { return new(OutboundOAuthStartResponse) }},
		{"OutboundToolAuthzResp", "../testdata/wire/agent/OutboundToolAuthzResp.json", func() any { return new(OutboundToolAuthzResponse) }},
		{"OutboundAuthorizeResp", "../testdata/wire/agent/OutboundAuthorizeResp.json", func() any { return new(OutboundAuthorizeResponse) }},
		{"RagSearchFilterResp", "../testdata/wire/agent/RagSearchFilterResp.json", func() any { return new(RagSearchFilterResponse) }},
		{"RagFilterDocumentsResp", "../testdata/wire/agent/RagFilterDocumentsResp.json", func() any { return new(RagFilterDocumentsResponse) }},
		{"AgentActionApprovalResp", "../testdata/wire/agent/AgentActionApprovalResp.json", func() any { return new(AgentActionApprovalResponse) }},
		{"AgentActionApprovalApproveResp", "../testdata/wire/agent/AgentActionApprovalApproveResp.json", func() any { return new(AgentActionApprovalApproveResponse) }},
		{"WorkloadTokenExchangeResp", "../testdata/wire/agent/WorkloadTokenExchangeResp.json", func() any { return new(WorkloadTokenExchangeResponse) }},
		{"EphemeralSubTokenResp", "../testdata/wire/agent/EphemeralSubTokenResp.json", func() any { return new(EphemeralSubTokenResponse) }},
		{"EphemeralSubTokenIntrospectResp", "../testdata/wire/agent/EphemeralSubTokenIntrospectResp.json", func() any { return new(EphemeralSubTokenIntrospectResponse) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wiretest.UnmarshalStrict(t, tc.path, tc.target())
		})
	}
}

func TestAgentClientHTTPFlows(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/decisions":
			if r.Header.Get("X-Execution-Mandate") != "m-1" || r.Header.Get("DPoP") != "dpop-proof" || r.Header.Get("x-envoy-original-path") != "/mcp" {
				t.Errorf("missing expected security headers: mandate=%q dpop=%q orig=%q", r.Header.Get("X-Execution-Mandate"), r.Header.Get("DPoP"), r.Header.Get("x-envoy-original-path"))
			}
			_, _ = w.Write([]byte(`{"allowed":true,"decision_id":"dec-1","remediation":"ALLOW"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/authz/agent-invocation-decisions":
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), `"run_uuid":"job"`) {
				t.Errorf("missing run: %s", body)
			}
			_, _ = w.Write([]byte(`{"decision_id":"d","agent_uuid":"ag","execution_mode":"autonomous","decision":"deny","policy_revision":3,"lifecycle_revision":2,"reason_code":"invoke_not_granted"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/authz/decisions":
			_, _ = w.Write([]byte(`{"decision_id":"pdp-1","allowed":false,"decision":"APPROVAL_REQUIRED","reason_code":"BOUNDARY_REQUIRES_APPROVAL","effective_autonomy_level":"L1_SUPERVISED","remediation":{"type":"APPROVAL_REQUIRED","approval_id":"appr-1"},"evaluated_layers":["AGENT_LIFECYCLE","HITL"]}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v1/broker/agents/ext-bot-1":
			_, _ = w.Write([]byte(`{"agent_uuid":"ag-1","external_agent_id":"ext-bot-1","hosting_mode":"PLATFORM_HOSTED","lifecycle_status":"ACTIVE","autonomy_level":"L2_BOUNDED","allow_delegation":true,"created":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/broker/mandates/exchange":
			_, _ = w.Write([]byte(`{"approval_id":"appr-1","mandate_token":"mnd_1","mandate_expires_at":"2026-12-05T01:00:00Z","tool_name":"crm.refund","action_args_hash":"hash-1"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/authz/rag/search-filter":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/RagSearchFilterResp.json"))
		case r.Method == http.MethodPost && r.URL.Path == "/oauth2/workload-token":
			if r.Header.Get("Authorization") != "" {
				t.Errorf("workload-token should not send Authorization header")
			}
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/WorkloadTokenExchangeResp.json"))
		case r.Method == http.MethodGet && r.URL.Path == "/.well-known/agent-card.json":
			if r.URL.Query().Get("tenant_code") != "acme" || r.URL.Query().Get("agent_code") != "bot-1" {
				t.Errorf("unexpected query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"name":"Bot 1","protocolVersion":"0.2"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/admv1/agents/ag-1/suspend":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/AgentResp.json"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	rc := rest.New(rest.Config{BaseURL: srv.URL})
	rc.Tokens().Set("bearer-tok", "")
	ns := NewAgentClient(rc)
	ctx := context.Background()

	dec, err := ns.Decisions.Decide(ctx, &UnifiedDecisionRequest{
		ToolName:     "crm.refund",
		MandateToken: "m-1",
		DPoPProof:    "dpop-proof",
	})
	if err != nil || !dec.Allowed || dec.DecisionID != "dec-1" {
		t.Fatalf("Decide failed: resp=%+v err=%v", dec, err)
	}

	rag, err := ns.Rag.SearchFilter(ctx, &RagSearchFilterRequest{Action: "read"})
	if err != nil || !rag.Allowed || len(rag.AllowedOrgIDs) != 1 {
		t.Fatalf("RagSearchFilter failed: resp=%+v err=%v", rag, err)
	}

	wl, err := ns.Workload.Exchange(ctx, &WorkloadTokenExchangeRequest{
		SubjectToken: "k8s-jwt",
		AgentCode:    "bot-1",
		TenantCode:   "acme",
	})
	if err != nil || wl.AccessToken != "accessToken" {
		t.Fatalf("ExchangeWorkloadToken failed: resp=%+v err=%v", wl, err)
	}

	card, err := ns.Registry.Card(ctx, "acme", "bot-1")
	if err != nil || card["name"] != "Bot 1" {
		t.Fatalf("GetAgentCard failed: card=%+v err=%v", card, err)
	}

	ag, err := ns.Registry.Suspend(ctx, "ag-1", "anomaly")
	if err != nil || ag.AgentCode != "agentCode" {
		t.Fatalf("SuspendAgent failed: resp=%+v err=%v", ag, err)
	}

	inv, err := ns.Decisions.Invocation(ctx, &AgentInvocationDecisionRequest{AgentUUID: "ag", RequestUUID: "r", ExecutionMode: "autonomous", EntryChannel: "schedule", TraceID: "t", RunUUID: "job"})
	if err != nil || inv.ReasonCode != "invoke_not_granted" || inv.ExecutionUUID != "" {
		t.Fatalf("invocation: %+v, %v", inv, err)
	}

	pdp, err := ns.Decisions.Programmatic(ctx, &ProgrammaticDecisionRequest{
		AgentUUID:             "ag-1",
		SubjectMembershipUUID: "mem-1",
		Tool:                  ProgrammaticToolDescriptor{Name: "crm.refund", Category: "connector", RiskLevel: "write"},
		Context:               &ProgrammaticDecisionContext{EntryChannel: "mcp_external", InteractionMode: "interactive"},
	})
	if err != nil || pdp.Decision != "APPROVAL_REQUIRED" || pdp.Remediation == nil || pdp.Remediation.ApprovalID != "appr-1" {
		t.Fatalf("DecideProgrammatic failed: resp=%+v err=%v", pdp, err)
	}

	hosted, err := ns.Broker.Upsert(ctx, "ext-bot-1", &BrokerAgentUpsertRequest{
		DisplayName:   "Bot 1",
		AutonomyLevel: "L2_BOUNDED",
	})
	if err != nil || hosted.AgentUUID != "ag-1" || !hosted.Created {
		t.Fatalf("UpsertHostedAgent failed: resp=%+v err=%v", hosted, err)
	}

	mnd, err := ns.Broker.ExchangeMandate(ctx, "mxc_1")
	if err != nil || mnd.MandateToken != "mnd_1" {
		t.Fatalf("ExchangeMandateCode failed: resp=%+v err=%v", mnd, err)
	}
}

func TestToolProviderHTTPFlows(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admv1/tool-providers":
			if r.URL.Query().Get("q") != "crm" || r.URL.Query().Get("provider_type") != "native_dual_mode" || r.URL.Query().Has("providerType") {
				t.Errorf("unexpected list query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"data":[{"uuid":"tp-1","code":"crm-erp","display_name":"CRM ERP","provider_type":"native_dual_mode","resource_indicator":"https://crm.example.com","status":1,"tool_count":3}],"pagination":{"total":1,"size":20,"page":1,"pages":1}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/admv1/tool-providers/tp-1":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/ToolProviderResp.json"))
		case r.Method == http.MethodPost && r.URL.Path == "/admv1/tool-providers":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/ToolProviderResp.json"))
		case r.Method == http.MethodPut && r.URL.Path == "/admv1/tool-providers/tp-1":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/ToolProviderResp.json"))
		case r.Method == http.MethodDelete && r.URL.Path == "/admv1/tool-providers/tp-1":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/admv1/tool-providers/tp-1/rotate-secret":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/ToolProviderRotateSecretResp.json"))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/tool-providers/discover":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/ToolProviderDiscoverResp.json"))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/tool-providers/org-members/resolve":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/OrgMembersResolveResp.json"))
		case r.Method == http.MethodPut && r.URL.Path == "/v1/tool-providers/crm-erp/manifest":
			bodyBytes, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read manifest body: %v", err)
			}
			bodyStr := string(bodyBytes)
			for _, want := range []string{
				`"input_schema"`,
				`"default_obligations"`,
				`"additionalProperties":false`,
				`"customerId"`,
				`"maxRows":100`,
				`"redactFields":["bankAccount"]`,
			} {
				if !strings.Contains(bodyStr, want) {
					t.Errorf("manifest request body missing %s: %s", want, bodyStr)
				}
			}
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/ToolProviderManifestSyncResp.json"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	rc := rest.New(rest.Config{BaseURL: srv.URL})
	rc.Tokens().Set("bearer-tok", "")
	ns := NewAgentClient(rc)
	ctx := context.Background()

	page, err := ns.ToolProviders.List(ctx, ToolProviderListQuery{Q: "crm", ProviderType: "native_dual_mode", Page: 1, Size: 20})
	if err != nil || len(page.Data) != 1 || page.Data[0].Code != "crm-erp" {
		t.Fatalf("ListToolProviders failed: page=%+v err=%v", page, err)
	}

	got, err := ns.ToolProviders.Get(ctx, "tp-1")
	if err != nil || got.UUID != "uuid" {
		t.Fatalf("GetToolProvider failed: resp=%+v err=%v", got, err)
	}

	created, err := ns.ToolProviders.Create(ctx, &ToolProviderCreateRequest{
		Code:              "crm-erp",
		DisplayName:       "CRM ERP",
		ProviderType:      "native_dual_mode",
		ResourceIndicator: "https://crm.example.com",
	})
	if err != nil || created.PEPCredentials == nil || created.PEPCredentials.ClientID != "clientId" {
		t.Fatalf("CreateToolProvider failed: resp=%+v err=%v", created, err)
	}

	updated, err := ns.ToolProviders.Update(ctx, "tp-1", &ToolProviderUpdateRequest{DisplayName: "CRM ERP v2"})
	if err != nil || updated.UUID != "uuid" {
		t.Fatalf("UpdateToolProvider failed: resp=%+v err=%v", updated, err)
	}

	if err := ns.ToolProviders.Delete(ctx, "tp-1"); err != nil {
		t.Fatalf("DeleteToolProvider failed: err=%v", err)
	}

	rot, err := ns.ToolProviders.RotateSecret(ctx, "tp-1")
	if err != nil || rot.ClientSecret != "clientSecret" {
		t.Fatalf("RotateToolProviderSecret failed: resp=%+v err=%v", rot, err)
	}

	disc, err := ns.ToolProviders.Discover(ctx)
	if err != nil || len(disc.Data) != 1 || disc.Data[0].ToolCount != 1 {
		t.Fatalf("DiscoverToolProviders failed: resp=%+v err=%v", disc, err)
	}

	resolved, err := ns.ToolProviders.ResolveOrgMembers(ctx, &OrgMembersResolveRequest{OrgUUIDs: []string{"org-1"}})
	if err != nil || len(resolved.IdentityUUIDs) != 1 || len(resolved.MembershipUUIDs) != 1 {
		t.Fatalf("ResolveOrgMembers failed: resp=%+v err=%v", resolved, err)
	}

	synced, err := ns.ToolProviders.SyncManifest(ctx, "crm-erp", &ToolProviderManifestRequest{
		SchemaVersion:     "utis/1.0",
		ProviderType:      "native_dual_mode",
		DisplayName:       "CRM ERP",
		ResourceIndicator: "https://crm.example.com",
		Permissions:       []ManifestPermission{{Code: "crm:order:read", Name: "Read Orders"}},
		Tools: []ManifestTool{
			{
				Name:      "crm.order.list",
				RiskLevel: "read",
				InputSchema: map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"properties": map[string]any{
						"customerId": map[string]any{"type": "string"},
					},
				},
				DefaultObligations: map[string]any{
					"maxRows":      100,
					"redactFields": []string{"bankAccount"},
				},
			},
		},
	})
	if err != nil || synced.ManifestHash != "manifestHash" || synced.ToolsCreated != 1 {
		t.Fatalf("SyncToolProviderManifest failed: resp=%+v err=%v", synced, err)
	}
}

func TestAgentReceiptScope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.Method != "PUT" || r.URL.Path != "/v1/broker/agent-event-receipts/evt" ||
			r.Header.Get("Authorization") != "Bearer tok" || r.Header.Get("X-Tenant-Code") != "acme" ||
			r.Header.Get("X-Space-Id") != "space" || !strings.Contains(string(b), `"affected_runs":201`) {
			t.Error("incorrect scoped receipt")
		}
		_, _ = w.Write(wiretest.Load(t, "../testdata/wire/agent/AgentEventReceiptResp.json"))
	}))
	defer srv.Close()
	rc := rest.New(rest.Config{BaseURL: srv.URL, DefaultHeader: map[string]string{"X-Tenant-Code": "acme", "X-Space-Id": "space"}})
	rc.Tokens().Set("tok", "")
	receipt, err := NewAgentClient(rc).Broker.AcknowledgeAgentEvent(context.Background(), "evt", &AgentEventReceiptUpdateRequest{
		AgentUUID: "ag", LifecycleRevision: 4, State: "applied", AffectedRuns: 201, ProcessedAt: "2026-12-17T12:00:00Z",
	})
	if err != nil || receipt.EventUUID != "eventUuid" {
		t.Fatalf("receipt: %+v %v", receipt, err)
	}
}
