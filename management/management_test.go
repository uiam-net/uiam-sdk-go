package management_test

import (
	uiam "github.com/uiam-net/uiam-sdk-go"
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	. "github.com/uiam-net/uiam-sdk-go/management"
	. "github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

// 本文件把 admin 域 DTO 钉死在 wire fixtures 上（testdata/wire/admin/，
// 唯一事实源 uiam-server .../contract/wire/admin/），并用 httptest 桩
// 回放 fixtures 走一遍管理面全流程（消费路径 × wire 形状 × 鉴权头）。

// adminFixture 解码 fixture 到 out（loadFixture 复用 fixtures_test.go）。
func adminFixture(t *testing.T, path string, out any) {
	t.Helper()
	if err := json.Unmarshal(wiretest.Load(t, path), out); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
}

func TestFixtureUserBatchImportResp(t *testing.T) {
	var resp UserBatchImportResponse
	adminFixture(t, "../testdata/wire/admin/UserBatchImportResp.json", &resp)
	if resp.Total != 1 || resp.Created != 1 || resp.Existed != 1 || resp.Failed != 1 {
		t.Errorf("batch counters drifted: %+v", resp)
	}
	if len(resp.Items) != 1 {
		t.Fatalf("items drifted: %d", len(resp.Items))
	}
	it := resp.Items[0]
	if it.ExternalID != "externalId" || it.Username != "username" || it.Status != "status" ||
		it.MembershipID != "membershipId" || it.Message != "message" {
		t.Errorf("batch item drifted: %+v", it)
	}
}

func TestFixtureUserDetailResp(t *testing.T) {
	var resp UserDetailResponse
	adminFixture(t, "../testdata/wire/admin/UserDetailResp.json", &resp)
	if resp.ID != "id" || resp.TenantID != "tenantId" || resp.SpaceID != "spaceId" ||
		resp.DisplayName != "displayName" || resp.ExternalID != "externalId" ||
		resp.SpaceName != "spaceName" || !resp.HasPassword {
		t.Errorf("user detail drifted: %+v", resp)
	}
	if resp.Status == nil || *resp.Status != 1 || resp.IsPrimary == nil || !*resp.IsPrimary {
		t.Errorf("user detail nullable scalars drifted: %+v", resp)
	}
	if len(resp.Roles) != 1 || resp.Roles[0].ID != "id" || resp.Roles[0].Code != "code" || resp.Roles[0].Name != "name" {
		t.Errorf("user detail roles drifted: %+v", resp.Roles)
	}
}

func TestFixtureOrganizationResp(t *testing.T) {
	var resp OrganizationResponse
	adminFixture(t, "../testdata/wire/admin/OrganizationResp.json", &resp)
	if resp.ID != "id" || resp.TenantID != "tenantId" || resp.ParentID != "parentId" ||
		resp.Code != "code" || resp.LeaderID != "leaderId" || resp.ParentPath != "parentPath" ||
		resp.TreePath != "treePath" || resp.Path != "path" || resp.StatusEnum != "active" {
		t.Errorf("organization drifted: %+v", resp)
	}
	if resp.Level == nil || *resp.Level != 1 || resp.SortOrder == nil || *resp.SortOrder != 1 ||
		resp.Status == nil || *resp.Status != 1 || resp.QuotaMaxUsers == nil || *resp.QuotaMaxUsers != 1 {
		t.Errorf("organization nullable scalars drifted: %+v", resp)
	}
	if !resp.IsRoot || !resp.IsActive {
		t.Errorf("organization flags drifted: %+v", resp)
	}
}

func TestFixtureSpaceResp(t *testing.T) {
	var resp SpaceResponse
	adminFixture(t, "../testdata/wire/admin/SpaceResp.json", &resp)
	if resp.ID != "id" || resp.Code != "code" || resp.TenantID != "tenantId" ||
		resp.Mode != "mode" || resp.Protection != "protection" || resp.Tier != "tier" ||
		resp.UserCount != 1 || resp.AppCount != 1 || !resp.PasskeyEnabled {
		t.Errorf("space drifted: %+v", resp)
	}
	if resp.PasskeyTimeout == nil || *resp.PasskeyTimeout != 1 ||
		resp.PasskeyUserVerification != "passkeyUserVerification" || resp.PasskeyAttestation != "passkeyAttestation" {
		t.Errorf("space passkey fields drifted: %+v", resp)
	}
}

func TestFixtureApplicationResp(t *testing.T) {
	var resp ApplicationResponse
	adminFixture(t, "../testdata/wire/admin/ApplicationResp.json", &resp)
	if resp.ID != "id" || resp.Code != "code" || resp.AppType != "appType" ||
		resp.Protocol != "protocol" || resp.ClientID != "clientId" ||
		resp.TokenEndpointAuthMethod != "tokenEndpointAuthMethod" || resp.Status != "status" ||
		resp.DefaultSpaceCode != "defaultSpaceCode" || resp.QrConfirmDeepLink != "qrConfirmDeepLink" {
		t.Errorf("application drifted: %+v", resp)
	}
	if !resp.IsDefaultLogin || !resp.ReuseRefreshTokens || !resp.IsCrossTenant {
		t.Errorf("application flags drifted: %+v", resp)
	}
	if len(resp.RedirectURIs) != 1 || resp.RedirectURIs[0] != "redirectUris" ||
		len(resp.PostLogoutRedirectURIs) != 1 || len(resp.GrantTypes) != 1 ||
		len(resp.Scopes) != 1 || len(resp.JwksKids) != 1 || len(resp.Tags) != 1 {
		t.Errorf("application lists drifted: %+v", resp)
	}
}

func TestFixtureApplicationSecretResp(t *testing.T) {
	var resp ApplicationSecretResponse
	adminFixture(t, "../testdata/wire/admin/ApplicationSecretResp.json", &resp)
	if resp.ID != "id" || resp.ClientID != "clientId" || resp.Name != "name" ||
		resp.ClientSecret != "clientSecret" || resp.SecretExposedAt == "" {
		t.Errorf("application secret drifted: %+v", resp)
	}
}

func TestFixtureAppTemplateAndVerifyResp(t *testing.T) {
	var tpl AppTemplateResponse
	adminFixture(t, "../testdata/wire/admin/AppTemplateResp.json", &tpl)
	if tpl.Code != "code" || tpl.Category != "category" || tpl.Protocol != "protocol" ||
		tpl.IconURL != "iconUrl" || tpl.DocsURL != "docsUrl" || tpl.SortOrder != 1 || !tpl.Enabled {
		t.Errorf("app template drifted: %+v", tpl)
	}
	if tpl.ConfigSchema != nil || tpl.DefaultPaths != nil {
		t.Errorf("app template free-json fields must stay nil on null: %+v", tpl)
	}

	var tv TemplateVerifyResponse
	adminFixture(t, "../testdata/wire/admin/TemplateVerifyResp.json", &tv)
	if !tv.OK || len(tv.Checks) != 1 || tv.Checks[0].Name != "name" || !tv.Checks[0].OK || tv.Checks[0].Message != "message" {
		t.Errorf("template verify drifted: %+v", tv)
	}
}

func TestFixtureRoleSuggestionAndImpactResp(t *testing.T) {
	var rs RoleSummarySuggestionResponse
	adminFixture(t, "../testdata/wire/admin/RoleSummarySuggestionResp.json", &rs)
	if rs.RoleID != "roleId" || rs.RoleCode != "roleCode" || rs.RoleName != "roleName" ||
		rs.SuggestedDescription != "suggestedDescription" || rs.Status != "status" {
		t.Errorf("role summary drifted: %+v", rs)
	}

	var rc RoleChangeImpactResponse
	adminFixture(t, "../testdata/wire/admin/RoleChangeImpactResp.json", &rc)
	if rc.RoleID != "roleId" || rc.HolderCount != 1 || rc.ImpactSummary != "impactSummary" ||
		len(rc.Added) != 1 || len(rc.Removed) != 1 || rc.Added[0].Code != "code" ||
		len(rc.RiskItems) != 1 || rc.RiskItems[0] != "riskItems" {
		t.Errorf("role change impact drifted: %+v", rc)
	}
}

func TestFixtureRoleMiningResp(t *testing.T) {
	var row RolePermissionUsageRowResponse
	adminFixture(t, "../testdata/wire/admin/RolePermissionUsageRowResp.json", &row)
	if row.RoleUUID != "roleUuid" || row.RoleCode != "roleCode" || row.HolderCount != 1 ||
		row.PermissionUUID != "permissionUuid" || row.TotalUseCount != 1 ||
		row.MemberCount != 1 || row.ActiveMemberCount != 1 || row.UsageStatus != "usageStatus" {
		t.Errorf("role mining row drifted: %+v", row)
	}

	var rs RoleSlimmingAnalysisResponse
	adminFixture(t, "../testdata/wire/admin/RoleSlimmingAnalysisResp.json", &rs)
	if rs.WindowDays != 1 || rs.ConsideredRoles != 1 || rs.ConsideredRows != 1 || !rs.Truncated ||
		len(rs.Recommendations) != 1 {
		t.Fatalf("role slimming drifted: %+v", rs)
	}
	rec := rs.Recommendations[0]
	if rec.RoleUUID != "roleUuid" || rec.HolderCount != 1 || rec.Verdict != "verdict" ||
		len(rec.UnusedPermissions) != 1 || rec.UnusedPermissions[0].Code != "code" ||
		len(rec.BorderlinePermissions) != 1 || rec.Rationale != "rationale" {
		t.Errorf("role slimming recommendation drifted: %+v", rec)
	}
}

func TestFixturePermissionDescriptionResp(t *testing.T) {
	var sug PermissionDescriptionSuggestionResponse
	adminFixture(t, "../testdata/wire/admin/PermissionDescriptionSuggestionResp.json", &sug)
	if sug.Total != 1 || sug.Generated != 1 || sug.Failed != 1 || len(sug.Items) != 1 ||
		sug.Items[0].PermissionID != "permissionId" ||
		sug.Items[0].SuggestedDescription != "suggestedDescription" {
		t.Errorf("permission description suggestion drifted: %+v", sug)
	}

	var app PermissionDescriptionApplyResponse
	adminFixture(t, "../testdata/wire/admin/PermissionDescriptionApplyResp.json", &app)
	if app.Total != 1 || app.Updated != 1 || app.Failed != 1 || len(app.Items) != 1 ||
		app.Items[0].PermissionID != "permissionId" || app.Items[0].Status != "status" {
		t.Errorf("permission description apply drifted: %+v", app)
	}

	var ex PermissionExplainResponse
	adminFixture(t, "../testdata/wire/admin/PermissionExplainResp.json", &ex)
	if ex.UserID != "userId" || ex.UserName != "userName" || ex.Explanation != "explanation" ||
		ex.Disclaimer != "disclaimer" {
		t.Errorf("permission explain drifted: %+v", ex)
	}
}

func TestFixtureAgentToolAndMemberTagSuggestionResp(t *testing.T) {
	var at AgentToolDescriptionSuggestionResponse
	adminFixture(t, "../testdata/wire/admin/AgentToolDescriptionSuggestionResp.json", &at)
	if at.Total != 1 || at.Generated != 1 || len(at.Items) != 1 ||
		at.Items[0].ToolID != "toolId" || at.Items[0].DisplayName != "displayName" {
		t.Errorf("agent tool suggestion drifted: %+v", at)
	}

	var mt MemberTagSuggestionResponse
	adminFixture(t, "../testdata/wire/admin/MemberTagSuggestionResp.json", &mt)
	if mt.MemberID != "memberId" || mt.MemberName != "memberName" || len(mt.Tags) != 1 ||
		mt.Tags[0].FieldID != "fieldId" || len(mt.Tags[0].Options) != 1 ||
		mt.Tags[0].Options[0].UUID != "uuid" || mt.Tags[0].Options[0].Label != "label" {
		t.Errorf("member tag suggestion drifted: %+v", mt)
	}
}

func TestFixturePermissionRecommendationResp(t *testing.T) {
	var resp PermissionRecommendationResponse
	adminFixture(t, "../testdata/wire/admin/PermissionRecommendationResp.json", &resp)
	if resp.Requirement != "requirement" || resp.Summary != "summary" ||
		resp.ConsideredCount != 1 || !resp.Truncated || resp.Disclaimer != "disclaimer" {
		t.Errorf("permission recommendation drifted: %+v", resp)
	}
	if len(resp.Recommendations) != 1 || resp.Recommendations[0].Reason != "reason" ||
		resp.Recommendations[0].Permission == nil ||
		resp.Recommendations[0].Permission.Code != "code" ||
		resp.Recommendations[0].Permission.Type != "type" {
		t.Errorf("permission recommendation items drifted: %+v", resp.Recommendations)
	}
}

func TestFixtureAlertAndSecurityDigestResp(t *testing.T) {
	var ai AlertInvestigationResponse
	adminFixture(t, "../testdata/wire/admin/AlertInvestigationResp.json", &ai)
	if ai.AlertID != "alertId" || ai.AlertType != "alertType" || ai.Severity != "severity" ||
		ai.Username != "username" || ai.Summary != "summary" ||
		len(ai.Recommendations) != 1 || ai.Status != "status" {
		t.Errorf("alert investigation drifted: %+v", ai)
	}

	var sd SecurityDigestResponse
	adminFixture(t, "../testdata/wire/admin/SecurityDigestResp.json", &sd)
	if sd.WindowDays != 1 || sd.GeneratedAt != "generatedAt" || sd.Digest != "digest" ||
		sd.AlertsTotal != 1 || sd.AlertsOpen != 1 || sd.FailedLogins != 1 ||
		sd.AlertsCritical != 1 || sd.AlertsHigh != 1 || sd.AlertsMedium != 1 || sd.AlertsLow != 1 ||
		len(sd.FocusItems) != 1 {
		t.Errorf("security digest drifted: %+v", sd)
	}
}

func TestFixtureNaturalQueryResp(t *testing.T) {
	var aq AuditNaturalQueryResponse
	adminFixture(t, "../testdata/wire/admin/AuditNaturalQueryResp.json", &aq)
	if aq.Question != "question" || aq.Total != 1 || aq.Interpreted.HoursBack != 1 ||
		aq.Interpreted.Limit != 1 || aq.Interpreted.AuditType != "auditType" ||
		len(aq.Logs) != 1 || aq.Logs[0].ClientIP != "clientIp" || aq.Status != "status" {
		t.Errorf("audit natural query drifted: %+v", aq)
	}

	var iq IdentityNaturalQueryResponse
	adminFixture(t, "../testdata/wire/admin/IdentityNaturalQueryResp.json", &iq)
	if iq.Question != "question" || iq.Total != 1 || iq.Interpreted.Intent != "intent" ||
		iq.Interpreted.Days == nil || *iq.Interpreted.Days != 1 ||
		len(iq.Results) != 1 || iq.Results[0].LastLoginAt != "lastLoginAt" ||
		len(iq.Results[0].Labels) != 1 || iq.Status != "status" {
		t.Errorf("identity natural query drifted: %+v", iq)
	}
}

func TestFixtureAgentToolCallDigestResp(t *testing.T) {
	var resp AgentToolCallDigestResponse
	adminFixture(t, "../testdata/wire/admin/AgentToolCallDigestResp.json", &resp)
	if resp.AgentID != "agentId" || resp.AgentName != "agentName" || resp.ClientID != "clientId" ||
		resp.WindowDays != 1 || resp.TotalCalls != 1 || resp.ConsideredCount != 1 ||
		!resp.Truncated || resp.SuccessCount != 1 || resp.FailureCount != 1 ||
		resp.Digest != "digest" {
		t.Errorf("agent tool call digest drifted: %+v", resp)
	}
	if len(resp.TopTools) != 1 || resp.TopTools[0].Tool != "tool" || resp.TopTools[0].Count != 1 {
		t.Errorf("top tools drifted: %+v", resp.TopTools)
	}
	if len(resp.RecentCalls) != 1 || resp.RecentCalls[0].Tool != "tool" ||
		resp.RecentCalls[0].ErrorMessage != "errorMessage" ||
		resp.RecentCalls[0].DurationMs == nil || *resp.RecentCalls[0].DurationMs != 1 {
		t.Errorf("recent calls drifted: %+v", resp.RecentCalls)
	}
}

func TestFixtureOffboardingChecklistResp(t *testing.T) {
	var resp OffboardingChecklistResponse
	adminFixture(t, "../testdata/wire/admin/OffboardingChecklistResp.json", &resp)
	if resp.UserID != "userId" || resp.Username != "username" || !resp.BindingsAvailable ||
		resp.Summary != "summary" || len(resp.Roles) != 1 || resp.Roles[0].Code != "code" {
		t.Errorf("offboarding checklist drifted: %+v", resp)
	}
	if len(resp.ApiKeys) != 1 || resp.ApiKeys[0].Prefix != "prefix" || resp.ApiKeys[0].Status == nil || *resp.ApiKeys[0].Status != 1 {
		t.Errorf("offboarding api keys drifted: %+v", resp.ApiKeys)
	}
	if len(resp.LedDepartments) != 1 || resp.LedDepartments[0].Path != "path" {
		t.Errorf("offboarding departments drifted: %+v", resp.LedDepartments)
	}
	if len(resp.IdentityBindings) != 1 || resp.IdentityBindings[0].ConnectorType != "connectorType" {
		t.Errorf("offboarding bindings drifted: %+v", resp.IdentityBindings)
	}
}

func TestFixtureUserActivityDigestResp(t *testing.T) {
	var resp UserActivityDigestResponse
	adminFixture(t, "../testdata/wire/admin/UserActivityDigestResp.json", &resp)
	if resp.UserID != "userId" || resp.BaselineDays != 1 || resp.CurrentDays != 1 ||
		resp.CurrentConsidered != 1 || !resp.CurrentTruncated ||
		resp.BaselineConsidered != 1 || !resp.BaselineTruncated || resp.Findings != "findings" {
		t.Errorf("activity digest drifted: %+v", resp)
	}
	if resp.Baseline.TotalActions != 1 || resp.Baseline.FailureRate == nil || *resp.Baseline.FailureRate != 1.0 ||
		len(resp.Baseline.TopActions) != 1 || resp.Baseline.TopActions[0].Action != "action" ||
		len(resp.Baseline.TopModules) != 1 || resp.Baseline.TopModules[0].Module != "module" {
		t.Errorf("baseline stats drifted: %+v", resp.Baseline)
	}
	if resp.Current.TotalActions != 1 || resp.Current.DistinctIPs != 1 || resp.Current.OffHoursCount != 1 {
		t.Errorf("current stats drifted: %+v", resp.Current)
	}
}

func TestFixturePermissionUsageResp(t *testing.T) {
	var row PermissionUsageAnalysisResponse
	adminFixture(t, "../testdata/wire/admin/PermissionUsageAnalysisResp.json", &row)
	if row.PermissionUUID != "permissionUuid" || row.Code != "code" || row.Category != "category" ||
		row.RoleCount != 1 || row.TotalUseCount != 1 || row.MemberCount != 1 ||
		row.ActiveMemberCount != 1 || row.LastUsedAt == "" || row.UsageStatus != "usageStatus" {
		t.Errorf("permission usage row drifted: %+v", row)
	}

	var sum PermissionUsageSummaryResponse
	adminFixture(t, "../testdata/wire/admin/PermissionUsageSummaryResp.json", &sum)
	if sum.WindowDays != 1 || sum.BoundPermissionCount != 1 || sum.ActiveCount != 1 ||
		sum.DormantCount != 1 || sum.NeverUsedCount != 1 || sum.UnattributedEndpointCount != 1 {
		t.Errorf("permission usage summary drifted: %+v", sum)
	}
}

func TestFixtureAccessRequestResp(t *testing.T) {
	const path = "../testdata/wire/admin/AccessRequestResp.json"
	var resp AccessRequestResponse
	wiretest.UnmarshalStrict(t, path, &resp)
	wiretest.AssertRoundTripKeys(t, path, resp)
	if resp.UUID != "uuid" || resp.Status != "status" || resp.Justification != "justification" ||
		resp.DecisionNote != "decisionNote" || resp.DecidedAt == "" ||
		resp.TargetSubjectType != "targetSubjectType" || resp.TargetMembershipUUID != "targetMembershipUuid" ||
		resp.ExpiresAt == "" || resp.RevokedAt == "" {
		t.Errorf("access request drifted: %+v", resp)
	}
	if resp.Role == nil || resp.Role.Code != "code" ||
		resp.Requester == nil || resp.Requester.Username != "username" ||
		resp.Approver == nil || resp.Approver.Username != "username" {
		t.Errorf("access request refs drifted: %+v", resp)
	}
	tm := resp.TargetMember
	if tm == nil || tm.UUID != "uuid" || tm.Username != "username" ||
		tm.DisplayName != "displayName" || tm.DeptName != "deptName" {
		t.Errorf("access request target member drifted: %+v", resp.TargetMember)
	}
}

func TestFixtureAuthzModelResp(t *testing.T) {
	var abac AbacPolicyResponse
	adminFixture(t, "../testdata/wire/admin/AbacPolicyResp.json", &abac)
	if abac.UUID != "uuid" || abac.Space == nil || abac.Space.Code != "code" ||
		abac.Effect != "effect" || abac.Action != "action" ||
		abac.ResourceType != "resourceType" || abac.Condition != "condition" ||
		abac.Enabled == nil || !*abac.Enabled {
		t.Errorf("abac policy drifted: %+v", abac)
	}

	var acl AclEntryResponse
	adminFixture(t, "../testdata/wire/admin/AclEntryResp.json", &acl)
	if acl.UUID != "uuid" || acl.Space == nil || acl.Space.Name != "name" ||
		acl.ResourceType != "resourceType" || acl.ResourceUUID != "resourceUuid" ||
		acl.SubjectType != "subjectType" || acl.Subject == nil || acl.Subject.Username != "username" ||
		acl.Effect != "effect" || acl.ExpiresAt == "" {
		t.Errorf("acl entry drifted: %+v", acl)
	}

	var binding AuthzModelBindingResponse
	adminFixture(t, "../testdata/wire/admin/AuthzModelBindingResp.json", &binding)
	if binding.Space == nil || binding.Space.UUID != "uuid" || binding.Model != "model" ||
		binding.InheritedFrom == nil || binding.InheritedFrom.Code != "code" {
		t.Errorf("authz model binding drifted: %+v", binding)
	}

	var preview AuthzModelBindingPreviewResponse
	adminFixture(t, "../testdata/wire/admin/AuthzModelBindingPreviewResp.json", &preview)
	if preview.Space == nil || preview.Space.Name != "name" ||
		preview.CurrentModel != "currentModel" || preview.TargetModel != "targetModel" ||
		preview.Switching == nil || !*preview.Switching ||
		preview.AbacPolicyCount == nil || *preview.AbacPolicyCount != 1 ||
		preview.AclEntryCount == nil || *preview.AclEntryCount != 1 ||
		len(preview.Notices) != 1 {
		t.Errorf("authz model preview drifted: %+v", preview)
	}

	var conflict RoleConflictResponse
	adminFixture(t, "../testdata/wire/admin/RoleConflictResp.json", &conflict)
	if conflict.UUID != "uuid" || conflict.ConflictType != "conflictType" ||
		conflict.RoleA == nil || conflict.RoleA.Code != "code" ||
		conflict.RoleB == nil || conflict.RoleB.Name != "name" ||
		conflict.Enabled == nil || !*conflict.Enabled {
		t.Errorf("role conflict drifted: %+v", conflict)
	}

	var decision AuthorizationDecisionResponse
	adminFixture(t, "../testdata/wire/admin/AuthorizationDecisionResp.json", &decision)
	if decision.Decision != "decision" || decision.Model != "model" ||
		decision.Reason != "reason" || decision.MatchedPolicyUUID != "matchedPolicyUuid" {
		t.Errorf("authorization decision drifted: %+v", decision)
	}
}

func TestFixtureRiskResp(t *testing.T) {
	var rp RiskProfileResponse
	adminFixture(t, "../testdata/wire/admin/RiskProfileResp.json", &rp)
	if rp.ID != "id" || rp.MemberID != "memberId" || rp.CurrentScore != 1 ||
		rp.RiskLevel != "riskLevel" || len(rp.Signals) != 1 || rp.Signals[0].Weight != 1 ||
		len(rp.Labels) != 1 || rp.LastEventAt == "" || rp.ComputedAt == "" {
		t.Errorf("risk profile drifted: %+v", rp)
	}

	var rl RiskLabelResponse
	adminFixture(t, "../testdata/wire/admin/RiskLabelResp.json", &rl)
	if rl.ID != "id" || rl.MemberID != "memberId" || rl.LabelCode != "labelCode" ||
		rl.LabelDescription != "labelDescription" || rl.Source != "source" ||
		!rl.Active || rl.Evidence != nil || rl.ClearedAt == "" || rl.ExpiresAt == "" {
		t.Errorf("risk label drifted: %+v", rl)
	}

	var re RiskExplanationResponse
	adminFixture(t, "../testdata/wire/admin/RiskExplanationResp.json", &re)
	if re.MemberID != "memberId" || re.RiskLevel != "riskLevel" || re.CurrentScore != 1 ||
		re.Summary != "summary" || len(re.Factors) != 1 || re.Factors[0].Label != "label" ||
		len(re.Recommendations) != 1 || re.Source != "source" {
		t.Errorf("risk explanation drifted: %+v", re)
	}

	var ds DepartureSignalResponse
	adminFixture(t, "../testdata/wire/admin/DepartureSignalResp.json", &ds)
	if ds.ID != "id" || ds.MemberID != "memberId" || ds.LastWorkingDate != "2026-01-01" ||
		ds.Source != "source" || ds.Note != "note" || ds.UpdatedAt == "" {
		t.Errorf("departure signal drifted: %+v", ds)
	}
}

// ---- httptest 桩全流程 ----

type adminFake struct {
	mu      sync.Mutex
	served  map[string]int
	bearers map[string]string
	queries map[string]string
	bodies  map[string]string
}

func newAdminFake(t *testing.T) (*adminFake, *httptest.Server, *uiam.Client) {
	t.Helper()
	f := &adminFake{
		served:  map[string]int{},
		bearers: map[string]string{},
		queries: map[string]string{},
		bodies:  map[string]string{},
	}
	writeJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	serveFixture := func(key, fixturePath string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			f.hit(key, r)
			raw, err := os.ReadFile(fixturePath)
			if err != nil {
				t.Fatalf("fixture %s: %v", fixturePath, err)
			}
			if b, _ := io.ReadAll(r.Body); len(b) > 0 {
				f.bodies[key] = string(b)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(raw)
		}
	}
	servePage := func(key, fixturePath string) http.HandlerFunc {
		inner := serveFixture(key, fixturePath)
		return func(w http.ResponseWriter, r *http.Request) {
			rec := httptest.NewRecorder()
			inner(rec, r)
			var item map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &item)
			writeJSON(w, 200, map[string]any{
				"data":       []map[string]any{item},
				"pagination": map[string]any{"total": 1, "size": 50, "page": 2, "pages": 1},
			})
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /admv1/users/batch", serveFixture("users-batch", "../testdata/wire/admin/UserBatchImportResp.json"))
	mux.HandleFunc("PUT /admv1/users/u-1", serveFixture("user-update", "../testdata/wire/admin/UserDetailResp.json"))
	mux.HandleFunc("POST /admv1/organizations", serveFixture("org-create", "../testdata/wire/admin/OrganizationResp.json"))
	mux.HandleFunc("GET /admv1/spaces", servePage("spaces", "../testdata/wire/admin/SpaceResp.json"))
	mux.HandleFunc("POST /admv1/roles/role-1/summarize", serveFixture("role-summarize", "../testdata/wire/admin/RoleSummarySuggestionResp.json"))
	mux.HandleFunc("POST /admv1/roles/role-1/change-impact", serveFixture("role-impact", "../testdata/wire/admin/RoleChangeImpactResp.json"))
	mux.HandleFunc("GET /admv1/role-mining/usage", servePage("role-mining", "../testdata/wire/admin/RolePermissionUsageRowResp.json"))
	mux.HandleFunc("POST /admv1/role-mining/slimming-analysis", serveFixture("role-slimming", "../testdata/wire/admin/RoleSlimmingAnalysisResp.json"))
	mux.HandleFunc("GET /admv1/permission-usage/summary", serveFixture("usage-summary", "../testdata/wire/admin/PermissionUsageSummaryResp.json"))
	mux.HandleFunc("GET /admv1/access-requests", servePage("access-requests", "../testdata/wire/admin/AccessRequestResp.json"))
	mux.HandleFunc("POST /admv1/access-requests/ar-1/approve", serveFixture("ar-approve", "../testdata/wire/admin/AccessRequestResp.json"))
	mux.HandleFunc("GET /admv1/applications", servePage("applications", "../testdata/wire/admin/ApplicationResp.json"))
	mux.HandleFunc("POST /admv1/app-templates/oidc-generic/verify", serveFixture("tpl-verify", "../testdata/wire/admin/TemplateVerifyResp.json"))
	mux.HandleFunc("POST /admv1/app-templates/oidc-generic/instantiate", serveFixture("tpl-instantiate", "../testdata/wire/admin/ApplicationSecretResp.json"))
	mux.HandleFunc("GET /admv1/abac-policies", servePage("abac", "../testdata/wire/admin/AbacPolicyResp.json"))
	mux.HandleFunc("PUT /admv1/spaces/sp-1/authz-model", serveFixture("model-bind", "../testdata/wire/admin/AuthzModelBindingResp.json"))
	mux.HandleFunc("POST /admv1/authz/decisions", serveFixture("authz-decide", "../testdata/wire/admin/AuthorizationDecisionResp.json"))
	mux.HandleFunc("GET /admv1/risk-profiles", servePage("risk-profiles", "../testdata/wire/admin/RiskProfileResp.json"))
	mux.HandleFunc("PUT /admv1/risk-profiles/m-1/departure-signal", serveFixture("departure-upsert", "../testdata/wire/admin/DepartureSignalResp.json"))
	mux.HandleFunc("DELETE /admv1/risk-profiles/m-1/departure-signal", func(w http.ResponseWriter, r *http.Request) {
		f.hit("departure-delete", r)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /admv1/security-digest", serveFixture("security-digest", "../testdata/wire/admin/SecurityDigestResp.json"))
	mux.HandleFunc("POST /admv1/registration-tokens", serveFixture("rt-issue", "../testdata/wire/admin/RegistrationTokenSecretResp.json"))
	mux.HandleFunc("GET /admv1/registration-tokens", func(w http.ResponseWriter, r *http.Request) {
		// 服务端 list 返回裸数组 List<RegistrationTokenResp>（非分页信封）。
		f.hit("rt-list", r)
		raw, err := os.ReadFile("../testdata/wire/admin/RegistrationTokenResp.json")
		if err != nil {
			t.Fatalf("fixture: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[" + string(raw) + "]"))
	})
	mux.HandleFunc("DELETE /admv1/registration-tokens/rt-1", func(w http.ResponseWriter, r *http.Request) {
		f.hit("rt-revoke", r)
		writeJSON(w, 200, map[string]any{"success": true})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := uiam.New(uiam.Config{BaseURL: srv.URL})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Tokens().Set("svcToken", "") // 机器 token 场景
	return f, srv, c
}

func (f *adminFake) hit(key string, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.served[key]++
	if h := r.Header.Get("Authorization"); h != "" {
		f.bearers[key] = h
	}
	f.queries[key] = r.URL.RawQuery
}

func TestAdminDirectoryFlow(t *testing.T) {
	f, _, c := newAdminFake(t)
	admin := NewManagementClient(c.Client)
	ctx := context.Background()

	// 批导（机器 token 随请求走 Bearer）。
	batch, err := admin.Users.BatchImport(ctx, &BatchImportUsersRequest{Users: []BatchImportUserRequest{{
		Username: "neo", ExternalID: "ext-1", MemberType: "EXTERNAL",
	}}})
	if err != nil {
		t.Fatalf("batch import: %v", err)
	}
	if batch.Total != 1 || batch.Created != 1 || batch.Items[0].Status != "status" {
		t.Fatalf("batch import shape: %+v", batch)
	}
	if f.bearers["users-batch"] != "Bearer svcToken" {
		t.Fatalf("batch import must carry machine-token bearer: %q", f.bearers["users-batch"])
	}

	// 更新老号 → 回读详情。
	detail, err := admin.Users.Update(ctx, "u-1", &UpdateUserRequest{DisplayName: "Neo", Status: intPtr(1)})
	if err != nil || detail.ExternalID != "externalId" || detail.Roles[0].Code != "code" {
		t.Fatalf("update user: %+v err=%v", detail, err)
	}

	// 组织补建。
	org, err := admin.Organizations.Create(ctx, &CreateOrganizationRequest{
		TenantID: "tenant-1", Type: "DEPARTMENT", Name: "研发部", Code: "rd",
	})
	if err != nil || org.StatusEnum != "active" || !org.IsRoot {
		t.Fatalf("create organization: %+v err=%v", org, err)
	}

	// 空间分页（page/size 查询参数 + PageResult 信封 + tenant_id 反查租户 uuid）。
	spaces, err := admin.Spaces.List(ctx, PageQuery{Page: 2, Size: 50, Filter: "code==staff"})
	if err != nil {
		t.Fatalf("spaces: %v", err)
	}
	if q := f.queries["spaces"]; !strings.Contains(q, "page=2") || !strings.Contains(q, "size=50") || !strings.Contains(q, "filter=code%3D%3Dstaff") {
		t.Fatalf("spaces query drifted: %q", q)
	}
	if len(spaces.Data) != 1 || spaces.Data[0].TenantID != "tenantId" ||
		spaces.Pagination == nil || spaces.Pagination.Page != 2 || spaces.Pagination.Total != 1 {
		t.Fatalf("spaces page envelope: %+v", spaces)
	}

	// 角色摘要建议。
	sum, err := admin.Roles.Summarize(ctx, "role-1")
	if err != nil || sum.RoleID != "roleId" || sum.SuggestedDescription != "suggestedDescription" {
		t.Fatalf("summarize role: %+v err=%v", sum, err)
	}
	if f.bearers["role-summarize"] != "Bearer svcToken" {
		t.Fatalf("summarize must be authenticated: %q", f.bearers["role-summarize"])
	}
}

func TestAdminGovernanceFlow(t *testing.T) {
	f, _, c := newAdminFake(t)
	admin := NewManagementClient(c.Client)
	ctx := context.Background()

	// 角色挖掘矩阵分页 + 瘦身分析。
	matrix, err := admin.Roles.UsageMatrix(ctx, 30, "NEVER_USED", PageQuery{Page: 2, Size: 50})
	if err != nil || len(matrix.Data) != 1 || matrix.Data[0].UsageStatus != "usageStatus" {
		t.Fatalf("role mining matrix: %+v err=%v", matrix, err)
	}
	if q := f.queries["role-mining"]; !strings.Contains(q, "days=30") || !strings.Contains(q, "status=NEVER_USED") || !strings.Contains(q, "page=2") {
		t.Fatalf("role mining query drifted: %q", q)
	}
	slim, err := admin.Roles.Slimming(ctx, 30)
	if err != nil || slim.WindowDays != 1 || slim.Recommendations[0].Verdict != "verdict" {
		t.Fatalf("role slimming: %+v err=%v", slim, err)
	}
	if !strings.Contains(f.bodies["role-slimming"], `"days":30`) {
		t.Fatalf("slimming body drifted: %s", f.bodies["role-slimming"])
	}

	// 权限使用汇总。
	sum, err := admin.Permissions.UsageSummary(ctx, 14)
	if err != nil || sum.UnattributedEndpointCount != 1 {
		t.Fatalf("usage summary: %+v err=%v", sum, err)
	}
	if q := f.queries["usage-summary"]; q != "days=14" {
		t.Fatalf("usage summary query drifted: %q", q)
	}

	// 访问申请：分页 + RSQL 过滤 + 批准（decision_note 只在有值时携带）。
	reqs, err := admin.AccessRequests.List(ctx, PageQuery{Filter: "status==PENDING", Page: 2, Size: 50})
	if err != nil || len(reqs.Data) != 1 || reqs.Data[0].Status != "status" ||
		reqs.Pagination.Total != 1 {
		t.Fatalf("access requests: %+v err=%v", reqs, err)
	}
	if q := f.queries["access-requests"]; !strings.Contains(q, "filter=status%3D%3DPENDING") || strings.Contains(q, "status=PENDING") || !strings.Contains(q, "page=2") {
		t.Fatalf("access requests query drifted: %q", q)
	}
	approved, err := admin.AccessRequests.Approve(ctx, "ar-1", "ok")
	if err != nil || approved.UUID != "uuid" || approved.Role.Code != "code" {
		t.Fatalf("approve access request: %+v err=%v", approved, err)
	}
	if !strings.Contains(f.bodies["ar-approve"], `"decision_note":"ok"`) {
		t.Fatalf("approve body drifted: %s", f.bodies["ar-approve"])
	}

	// 应用分页 + 模板探测/实例化（一次性密钥）。
	apps, err := admin.Applications.List(ctx, PageQuery{Page: 1, Size: 20})
	if err != nil || len(apps.Data) != 1 || apps.Data[0].Protocol != "protocol" {
		t.Fatalf("applications: %+v err=%v", apps, err)
	}
	tv, err := admin.Applications.VerifyTemplate(ctx, "oidc-generic", &TemplateInstantiateRequest{Name: "巡检工作台"})
	if err != nil || !tv.OK || tv.Checks[0].Name != "name" {
		t.Fatalf("verify template: %+v err=%v", tv, err)
	}
	secret, err := admin.Applications.InstantiateTemplate(ctx, "oidc-generic", &TemplateInstantiateRequest{Name: "巡检工作台"})
	if err != nil || secret.ClientSecret != "clientSecret" {
		t.Fatalf("instantiate template: %+v err=%v", secret, err)
	}
	if !strings.Contains(f.bodies["tpl-instantiate"], "巡检工作台") {
		t.Fatalf("instantiate body drifted: %s", f.bodies["tpl-instantiate"])
	}
}

func TestAdminAuthzAndRiskFlow(t *testing.T) {
	f, _, c := newAdminFake(t)
	admin := NewManagementClient(c.Client)
	ctx := context.Background()

	// ABAC 策略分页（信封 + 空间简引）。
	policies, err := admin.Authz.AbacPolicies(ctx, PageQuery{Page: 2, Size: 50})
	if err != nil || len(policies.Data) != 1 || policies.Data[0].Space == nil ||
		policies.Data[0].Space.Code != "code" || policies.Data[0].Effect != "effect" {
		t.Fatalf("abac policies: %+v err=%v", policies, err)
	}

	// 模型绑定 PUT（覆盖式绑定）。
	binding, err := admin.Authz.BindModel(ctx, "sp-1", "abac")
	if err != nil || binding.Model != "model" || binding.InheritedFrom == nil {
		t.Fatalf("bind authz model: %+v err=%v", binding, err)
	}
	if !strings.Contains(f.bodies["model-bind"], `"model":"abac"`) {
		t.Fatalf("bind body drifted: %s", f.bodies["model-bind"])
	}

	// 授权判定调试。
	decision, err := admin.Authz.Check(ctx, &AuthzDecisionCheckRequest{Action: "doc:read", ResourceUUID: "doc-1"})
	if err != nil || decision.Decision != "decision" || decision.Model != "model" {
		t.Fatalf("authz decision: %+v err=%v", decision, err)
	}
	if !strings.Contains(f.bodies["authz-decide"], `"action":"doc:read"`) ||
		!strings.Contains(f.bodies["authz-decide"], `"resource_uuid":"doc-1"`) {
		t.Fatalf("decision body drifted: %s", f.bodies["authz-decide"])
	}

	// 风险画像分页。
	profiles, err := admin.Risk.List(ctx, PageQuery{Size: 20})
	if err != nil || len(profiles.Data) != 1 || profiles.Data[0].RiskLevel != "riskLevel" ||
		profiles.Data[0].Signals[0].Weight != 1 {
		t.Fatalf("risk profiles: %+v err=%v", profiles, err)
	}

	// 离职信号登记 → （桩内同形状）→ 撤销。
	sig, err := admin.Risk.UpsertSignal(ctx, "m-1", &DepartureSignalRequest{
		LastWorkingDate: "2026-10-31", Source: "MANUAL", Note: "HR-42",
	})
	if err != nil || sig.LastWorkingDate != "2026-01-01" || sig.Source != "source" {
		t.Fatalf("upsert departure signal: %+v err=%v", sig, err)
	}
	if !strings.Contains(f.bodies["departure-upsert"], `"last_working_date":"2026-10-31"`) {
		t.Fatalf("departure body drifted: %s", f.bodies["departure-upsert"])
	}
	if err := admin.Risk.DeleteSignal(ctx, "m-1"); err != nil {
		t.Fatalf("delete departure signal: %v", err)
	}
	if f.bearers["departure-delete"] != "Bearer svcToken" {
		t.Fatalf("delete must be authenticated: %q", f.bearers["departure-delete"])
	}

	// 安全摘要（days 显式携带）。
	digest, err := admin.Insights.SecurityDigest(ctx, 7)
	if err != nil || digest.WindowDays != 1 || digest.AlertsTotal != 1 {
		t.Fatalf("security digest: %+v err=%v", digest, err)
	}
	if !strings.Contains(f.bodies["security-digest"], `"days":7`) {
		t.Fatalf("digest body drifted: %s", f.bodies["security-digest"])
	}
}

// intPtr 是可空 int 字面量助手（状态位 0 为合法值，须显式指针）。
func intPtr(v int) *int { return &v }

func TestFixtureRegistrationTokenResp(t *testing.T) {
	var resp RegistrationTokenResponse
	adminFixture(t, "../testdata/wire/admin/RegistrationTokenResp.json", &resp)
	if resp.ID != "id" || resp.Name != "name" || resp.Status != "status" ||
		resp.MaxUses != 1 || resp.UseCount != 1 || resp.ExpiresAt != "2026-01-01T00:00:00Z" {
		t.Errorf("registration token drifted: %+v", resp)
	}
	if len(resp.AllowedScopes) != 1 || resp.AllowedScopes[0] != "allowedScopes" {
		t.Errorf("allowed scopes drifted: %+v", resp.AllowedScopes)
	}
}

func TestFixtureRegistrationTokenSecretResp(t *testing.T) {
	var resp RegistrationTokenSecretResponse
	adminFixture(t, "../testdata/wire/admin/RegistrationTokenSecretResp.json", &resp)
	if resp.ID != "id" || resp.Name != "name" || resp.Token != "token" ||
		resp.MaxUses != 1 || resp.ExpiresAt != "2026-01-01T00:00:00Z" {
		t.Errorf("registration token secret drifted: %+v", resp)
	}
}

func TestAdminRegistrationTokenFlow(t *testing.T) {
	f, _, c := newAdminFake(t)
	admin := NewManagementClient(c.Client)
	ctx := context.Background()

	// 签发（请求体 wire 键 name/max_uses/ttl_hours/allowed_scopes；明文仅此一次）。
	secret, err := admin.RegistrationTokens.Issue(ctx, &RegistrationTokenIssueRequest{
		Name: "WorkBuddy 接入", MaxUses: intPtr(-1), TTLHours: intPtr(24),
		AllowedScopes: []string{"openid", "profile"},
	})
	if err != nil || secret.Token != "token" || secret.MaxUses != 1 {
		t.Fatalf("issue: %+v err=%v", secret, err)
	}
	if !strings.Contains(f.bodies["rt-issue"], `"name":"WorkBuddy 接入"`) ||
		!strings.Contains(f.bodies["rt-issue"], `"max_uses":-1`) ||
		!strings.Contains(f.bodies["rt-issue"], `"ttl_hours":24`) ||
		!strings.Contains(f.bodies["rt-issue"], `"allowed_scopes":["openid","profile"]`) {
		t.Fatalf("issue body drifted: %s", f.bodies["rt-issue"])
	}
	if f.bearers["rt-issue"] != "Bearer svcToken" {
		t.Fatalf("issue must carry machine-token bearer: %q", f.bearers["rt-issue"])
	}

	// 列表（fixture 回放钉形状；不含明文）。
	items, err := admin.RegistrationTokens.List(ctx)
	if err != nil || len(items) != 1 || items[0].ID != "id" || items[0].UseCount != 1 {
		t.Fatalf("list: %+v err=%v", items, err)
	}

	// 吊销（DELETE 路径 + {"success":bool} 响应）。
	ok, err := admin.RegistrationTokens.Revoke(ctx, "rt-1")
	if err != nil || !ok {
		t.Fatalf("revoke: ok=%v err=%v", ok, err)
	}
	if f.bearers["rt-revoke"] != "Bearer svcToken" {
		t.Fatalf("revoke must be authenticated: %q", f.bearers["rt-revoke"])
	}
}
