package admin

import (
	"github.com/uiam-net/uiam-sdk-go/rest"

	"context"
	"net/http"
)

// ---- 空间（uiam-core SpaceController）----

// SpaceResponse 是 GET /admv1/spaces 分页元素（fixtures admin/SpaceResp.json；
// 消费方靠 tenant_id 反查租户 uuid 作为组织创建入参）。
type SpaceResponse struct {
	ID                      string `json:"id"`
	Code                    string `json:"code"`
	Name                    string `json:"name"`
	TenantID                string `json:"tenant_id"`
	Description             string `json:"description"`
	Status                  int    `json:"status"`
	CreatedAt               string `json:"created_at"`
	UpdatedAt               string `json:"updated_at"`
	Type                    string `json:"type"` // project, department, team（保留字段）
	Mode                    string `json:"mode"` // eiam | ciam
	Protection              string `json:"protection"`
	Tier                    string `json:"tier"` // system/tenant/workspace/resource
	UserCount               int    `json:"user_count"`
	AppCount                int    `json:"app_count"`
	PasskeyEnabled          bool   `json:"passkey_enabled"`
	PasskeyRpID             string `json:"passkey_rp_id"`
	PasskeyRpName           string `json:"passkey_rp_name"`
	PasskeyRpOrigin         string `json:"passkey_rp_origin"`
	PasskeyTimeout          *int   `json:"passkey_timeout"`
	PasskeyUserVerification string `json:"passkey_user_verification"`
	PasskeyAttestation      string `json:"passkey_attestation"`
}

// SpaceCreateRequest 是 POST /admv1/spaces 的请求体（tier 为创建期属性，
// system/tenant/workspace/resource；无 tier 变更端点，PUT 只改 name/description）。
type SpaceCreateRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Mode        string `json:"mode"` // eiam | ciam，缺省 eiam
	Description string `json:"description,omitempty"`
	Protection  string `json:"protection,omitempty"` // CUSTOM（缺省）/SYSTEM
	Tier        string `json:"tier,omitempty"`       // 缺省 tenant
}

// Spaces GET /admv1/spaces（标准分页；filter=code=={code} 可反查空间，
// 从 tenant_id 取租户 uuid 作为组织创建入参）。
func (n *AdminNamespace) Spaces(ctx context.Context, pq rest.PageQuery) (*rest.PageResult[SpaceResponse], error) {
	var resp rest.PageResult[SpaceResponse]
	if err := n.c.Do(ctx, http.MethodGet, "/admv1/spaces", pq.Values(), nil, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateSpace POST /admv1/spaces（tenant:space:create；code 租户内唯一，
// 重码 400 validation_error；配额不足 400 quota_exceeded）。
func (n *AdminNamespace) CreateSpace(ctx context.Context, req *SpaceCreateRequest) (*SpaceResponse, error) {
	var resp SpaceResponse
	if err := n.c.Do(ctx, http.MethodPost, "/admv1/spaces", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
