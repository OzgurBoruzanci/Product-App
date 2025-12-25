package request

import "product-app/services/model"

type AddProductRequest struct {
	Name     string  `json: "name"`
	Price    float32 `json: "price"`
	Discount float32 `json: "discount"`
	Store    string  `json: "store"`
}

func (p AddProductRequest) ToModel() model.ProductCreate {
	return model.ProductCreate{p.Name, p.Price, p.Discount, p.Store}
}
