package server

import (
	"financial-bi/docs"
	"financial-bi/pkg/api/route"
	"financial-bi/pkg/model"

	userController "financial-bi/pkg/api/controller/user"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"

	"gorm.io/gorm"
)

type Server struct {
	env    *model.Env
	echo   *echo.Echo
	router *route.Route
	store  *Store
}

func New(env *model.Env, echo *echo.Echo, db *gorm.DB) *Server {
	store := NewStore(env, db)
	logic := NewLogic(env, store)

	return &Server{
		env:   env,
		echo:  echo,
		store: store,
		router: &route.Route{
			Root: &route.Root{},
			Shop: &route.Shop{
				UserC: userController.NewShop(logic.Shop),
			},
			Product: &route.Product{
				UserC: userController.NewProduct(logic.Product),
			},
		},
	}
}

func (s *Server) SetupUser() {
	user := s.echo.Group(s.env.App.User.Path)
	//user.Use(s.auth.Jwt(false))
	//user.Use(s.auth.Casbin())

	s.router.UserRoutes(user)
	s.router.SwaggerRoute(user, s.env.App.User.Host, s.env.App.User.Path,
		s.env.Swagger.UserSwagger, docs.SwaggerInfouser, "user")
}

//func (s *Server) SetupAdmin() {
//	admin := s.echo.Group(s.env.App.Admin.Path)
//	admin.Use(s.auth.Jwt(true))
//	admin.Use(s.auth.Casbin())
//
//	s.router.AdminRoutes(admin)
//	s.router.SwaggerRoute(admin, s.env.App.Admin.Host, s.env.App.Admin.Path,
//		s.env.Swagger.AdminSwagger, docs.SwaggerInfoadmin, "admin")
//}

func (s *Server) Start() {
	logrus.Fatal(s.echo.Start(s.env.Server.Host + ":" + s.env.Server.Port))
}
