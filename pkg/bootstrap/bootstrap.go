package bootstrap

import (
	"financial-bi/pkg/model"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type Bootstrap struct {
	Env  *model.Env
	Echo *echo.Echo
	DB   *gorm.DB
}

func New(applicationType string) *Bootstrap {
	env := model.NewEnv()

	SetupLogrus(env.Log.Level)

	e := NewEcho(env)

	db := NewDatabase(env)

	return &Bootstrap{
		Env:  env,
		Echo: e,
		DB:   db,
	}
}
