//go:build !solution

package fieldtags

func Fields(value any, tag string) ([]Field, error) {
	_, _ = value, tag
	panic("TODO: implement Fields")
}
