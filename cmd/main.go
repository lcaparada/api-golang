package main

import (
	"api-golang/controllers"
	"api-golang/db"
	"api-golang/repositories"
	usecases "api-golang/useCases"

	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()

	dbConnection, err := db.ConnectDB()
	if err != nil {
		panic(err)
	}

	ProductRepository := repositories.NewProductRepository(dbConnection)
	ProductUseCase := usecases.NewProductUseCase(ProductRepository)
	ProductController := controllers.NewProductController(ProductUseCase)

	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	server.GET("/products", ProductController.GetProducts)
	server.GET("/products/:productId", ProductController.GetProductById)
	server.POST("/products", ProductController.CreateProduct)
	server.DELETE("/products/:productId", ProductController.DeleteProductById)
	server.PUT("/products/:productId", ProductController.UpdateProductById)

	server.Run(":8000")
}
