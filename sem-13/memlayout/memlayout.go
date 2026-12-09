//go:build !solution

package memlayout

import "reflect"

// Describe описывает раскладку структуры.
func Describe(record any) (Layout, bool) {
	t := reflect.TypeOf(record)
	if t == nil || t.Kind() != reflect.Struct {
		return Layout{}, false
	}

	layout := Layout{
		Size:   t.Size(),
		Align:  t.Align(),
		Fields: make([]Field, 0, t.NumField()),
	}
	var fieldsSize uintptr
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		size := field.Type.Size()
		layout.Fields = append(layout.Fields, Field{
			Name:   field.Name,
			Offset: field.Offset,
			Size:   size,
		})
		fieldsSize += size
	}
	layout.Padding = layout.Size - fieldsSize

	return layout, true
}
