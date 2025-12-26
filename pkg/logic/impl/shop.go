package impl

import (
	"context"
	"financial-bi/pkg/model"
	"financial-bi/pkg/store"
)

type shop struct {
	store store.Shop
}

func NewShop(store store.Shop) *shop {
	return &shop{
		store: store,
	}
}

func (s *shop) GetAll(ctx context.Context, req *model.PaginationRequest) (*model.ShopsResponse, error) {
	shops, rows, err := s.store.SelectAll(ctx, req)
	if err != nil {
		return nil, err
	}

	resp := &model.ShopsResponse{
		PaginationResponse: model.PaginationResponse{
			Total:  rows,
			Limit:  req.Limit,
			Offset: req.Offset,
		},
		Shops: make([]*model.ShopResponse, len(shops)),
	}
	for i, shop := range shops {
		resp.Shops[i] = shop.ToResponse()
	}
	return resp, nil
}

func (s *shop) GetByID(ctx context.Context, req *model.IDRequest) (*model.ShopResponse, error) {
	shop, err := s.store.SelectByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return shop.ToResponse(), nil
}
