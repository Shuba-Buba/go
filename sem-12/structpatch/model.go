package structpatch

import "errors"

var (
	ErrTarget = errors.New("expected non-nil pointer to struct")
	ErrField  = errors.New("unknown or unexported direct field")
	ErrType   = errors.New("value is not assignable to field")
)
