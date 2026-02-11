package usecases

import (
	"context"
	"time"

	valueobjects "go-rest-api/internal/core/domain/value-objects"
	"go-rest-api/internal/product/app/ports/inbound"
	"go-rest-api/internal/product/domain/entities"
	"go-rest-api/internal/product/domain/errors"
	"go-rest-api/internal/product/domain/repositories"
)

type CreateProductUseCase struct {
	repository repositories.ProductRepository
}

func NewCreateProductUseCase(repository repositories.ProductRepository) *CreateProductUseCase {
	return &CreateProductUseCase{
		repository: repository,
	}
}

func (uc *CreateProductUseCase) Execute(ctx context.Context, input inbound.CreateProductInput) (inbound.CreateProductOutput, error) {
	if input.Name == "" {
		return inbound.CreateProductOutput{}, errors.ProductNameRequiredError()
	}

	if input.Price < 0 {
		return inbound.CreateProductOutput{}, errors.ProductPriceInvalidError()
	}

	now := time.Now()
	id := valueobjects.NewID()
	product := entities.NewProduct(id, input.Name, input.Price, now, now)

	if err := uc.repository.Create(ctx, product); err != nil {
		return inbound.CreateProductOutput{}, err
	}

	return inbound.CreateProductOutput{
		Product: product.ToSnapshot(),
	}, nil
}
