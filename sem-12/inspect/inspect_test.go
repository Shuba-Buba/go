package inspect

import (
	"reflect"
	"testing"
)

type Age int

func TestDescribe(t *testing.T) {
	var pointer *int
	var wrapped any = pointer
	cases := []struct {
		name  string
		input any
		want  Info
	}{
		{"nil", nil, Info{"<nil>", reflect.Invalid, true}},
		{"number", 42, Info{"int", reflect.Int, false}},
		{"named", Age(20), Info{"inspect.Age", reflect.Int, false}},
		{"pointer", wrapped, Info{"*int", reflect.Ptr, true}},
		{"nil slice", []int(nil), Info{"[]int", reflect.Slice, true}},
		{"empty slice", []int{}, Info{"[]int", reflect.Slice, false}},
		{"nil map", map[string]int(nil), Info{"map[string]int", reflect.Map, true}},
		{"map", map[string]int{}, Info{"map[string]int", reflect.Map, false}},
		{"nil channel", (chan int)(nil), Info{"chan int", reflect.Chan, true}},
		{"nil function", (func())(nil), Info{"func()", reflect.Func, true}},
		{"string", "", Info{"string", reflect.String, false}},
		{"array", [0]int{}, Info{"[0]int", reflect.Array, false}},
		{"struct", struct{ Value int }{}, Info{"struct { Value int }", reflect.Struct, false}},
		{"function", func() {}, Info{"func()", reflect.Func, false}},
	}
	for _, test := range cases {
		t.Run(
			test.name,
			func(t *testing.T) {
				if got := Describe(test.input); got != test.want {
					t.Fatalf("Describe(%T) = %+v, want %+v", test.input, got, test.want)
				}
			},
		)
	}
}
