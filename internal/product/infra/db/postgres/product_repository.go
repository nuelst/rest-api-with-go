package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go-rest-api/internal/product/domain/entities"
	"go-rest-api/internal/product/domain/repositories"
)

type productRepository struct {
	db *sql.DB
	tx *sql.Tx
}

func NewProductRepository(db *sql.DB) repositories.ProductRepository {
	return &productRepository{db: db}
}

func NewProductRepositoryWithTx(tx *sql.Tx) repositories.ProductRepository {
	return &productRepository{tx: tx}
}

func (r *productRepository) Create(ctx context.Context, product *entities.Product) error {
	query := `INSERT INTO product (id, name, price, created_at, updated_at) 
	          VALUES ($1, $2, $3, $4, $5)`

	snapshot := product.ToSnapshot()
	createdAt, _ := time.Parse(time.RFC3339, snapshot.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, snapshot.UpdatedAt)

	if r.tx != nil {
		_, err := r.tx.ExecContext(ctx, query,
			snapshot.ID,
			snapshot.Name,
			snapshot.Price,
			createdAt,
			updatedAt,
		)
		return err
	}
	_, err := r.db.ExecContext(ctx, query,
		snapshot.ID,
		snapshot.Name,
		snapshot.Price,
		createdAt,
		updatedAt,
	)
	return err
}

func (r *productRepository) FindByID(ctx context.Context, id string) (*entities.Product, error) {
	query := `SELECT id, name, price, created_at, updated_at FROM product WHERE id = $1`

	var snapshot entities.ProductSnapshot
	var createdAt, updatedAt time.Time

	var err error
	if r.tx != nil {
		err = r.tx.QueryRowContext(ctx, query, id).Scan(
			&snapshot.ID,
			&snapshot.Name,
			&snapshot.Price,
			&createdAt,
			&updatedAt,
		)
	} else {
		err = r.db.QueryRowContext(ctx, query, id).Scan(
			&snapshot.ID,
			&snapshot.Name,
			&snapshot.Price,
			&createdAt,
			&updatedAt,
		)
	}
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	snapshot.CreatedAt = createdAt.Format(time.RFC3339)
	snapshot.UpdatedAt = updatedAt.Format(time.RFC3339)

	return entities.ProductFromSnapshot(snapshot)
}

func (r *productRepository) FindAll(ctx context.Context) ([]*entities.Product, error) {
	query := `SELECT id, name, price, created_at, updated_at FROM product ORDER BY created_at DESC`

	var rows *sql.Rows
	var err error
	if r.tx != nil {
		rows, err = r.tx.QueryContext(ctx, query)
	} else {
		rows, err = r.db.QueryContext(ctx, query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]*entities.Product, 0)
	for rows.Next() {
		var snapshot entities.ProductSnapshot
		var createdAt, updatedAt time.Time

		err := rows.Scan(
			&snapshot.ID,
			&snapshot.Name,
			&snapshot.Price,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning row: %w", err)
		}

		snapshot.CreatedAt = createdAt.Format(time.RFC3339)
		snapshot.UpdatedAt = updatedAt.Format(time.RFC3339)

		product, err := entities.ProductFromSnapshot(snapshot)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *productRepository) Update(ctx context.Context, product *entities.Product) error {
	query := `UPDATE product SET name = $1, price = $2, updated_at = $3 WHERE id = $4`

	snapshot := product.ToSnapshot()
	updatedAt, _ := time.Parse(time.RFC3339, snapshot.UpdatedAt)

	if r.tx != nil {
		_, err := r.tx.ExecContext(ctx, query,
			snapshot.Name,
			snapshot.Price,
			updatedAt,
			snapshot.ID,
		)
		return err
	}
	_, err := r.db.ExecContext(ctx, query,
		snapshot.Name,
		snapshot.Price,
		updatedAt,
		snapshot.ID,
	)
	return err
}

func (r *productRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM product WHERE id = $1`
	if r.tx != nil {
		_, err := r.tx.ExecContext(ctx, query, id)
		return err
	}
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
