package management

type DirectoryScopeRef struct {
	UUID string  `json:"uuid"`
	Code *string `json:"code"`
	Name *string `json:"name"`
}

type DirectoryOrganizationRef struct {
	UUID string  `json:"uuid"`
	Code *string `json:"code"`
	Name string  `json:"name"`
}

type DirectoryPositionResponse struct {
	UUID string `json:"uuid"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type DirectoryLeaderRef struct {
	UUID        string  `json:"uuid"`
	DisplayName *string `json:"display_name"`
}

type DirectoryPositionRef struct {
	UUID *string `json:"uuid"`
	Code *string `json:"code"`
	Name *string `json:"name"`
}

type DirectoryMemberResponse struct {
	UUID                string                    `json:"uuid"`
	Username            string                    `json:"username"`
	DisplayName         *string                   `json:"display_name"`
	PrimaryOrganization *DirectoryOrganizationRef `json:"primary_organization"`
	Position            *DirectoryPositionRef     `json:"position"`
}

type DirectoryAffiliationResponse struct {
	Organization DirectoryOrganizationRef `json:"organization"`
	IsPrimary    bool                     `json:"is_primary"`
	Leader       *DirectoryLeaderRef      `json:"leader"`
}

type DirectoryOrganizationResponse struct {
	UUID      string                    `json:"uuid"`
	Code      *string                   `json:"code"`
	Name      string                    `json:"name"`
	Parent    *DirectoryOrganizationRef `json:"parent"`
	Leader    *DirectoryLeaderRef       `json:"leader"`
	SortOrder int                       `json:"sort_order"`
}

type DirectoryMemberDetailResponse struct {
	Member       DirectoryMemberResponse        `json:"member"`
	Affiliations []DirectoryAffiliationResponse `json:"affiliations"`
}

type DirectorySelfResponse struct {
	Tenant       DirectoryScopeRef              `json:"tenant"`
	Space        DirectoryScopeRef              `json:"space"`
	Member       DirectoryMemberResponse        `json:"member"`
	Affiliations []DirectoryAffiliationResponse `json:"affiliations"`
}
