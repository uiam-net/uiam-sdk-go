package management_test

import (
	"github.com/uiam-net/uiam-sdk-go/internal/wiretest"
	. "github.com/uiam-net/uiam-sdk-go/management"

	"testing"
)

// 身份源管理面 wire fixtures 严格解码（DisallowUnknownFields）：DTO 与
// testdata/wire/admin/ 下四个 fixture 逐键钉死，形状漂移即红。
// fixtures 唯一事实源在 uiam-server 的 contract/wire/admin/（README「契约同步」）。
func TestIdentitySourceWireFixturesStrictDecode(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		target func() any
	}{
		{"IdentitySourceCreateReq", "../testdata/wire/admin/IdentitySourceCreateReq.json", func() any { return new(IdentitySourceCreateRequest) }},
		{"IdentitySourceUpdateReq", "../testdata/wire/admin/IdentitySourceUpdateReq.json", func() any { return new(IdentitySourceUpdateRequest) }},
		{"IdentitySourceResp", "../testdata/wire/admin/IdentitySourceResp.json", func() any { return new(IdentitySourceResponse) }},
		{"IdentitySourceRotateSecretResp", "../testdata/wire/admin/IdentitySourceRotateSecretResp.json", func() any { return new(IdentitySourceRotateSecretResponse) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wiretest.UnmarshalStrict(t, tc.path, tc.target())
		})
	}
}
