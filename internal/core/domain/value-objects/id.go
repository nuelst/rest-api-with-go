package valueobjects

import (
	"github.com/google/uuid"
)

type ID struct {
	value string
}

func NewID() ID {
	return ID{value: uuid.New().String()}
}

func IDFromString(s string) (ID, error) {
	if s == "" {
		return ID{}, ErrEmptyID
	}
	_, err := uuid.Parse(s)
	if err != nil {
		return ID{}, ErrInvalidID
	}
	return ID{value: s}, nil
}

func (id ID) String() string {
	return id.value
}

func (id ID) Value() string {
	return id.value
}

func (id ID) IsZero() bool {
	return id.value == ""
}
