package inspect

import "reflect"

type Info struct {
	Type  string
	Kind  reflect.Kind
	IsNil bool
}
