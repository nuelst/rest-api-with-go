package app

import (
	"go-rest-api/internal/core/app"
	"go-rest-api/internal/product/domain/repositories"
)

type ProductRepositoryBundle struct {
	ProductRepo repositories.ProductRepository
}

type ProductUnitOfWork = app.BaseUnitOfWork[ProductRepositoryBundle]
