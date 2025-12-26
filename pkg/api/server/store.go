package server

import (
	"financial-bi/pkg/model"
	"gorm.io/gorm"
)

type Store struct {
}

func NewStore(env *model.Env, db *gorm.DB) *Store {
	return &Store{}
}
