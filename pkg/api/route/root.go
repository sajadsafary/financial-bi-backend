package route

import (
	"financial-bi/pkg/api/controller/user"
	"financial-bi/pkg/api/middleware"

	"github.com/labstack/echo/v4"
)

type Root struct {
	InternalC *user.Root
}

func (r *Root) user(v1 *echo.Group) {
	middleware.Public(v1.GET("/health", r.InternalC.Health))
}
