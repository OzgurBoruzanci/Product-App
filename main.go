package main

import (
	"context"
	"product-app/common/app"
	"product-app/common/postgressql"
	"product-app/controller"
	"product-app/persistence"
	"product-app/services"

	"github.com/labstack/echo/v4"
)

func main() {
	ctx := context.Background()
	e := echo.New()

	configurationManager := app.NewConfigurationManager()
	dbPool := postgressql.GetConnectionPool(ctx, configurationManager.PostgreSqlConfig)
	productRepository := persistence.NewProductRepository(dbPool)
	productService := services.NewProductService(productRepository)
	productController := controller.NewProductController(productService)
	productController.RegisterRoutes(e)
	e.Start("localhost:8080")

}
