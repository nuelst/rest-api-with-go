package main

import (
	"log"
	"net/http"

	"go-rest-api/db"
	"go-rest-api/internal/product/infra/factories"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro ao carregar .env")
	}

	server := gin.Default()

	dbConnection, err := db.ConnectBD()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	} else {
		log.Default().Printf("Connected to database successfully")
	}

	// Initialize product module using factory pattern
	productController := factories.NewProductController(dbConnection)

	// Health check routes
	server.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "server is up",
		})
	})

	server.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	// Product routes
	server.GET("/products", productController.GetProducts)
	server.GET("/products/:id", productController.GetProductByID)
	server.POST("/products", productController.CreateProduct)
	server.PUT("/products/:id", productController.UpdateProduct)
	server.PATCH("/products/:id", productController.UpdateProduct)
	server.DELETE("/products/:id", productController.DeleteProduct)

	log.Default().Printf("Server is running on :3333")
	if err := server.Run(":3333"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
