package repositories

import (
	"errors"

	"ecommerce-backend-go/internal/config"
	"ecommerce-backend-go/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReceiptRepository struct{}

func NewReceiptRepository() *ReceiptRepository {
	return &ReceiptRepository{}
}

// CreateWithTransaction creates a receipt and its items, and updates product stock in a single transaction
func (r *ReceiptRepository) CreateWithTransaction(receipt *models.Receipt, items []models.ReceiptItem) error {
	return config.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Create the receipt
		if err := tx.Create(receipt).Error; err != nil {
			return err
		}

		// 2. Loop through items
		for i := range items {
			item := &items[i]
			item.ReceiptID = receipt.ID

			// Update product stock
			var product models.Product
			// Use pessimistic locking to prevent race conditions during stock update
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&product, item.ProductID).Error; err != nil {
				return err
			}

			if product.Stock < item.Quantity {
				return errors.New("insufficient stock for product " + product.Name)
			}

			// Decrease stock
			product.Stock -= item.Quantity
			if err := tx.Save(&product).Error; err != nil {
				return err
			}

			// Create receipt item
			if err := tx.Create(item).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *ReceiptRepository) FindAll() ([]models.Receipt, error) {
	var receipts []models.Receipt
	err := config.DB.Preload("Items").Find(&receipts).Error
	return receipts, err
}

func (r *ReceiptRepository) FindByID(id uint) (*models.Receipt, error) {
	var receipt models.Receipt
	err := config.DB.Preload("Items").First(&receipt, id).Error
	if err != nil {
		return nil, err
	}
	return &receipt, nil
}

func (r *ReceiptRepository) FindByUserID(userID uint) ([]models.Receipt, error) {
	var receipts []models.Receipt
	err := config.DB.Preload("Items").Where("user_id = ?", userID).Find(&receipts).Error
	return receipts, err
}

func (r *ReceiptRepository) Delete(id uint) error {
	// GORM will handle cascading if configured, or we delete items first manually in a transaction
	return config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("receipt_id = ?", id).Delete(&models.ReceiptItem{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.Receipt{}, id).Error; err != nil {
			return err
		}
		return nil
	})
}
