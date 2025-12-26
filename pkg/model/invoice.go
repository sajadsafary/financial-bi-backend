package model

import (
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Invoice struct {
	gorm.Model
	ShopID uint `gorm:"not null;"`
	Shop   Shop
	Items  []InvoiceItem   `gorm:"foreignKey:OrderID"`
	Value  decimal.Decimal `gorm:"type:decimal(65, 15);"`
}

type InvoiceItem struct {
	gorm.Model
	InvoiceID uint `gorm:"not null"`
	Product   Product
	Quantity  uint `gorm:"not null; check:quantity > 0"`
	ProductID uint `gorm:"not null;"`
}
