package management_test

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	. "github.com/uiam-net/uiam-sdk-go/management"
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// legacy ERP sidecar bridge wire fixtures 严格解码（DisallowUnknownFields）：
// sidecar 运行面与管理面桥接契约共 15 个 fixture 逐键钉死，形状漂移即红。
// fixtures 唯一事实源在 uiam-server 的 contract/wire/admin/（README「契约同步」）。
func TestBridgeWireFixturesStrictDecode(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		target func() any
	}{
		{"SovereigntyTransitionReq", "../testdata/wire/admin/SovereigntyTransitionReq.json", func() any { return new(SovereigntyTransitionRequest) }},
		{"BridgeClaimReq", "../testdata/wire/admin/BridgeClaimReq.json", func() any { return new(BridgeClaimRequest) }},
		{"BridgeClaimResp", "../testdata/wire/admin/BridgeClaimResp.json", func() any { return new(BridgeClaimResponse) }},
		{"BridgeSyncTaskResp", "../testdata/wire/admin/BridgeSyncTaskResp.json", func() any { return new(BridgeSyncTaskResponse) }},
		{"BridgeManifestResp", "../testdata/wire/admin/BridgeManifestResp.json", func() any { return new(BridgeManifestResponse) }},
		{"BridgeSyncBatchReq", "../testdata/wire/admin/BridgeSyncBatchReq.json", func() any { return new(BridgeSyncBatchRequest) }},
		{"BridgeSyncBatchResp", "../testdata/wire/admin/BridgeSyncBatchResp.json", func() any { return new(BridgeSyncBatchResponse) }},
		{"BridgeSubjectResolveReq", "../testdata/wire/admin/BridgeSubjectResolveReq.json", func() any { return new(BridgeSubjectResolveRequest) }},
		{"BridgeSubjectResolveResp", "../testdata/wire/admin/BridgeSubjectResolveResp.json", func() any { return new(BridgeSubjectResolveResponse) }},
		{"BridgeWritebackAckReq", "../testdata/wire/admin/BridgeWritebackAckReq.json", func() any { return new(BridgeWritebackAckRequest) }},
		{"BridgeWritebackAckResp", "../testdata/wire/admin/BridgeWritebackAckResp.json", func() any { return new(BridgeWritebackAckResponse) }},
		{"BridgeSyncTaskCreateReq", "../testdata/wire/admin/BridgeSyncTaskCreateReq.json", func() any { return new(BridgeSyncTaskCreateRequest) }},
		{"BridgeSyncTaskCompleteReq", "../testdata/wire/admin/BridgeSyncTaskCompleteReq.json", func() any { return new(BridgeSyncTaskCompleteRequest) }},
		{"BridgeProxyInvokeReq", "../testdata/wire/admin/BridgeProxyInvokeReq.json", func() any { return new(BridgeProxyInvokeRequest) }},
		{"BridgeProxyInvokeResp", "../testdata/wire/admin/BridgeProxyInvokeResp.json", func() any { return new(BridgeProxyInvokeResponse) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wiretest.UnmarshalStrict(t, tc.path, tc.target())
		})
	}
}

// BridgeNamespace HTTP 流：六方法 method/path/鉴权逐项钉死；sync-batches
// 额外断言 path-escaped uuid（RequestURI 保留线上原样转义）与 bearer 头。
func TestBridgeNamespaceHTTPFlows(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer bearer-tok" {
			t.Errorf("missing bearer header: %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.RequestURI == "/v1/bridge/sources/a%20b%2Fc/manifest":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/admin/BridgeManifestResp.json"))
		case r.Method == http.MethodPost && r.RequestURI == "/v1/bridge/sources/a%20b%2Fc/sync-batches":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/admin/BridgeSyncBatchResp.json"))
		case r.Method == http.MethodPost && r.RequestURI == "/v1/bridge/sources/a%20b%2Fc/resolve-subject":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/admin/BridgeSubjectResolveResp.json"))
		case r.Method == http.MethodPost && r.RequestURI == "/v1/bridge/sources/a%20b%2Fc/writeback-events/ev%2F1/ack":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/admin/BridgeWritebackAckResp.json"))
		case r.Method == http.MethodPost && r.RequestURI == "/v1/bridge/sources/a%20b%2Fc/sync-tasks":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/admin/BridgeSyncTaskResp.json"))
		case r.Method == http.MethodPost && r.RequestURI == "/v1/bridge/sources/a%20b%2Fc/sync-tasks/ta%20sk%2F1/complete":
			_, _ = w.Write(wiretest.Load(t, "../testdata/wire/admin/BridgeSyncTaskResp.json"))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.RequestURI)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	rc := rest.New(rest.Config{BaseURL: srv.URL})
	rc.Tokens().Set("bearer-tok", "")
	ns := NewManagementClient(rc).Bridge
	ctx := context.Background()

	manifest, err := ns.GetManifest(ctx, "a b/c")
	if err != nil || manifest.SourceUUID != "sourceUuid" || manifest.SovereigntyMode != "erp_master" {
		t.Fatalf("GetManifest failed: resp=%+v err=%v", manifest, err)
	}

	batch, err := ns.PushSyncBatch(ctx, "a b/c", &BridgeSyncBatchRequest{
		EntityType: "org",
		Items:      []map[string]any{{"external_id": "d1"}},
	})
	if err != nil || batch.EntityType != "org" || batch.Counts.Created != 1 || len(batch.Failed) != 1 {
		t.Fatalf("PushSyncBatch failed: resp=%+v err=%v", batch, err)
	}

	subject, err := ns.ResolveSubject(ctx, "a b/c", &BridgeSubjectResolveRequest{MembershipUUID: "mem-1"})
	if err != nil || subject.Username != "username" || subject.CacheTTLSeconds != 1 {
		t.Fatalf("ResolveSubject failed: resp=%+v err=%v", subject, err)
	}

	ack, err := ns.AckWriteback(ctx, "a b/c", "ev/1", &BridgeWritebackAckRequest{Applied: true})
	if err != nil || ack.Status != "pending" {
		t.Fatalf("AckWriteback failed: resp=%+v err=%v", ack, err)
	}

	task, err := ns.CreateSyncTask(ctx, "a b/c", &BridgeSyncTaskCreateRequest{TriggerType: "startup"})
	if err != nil || task.TriggerType != "scheduled" || task.Status != "pending" {
		t.Fatalf("CreateSyncTask failed: resp=%+v err=%v", task, err)
	}

	done, err := ns.CompleteSyncTask(ctx, "a b/c", "ta sk/1", &BridgeSyncTaskCompleteRequest{Status: "succeeded"})
	if err != nil || done.Status != "pending" {
		t.Fatalf("CompleteSyncTask failed: resp=%+v err=%v", done, err)
	}
}
