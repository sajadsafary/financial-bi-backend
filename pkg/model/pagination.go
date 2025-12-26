package model

import (
	"github.com/google/uuid"
)

type PaginationRequest struct {
	Offset int    `query:"offset" json:"-" validate:"gte=0" example:"1"`
	Limit  int    `query:"limit" json:"-"  validate:"required,gt=0,lte=100" example:"10"`
	Sort   string `query:"sort" validate:"omitempty" example:"expires_at"`
	Asc    bool   `query:"asc" validate:"omitempty" example:"true"`
}

type PaginationResponse struct {
	Total  int64 `json:"total" validate:"required" example:"100"`
	Limit  int   `json:"limit" validate:"required" example:"10"`
	Offset int   `json:"offset" validate:"required" example:"0"`
}

type UserScopedIDRequest struct {
	RID    uuid.UUID `param:"rid" validate:"required,uuid" example:"0df189f2-2e41-4b2a-91d8-97d80280a4bb"`
	UserID uint      `json:"-" param:"-"`
}

type RIDRequest struct {
	RID uuid.UUID `param:"rid" validate:"required,uuid" example:"0df189f2-2e41-4b2a-91d8-97d80280a4bb"`
}

type IDRequest struct {
	ID uint `param:"id" json:"-" validate:"required" example:"1"`
}
