package usecases

import (
	"context"

	"go-rest-api/internal/product/app/ports/inbound"
	"go-rest-api/internal/product/domain/errors"
	"go-rest-api/internal/product/domain/repositories"
)

type DeleteProductUseCase struct {
	repository repositories.ProductRepository
}

func NewDeleteProductUseCase(repository repositories.ProductRepository) *DeleteProductUseCase {
	return &DeleteProductUseCase{
		repository: repository,
	}
}

func (uc *DeleteProductUseCase) Execute(ctx context.Context, input inbound.DeleteProductInput) (inbound.DeleteProductOutput, error) {
	product, err := uc.repository.FindByID(ctx, input.ID)
	if err != nil {
		return inbound.DeleteProductOutput{}, err
	}

	if product == nil {
		return inbound.DeleteProductOutput{}, errors.ProductNotFoundError(input.ID)
	}

	if err := uc.repository.Delete(ctx, input.ID); err != nil {
		return inbound.DeleteProductOutput{}, err
	}

	return inbound.DeleteProductOutput{}, nil
}
