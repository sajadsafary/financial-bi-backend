package impl

import (
	"context"
	"financial-bi/internal/query"
	"financial-bi/pkg/model"

	"gorm.io/gen/field"
)

type shop struct{}

func NewShop() *shop {
	return &shop{}
}

func (s *shop) SelectAll(ctx context.Context, req *model.PaginationRequest) ([]*model.Shop, int64, error) {
	//q := query.Shop

	expr := s.sortShop(req.Sort, req.Asc)
	return expr.WithContext(ctx).FindByPage(req.Offset, req.Limit)
}

func (s *shop) SelectByID(ctx context.Context, id uint) (*model.Shop, error) {
	q := query.Shop
	return q.WithContext(ctx).Where(q.ID.Eq(id)).First()
}

func (*shop) sortShop(column string, isAsc bool) (expr query.IShopDo) {
	var ex field.OrderExpr
	db := query.Shop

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
