package route

import (
	"financial-bi/pkg/api/middleware"
	"financial-bi/pkg/model"
	"net/http"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
	"github.com/swaggo/swag"
)

type Route struct {
	Root    *Root
	Shop    *Shop
	Product *Product
}

func (r *Route) UserRoutes(v1 *echo.Group) {
	r.Root.user(v1)
	r.Shop.user(v1.Group("/shops"))
	r.Product.user(v1.Group("/products"))
}

func (r *Route) SwaggerRoute(
	e *echo.Group, host, path string,
	info *model.SwaggerInfo,
	specs *swag.Spec,
	instanceName string,
) {
	if info.Serve {
		specs.Title = info.Title
		specs.Version = info.Version
		specs.Description = info.Description
		specs.Host = host
		specs.BasePath = path
		WrapHandler := echoSwagger.EchoWrapHandler(echoSwagger.InstanceName(instanceName))
		middleware.Public(e.GET("/swagger", func(c echo.Context) error {
			return c.Redirect(http.StatusTemporaryRedirect, c.Path()+"/index.html")
		}))
		middleware.Public(e.GET("/swagger/*", WrapHandler))
	}
}
