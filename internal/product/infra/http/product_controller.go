package http

import (
	"net/http"

	"go-rest-api/internal/core/domain/errors"
	"go-rest-api/internal/product/app/ports/inbound"
	usecases "go-rest-api/internal/product/app/use-cases"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	getProductsUseCase    *usecases.GetProductsUseCase
	getProductByIDUseCase *usecases.GetProductByIDUseCase
	createProductUseCase  *usecases.CreateProductUseCase
	updateProductUseCase  *usecases.UpdateProductUseCase
	deleteProductUseCase  *usecases.DeleteProductUseCase
}

func NewProductController(
	getProductsUseCase *usecases.GetProductsUseCase,
	getProductByIDUseCase *usecases.GetProductByIDUseCase,
	createProductUseCase *usecases.CreateProductUseCase,
	updateProductUseCase *usecases.UpdateProductUseCase,
	deleteProductUseCase *usecases.DeleteProductUseCase,
) *ProductController {
	return &ProductController{
		getProductsUseCase:    getProductsUseCase,
		getProductByIDUseCase:   getProductByIDUseCase,
		createProductUseCase:   createProductUseCase,
		updateProductUseCase:   updateProductUseCase,
		deleteProductUseCase:   deleteProductUseCase,
	}
}

func (pc *ProductController) GetProducts(c *gin.Context) {
	output, err := pc.getProductsUseCase.Execute(c.Request.Context(), inbound.GetProductsInput{})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, output.Products)
}

func (pc *ProductController) GetProductByID(c *gin.Context) {
	id := c.Param("id")
	output, err := pc.getProductByIDUseCase.Execute(c.Request.Context(), inbound.GetProductByIDInput{ID: id})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, output.Product)
}

func (pc *ProductController) CreateProduct(c *gin.Context) {
	var input inbound.CreateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := pc.createProductUseCase.Execute(c.Request.Context(), input)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, output.Product)
}

func (pc *ProductController) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var input inbound.UpdateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input.ID = id
	output, err := pc.updateProductUseCase.Execute(c.Request.Context(), input)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, output.Product)
}

func (pc *ProductController) DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	_, err := pc.deleteProductUseCase.Execute(c.Request.Context(), inbound.DeleteProductInput{ID: id})
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

func handleError(c *gin.Context, err error) {
	if domainErr, ok := err.(*errors.DomainError); ok {
		c.JSON(domainErr.StatusCode, gin.H{
			"error":      domainErr.Message,
			"error_code": domainErr.ErrorCode,
		})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
}

