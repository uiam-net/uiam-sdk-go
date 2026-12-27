package management

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	"testing"
)

func TestDirectoryOrganizationRef(t *testing.T) {
	const file = "../testdata/wire/directory/DirectoryOrganizationRef.json"
	var v DirectoryOrganizationRef
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestDirectoryPositionResponse(t *testing.T) {
	const file = "../testdata/wire/directory/DirectoryPositionResp.json"
	var v DirectoryPositionResponse
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestDirectoryLeaderRef(t *testing.T) {
	const file = "../testdata/wire/directory/DirectoryLeaderRef.json"
	var v DirectoryLeaderRef
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestDirectoryPositionRef(t *testing.T) {
	const file = "../testdata/wire/directory/DirectoryPositionRef.json"
	var v DirectoryPositionRef
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestDirectoryMemberResponse(t *testing.T) {
	const file = "../testdata/wire/directory/DirectoryMemberResp.json"
	var v DirectoryMemberResponse
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestDirectoryAffiliationResponse(t *testing.T) {
	const file = "../testdata/wire/directory/DirectoryAffiliationResp.json"
	var v DirectoryAffiliationResponse
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestDirectoryOrganizationResponse(t *testing.T) {
	const file = "../testdata/wire/directory/DirectoryOrganizationResp.json"
	var v DirectoryOrganizationResponse
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestDirectoryMemberDetailResponse(t *testing.T) {
	const file = "../testdata/wire/directory/DirectoryMemberDetailResp.json"
	var v DirectoryMemberDetailResponse
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestDirectorySelfResponse(t *testing.T) {
	const file = "../testdata/wire/directory/DirectorySelfResp.json"
	var v DirectorySelfResponse
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}
