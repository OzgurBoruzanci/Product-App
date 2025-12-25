package controller

import (
	"net/http"
	"product-app/controller/request"
	"product-app/controller/response"
	"product-app/services"
	"strconv"

	"github.com/labstack/echo/v4"
)

type ProductController struct {
	productService services.IProductService
}

func NewProductController(productService services.IProductService) *ProductController {
	return &ProductController{productService: productService}
}

func (p *ProductController) RegisterRoutes(e *echo.Echo) {
	e.GET("/api/v1/products/:id", p.GetProductById)
	e.GET("/api/v1/products", p.GetAllProducts)
	e.POST("/api/v1/products", p.AddProduct)
	e.PUT("/api/v1/products/:id", p.UpdatePrice)
	e.DELETE("/api/v1/products/:id", p.DeleteById)
}

func (p *ProductController) GetProductById(c echo.Context) error {
	param := c.Param("id")
	productId, _ := strconv.Atoi(param)
	product, err := p.productService.GetById(int64(productId))
	if err != nil {
		return c.JSON(http.StatusBadRequest, response.ErrorResponse{ErrorDescription: err.Error()})
	}
	return c.JSON(http.StatusOK, response.ToResponseProduct(product))
}

func (p *ProductController) GetAllProducts(c echo.Context) error {
	store := c.QueryParam("store")
	if len(store) == 0 {
		allProduct := c.JSON(http.StatusBadRequest, p.productService.GetAllProducts())
		return c.JSON(http.StatusOK, allProduct)
	}
	return c.JSON(http.StatusOK, response.ToResponseProducts(p.productService.GetAllProducts()))
}

func (p *ProductController) AddProduct(c echo.Context) error {
	addProductReguest := request.AddProductRequest{}
	bindErr := c.Bind(&addProductReguest)
	if bindErr != nil {
		return c.JSON(http.StatusBadRequest, response.ErrorResponse{
			ErrorDescription: bindErr.Error(),
		})
	}
	err := p.productService.Add(addProductReguest.ToModel())
	if err != nil {
		return c.JSON(http.StatusUnprocessableEntity, response.ErrorResponse{
			ErrorDescription: err.Error(),
		})
	}
	return c.JSON(http.StatusCreated, addProductReguest)
}

func (p *ProductController) UpdatePrice(c echo.Context) error {
	param := c.Param("id")
	id, _ := strconv.Atoi(param)
	newPrice := c.QueryParam("newPrice")
	convertedPrice, errPrice := strconv.ParseFloat(newPrice, 32)
	if len(newPrice) == 0 {
		return c.JSON(http.StatusBadRequest, response.ErrorResponse{
			ErrorDescription: "new price is empty",
		})
	}
	if errPrice != nil {
		return c.JSON(http.StatusBadRequest, response.ErrorResponse{
			ErrorDescription: "new price is Disrupted",
		})
	}
	err := p.productService.UpdatePrice(int64(id), float32(convertedPrice))
	if err != nil {
		return c.JSON(http.StatusUnprocessableEntity, response.ErrorResponse{
			ErrorDescription: err.Error(),
		})
	}
	return c.NoContent(http.StatusOK)
}

func (p *ProductController) DeleteById(c echo.Context) error {
	param := c.Param("id")
	id, _ := strconv.Atoi(param)
	err := p.productService.DeleteById(int64(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, response.ErrorResponse{
			ErrorDescription: err.Error(),
		})
	}
	return c.NoContent(http.StatusOK)
}
