package usecases

import (
	"context"

	"go-rest-api/internal/product/app/ports/inbound"
	"go-rest-api/internal/product/domain/entities"
	"go-rest-api/internal/product/domain/repositories"
)

type GetProductsUseCase struct {
	repository repositories.ProductRepository
}

func NewGetProductsUseCase(repository repositories.ProductRepository) *GetProductsUseCase {
	return &GetProductsUseCase{
		repository: repository,
	}
}

func (uc *GetProductsUseCase) Execute(ctx context.Context, input inbound.GetProductsInput) (inbound.GetProductsOutput, error) {
	products, err := uc.repository.FindAll(ctx)
	if err != nil {
		return inbound.GetProductsOutput{}, err
	}

	snapshots := make([]entities.ProductSnapshot, 0, len(products))
	for _, product := range products {
		snapshots = append(snapshots, product.ToSnapshot())
	}

	return inbound.GetProductsOutput{
		Products: snapshots,
	}, nil
}
