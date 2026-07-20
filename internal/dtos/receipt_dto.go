package dtos

import "github.com/shopspring/decimal"

type CreateReceiptItemDTO struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}

type CreateReceiptDTO struct {
	Items []CreateReceiptItemDTO `json:"items" binding:"required,min=1,dive"`
}

type ReceiptItemResponseDTO struct {
	ID        uint            `json:"id"`
	ProductID uint            `json:"product_id"`
	Quantity  int             `json:"quantity"`
	UnitPrice decimal.Decimal `json:"unit_price"`
	Subtotal  decimal.Decimal `json:"subtotal"`
}

type ReceiptResponseDTO struct {
	ID        uint                     `json:"id"`
	UserID    uint                     `json:"user_id"`
	Total     decimal.Decimal          `json:"total"`
	Items     []ReceiptItemResponseDTO `json:"items"`
	CreatedAt string                   `json:"created_at"`
}
