package querydecode

import (
	"errors"
	"net/url"
	"reflect"
	"testing"
)

type Limit int8
type Label string
type Labels []Label

type Filter struct {
	Limit   Limit  `query:"max"`
	Exact   bool   `query:"x"`
	Labels  Labels `query:"l"`
	Page    *int
	Ignored map[string]int `query:"-"`
	private chan int
}

func TestDecode(t *testing.T) {
	oldPage := 9
	filter := Filter{Limit: 10, Page: &oldPage, Labels: Labels{"old"}}
	values := url.Values{"max": {"3"}, "x": {"true"}, "l": {"go", "sql"}, "page": {"2"}}
	snapshot := url.Values{"max": {"3"}, "x": {"true"}, "l": {"go", "sql"}, "page": {"2"}}
	if err := Decode(values, &filter); err != nil {
		t.Fatal(err)
	}
	if filter.Limit != 3 || !filter.Exact || !reflect.DeepEqual(filter.Labels, Labels{"go", "sql"}) {
		t.Fatalf("unexpected filter: %+v", filter)
	}
	if filter.Page == &oldPage || *filter.Page != 2 || oldPage != 9 {
		t.Fatal("pointer must be replaced without changing previous pointee")
	}
	if !reflect.DeepEqual(values, snapshot) {
		t.Fatal("source values changed")
	}
	filter.Labels[0] = "changed"
	if values["l"][0] != "go" {
		t.Fatal("result shares query storage")
	}
	if err := Decode(nil, &filter); err != nil || filter.Limit != 3 {
		t.Fatalf("defaults: %+v %v", filter, err)
	}
}

func TestAtomicFailures(t *testing.T) {
	cases := []struct {
		name   string
		values url.Values
		want   error
	}{
		{"overflow", url.Values{"max": {"128"}, "x": {"true"}, "page": {"2"}}, ErrValue},
		{"syntax", url.Values{"max": {"abc"}, "l": {"new"}, "page": {"2"}}, ErrValue},
		{"bool", url.Values{"max": {"3"}, "x": {"maybe"}}, ErrValue},
		{"repeated scalar", url.Values{"max": {"1", "2"}, "l": {"new"}}, ErrValue},
		{"no values", url.Values{"page": nil, "max": {"2"}}, ErrValue},
		{"unknown", url.Values{"other": {"1"}, "max": {"2"}, "page": {"2"}}, ErrUnknown},
	}
	for _, test := range cases {
		t.Run(
			test.name,
			func(t *testing.T) {
				for i := 0; i < 10; i++ {
					page := 9
					labels := Labels{"old"}
					filter := Filter{Limit: 10, Page: &page, Labels: labels}
					err := Decode(test.values, &filter)
					if !errors.Is(err, test.want) || filter.Limit != 10 || filter.Exact ||
						filter.Page != &page || page != 9 || !reflect.DeepEqual(labels, Labels{"old"}) ||
						!reflect.DeepEqual(filter.Labels, labels) {
						t.Fatalf("partial decode: %+v, page=%d, err=%v", filter, page, err)
					}
				}
			},
		)
	}
}

func TestSchemaAndTarget(t *testing.T) {
	var nilFilter *Filter
	pointer := &Filter{}
	for _, value := range []any{nil, Filter{}, nilFilter, &pointer, new(int)} {
		if err := Decode(nil, value); !errors.Is(err, ErrTarget) {
			t.Fatalf("target %T: %v", value, err)
		}
	}
	badSchemas := []any{
		&struct {
			A int `query:"x"`
			B int `query:"x"`
		}{},
		&struct{ A map[string]int }{},
		&struct{ A **int }{},
		&struct{ A []*int }{},
		&struct{ A struct{ Value int } }{},
	}
	for _, target := range badSchemas {
		if err := Decode(nil, target); !errors.Is(err, ErrSchema) {
			t.Fatalf("schema %T: %v", target, err)
		}
	}
}

func TestKindsAndNilPointer(t *testing.T) {
	type Word string
	var dst struct {
		Text    Word
		Enabled bool
		Numbers []int16
		Ptr     *bool
		Big     int64
		Native  int
		Short   int32
	}
	values := url.Values{
		"text": {""}, "enabled": {"1"}, "numbers": {"-32768", "32767"},
		"ptr": {"false"}, "big": {"9223372036854775807"}, "native": {"-1"}, "short": {"-2147483648"},
	}
	if err := Decode(values, &dst); err != nil {
		t.Fatal(err)
	}
	if dst.Text != "" || !dst.Enabled || dst.Ptr == nil || *dst.Ptr ||
		!reflect.DeepEqual(dst.Numbers, []int16{-32768, 32767}) ||
		dst.Big != 9223372036854775807 || dst.Native != -1 || dst.Short != -2147483648 {
		t.Fatalf("unexpected values: %+v", dst)
	}
	before := append([]int16(nil), dst.Numbers...)
	if err := Decode(url.Values{"numbers": {"1", "40000"}}, &dst); !errors.Is(err, ErrValue) ||
		!reflect.DeepEqual(dst.Numbers, before) {
		t.Fatalf("slice overflow changed target: %+v %v", dst, err)
	}
}
