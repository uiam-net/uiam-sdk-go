// Package wiretest 提供 wire fixtures 钉形测试的共享助手（与 Kotlin/TS SDK
// 的 wire-fixtures 测试同款纪律）：fixtures 唯一事实源在
// uiam-server/src/test/resources/contract/wire/，由 ConsumerWireSnapshotTest
// 维护；服务端契约变更后按 README「契约同步」节重新拷贝，本组测试必失败于
// 形状漂移。
//
// 放在 internal/ 下：只服务本仓各域包的 _test，不是 SDK 公共面。T 是
// testing.T 的最小面（Helper/Fatalf/Errorf），避免普通包直接依赖 testing。
package wiretest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
)

// T 是测试日志的最小接口（*testing.T 天然满足）。
type T interface {
	Helper()
	Fatalf(format string, args ...any)
	Errorf(format string, args ...any)
}

// Load 读取 fixture 文件原文。
func Load(t T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return raw
}

// UnmarshalStrict 严格解码：DTO 出现 fixture 没有的字段即失败
// （DisallowUnknownFields——Go 结构落后或超前于 wire 都会被抓住）。
func UnmarshalStrict(t T, fixturePath string, target any) {
	t.Helper()
	raw := Load(t, fixturePath)
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		t.Fatalf("strict decode %s failed (DTO drifted from wire fixture): %v", fixturePath, err)
	}
}

// Decode 宽松解码 fixture 到 out（桩回放路径用：只关心取值，不钉全形状）。
func Decode(t T, fixturePath string, out any) {
	t.Helper()
	if err := json.Unmarshal(Load(t, fixturePath), out); err != nil {
		t.Fatalf("unmarshal %s: %v", fixturePath, err)
	}
}

// AssertRoundTripKeys 双向钉形：fixture → 解码 → 再序列化，键集合必须与
// fixture 完全一致（多键 = Go 结构多了 wire 没有的字段；少键 = 漏镜像），
// 且每个 struct 字段的 json tag 必须在 fixture 中有对应键。
func AssertRoundTripKeys(t T, fixturePath string, decoded any) {
	t.Helper()
	var want any
	if err := json.Unmarshal(Load(t, fixturePath), &want); err != nil {
		t.Fatalf("unmarshal fixture %s: %v", fixturePath, err)
	}
	marshaled, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("marshal %s: %v", fixturePath, err)
	}
	var got any
	if err := json.Unmarshal(marshaled, &got); err != nil {
		t.Fatalf("unmarshal marshaled %s: %v", fixturePath, err)
	}
	compareKeySets(t, fixturePath, "$", want, got)
	assertStructTagsInFixture(t, fixturePath, "$", reflect.ValueOf(decoded), want)
}

func assertStructTagsInFixture(t T, fixturePath, path string, rv reflect.Value, want any) {
	t.Helper()
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Struct:
		w, ok := want.(map[string]any)
		if !ok {
			t.Errorf("%s %s: expected JSON object for struct %s, got %T", fixturePath, path, rv.Type().Name(), want)
			return
		}
		rt := rv.Type()
		for i := 0; i < rt.NumField(); i++ {
			sf := rt.Field(i)
			if !sf.IsExported() {
				continue
			}
			tag := sf.Tag.Get("json")
			if tag == "-" {
				continue
			}
			name := strings.Split(tag, ",")[0]
			if sf.Anonymous && name == "" {
				assertStructTagsInFixture(t, fixturePath, path, rv.Field(i), want)
				continue
			}
			if name == "" {
				name = sf.Name
			}
			wv, exists := w[name]
			if !exists {
				t.Errorf("%s %s.%s: Go struct field %s.%s (json:%q) not present in fixture", fixturePath, path, name, rt.Name(), sf.Name, tag)
				continue
			}
			assertStructTagsInFixture(t, fixturePath, path+"."+name, rv.Field(i), wv)
		}
	case reflect.Slice, reflect.Array:
		w, ok := want.([]any)
		if !ok {
			return
		}
		for i := 0; i < rv.Len() && i < len(w); i++ {
			assertStructTagsInFixture(t, fixturePath, fmt.Sprintf("%s[%d]", path, i), rv.Index(i), w[i])
		}
	}
}

func compareKeySets(t T, fixturePath, path string, want, got any) {
	t.Helper()
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			t.Errorf("%s %s: expected JSON object after round-trip, got %T", fixturePath, path, got)
			return
		}
		for k, wv := range w {
			gv, exists := g[k]
			if !exists {
				t.Errorf("%s %s.%s: key present in fixture but missing after marshal round-trip", fixturePath, path, k)
				continue
			}
			compareKeySets(t, fixturePath, path+"."+k, wv, gv)
		}
		for k := range g {
			if _, exists := w[k]; !exists {
				t.Errorf("%s %s.%s: extra key emitted by Go struct not present in fixture", fixturePath, path, k)
			}
		}
	case []any:
		g, ok := got.([]any)
		if !ok {
			t.Errorf("%s %s: expected JSON array after round-trip, got %T", fixturePath, path, got)
			return
		}
		if len(w) != len(g) {
			t.Errorf("%s %s: array length drifted: want %d, got %d", fixturePath, path, len(w), len(g))
			return
		}
		for i := range w {
			compareKeySets(t, fixturePath, fmt.Sprintf("%s[%d]", path, i), w[i], g[i])
		}
	}
}
