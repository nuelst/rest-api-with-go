package database

import (
	"database/sql"

	"go-rest-api/internal/core/app"
	productApp "go-rest-api/internal/product/app"
	"go-rest-api/internal/product/infra/db/postgres"
)

func CreateProductUnitOfWork(db *sql.DB) productApp.ProductUnitOfWork {
	return app.NewSQLUnitOfWork[productApp.ProductRepositoryBundle](
		db,
		func(tx *sql.Tx) productApp.ProductRepositoryBundle {
			return productApp.ProductRepositoryBundle{
				ProductRepo: postgres.NewProductRepositoryWithTx(tx),
			}
		},
	)
}
