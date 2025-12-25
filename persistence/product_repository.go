package persistence

import (
	"context"
	"errors"
	"fmt"
	"product-app/domain"
	"product-app/persistence/common"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
	"github.com/labstack/gommon/log"
)

type IProductRepository interface {
	GetAllProducts() []domain.Product
	GetAllProductsByStore(storeName string) []domain.Product
	AddProduct(product domain.Product) error
	GetById(productId int64) (domain.Product, error)
	DeleteById(productId int64) error
	UpdatePrice(productId int64, newPrice float32) error
}

type ProductRepository struct {
	dbPool *pgxpool.Pool
}

func NewProductRepository(dbPool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{dbPool: dbPool}
}

func (productRepository *ProductRepository) DeleteById(id int64) error {
	ctx := context.Background()
	_, getErr := productRepository.GetById(id)
	if getErr != nil {
		return errors.New("Product not found")
	}
	deleteSql := "DELETE FROM products WHERE id=$1"
	_, err := productRepository.dbPool.Exec(ctx, deleteSql, id)
	if err != nil {
		return errors.New(fmt.Sprintf("Error deleting product id %d", id))
	}
	log.Info("Deleted product id %d", id)
	return nil
}

func (productRepository *ProductRepository) GetAllProducts() []domain.Product {
	ctx := context.Background()
	productRows, err := productRepository.dbPool.Query(ctx, "SELECT * FROM products")
	if err != nil {
		log.Error("Error while getting all product %v", err)
		return []domain.Product{}
	}

	return extractProductsFromRows(productRows)
}

func (productRepository *ProductRepository) GetAllProductsByStore(storeName string) []domain.Product {
	ctx := context.Background()

	getProductsByStoreNameSql := "SELECT * FROM products WHERE store_name = $1"

	productRows, err := productRepository.dbPool.Query(ctx, getProductsByStoreNameSql, storeName)
	if err != nil {
		log.Error("Error while getting all product %v", err)
		return []domain.Product{}
	}

	return extractProductsFromRows(productRows)
}

func extractProductsFromRows(productRows pgx.Rows) []domain.Product {
	var products = []domain.Product{}
	var id int64
	var name string
	var price float32
	var discount float32
	var store string

	for productRows.Next() {
		productRows.Scan(&id, &name, &price, &discount, &store)
		products = append(products, domain.Product{id, name, price, discount, store})
	}
	return products
}

func (productRepository *ProductRepository) AddProduct(product domain.Product) error {
	ctx := context.Background()
	insert_sql := "Insert into prducts (name,price,discount,store) VALUES ($1,$2,$3,$4)"
	addNewProduct, err := productRepository.dbPool.Exec(ctx, insert_sql, product.Name, product.Price, product.Discount, product.Store)
	if err != nil {
		log.Error("Error while adding product %v", err)
		return err
	}
	log.Infof("Added product %v", addNewProduct)
	return nil
}

func (productRepository *ProductRepository) GetById(productId int64) (domain.Product, error) {
	ctx := context.Background()

	getByIdSql := "Select * from products where id = $1"

	row := productRepository.dbPool.QueryRow(ctx, getByIdSql, productId)
	var id int64
	var name string
	var price float32
	var discount float32
	var store string
	scanErr := row.Scan(&id, &name, &price, &discount, &store)
	if scanErr != nil && scanErr.Error() == common.NOT_FOUND_ERROR {
		return domain.Product{}, errors.New(fmt.Sprintf("Product not found with id %d", productId))
	}
	if scanErr != nil {
		log.Error("Error while getting product %v", scanErr)
		return domain.Product{}, errors.New(fmt.Sprintf("Error while getting product %d", productId))
	}
	return domain.Product{id, name, price, discount, store}, nil
}

func (productRepository *ProductRepository) UpdatePrice(productId int64, newPrice float32) error {
	ctx := context.Background()
	updateSql := "UPDATE products SET price = $2 WHERE id = $1 RETURNING id, name, price, discount, store"
	row := productRepository.dbPool.QueryRow(ctx, updateSql, productId, newPrice)

	var id int64
	var name string
	var price float32
	var discount float32
	var store string
	scanErr := row.Scan(&id, &name, &price, &discount, &store)

	if scanErr != nil {
		if scanErr.Error() == common.NOT_FOUND_ERROR || scanErr.Error() == "no rows in result set" {
			return fmt.Errorf("Product not found with id %d", productId)
		}
		log.Error("Error while updating product %v", scanErr)
		return fmt.Errorf("Error while updating product %d", productId)
	}

	return nil
}
