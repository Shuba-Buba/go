//go:build !solution

package memlayout

import (
	"reflect"
)

// Describe описывает раскладку структуры.
func Describe(record any) (Layout, bool) {
	if record == nil {
		return Layout{}, false
	}
	t := reflect.TypeOf(record)
	if t.Kind() != reflect.Struct {
		return Layout{}, false
	}
	fields := []Field{}
	var sum uintptr
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		fields = append(fields, Field{
			Name:   f.Name,
			Offset: f.Offset,
			Size:   f.Type.Size(),
		})
		sum += f.Type.Size()
	}
	return Layout{
		Size:    t.Size(),
		Align:   t.Align(),
		Fields:  fields,
		Padding: t.Size() - sum,
	}, true
}
