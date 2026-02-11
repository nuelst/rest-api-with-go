package inbound

import "go-rest-api/internal/product/domain/entities"

type GetProductsInput struct{}

type GetProductsOutput struct {
	Products []entities.ProductSnapshot
}

type GetProductByIDInput struct {
	ID string
}

type GetProductByIDOutput struct {
	Product entities.ProductSnapshot
}

type CreateProductInput struct {
	Name  string
	Price float64
}

type CreateProductOutput struct {
	Product entities.ProductSnapshot
}

type UpdateProductInput struct {
	ID    string
	Name  string
	Price float64
}

type UpdateProductOutput struct {
	Product entities.ProductSnapshot
}

type DeleteProductInput struct {
	ID string
}

type DeleteProductOutput struct{}

type ProductUseCases interface {
	GetProducts(ctx GetProductsInput) (GetProductsOutput, error)
	GetProductByID(ctx GetProductByIDInput) (GetProductByIDOutput, error)
	CreateProduct(ctx CreateProductInput) (CreateProductOutput, error)
	UpdateProduct(ctx UpdateProductInput) (UpdateProductOutput, error)
	DeleteProduct(ctx DeleteProductInput) (DeleteProductOutput, error)
}
