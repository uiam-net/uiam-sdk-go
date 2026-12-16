package platform_test

import (
	"testing"

	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	. "github.com/uiam-net/uiam-sdk-go/platform"
)

// 本文件把 app-parity 安装域 DTO 钉死在 wire fixtures 上（testdata/wire/installation/，
// 2026-12-16 同步批次；fixtures 唯一事实源在 uiam-server contract/wire/installation/，
// README「契约同步」）。严格解码 + 回环键集合双向一致，形状漂移即红。

func str(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func TestFixtureProductResp(t *testing.T) {
	const path = "../testdata/wire/installation/ProductResp.json"
	var resp ProductResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Code != "code" || resp.Name != "name" ||
		resp.Audience != "audience" || resp.Status != "status" || resp.Version != 1 ||
		len(resp.Capabilities) != 1 || resp.Capabilities[0] != "capabilities" ||
		len(resp.RedirectURIs) != 1 || resp.RedirectURIs[0] != "redirectUris" {
		t.Errorf("product drifted: %+v", resp)
	}
}

func TestFixtureInstallationResp(t *testing.T) {
	const path = "../testdata/wire/installation/InstallationResp.json"
	var resp InstallationResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Status != "status" || resp.Version != 1 || resp.AccessEpoch != 1 {
		t.Errorf("installation drifted: %+v", resp)
	}
	if resp.Product.UUID != "uuid" || resp.Product.Code == nil || *resp.Product.Code != "code" ||
		resp.Tenant.UUID != "uuid" || len(resp.Spaces) != 1 || resp.Spaces[0].UUID != "uuid" {
		t.Errorf("installation refs drifted: %+v", resp)
	}
	if resp.InitialAdmin == nil || resp.InitialAdmin.UUID != "uuid" || str(resp.InitialAdmin.Username) != "username" {
		t.Errorf("installation initial admin drifted: %+v", resp.InitialAdmin)
	}
	if resp.Operation == nil || resp.Operation.UUID != "uuid" || resp.Operation.Generation != 1 {
		t.Errorf("installation operation ref drifted: %+v", resp.Operation)
	}
	if resp.ErrorCode == nil || *resp.ErrorCode != "errorCode" || str(resp.InitializedAt) != "initializedAt" {
		t.Errorf("installation optional fields drifted: %+v", resp)
	}
}

func TestFixtureOperationResp(t *testing.T) {
	const path = "../testdata/wire/installation/OperationResp.json"
	var resp OperationResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Generation != 1 || resp.Step != "step" ||
		resp.Status != "status" || resp.Attempt != 1 || !resp.Resumable {
		t.Errorf("operation drifted: %+v", resp)
	}
	if resp.Installation.UUID != "uuid" || resp.Installation.Status == nil || *resp.Installation.Status != "status" ||
		resp.Installation.Version == nil || *resp.Installation.Version != 1 {
		t.Errorf("operation installation ref drifted: %+v", resp.Installation)
	}
	if resp.ErrorCode == nil || *resp.ErrorCode != "errorCode" || str(resp.NextRetryAt) != "nextRetryAt" {
		t.Errorf("operation optional fields drifted: %+v", resp)
	}
}

func TestFixtureInstallationCredentialRotationResp(t *testing.T) {
	const path = "../testdata/wire/installation/InstallationCredentialRotationResp.json"
	var resp InstallationCredentialRotationResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Purpose != "purpose" || resp.CredentialVersion != 1 ||
		resp.Status != "status" || resp.Secret == nil || *resp.Secret != "secret" {
		t.Errorf("credential rotation drifted: %+v", resp)
	}
	if resp.Installation.UUID != "uuid" || resp.Client.UUID != "uuid" ||
		resp.Client.Code == nil || *resp.Client.Code != "code" {
		t.Errorf("credential rotation refs drifted: %+v", resp)
	}
}

func TestFixtureReceiptResp(t *testing.T) {
	const path = "../testdata/wire/installation/ReceiptResp.json"
	var resp ReceiptResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.Installation.UUID != "uuid" || resp.Installation.AccessEpoch != 1 ||
		resp.Operation.UUID != "uuid" || resp.Operation.Generation != 1 || !resp.Operation.Resumable {
		t.Errorf("receipt drifted: %+v", resp)
	}
}

func TestFixtureInstallationOperatorResp(t *testing.T) {
	const path = "../testdata/wire/installation/InstallationOperatorResp.json"
	var resp InstallationOperatorResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.CreatedAt != "createdAt" {
		t.Errorf("installation operator drifted: %+v", resp)
	}
	if resp.Installation.UUID != "uuid" || resp.Installation.Status == nil || *resp.Installation.Status != "status" ||
		resp.Installation.Version == nil || *resp.Installation.Version != 1 {
		t.Errorf("installation operator installation ref drifted: %+v", resp.Installation)
	}
	if resp.Operator.UUID != "uuid" || resp.Operator.Username == nil || *resp.Operator.Username != "username" {
		t.Errorf("installation operator operator ref drifted: %+v", resp.Operator)
	}
}

func TestFixtureInstallationClientCredentialResp(t *testing.T) {
	const path = "../testdata/wire/installation/InstallationClientCredentialResp.json"
	var resp InstallationClientCredentialResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.ClientID != "clientId" || resp.Purpose != "purpose" ||
		resp.CredentialVersion != 1 || resp.Status != "status" || resp.Secret == nil || *resp.Secret != "secret" {
		t.Errorf("client credential drifted: %+v", resp)
	}
	if resp.Installation.UUID != "uuid" || resp.Client.UUID != "uuid" ||
		resp.Client.Code == nil || *resp.Client.Code != "code" {
		t.Errorf("client credential refs drifted: %+v", resp)
	}
}
