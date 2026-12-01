package querydecode

import "errors"

var (
	ErrTarget  = errors.New("expected non-nil pointer to struct")
	ErrSchema  = errors.New("invalid query schema")
	ErrUnknown = errors.New("unknown query parameter")
	ErrValue   = errors.New("invalid query value")
)
