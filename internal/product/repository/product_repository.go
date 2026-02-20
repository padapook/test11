package repository

import (
	"errors"
	"gorm.io/gorm"
	"test11/internal/product/model"
)

type ProductRepository interface {
	Create(p *model.Product) error
	GetByID(id string) (*model.Product, error)
	Update(p *model.Product) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(p *model.Product) error {
	result := r.db.Create(p)
	return result.Error
}

func (r *productRepository) GetByID(id string) (*model.Product, error) {
	var product model.Product
	result := r.db.Where("id = ?", id).First(&product)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, result.Error
	}
	return &product, nil
}

func (r *productRepository) Update(p *model.Product) error {
	result := r.db.Save(p)
	return result.Error
}
