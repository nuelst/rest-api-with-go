package usecases

import (
	"context"

	"go-rest-api/internal/product/app/ports/inbound"
	"go-rest-api/internal/product/domain/errors"
	"go-rest-api/internal/product/domain/repositories"
)

type GetProductByIDUseCase struct {
	repository repositories.ProductRepository
}

func NewGetProductByIDUseCase(repository repositories.ProductRepository) *GetProductByIDUseCase {
	return &GetProductByIDUseCase{
		repository: repository,
	}
}

func (uc *GetProductByIDUseCase) Execute(ctx context.Context, input inbound.GetProductByIDInput) (inbound.GetProductByIDOutput, error) {
	product, err := uc.repository.FindByID(ctx, input.ID)
	if err != nil {
		return inbound.GetProductByIDOutput{}, err
	}

	if product == nil {
		return inbound.GetProductByIDOutput{}, errors.ProductNotFoundError(input.ID)
	}

	return inbound.GetProductByIDOutput{
		Product: product.ToSnapshot(),
	}, nil
}
