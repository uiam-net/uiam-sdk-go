package management

type BridgeApplicationMapping struct {
	InstallationUUID string `json:"installation_uuid"`
	Subject          string `json:"subject"`
	ExternalID       string `json:"external_id"`
}

type AdmissionInstallationStats struct {
	InstallationUUID string `json:"installation_uuid"`
	GrantCount       int    `json:"grant_count"`
	RevokeCount      int    `json:"revoke_count"`
	CoveredCount     int    `json:"covered_count"`
	UnchangedCount   int    `json:"unchanged_count"`
}

type AdmissionPreviewRequest struct {
	ApplicationMappings []BridgeApplicationMapping `json:"application_mappings"`
}

type AdmissionApplicationRequest struct {
	PreviewUUID string `json:"preview_uuid"`
}

type AdmissionPreviewResponse struct {
	UUID           string                       `json:"uuid"`
	Scanned        int                          `json:"scanned"`
	GrantCount     int                          `json:"grant_count"`
	RevokeCount    int                          `json:"revoke_count"`
	CoveredCount   int                          `json:"covered_count"`
	UnchangedCount int                          `json:"unchanged_count"`
	Installations  []AdmissionInstallationStats `json:"installations"`
	ExpiresAt      string                       `json:"expires_at"`
}

type AdmissionApplicationResponse struct {
	UUID           string                       `json:"uuid"`
	Scanned        int                          `json:"scanned"`
	GrantCount     int                          `json:"grant_count"`
	RevokeCount    int                          `json:"revoke_count"`
	CoveredCount   int                          `json:"covered_count"`
	UnchangedCount int                          `json:"unchanged_count"`
	Installations  []AdmissionInstallationStats `json:"installations"`
	PreviewUUID    string                       `json:"preview_uuid"`
	AppliedAt      string                       `json:"applied_at"`
	Result         string                       `json:"result"`
}
