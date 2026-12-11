package agent

import (
	"context"
	"net/http"
)

// ---- RAG 授权过滤（Pre-filter 谓词下推 + Post-filter 候选精筛）----

// RagSearchFilterRequest 是 POST /v1/authz/rag/search-filter 的请求体。
type RagSearchFilterRequest struct {
	SubjectMembershipUUID string `json:"subject_membership_uuid,omitempty"`
	AgentUUID             string `json:"agent_uuid,omitempty"`
	SpaceUUID             string `json:"space_uuid,omitempty"`
	Action                string `json:"action,omitempty"`
	ObjectType            string `json:"object_type,omitempty"`
	MaxDataClassification string `json:"max_data_classification,omitempty"`
}

// RagSearchFilterResponse 镜像 RagSearchFilterResp。
type RagSearchFilterResponse struct {
	TenantCode                  string         `json:"tenant_code"`
	SpaceUUID                   string         `json:"space_uuid,omitempty"`
	Allowed                     bool           `json:"allowed"`
	DataScope                   string         `json:"data_scope"`
	AllowedOrgIDs               []string       `json:"allowed_org_ids"`
	AllowedRoleCodes            []string       `json:"allowed_role_codes"`
	MaxClassification           string         `json:"max_classification,omitempty"`
	AllowedClassificationLevels []string       `json:"allowed_classification_levels"`
	RebacObjectIDs              []string       `json:"rebac_object_ids,omitempty"`
	FilterPredicate             map[string]any `json:"filter_predicate"`
}

// RagDocumentCandidate 是 RAG Post-filter 候选文档元数据。
type RagDocumentCandidate struct {
	DocumentID             string   `json:"document_id"`
	SpaceUUID              string   `json:"space_uuid,omitempty"`
	OrgUUID                string   `json:"org_uuid,omitempty"`
	OwnerMembershipUUID    string   `json:"owner_membership_uuid,omitempty"`
	Classification         string   `json:"classification,omitempty"`
	AllowedMembershipUUIDs []string `json:"allowed_membership_uuids,omitempty"`
	AllowedRoleCodes       []string `json:"allowed_role_codes,omitempty"`
}

// RagFilterDocumentsRequest 是 POST /v1/authz/rag/filter-documents 的请求体。
type RagFilterDocumentsRequest struct {
	SubjectMembershipUUID string                 `json:"subject_membership_uuid,omitempty"`
	AgentUUID             string                 `json:"agent_uuid,omitempty"`
	SpaceUUID             string                 `json:"space_uuid,omitempty"`
	Action                string                 `json:"action,omitempty"`
	ObjectType            string                 `json:"object_type,omitempty"`
	MaxDataClassification string                 `json:"max_data_classification,omitempty"`
	Documents             []RagDocumentCandidate `json:"documents"`
}

// RagFilterDocumentsResponse 镜像 RagFilterDocumentsResp。
type RagFilterDocumentsResponse struct {
	AllowedDocumentIDs []string `json:"allowed_document_ids"`
	DeniedDocumentIDs  []string `json:"denied_document_ids"`
	TotalInput         int      `json:"total_input"`
	TotalAllowed       int      `json:"total_allowed"`
}

// RagSearchFilter POST /v1/authz/rag/search-filter：RAG Pre-filter 谓词下推。
func (n *AgentNamespace) RagSearchFilter(ctx context.Context, req *RagSearchFilterRequest) (*RagSearchFilterResponse, error) {
	var resp RagSearchFilterResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/authz/rag/search-filter", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RagFilterDocuments POST /v1/authz/rag/filter-documents：RAG Post-filter 候选文档精筛。
func (n *AgentNamespace) RagFilterDocuments(ctx context.Context, req *RagFilterDocumentsRequest) (*RagFilterDocumentsResponse, error) {
	var resp RagFilterDocumentsResponse
	if err := n.c.Do(ctx, http.MethodPost, "/v1/authz/rag/filter-documents", nil, req, &resp, true); err != nil {
		return nil, err
	}
	return &resp, nil
}
