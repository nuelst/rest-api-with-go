package controller

import (
	"go-rest-api/model"
	usecases "go-rest-api/use-cases"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type productController struct {
	productUseCase usecases.ProductUseCases
}

func NewProductController(usecases usecases.ProductUseCases) productController {
	return productController{
		productUseCase: usecases,
	}
}

func (pc *productController) GetProducts(ctx *gin.Context) {
	products, err := pc.productUseCase.GetProducts()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve products"})
		return
	}

	ctx.JSON(http.StatusOK, products)
}

func (pc *productController) GetProductByID(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	product, err := pc.productUseCase.GetProductByID(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve product"})
		return
	}

	if product == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	ctx.JSON(http.StatusOK, product)
}

func (pc *productController) CreateProduct(ctx *gin.Context) {
	var product model.Product
	if err := ctx.ShouldBindJSON(&product); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if product.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Product name is required"})
		return
	}

	if product.Price < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Product price must be positive"})
		return
	}

	id, err := pc.productUseCase.CreateProduct(product)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product"})
		return
	}

	product.ID = int(id)
	ctx.JSON(http.StatusCreated, product)
}

func (pc *productController) UpdateProduct(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var product model.Product
	if err := ctx.ShouldBindJSON(&product); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if product.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Product name is required"})
		return
	}

	if product.Price < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Product price must be positive"})
		return
	}

	err = pc.productUseCase.UpdateProduct(id, product)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product"})
		return
	}

	product.ID = id
	ctx.JSON(http.StatusOK, product)
}

func (pc *productController) SaveProduct(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var product model.Product
	if err := ctx.ShouldBindJSON(&product); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if product.Name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Product name is required"})
		return
	}

	if product.Price < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Product price must be positive"})
		return
	}

	err = pc.productUseCase.UpdateProduct(id, product)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update product"})
		return
	}

	product.ID = id
	ctx.JSON(http.StatusOK, product)
}

func (pc *productController) DeleteProduct(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	err = pc.productUseCase.DeleteProduct(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete product"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Product deleted successfully"})
}
