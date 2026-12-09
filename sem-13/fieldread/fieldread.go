//go:build !solution

package fieldread

import (
	"reflect"
	"unsafe"
)

// ReadUint16 читает экспортируемое поле со счётчиком из структуры.
func ReadUint16(record any, name string) (uint16, bool) {
	v := reflect.ValueOf(record)
	if !v.IsValid() || v.Kind() != reflect.Ptr || v.IsNil() {
		return 0, false
	}
	t := v.Type().Elem()
	if t.Kind() != reflect.Struct {
		return 0, false
	}

	field, ok := t.FieldByName(name)
	if !ok ||
		len(field.Index) != 1 ||
		!field.IsExported() ||
		field.Type.Kind() != reflect.Uint16 {
		return 0, false
	}

	address := unsafe.Add(v.UnsafePointer(), field.Offset)
	pointer := (*uint16)(address)
	value := *pointer
	return value, true
}
