package structpatch

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

type Port int
type Embedded struct{ Promoted string }
type Settings struct {
	Embedded
	Name    string
	Port    Port
	Extra   any
	Pointer *int
	Items   []int
	secret  string
}
type message string

func (m message) String() string { return string(m) }

func TestApply(t *testing.T) {
	number := 7
	values := []int{1, 2}
	dst := Settings{Name: "old", Port: 80, Pointer: &number, secret: "kept"}
	changes := map[string]any{"Name": "new", "Port": Port(8080), "Extra": 42, "Items": values}
	if err := Apply(&dst, changes); err != nil {
		t.Fatal(err)
	}
	if dst.Name != "new" || dst.Port != 8080 || dst.Extra != 42 || dst.secret != "kept" {
		t.Fatalf("unexpected settings: %+v", dst)
	}
	dst.Items[0] = 9
	if values[0] != 9 || len(changes) != 4 {
		t.Fatal("assignment must preserve slice sharing and input map")
	}
	if err := Apply(&dst, map[string]any{"Pointer": nil, "Extra": nil, "Items": nil}); err != nil {
		t.Fatal(err)
	}
	if dst.Pointer != nil || dst.Extra != nil || dst.Items != nil {
		t.Fatal("nil was not assigned")
	}
	var text *string
	if err := Apply(&dst, map[string]any{"Extra": text}); err != nil {
		t.Fatal(err)
	}
	if reflect.TypeOf(dst.Extra) != reflect.TypeOf(text) {
		t.Fatal("typed nil lost its type")
	}
	var target struct{ Writer fmt.Stringer }
	if err := Apply(&target, map[string]any{"Writer": message("hello")}); err != nil {
		t.Fatal(err)
	}
	if target.Writer.String() != "hello" {
		t.Fatal("interface assignment failed")
	}
}

func TestAtomicErrors(t *testing.T) {
	cases := []struct {
		key   string
		value any
		want  error
	}{
		{"Port", 8080, ErrType},
		{"Port", int64(80), ErrType},
		{"Port", nil, ErrType},
		{"Name", 1, ErrType},
		{"Pointer", (*string)(nil), ErrType},
		{"Missing", 1, ErrField},
		{"secret", "changed", ErrField},
		{"Promoted", "changed", ErrField},
	}
	for _, test := range cases {
		t.Run(
			test.key+fmt.Sprint(test.value),
			func(t *testing.T) {
				for i := 0; i < 10; i++ {
					dst := Settings{Name: "old", Port: 80, secret: "kept"}
					before := dst
					err := Apply(&dst, map[string]any{"Name": "new", test.key: test.value})
					if !errors.Is(err, test.want) || !reflect.DeepEqual(dst, before) {
						t.Fatalf("partial patch: dst=%+v err=%v", dst, err)
					}
				}
			},
		)
	}
}

func TestTargetsAndEmbedded(t *testing.T) {
	var nilPointer *Settings
	pointer := &Settings{}
	for _, dst := range []any{nil, 1, Settings{}, nilPointer, &pointer} {
		if err := Apply(dst, nil); !errors.Is(err, ErrTarget) {
			t.Fatalf("Apply(%T) = %v", dst, err)
		}
	}
	dst := Settings{}
	if err := Apply(&dst, nil); err != nil {
		t.Fatal(err)
	}
	if err := Apply(&dst, map[string]any{"Embedded": Embedded{"direct"}}); err != nil || dst.Promoted != "direct" {
		t.Fatalf("embedded field: %+v %v", dst, err)
	}
}
