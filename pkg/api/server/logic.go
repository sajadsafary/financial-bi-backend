package server

import "financial-bi/pkg/model"

type Logic struct {
}

func NewLogic(env *model.Env, s *Store) *Logic {
	return &Logic{}
}
