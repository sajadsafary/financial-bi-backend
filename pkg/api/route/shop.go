package route

import (
	"financial-bi/pkg/api/controller/user"
	"financial-bi/pkg/api/middleware"

	"github.com/labstack/echo/v4"
)

type Shop struct {
	UserC *user.Shop
}

func (s *Shop) user(v1 *echo.Group) {
	middleware.Public(v1.GET("", s.UserC.Get))
	middleware.Public(v1.GET("/:id", s.UserC.GetByID))
}
