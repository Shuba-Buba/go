package fieldtags

import (
	"errors"
	"reflect"
)

var ErrInput = errors.New("expected a struct or non-nil pointer to struct")

type Field struct {
	GoName string
	Name   string
	Type   reflect.Type
}
