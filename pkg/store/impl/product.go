package impl

import (
	"context"
	"financial-bi/internal/query"
	"financial-bi/pkg/model"

	"gorm.io/gen/field"
)

type product struct{}

func NewProduct() *product {
	return &product{}
}

func (p *product) SelectAll(ctx context.Context, req *model.PaginationRequest) ([]*model.Product, int64, error) {
	//q := query.product

	expr := p.sortProduct(req.Sort, req.Asc)
	return expr.WithContext(ctx).FindByPage(req.Offset, req.Limit)
}

func (p *product) SelectByID(ctx context.Context, id uint) (*model.Product, error) {
	q := query.Product
	return q.WithContext(ctx).Where(q.ID.Eq(id)).First()
}

func (*product) sortProduct(column string, isAsc bool) (expr query.IProductDo) {
	var ex field.OrderExpr
	db := query.Product

	switch column {
	case db.Name.ColumnName().String():
		ex = db.Name
	case db.ID.ColumnName().String():
		ex = db.ID
	case db.UpdatedAt.ColumnName().String():
		ex = db.UpdatedAt
	default:
		ex = db.CreatedAt
	}
	if !isAsc {
		return db.Order(ex.Desc())
	}
	return db.Order(ex)
}
