package services

import (
	"errors"

	"ecommerce-backend-go/internal/dtos"
	"ecommerce-backend-go/internal/models"
	"ecommerce-backend-go/internal/repositories"

	"fmt"

	"github.com/shopspring/decimal"
)

type ReceiptService struct {
	repo        *repositories.ReceiptRepository
	productRepo *repositories.ProductRepository
}

func NewReceiptService() *ReceiptService {
	return &ReceiptService{
		repo:        repositories.NewReceiptRepository(),
		productRepo: repositories.NewProductRepository(),
	}
}

func (s *ReceiptService) CreateReceipt(userID uint, dto dtos.CreateReceiptDTO) (*models.Receipt, error) {
	receipt := &models.Receipt{
		UserID: userID,
		Total:  decimal.NewFromInt(0),
	}

	var items []models.ReceiptItem

	// Validate and calculate totals using real DB prices
	for _, itemDto := range dto.Items {
		product, err := s.productRepo.FindByID(itemDto.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %d", itemDto.ProductID)
		}

		if product.Stock < itemDto.Quantity {
			return nil, fmt.Errorf("insufficient stock for product ID %d", itemDto.ProductID)
		}

		subtotal := product.Price.Mul(decimal.NewFromInt(int64(itemDto.Quantity)))
		receipt.Total = receipt.Total.Add(subtotal)

		items = append(items, models.ReceiptItem{
			ProductID: product.ID,
			Quantity:  itemDto.Quantity,
			UnitPrice: product.Price, // Use real price from DB
			Subtotal:  subtotal,
		})
	}

	err := s.repo.CreateWithTransaction(receipt, items)
	if err != nil {
		return nil, err
	}

	// Fetch again to load items for the response
	return s.repo.FindByID(receipt.ID)
}

func (s *ReceiptService) GetAllReceipts() ([]models.Receipt, error) {
	return s.repo.FindAll()
}

func (s *ReceiptService) GetReceipt(id uint) (*models.Receipt, error) {
	return s.repo.FindByID(id)
}

func (s *ReceiptService) GetUserReceipts(userID uint) ([]models.Receipt, error) {
	return s.repo.FindByUserID(userID)
}

func (s *ReceiptService) DeleteReceipt(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("receipt not found")
	}
	return s.repo.Delete(id)
}
