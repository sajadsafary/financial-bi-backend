package model

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Name    string          `gorm:"size:255;not null"`
	Brand   string          `gorm:"size:255;not null"`
	Country string          `gorm:"size:255;not null"`
	Price   decimal.Decimal `gorm:"type:decimal(65, 15);not null"`
	Weight  decimal.Decimal `gorm:"type:decimal(65, 3);not null"`
}

func (p *Product) ToResponse() *ProductResponse {
	return &ProductResponse{
		Name:      p.Name,
		Brand:     p.Brand,
		Country:   p.Country,
		Price:     p.Price,
		Weight:    p.Weight,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

type ProductResponse struct {
	Name      string          `json:"name" validate:"required"`
	Brand     string          `json:"brand" validate:"required"`
	Country   string          `json:"country" validate:"required"`
	Price     decimal.Decimal `json:"price" validate:"required" swaggertype:"string"`
	Weight    decimal.Decimal `json:"weight" validate:"required" swaggertype:"string"`
	CreatedAt time.Time       `json:"createdAt" validate:"required" example:"2023-01-01T01:00:00.974893729+03:30"`
	UpdatedAt time.Time       `json:"updatedAt" validate:"required" example:"2023-01-01T01:00:00.974893729+03:30"`
}

type ProductsResponse struct {
	Products []*ProductResponse `json:"products"`
	PaginationResponse
}
