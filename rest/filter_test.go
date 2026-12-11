package rest

import "testing"

func TestFilterZeroIsEmpty(t *testing.T) {
	if got := (Filter{}).String(); got != "" {
		t.Fatalf("zero filter should render empty, got %q", got)
	}
}

func TestFilterComparators(t *testing.T) {
	got := Filter{}.Eq("name", "prod").Ne("env", "test").Gt("age", "7").Ge("score", "60").Lt("load", "90").Le("quota", "100")
	want := `name==prod;env!=test;age=gt=7;score=ge=60;load=lt=90;quota=le=100`
	if got.String() != want {
		t.Fatalf("comparators: got %s want %s", got.String(), want)
	}
}

func TestFilterIn(t *testing.T) {
	got := Filter{}.In("status", "active", "open")
	if want := "status=in=(active,open)"; got.String() != want {
		t.Fatalf("in: got %s want %s", got.String(), want)
	}
}

func TestFilterQuoting(t *testing.T) {
	cases := []struct {
		value, want string
	}{
		{"plain-1.2_3", "plain-1.2_3"},  // 非保留字符全集，裸写
		{"a b", `"a b"`},                // 空格需引号
		{`he"llo`, `"he\"llo"`},         // 内嵌引号转义
		{`back\slash`, `"back\\slash"`}, // 反斜杠转义
		{"", `""`},                      // 空串需引号
	}
	for _, c := range cases {
		if got := (Filter{}).Eq("f", c.value).String(); got != "f=="+c.want {
			t.Fatalf("quote %q: got %s want f==%s", c.value, got, c.want)
		}
	}
	// in 成员同样走定界逻辑
	if got := (Filter{}).In("tag", "a", "b c").String(); got != `tag=in=(a,"b c")` {
		t.Fatalf("in quoting: got %s", got)
	}
}

func TestFilterImmutable(t *testing.T) {
	base := Filter{}.Eq("a", "1")
	more := base.Eq("b", "2")
	if base.String() != "a==1" {
		t.Fatalf("base mutated: %s", base.String())
	}
	if more.String() != "a==1;b==2" {
		t.Fatalf("derived: %s", more.String())
	}
}
