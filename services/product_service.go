package services

import (
	"errors"
	"product-app/domain"
	"product-app/persistence"
	"product-app/services/model"
)

type IProductService interface {
	Add(productCreate model.ProductCreate) error
	DeleteById(id int64) error
	GetById(productId int64) (domain.Product, error)
	UpdatePrice(productId int64, price float32) error
	GetAllProducts() []domain.Product
	GetAllProductsByStore(store string) []domain.Product
}

type ProductService struct {
	productRepository persistence.IProductRepository
}

func NewProductService(productRepository persistence.IProductRepository) IProductService {
	return &ProductService{
		productRepository: productRepository,
	}
}

func (p *ProductService) Add(productCreate model.ProductCreate) error {
	err := validateProductCreate(productCreate)
	if err != nil {
		return err
	}
	return p.productRepository.AddProduct(domain.Product{
		Name:     productCreate.Name,
		Price:    productCreate.Price,
		Discount: productCreate.Discount,
		Store:    productCreate.Store,
	})
}

func (p *ProductService) DeleteById(id int64) error {
	return p.productRepository.DeleteById(id)
}
func (p *ProductService) GetById(productId int64) (domain.Product, error) {
	return p.productRepository.GetById(productId)
}
func (p *ProductService) UpdatePrice(productId int64, price float32) error {
	return p.productRepository.UpdatePrice(productId, price)
}
func (p *ProductService) GetAllProducts() []domain.Product {
	return p.productRepository.GetAllProducts()
}
func (p *ProductService) GetAllProductsByStore(store string) []domain.Product {
	return p.productRepository.GetAllProductsByStore(store)
}

func validateProductCreate(create model.ProductCreate) error {
	if create.Discount > 70 {
		return errors.New("Discount can not be greater rhan 70")
	}
	return nil
}
