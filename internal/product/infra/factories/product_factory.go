package factories

import (
	"database/sql"

	usecases "go-rest-api/internal/product/app/use-cases"
	"go-rest-api/internal/product/infra/db/postgres"
	"go-rest-api/internal/product/infra/http"
)

func NewProductController(db *sql.DB) *http.ProductController {
	repository := postgres.NewProductRepository(db)

	getProductsUseCase := usecases.NewGetProductsUseCase(repository)
	getProductByIDUseCase := usecases.NewGetProductByIDUseCase(repository)
	createProductUseCase := usecases.NewCreateProductUseCase(repository)
	updateProductUseCase := usecases.NewUpdateProductUseCase(repository)
	deleteProductUseCase := usecases.NewDeleteProductUseCase(repository)

	return http.NewProductController(
		getProductsUseCase,
		getProductByIDUseCase,
		createProductUseCase,
		updateProductUseCase,
		deleteProductUseCase,
	)
}
