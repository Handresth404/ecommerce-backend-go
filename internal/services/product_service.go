package services

import (
	"errors"

	"ecommerce-backend-go/internal/dtos"
	"ecommerce-backend-go/internal/models"
	"ecommerce-backend-go/internal/repositories"
)

type ProductService struct {
	repo *repositories.ProductRepository
}

func NewProductService() *ProductService {
	return &ProductService{repo: repositories.NewProductRepository()}
}

func (s *ProductService) CreateProduct(dto dtos.CreateProductDTO) (*models.Product, error) {
	if dto.Price.IsNegative() || dto.Price.IsZero() {
		return nil, errors.New("price must be greater than zero")
	}

	product := &models.Product{
		Name:        dto.Name,
		Description: dto.Description,
		Price:       dto.Price,
		Stock:       dto.Stock,
	}

	err := s.repo.Create(product)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) GetAllProducts() ([]models.Product, error) {
	return s.repo.FindAll()
}

func (s *ProductService) GetProduct(id uint) (*models.Product, error) {
	return s.repo.FindByID(id)
}

func (s *ProductService) UpdateProduct(id uint, dto dtos.UpdateProductDTO) (*models.Product, error) {
	product, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("product not found")
	}

	if dto.Name != "" {
		product.Name = dto.Name
	}
	if dto.Description != "" {
		product.Description = dto.Description
	}
	if !dto.Price.IsZero() {
		if dto.Price.IsNegative() {
			return nil, errors.New("price must be greater than zero")
		}
		product.Price = dto.Price
	}
	// Stock can be 0, so we just set it (in a real app you might want more complex stock update logic)
	// We'll trust the binding to prevent negative values
	if dto.Stock >= 0 {
		product.Stock = dto.Stock
	}

	err = s.repo.Update(product)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (s *ProductService) DeleteProduct(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("product not found")
	}
	return s.repo.Delete(id)
}
