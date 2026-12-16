package management_test

import (
	"testing"

	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	. "github.com/uiam-net/uiam-sdk-go/management"
)

// 本文件把 app-parity 授权域 DTO 钉死在 wire fixtures 上（testdata/wire/grant/，
// 2026-12-16 同步批次；fixtures 唯一事实源在 uiam-server contract/wire/grant/，
// README「契约同步」）。严格解码 + 回环键集合双向一致，形状漂移即红。

func TestFixtureGrantResp(t *testing.T) {
	const path = "../testdata/wire/grant/GrantResp.json"
	var resp GrantResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Effect != "effect" || resp.Status != "status" ||
		resp.Version != 1 || resp.ValidFrom == nil || *resp.ValidFrom != "validFrom" ||
		resp.ValidUntil == nil || *resp.ValidUntil != "validUntil" {
		t.Errorf("grant drifted: %+v", resp)
	}
	if resp.Installation.UUID != "uuid" || resp.Installation.Status == nil || *resp.Installation.Status != "status" {
		t.Errorf("grant installation ref drifted: %+v", resp.Installation)
	}
	if resp.Space.UUID != "uuid" || resp.Space.Code != "code" || resp.Space.Name != "name" {
		t.Errorf("grant space ref drifted: %+v", resp.Space)
	}
	if resp.Subject.Type != "type" || resp.Subject.UUID != "uuid" ||
		!resp.Subject.IncludeDescendants || resp.Subject.Username == nil || *resp.Subject.Username != "username" {
		t.Errorf("grant subject drifted: %+v", resp.Subject)
	}
}

func TestFixtureGrantPreviewResp(t *testing.T) {
	const path = "../testdata/wire/grant/GrantPreviewResp.json"
	var resp GrantPreviewResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Version != 1 || resp.ValidUntil != "validUntil" ||
		resp.Total != 1 || resp.AffectedCount != 1 {
		t.Errorf("grant preview drifted: %+v", resp)
	}
	for _, group := range [][]GrantPreviewIssueResponse{resp.Duplicates, resp.Conflicts, resp.Rejected} {
		if len(group) != 1 {
			t.Fatalf("grant preview issue groups drifted: %+v", resp)
		}
		issue := group[0]
		if issue.Index != 1 || issue.Reason != "reason" ||
			issue.Subject == nil || issue.Subject.Type != "type" || !issue.Subject.IncludeDescendants {
			t.Errorf("grant preview issue drifted: %+v", issue)
		}
	}
}

func TestFixtureGrantBatchResp(t *testing.T) {
	const path = "../testdata/wire/grant/GrantBatchResp.json"
	var resp GrantBatchResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Applied != 1 || resp.CreatedAt != "createdAt" ||
		resp.Installation.UUID != "uuid" {
		t.Errorf("grant batch drifted: %+v", resp)
	}
}

func TestFixtureApplicationAccessDecisionResp(t *testing.T) {
	const path = "../testdata/wire/grant/ApplicationAccessDecisionResp.json"
	var resp ApplicationAccessDecisionResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if !resp.Allowed || resp.Reason != "reason" || resp.AccessEpoch != 1 ||
		resp.CheckedAt != "checkedAt" || resp.ValidUntil == nil || *resp.ValidUntil != "validUntil" {
		t.Errorf("access decision drifted: %+v", resp)
	}
}
