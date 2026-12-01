//go:build !solution

package querydecode

import "net/url"

func Decode(values url.Values, dst any) error {
	_, _ = values, dst
	panic("TODO: implement Decode")
}
