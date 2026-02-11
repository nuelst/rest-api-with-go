package usecases

import (
	"context"

	"go-rest-api/internal/product/app/ports/inbound"
	"go-rest-api/internal/product/domain/errors"
	"go-rest-api/internal/product/domain/repositories"
)

type UpdateProductUseCase struct {
	repository repositories.ProductRepository
}

func NewUpdateProductUseCase(repository repositories.ProductRepository) *UpdateProductUseCase {
	return &UpdateProductUseCase{
		repository: repository,
	}
}

func (uc *UpdateProductUseCase) Execute(ctx context.Context, input inbound.UpdateProductInput) (inbound.UpdateProductOutput, error) {
	if input.Name == "" {
		return inbound.UpdateProductOutput{}, errors.ProductNameRequiredError()
	}

	if input.Price < 0 {
		return inbound.UpdateProductOutput{}, errors.ProductPriceInvalidError()
	}

	product, err := uc.repository.FindByID(ctx, input.ID)
	if err != nil {
		return inbound.UpdateProductOutput{}, err
	}

	if product == nil {
		return inbound.UpdateProductOutput{}, errors.ProductNotFoundError(input.ID)
	}

	product.UpdateName(input.Name)
	product.UpdatePrice(input.Price)

	if err := uc.repository.Update(ctx, product); err != nil {
		return inbound.UpdateProductOutput{}, err
	}

	return inbound.UpdateProductOutput{
		Product: product.ToSnapshot(),
	}, nil
}
