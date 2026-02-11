package valueobjects

import "errors"

var (
	ErrEmptyID   = errors.New("id cannot be empty")
	ErrInvalidID = errors.New("invalid id format")
)
