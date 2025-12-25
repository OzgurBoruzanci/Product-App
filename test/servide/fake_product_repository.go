package servide

import (
	"product-app/domain"
	"product-app/persistence"
)

type FakeProductRepository struct {
	products []domain.Product
}

func NewFakeProductRepository(initialProducts []domain.Product) persistence.IProductRepository {
	return &FakeProductRepository{
		products: initialProducts,
	}
}

func (productRepository *FakeProductRepository) DeleteById(id int64) error {
	return nil
}

func (productRepository *FakeProductRepository) GetAllProducts() []domain.Product {
	return productRepository.products
}

func (productRepository *FakeProductRepository) GetAllProductsByStore(storeName string) []domain.Product {
	// todo
	return nil
}

func (productRepository *FakeProductRepository) AddProduct(product domain.Product) error {
	productRepository.products = append(productRepository.products, domain.Product{
		Id:       product.Id + 1,
		Name:     product.Name,
		Price:    product.Price,
		Discount: product.Discount,
		Store:    product.Store,
	})
	//todo
	return nil
}

func (productRepository *FakeProductRepository) GetById(productId int64) (domain.Product, error) {
	// todo
	return domain.Product{}, nil
}

func (productRepository *FakeProductRepository) UpdatePrice(productId int64, newPrice float32) error {
	return nil
}
