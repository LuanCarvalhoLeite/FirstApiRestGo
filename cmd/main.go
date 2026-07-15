package main

import (
	"github.com/gin-gonic/gin"
	"github.com/luancarvalho/product-api/docs"
	"github.com/luancarvalho/product-api/internal/application/service"
	"github.com/luancarvalho/product-api/internal/infra/handler"
	"github.com/luancarvalho/product-api/internal/infra/persistence"
	"github.com/luancarvalho/product-api/internal/infra/routes"
)

// @title Product API
// @version 1.0
// @description Uma API REST para gerenciar produtos, desenvolvida em Go com Clean Architecture e DDD
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @basePath /
// @schemes http

func main() {
	// Swagger initialization
	docs.SwaggerInfo.BasePath = "/"

	// Dependency Injection
	productRepository := persistence.NewInMemoryProductRepository()
	productService := service.NewProductService(productRepository)
	productHandler := handler.NewProductHandler(productService)

	// Setup Router
	router := gin.Default()

	// Setup Routes
	routes.SetupRoutes(router, productHandler)

	// Start Server
	router.Run(":8080")
}
