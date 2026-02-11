package main

import (
	"go-rest-api/controller"
	"go-rest-api/db"
	"go-rest-api/repository"
	usecases "go-rest-api/use-cases"
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"github.com/gin-gonic/gin"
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

	ProductRepository := repository.NewProductRepository(dbConnection)

	ProductUseCase := usecases.NewProductUseCases(ProductRepository)

	ProductController := controller.NewProductController(ProductUseCase)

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

	server.GET("/products", ProductController.GetProducts)
	server.GET("/products/:id", ProductController.GetProductByID)
	server.POST("/products", ProductController.CreateProduct)
	server.PUT("/products/:id", ProductController.UpdateProduct)
	server.PATCH("/products/:id", ProductController.UpdateProduct)
	server.DELETE("/products/:id", ProductController.DeleteProduct)

	log.Default().Printf("Server is running on :3333")
	if err := server.Run(":3333"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

}
