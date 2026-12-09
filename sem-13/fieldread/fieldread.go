//go:build !solution

package fieldread

import (
	"reflect"
	"unsafe"
)

// ReadUint16 читает экспортируемое поле со счётчиком из структуры.
func ReadUint16(record any, name string) (uint16, bool) {
	v := reflect.ValueOf(record)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return 0, false
	}
	t := v.Type().Elem()
	if t.Kind() != reflect.Struct {
		return 0, false
	}
	f, flag := t.FieldByName(name)
	if !flag || len(f.Index) != 1 || !f.IsExported() || f.Type.Kind() != reflect.Uint16 {
		return 0, false
	}
	ptr := (*uint16)(unsafe.Add(v.UnsafePointer(), f.Offset))
	return *ptr, true
}
