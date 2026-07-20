package dtos

import "github.com/shopspring/decimal"

type CreateProductDTO struct {
	Name        string          `json:"name" binding:"required"`
	Description string          `json:"description"`
	Price       decimal.Decimal `json:"price" binding:"required"`
	Stock       int             `json:"stock" binding:"required,min=0"`
}

type UpdateProductDTO struct {
	Name        string          `json:"name" binding:"omitempty"`
	Description string          `json:"description" binding:"omitempty"`
	Price       decimal.Decimal `json:"price" binding:"omitempty"`
	Stock       int             `json:"stock" binding:"omitempty,min=0"`
}

type ProductResponseDTO struct {
	ID          uint            `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Price       decimal.Decimal `json:"price"`
	Stock       int             `json:"stock"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}
