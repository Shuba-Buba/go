//go:build !solution

package structpatch

func Apply(dst any, changes map[string]any) error {
	_, _ = dst, changes
	panic("TODO: implement Apply")
}
