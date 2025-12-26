package store

import (
	"context"
	"financial-bi/pkg/model"
)

type Product interface {
	SelectAll(ctx context.Context, req *model.PaginationRequest) ([]*model.Product, int64, error)
	SelectByID(ctx context.Context, id uint) (*model.Product, error)
}
