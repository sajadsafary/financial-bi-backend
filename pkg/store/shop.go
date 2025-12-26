package store

import (
	"context"
	"financial-bi/pkg/model"
)

type Shop interface {
	SelectAll(ctx context.Context, req *model.PaginationRequest) ([]*model.Shop, int64, error)
	SelectByID(ctx context.Context, id uint) (*model.Shop, error)
}
