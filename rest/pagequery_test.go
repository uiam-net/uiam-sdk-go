package rest

import (
	"net/url"
	"testing"
)

func TestPageQueryValuesOmitsZeroFields(t *testing.T) {
	if got := (PageQuery{}).Values(); len(got) != 0 {
		t.Fatalf("zero query should send nothing, got %v", got)
	}
	pq := PageQuery{Page: 2, Size: 50, Sort: "-created_at", Q: "neo", Filter: `name=="prod"`}
	want := url.Values{
		"page":   []string{"2"},
		"size":   []string{"50"},
		"sort":   []string{"-created_at"},
		"q":      []string{"neo"},
		"filter": []string{`name=="prod"`},
	}
	if got := pq.Values().Encode(); got != want.Encode() {
		t.Fatalf("values: got %s want %s", got, want.Encode())
	}
}

func TestPageQueryWithFilterDSL(t *testing.T) {
	f := Filter{}.Eq("name", "prod").In("status", "active", "open")
	pq := PageQuery{Page: 1, Filter: f.String()}
	want := url.Values{
		"page":   []string{"1"},
		"filter": []string{`name==prod;status=in=(active,open)`},
	}
	if got := pq.Values().Encode(); got != want.Encode() {
		t.Fatalf("dsl: got %s want %s", got, want.Encode())
	}
}
