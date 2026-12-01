//go:build !solution

package fieldtags

import (
	"reflect"
	"strings"
)

func Fields(value any, tag string) ([]Field, error) {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return nil, ErrInput
	}

	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, ErrInput
		}
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return nil, ErrInput
	}

	t := v.Type()
	var fields []Field

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		name := field.Name
		if tag != "" {
			tagName, _, _ := strings.Cut(field.Tag.Get(tag), ",")
			if tagName == "-" {
				continue
			}
			if tagName != "" {
				name = tagName
			}
		}

		fields = append(fields, Field{
			GoName: field.Name,
			Name:   name,
			Type:   field.Type,
		})
	}

	return fields, nil
}
