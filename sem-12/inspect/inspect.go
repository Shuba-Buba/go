//go:build !solution

package inspect

import "reflect"

func Describe(value any) Info {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return Info{
			Type:  "<nil>",
			Kind:  reflect.Invalid,
			IsNil: true,
		}
	}

	info := Info{
		Type: v.Type().String(),
		Kind: v.Kind(),
	}

	switch v.Kind() {
	case reflect.Ptr, reflect.Slice, reflect.Map,
		reflect.Chan, reflect.Func, reflect.Interface:
		info.IsNil = v.IsNil()
	default:
		info.IsNil = false
	}

	return info
}
