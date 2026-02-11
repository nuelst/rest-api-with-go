package entities

import (
	"time"

	"go-rest-api/internal/core/domain/entities"
	valueobjects "go-rest-api/internal/core/domain/value-objects"
)

type ProductSnapshot struct {
	entities.BaseSnapshot
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

type Product struct {
	entities.BaseEntity
	name  string
	price float64
}

func NewProduct(id valueobjects.ID, name string, price float64, createdAt, updatedAt time.Time) *Product {
	return &Product{
		BaseEntity: entities.NewBaseEntity(id, createdAt, updatedAt),
		name:       name,
		price:      price,
	}
}

func (p *Product) Name() string {
	return p.name
}

func (p *Product) Price() float64 {
	return p.price
}

func (p *Product) UpdateName(name string) {
	p.name = name
	p.Touch()
}

func (p *Product) UpdatePrice(price float64) {
	p.price = price
	p.Touch()
}

func (p *Product) ToSnapshot() ProductSnapshot {
	base := p.ToBaseSnapshot()
	return ProductSnapshot{
		BaseSnapshot: base,
		Name:         p.name,
		Price:        p.price,
	}
}

func ProductFromSnapshot(snapshot ProductSnapshot) (*Product, error) {
	id, err := valueobjects.IDFromString(snapshot.ID)
	if err != nil {
		return nil, err
	}

	createdAt, err := time.Parse(time.RFC3339, snapshot.CreatedAt)
	if err != nil {
		return nil, err
	}

	updatedAt, err := time.Parse(time.RFC3339, snapshot.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return NewProduct(id, snapshot.Name, snapshot.Price, createdAt, updatedAt), nil
}
