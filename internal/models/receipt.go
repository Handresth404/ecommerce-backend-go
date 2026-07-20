package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Receipt struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	UserID    uint            `gorm:"not null" json:"user_id"`
	User      User            `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Total     decimal.Decimal `gorm:"type:numeric(10,2);not null" json:"total"`
	Items     []ReceiptItem   `gorm:"foreignKey:ReceiptID" json:"items,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
