package model

import (
	"time"

	"gorm.io/gorm"
)

type Shop struct {
	gorm.Model
	Name string `gorm:"size:255;not null"`
}

func (s *Shop) ToResponse() *ShopResponse {
	return &ShopResponse{
		ID:        s.ID,
		Name:      s.Name,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

type ShopResponse struct {
	ID        uint      `json:"id" example:"1" validate:"required"`
	Name      string    `json:"name" validate:"required"`
	CreatedAt time.Time `json:"createdAt" validate:"required" example:"2023-01-01T01:00:00.974893729+03:30"`
	UpdatedAt time.Time `json:"updatedAt" validate:"required" example:"2023-01-01T01:00:00.974893729+03:30"`
}

type ShopsResponse struct {
	PaginationResponse
	Shops []*ShopResponse `json:"shops" validate:"required"`
}
