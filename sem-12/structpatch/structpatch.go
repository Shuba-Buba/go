//go:build !solution

package structpatch

import "reflect"

func Apply(dst any, changes map[string]any) error {
	v := reflect.ValueOf(dst)

	if !v.IsValid() || v.Kind() != reflect.Ptr || v.IsNil() {
		return ErrTarget
	}

	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return ErrTarget
	}

	t := v.Type()
	fields := make(map[string]int)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.IsExported() {
			fields[field.Name] = i
		}
	}

	type assignment struct {
		target reflect.Value
		source reflect.Value
	}

	var to_change []assignment

	for name, value := range changes {
		index, ok := fields[name]
		if !ok {
			return ErrField
		}

		target := v.Field(index)
		source := reflect.ValueOf(value)

		if !source.IsValid() {
			switch target.Kind() {
			case reflect.Ptr, reflect.Slice, reflect.Map,
				reflect.Chan, reflect.Func, reflect.Interface:
				source = reflect.Zero(target.Type())
			default:
				return ErrType
			}
		} else if !source.Type().AssignableTo(target.Type()) {
			return ErrType
		}

		to_change = append(to_change, assignment{
			target: target,
			source: source,
		})
	}

	for _, item := range to_change {
		item.target.Set(item.source)
	}
	return nil
}
