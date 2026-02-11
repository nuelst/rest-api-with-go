package usecases

import (
	"go-rest-api/model"
	"go-rest-api/repository"
)

type ProductUseCases struct {
	repository repository.ProductRepository
}

func NewProductUseCases(productRepository repository.ProductRepository) ProductUseCases {
	return ProductUseCases{
		repository: productRepository,
	}
}

func (pu *ProductUseCases) GetProducts() ([]model.Product, error) {
	return pu.repository.GetProducts()
}

func (pu *ProductUseCases) GetProductByID(id int) (*model.Product, error) {
	return pu.repository.GetProductByID(id)
}

func (pu *ProductUseCases) CreateProduct(product model.Product) (int64, error) {
	return pu.repository.CreateProduct(product)
}

func (pu *ProductUseCases) UpdateProduct(id int, product model.Product) error {
	product.ID = id
	return pu.repository.UpdateProduct(product)
}

func (pu *ProductUseCases) SaveProduct(id int, product model.Product) error {
	product.ID = id
	return pu.repository.UpdateProduct(product)
}

func (pu *ProductUseCases) DeleteProduct(id int) error {
	return pu.repository.DeleteProduct(id)
}
