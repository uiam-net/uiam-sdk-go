package authentication_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	. "github.com/uiam-net/uiam-sdk-go/authentication"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// flow 域 wire 形状。服务端快照 fixtures 已落地（testdata/wire/authn-flow/，
// 源 uiam-server/.../contract/wire/authn-flow/），TestFixtureFlowResp 把每个 DTO
// 钉死在 fixture 形状上；下方手写 JSON 仅用于 httptest 回放全流程。
const flowPendingChooserWire = `{
  "flow_token" : "ft-1",
  "state" : "PENDING",
  "flow" : {
    "slug" : "portal-login",
    "name" : "portalLogin",
    "designation" : "AUTHENTICATION"
  },
  "current_stage" : {
    "binding_uuid" : "b-1",
    "stage_type" : "METHOD_CHOOSER",
    "title" : "title",
    "payload" : {
      "show_tenant_code" : true,
      "method_options" : [ {
        "type" : "password",
        "label" : "label",
        "connector_type" : null
      }, {
        "type" : "social",
        "label" : "social",
        "connector_type" : "github"
      } ],
      "factor_types" : [ ],
      "mask_dest" : null,
      "tenants" : [ {
        "uuid" : "uuid",
        "code" : "acme",
        "name" : "name"
      } ],
      "launch" : {
        "mode" : "redirect",
        "auth_url" : "authUrl",
        "sdk_url" : null,
        "state" : "state",
        "params" : {
          "client_id" : "spa"
        }
      }
    }
  },
  "passed_evidence" : [ ],
  "tenant" : null,
  "denial_reason" : null,
  "result" : null
}`

const flowPendingMfaWire = `{
  "flow_token" : "ft-1",
  "state" : "PENDING",
  "flow" : {
    "slug" : "portal-login",
    "name" : "portalLogin",
    "designation" : "AUTHENTICATION"
  },
  "current_stage" : {
    "binding_uuid" : "b-2",
    "stage_type" : "MFA_VERIFY",
    "title" : "title",
    "payload" : {
      "show_tenant_code" : false,
      "method_options" : [ ],
      "factor_types" : [ "TOTP", "SMS" ],
      "mask_dest" : "maskDest",
      "tenants" : [ ],
      "launch" : null
    }
  },
  "passed_evidence" : [ "identifier" ],
  "tenant" : {
    "uuid" : "uuid",
    "code" : "acme",
    "name" : "name"
  },
  "denial_reason" : null,
  "result" : null
}`

const flowCompletedWire = `{
  "flow_token" : "ft-1",
  "state" : "COMPLETED",
  "flow" : {
    "slug" : "portal-login",
    "name" : "portalLogin",
    "designation" : "AUTHENTICATION"
  },
  "current_stage" : null,
  "passed_evidence" : [ "identifier", "mfa" ],
  "tenant" : {
    "uuid" : "uuid",
    "code" : "acme",
    "name" : "name"
  },
  "denial_reason" : null,
  "result" : {
    "access_token" : "accessToken",
    "refresh_token" : "refreshToken",
    "token_type" : "Bearer",
    "expires_in" : 900,
    "user" : {
      "user_id" : "userId",
      "username" : "username",
      "nickname" : "nickname",
      "email" : "email",
      "phone" : "phone",
      "avatar" : "avatar",
      "tenant_id" : "tenantId",
      "tenant_code" : "tenantCode",
      "tenant_name" : "tenantName",
      "space_id" : "spaceId"
    }
  }
}`

const flowDeniedWire = `{
  "flow_token" : "ft-1",
  "state" : "DENIED",
  "flow" : {
    "slug" : "portal-login",
    "name" : "portalLogin",
    "designation" : "AUTHENTICATION"
  },
  "current_stage" : null,
  "passed_evidence" : [ "identifier" ],
  "tenant" : null,
  "denial_reason" : "denialReason",
  "result" : null
}`

// newFlowStub 回放上述 wire 形状；请求体以 wire 键为断言对象，
// 键漂移（camelCase 等）直接 400，令 SDK 返回 APIError 使用例红。
func newFlowStub(t *testing.T) (*httptest.Server, *uiam.Client) {
	t.Helper()
	decodeBody := func(r *http.Request) map[string]any {
		var m map[string]any
		_ = json.NewDecoder(r.Body).Decode(&m)
		return m
	}
	fail := func(w http.ResponseWriter, why string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"type": "/errors/bad_request", "title": "bad_request", "status": 400, "detail": why, "code": "bad_request", "timestamp": "2026-10-31T00:00:00Z", "debug": ""})
	}
	serve := func(w http.ResponseWriter, wire string) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(wire))
	}
	has := func(m map[string]any, key string) bool { _, ok := m[key]; return ok }

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/authn/flow-instances", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			fail(w, "create must be POST")
			return
		}
		m := decodeBody(r)
		if len(m) > 0 && (!has(m, "client_id") || !has(m, "tenant_code")) {
			fail(w, "create body keys drifted")
			return
		}
		serve(w, flowPendingChooserWire)
	})
	mux.HandleFunc("/v1/authn/flow-instances/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/authn/flow-instances/"), "/")
		if len(parts) == 1 && r.Method == http.MethodGet { // load
			if parts[0] != "ft-1" {
				fail(w, "load path token drifted: "+parts[0])
				return
			}
			serve(w, flowCompletedWire)
			return
		}
		if len(parts) == 3 && parts[1] == "stages" && r.Method == http.MethodPost { // executeStage
			if parts[0] != "ft-1" || parts[2] != "b-1" && parts[2] != "b-2" {
				fail(w, "execute path drifted: "+r.URL.Path)
				return
			}
			m := decodeBody(r)
			switch parts[2] {
			case "b-1": // METHOD_CHOOSER 提交
				if !has(m, "method") || !has(m, "tenant_code") {
					fail(w, "chooser submit keys drifted")
					return
				}
				serve(w, flowPendingMfaWire)
			case "b-2": // MFA 提交
				if !has(m, "code") || !has(m, "factor_type") {
					fail(w, "mfa submit keys drifted")
					return
				}
				serve(w, flowCompletedWire)
			}
			return
		}
		fail(w, "unexpected path "+r.URL.Path)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return srv, c
}

// TestFlowWireShapePinning 把 DTO 逐字段钉在上面的 wire 形状上
// （fixture 缺位期间的形状守卫；键漂移 → 字段零值 → 断言红）。
func TestFlowWireShapePinning(t *testing.T) {
	var chooser FlowInstanceResponse
	if err := json.Unmarshal([]byte(flowPendingChooserWire), &chooser); err != nil {
		t.Fatalf("unmarshal chooser: %v", err)
	}
	if chooser.FlowToken != "ft-1" || chooser.State != "PENDING" {
		t.Fatalf("instance head drifted: %+v", chooser)
	}
	if chooser.Flow.Slug != "portal-login" || chooser.Flow.Name != "portalLogin" || chooser.Flow.Designation != "AUTHENTICATION" {
		t.Errorf("flow ref drifted: %+v", chooser.Flow)
	}
	s := chooser.CurrentStage
	if s == nil || s.BindingUUID != "b-1" || s.StageType != "METHOD_CHOOSER" || s.Title != "title" {
		t.Fatalf("chooser stage drifted: %+v", s)
	}
	if !s.Payload.ShowTenantCode || s.Payload.MaskDest != "" || s.Payload.Launch == nil {
		t.Errorf("chooser payload drifted: %+v", s.Payload)
	}
	if len(s.Payload.MethodOptions) != 2 || s.Payload.MethodOptions[0].Type != "password" ||
		s.Payload.MethodOptions[0].ConnectorType != "" || s.Payload.MethodOptions[1].ConnectorType != "github" {
		t.Errorf("method options drifted: %+v", s.Payload.MethodOptions)
	}
	if len(s.Payload.Tenants) != 1 || s.Payload.Tenants[0].UUID != "uuid" || s.Payload.Tenants[0].Code != "acme" {
		t.Errorf("tenants drifted: %+v", s.Payload.Tenants)
	}
	if s.Payload.Launch.Mode != "redirect" || s.Payload.Launch.AuthURL != "authUrl" ||
		s.Payload.Launch.SDKURL != "" || s.Payload.Launch.State != "state" || s.Payload.Launch.Params["client_id"] != "spa" {
		t.Errorf("launch drifted: %+v", s.Payload.Launch)
	}
	if chooser.Tenant != nil || chooser.DenialReason != "" || chooser.Result != nil || len(chooser.PassedEvidence) != 0 {
		t.Errorf("nullable heads drifted: %+v", chooser)
	}

	var mfa FlowInstanceResponse
	if err := json.Unmarshal([]byte(flowPendingMfaWire), &mfa); err != nil {
		t.Fatalf("unmarshal mfa: %v", err)
	}
	if mfa.CurrentStage == nil || mfa.CurrentStage.StageType != "MFA_VERIFY" ||
		mfa.CurrentStage.BindingUUID != "b-2" {
		t.Fatalf("mfa stage drifted: %+v", mfa.CurrentStage)
	}
	p := mfa.CurrentStage.Payload
	if p.ShowTenantCode || len(p.FactorTypes) != 2 || p.FactorTypes[0] != "TOTP" || p.FactorTypes[1] != "SMS" || p.MaskDest != "maskDest" {
		t.Errorf("mfa payload drifted: %+v", p)
	}
	if mfa.Tenant == nil || mfa.Tenant.Code != "acme" || len(mfa.PassedEvidence) != 1 || mfa.PassedEvidence[0] != "identifier" {
		t.Errorf("mfa tenant/evidence drifted: %+v", mfa)
	}

	var done FlowInstanceResponse
	if err := json.Unmarshal([]byte(flowCompletedWire), &done); err != nil {
		t.Fatalf("unmarshal completed: %v", err)
	}
	if done.State != "COMPLETED" || done.CurrentStage != nil {
		t.Fatalf("completed head drifted: %+v", done)
	}
	r := done.Result
	if r == nil || r.AccessToken != "accessToken" || r.RefreshToken != "refreshToken" ||
		r.TokenType != "Bearer" || r.ExpiresIn != 900 {
		t.Fatalf("flow token result drifted: %+v", r)
	}
	if r.User == nil || r.User.UserID != "userId" || r.User.TenantCode != "tenantCode" || r.User.SpaceID != "spaceId" {
		t.Errorf("result user drifted: %+v", r.User)
	}

	var denied FlowInstanceResponse
	if err := json.Unmarshal([]byte(flowDeniedWire), &denied); err != nil {
		t.Fatalf("unmarshal denied: %v", err)
	}
	if denied.State != "DENIED" || denied.DenialReason != "denialReason" || denied.Result != nil {
		t.Fatalf("denied drifted: %+v", denied)
	}
}

// TestFlowInstanceLifecycle 全流程：start → chooser 提交 → mfa 提交（COMPLETED，
// token 一次性在 result）→ load 恢复；并验证本命名空间不隐式写 TokenStorage。
func TestFlowInstanceLifecycle(t *testing.T) {
	_, c := newFlowStub(t)
	ctx := context.Background()
	n := NewAuthenticationClient(c.Client).Flow

	first, err := n.Start(ctx, &FlowInstanceCreateRequest{ClientID: "spa", TenantCode: "acme"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if first.State != "PENDING" || first.CurrentStage == nil || first.CurrentStage.BindingUUID != "b-1" {
		t.Fatalf("first step: %+v", first)
	}

	second, err := n.ExecuteStage(ctx, first.FlowToken, first.CurrentStage.BindingUUID,
		&StageExecuteRequest{Method: "password", TenantCode: "acme"})
	if err != nil {
		t.Fatalf("execute chooser: %v", err)
	}
	if second.CurrentStage == nil || second.CurrentStage.StageType != "MFA_VERIFY" || second.CurrentStage.Payload.MaskDest != "maskDest" {
		t.Fatalf("second step: %+v", second)
	}

	done, err := n.ExecuteStage(ctx, second.FlowToken, second.CurrentStage.BindingUUID,
		&StageExecuteRequest{Code: "123456", FactorType: "TOTP"})
	if err != nil {
		t.Fatalf("execute mfa: %v", err)
	}
	if done.State != "COMPLETED" || done.Result == nil || done.Result.AccessToken != "accessToken" {
		t.Fatalf("completed: %+v", done)
	}
	// 令牌一次性下发，SDK 不隐式落存储（与 Kotlin/TS 镜像一致）。
	if access, _ := c.Tokens().Get(); access != "" {
		t.Fatalf("flow namespace must not store tokens implicitly, got %q", access)
	}

	resumed, err := n.Load(ctx, done.FlowToken)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if resumed.State != "COMPLETED" || resumed.Result == nil || resumed.Result.User == nil {
		t.Fatalf("resumed: %+v", resumed)
	}
}

// TestFixtureFlowResp 把 flow 执行面 DTO 钉死在服务端 wire 快照上
// （testdata/wire/authn-flow/，契约一漂移本测试即红）。
func TestFixtureFlowResp(t *testing.T) {
	cases := []struct {
		file string
		v    any
	}{
		{"FlowInstanceResp.json", &FlowInstanceResponse{}},
		{"FlowRefResp.json", &FlowRefResponse{}},
		{"FlowResp.json", &map[string]any{}},
		{"FlowTenantRef.json", &FlowTenantRefResponse{}},
		{"FlowTokenResultResp.json", &FlowTokenResultResponse{}},
		{"MethodOptionResp.json", &MethodOptionResponse{}},
		{"PolicyResp.json", &map[string]any{}},
		{"StageDescriptor.json", &StageDescriptorResponse{}},
		{"StageLaunchResp.json", &StageLaunchResponse{}},
		{"StagePayload.json", &StagePayloadResponse{}},
		{"StageResp.json", &map[string]any{}},
	}
	for _, c := range cases {
		raw := wiretest.Load(t, "../testdata/wire/authn-flow/"+c.file)
		if err := json.Unmarshal(raw, c.v); err != nil {
			t.Errorf("%s: unmarshal: %v", c.file, err)
		}
	}
	payload := cases[9].v.(*StagePayloadResponse)
	if payload.SpaceID != "spaceId" || !payload.SelfSignupEnabled || !payload.TenantLocked {
		t.Errorf("StagePayload new fields drifted: %+v", payload)
	}
}

// TestFixtureAuthTokenRespFlow 登录令牌响应的 flow 续接键（服务端 2026-09-19 起挂载）。
func TestFixtureAuthTokenRespFlow(t *testing.T) {
	var resp AuthTokenResponse
	if err := json.Unmarshal(wiretest.Load(t, "../testdata/wire/auth/AuthTokenResp.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Flow == nil || resp.Flow.State != "PENDING" || resp.Flow.Flow.Designation != "AUTHENTICATION" {
		t.Errorf("auth token flow continuation drifted: %+v", resp.Flow)
	}
}
