package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"test11/internal/product/model"
	"test11/internal/product/repository"
)

type CreateProductRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price"`
	Price       float64  `json:"price" binding:"required"`
}

type CreateProductData struct {
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
}

type ProductService interface {
	CreateProduct(req CreateProductRequest) (*CreateProductData, error)
	PatchProduct(id string, updates map[string]interface{}) error
	GetProduct(id string) (*model.Product, error)
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) CreateProduct(req CreateProductRequest) (*CreateProductData, error) {
	newProduct := &model.Product{
		ID:          uuid.NewString(),
		Name:        req.Name,
		Description: req.Description,
		SalePrice:   req.SalePrice,
		Price:       req.Price,
	}

	err := s.repo.Create(newProduct)
	if err != nil {
		return nil, err
	}

	data := &CreateProductData{
		Data1: newProduct.ID,
		Data2: fmt.Sprintf("Created Product at %s", time.Now().Format(time.RFC3339)),
	}

	return data, nil
}

func (s *productService) PatchProduct(id string, updates map[string]interface{}) error {
	product, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if val, ok := updates["name"]; ok {
		if strVal, ok := val.(string); ok {
			product.Name = strVal
		} else {
			return errors.New("INVALID_FIELD_NAME")
		}
	}

	if val, ok := updates["description"]; ok {
		if val == nil {
			product.Description = nil
		} else if strVal, ok := val.(string); ok {
			product.Description = &strVal
		} else {
			return errors.New("INVALID_FIELD_DESCRIPTION")
		}
	}

	if val, ok := updates["sale_price"]; ok {
		if val == nil {
			product.SalePrice = nil
		} else if floatVal, ok := val.(float64); ok {
			product.SalePrice = &floatVal
		} else {
			return errors.New("INVALID_FIELD_SALE_PRICE")
		}
	}

	if val, ok := updates["price"]; ok {
		if floatVal, ok := val.(float64); ok {
			product.Price = floatVal
		} else {
			return errors.New("INVALID_FIELD_PRICE")
		}
	}

	return s.repo.Update(product)
}

func (s *productService) GetProduct(id string) (*model.Product, error) {
	return s.repo.GetByID(id)
}
