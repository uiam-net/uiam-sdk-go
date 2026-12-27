package management

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	"testing"
)

func TestAdmissionPreviewRequest(t *testing.T) {
	const file = "../testdata/wire/admin/AdmissionPreviewReq.json"
	var v AdmissionPreviewRequest
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestAdmissionApplicationRequest(t *testing.T) {
	const file = "../testdata/wire/admin/AdmissionApplicationReq.json"
	var v AdmissionApplicationRequest
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestAdmissionPreviewResponse(t *testing.T) {
	const file = "../testdata/wire/admin/AdmissionPreviewResp.json"
	var v AdmissionPreviewResponse
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}

func TestAdmissionApplicationResponse(t *testing.T) {
	const file = "../testdata/wire/admin/AdmissionApplicationResp.json"
	var v AdmissionApplicationResponse
	wiretest.UnmarshalStrict(t, file, &v)
	wiretest.AssertRoundTripKeys(t, file, v)
}
