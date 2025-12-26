package logic

import (
	"context"
	"financial-bi/pkg/model"
)

type Shop interface {
	GetAll(ctx context.Context, req *model.PaginationRequest) (*model.ShopsResponse, error)
	GetByID(ctx context.Context, req *model.IDRequest) (*model.ShopResponse, error)
}
