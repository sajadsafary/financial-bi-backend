package server

import (
	"financial-bi/pkg/model"
	"financial-bi/pkg/store"
	"financial-bi/pkg/store/impl"

	"gorm.io/gorm"
)

type Store struct {
	Env     *model.Env
	Shop    store.Shop
	Product store.Product
}

func NewStore(env *model.Env, db *gorm.DB) *Store {
	return &Store{
		Env:     env,
		Shop:    impl.NewShop(),
		Product: impl.NewProduct(),
	}
}
