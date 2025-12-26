package server

import (
	"financial-bi/pkg/logic"
	"financial-bi/pkg/logic/impl"
	"financial-bi/pkg/model"
)

type Logic struct {
	Shop    logic.Shop
	Product logic.Product
}

func NewLogic(env *model.Env, s *Store) *Logic {
	return &Logic{
		Shop:    impl.NewShop(s.Shop),
		Product: impl.NewProduct(s.Product),
	}
}
