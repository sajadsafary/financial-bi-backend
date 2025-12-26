package route

import (
	"financial-bi/pkg/api/controller/user"
	"financial-bi/pkg/api/middleware"

	"github.com/labstack/echo/v4"
)

type Product struct {
	UserC *user.Product
}

func (s *Product) user(v1 *echo.Group) {
	middleware.Public(v1.GET("", s.UserC.GetProducts))
}
