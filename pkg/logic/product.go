package logic

import (
	"context"
	"financial-bi/pkg/model"
)

type Product interface {
	GetAll(ctx context.Context, req *model.PaginationRequest) (*model.ProductsResponse, error)
	GetByID(ctx context.Context, req *model.IDRequest) (*model.ProductResponse, error)
}
