package impl

import (
	"context"
	"financial-bi/pkg/model"
	"financial-bi/pkg/store"
)

type product struct {
	store store.Product
}

func NewProduct(store store.Product) *product {
	return &product{
		store: store,
	}
}

func (p *product) GetAll(ctx context.Context, req *model.PaginationRequest) (*model.ProductsResponse, error) {
	products, rows, err := p.store.SelectAll(ctx, req)
	if err != nil {
		return nil, err
	}

	resp := &model.ProductsResponse{
		PaginationResponse: model.PaginationResponse{
			Total:  rows,
			Limit:  req.Limit,
			Offset: req.Offset,
		},
		Products: make([]*model.ProductResponse, len(products)),
	}
	for i, product := range products {
		resp.Products[i] = product.ToResponse()
	}
	return resp, nil
}

func (p *product) GetByID(ctx context.Context, req *model.IDRequest) (*model.ProductResponse, error) {
	product, err := p.store.SelectByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	return product.ToResponse(), nil
}
