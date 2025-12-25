package response

import "product-app/domain"

type ErrorResponse struct {
	ErrorDescription string `json:"errorDescription"`
}

type ProductResponse struct {
	Name     string  `json: "name"`
	Price    float32 `json: "price"`
	Discount float32 `json: "discount"`
	Store    string  `json: "store"`
}

func ToResponseProduct(product domain.Product) ProductResponse {
	return ProductResponse{
		Name:     product.Name,
		Price:    product.Price,
		Discount: product.Discount,
		Store:    product.Store,
	}
}

func ToResponseProducts(products []domain.Product) []ProductResponse {
	productsResponse := []ProductResponse{}
	for _, product := range products {
		productsResponse = append(productsResponse, ToResponseProduct(product))
	}
	return productsResponse
}
