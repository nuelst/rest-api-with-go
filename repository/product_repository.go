package repository

import (
	"database/sql"
	"fmt"
	"go-rest-api/model"
)

type ProductRepository struct {
	connection *sql.DB
}

func NewProductRepository(connection *sql.DB) ProductRepository {
	return ProductRepository{
		connection: connection,
	}
}

func (pr *ProductRepository) GetProducts() ([]model.Product, error) {
	query := "SELECT id, name, price FROM product"
	rows, err := pr.connection.Query(query)
	if err != nil {
		fmt.Printf("Error executing query: %v\n", err)
		return nil, err
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		var product model.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Price)
		if err != nil {
			fmt.Printf("Error scanning row: %v\n", err)
			return nil, err
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		fmt.Printf("Error iterating rows: %v\n", err)
		return nil, err
	}

	return products, nil
}

func (pr *ProductRepository) GetProductByID(id int) (*model.Product, error) {
	query := "SELECT id, name, price FROM product WHERE id = $1"
	row := pr.connection.QueryRow(query, id)

	var product model.Product
	err := row.Scan(&product.ID, &product.Name, &product.Price)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		fmt.Printf("Error scanning row: %v\n", err)
		return nil, err
	}

	return &product, nil
}

func (pr *ProductRepository) CreateProduct(product model.Product) (int64, error) {
	query := "INSERT INTO product (name, price) VALUES ($1, $2) RETURNING id"
	var id int64
	err := pr.connection.QueryRow(query, product.Name, product.Price).Scan(&id)
	if err != nil {
		fmt.Printf("Error executing query: %v\n", err)
		return 0, err
	}

	return id, nil
}

func (pr *ProductRepository) UpdateProduct(product model.Product) error {
	query := "UPDATE product SET name = $1, price = $2 WHERE id = $3"
	_, err := pr.connection.Exec(query, product.Name, product.Price, product.ID)
	if err != nil {
		fmt.Printf("Error executing query: %v\n", err)
		return err
	}

	return nil
}

func (pr *ProductRepository) DeleteProduct(id int) error {
	query := "DELETE FROM product WHERE id = $1"
	_, err := pr.connection.Exec(query, id)
	if err != nil {
		fmt.Printf("Error executing query: %v\n", err)
		return err
	}

	return nil
}
