package entities

import (
	"time"

	valueobjects "go-rest-api/internal/core/domain/value-objects"
)

type BaseSnapshot struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type BaseEntity struct {
	id        valueobjects.ID
	createdAt time.Time
	updatedAt time.Time
}

func NewBaseEntity(id valueobjects.ID, createdAt, updatedAt time.Time) BaseEntity {
	return BaseEntity{
		id:        id,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (e *BaseEntity) ID() valueobjects.ID {
	return e.id
}

func (e *BaseEntity) CreatedAt() time.Time {
	return e.createdAt
}

func (e *BaseEntity) UpdatedAt() time.Time {
	return e.updatedAt
}

func (e *BaseEntity) Touch() {
	e.updatedAt = time.Now()
}

func (e *BaseEntity) ToBaseSnapshot() BaseSnapshot {
	return BaseSnapshot{
		ID:        e.id.String(),
		CreatedAt: e.createdAt.Format(time.RFC3339),
		UpdatedAt: e.updatedAt.Format(time.RFC3339),
	}
}
