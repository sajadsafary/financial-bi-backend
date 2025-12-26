package middleware

import (
	//"silver/internal/erroring"
	//"silver/pkg/model"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var (
	publicRoutes                 map[string]bool = make(map[string]bool, 1000)
	anonymousAccessAllowedRoutes map[string]bool = make(map[string]bool, 1000)
)

func Recover() echo.MiddlewareFunc {
	return middleware.Recover()
}

//func Sentry() echo.MiddlewareFunc {
//	return sentryecho.New(sentryecho.Options{
//		Repanic:         true,
//		WaitForDelivery: false,
//		Timeout:         2 * time.Second,
//	})
//}

//func Security(s *model.Security) echo.MiddlewareFunc {
//	return middleware.SecureWithConfig(middleware.SecureConfig{
//		XSSProtection:         s.XSSProtection,
//		ContentTypeNosniff:    s.ContentTypeNosniff,
//		XFrameOptions:         s.XFrameOptions,
//		HSTSMaxAge:            s.HSTSMaxAge,
//		HSTSExcludeSubdomains: s.HSTSExcludeSubdomains,
//		ContentSecurityPolicy: s.ContentSecurityPolicy,
//		ReferrerPolicy:        s.ReferrerPolicy,
//		CSPReportOnly:         s.CSPReportOnly,
//		HSTSPreloadEnabled:    s.HSTSPreloadEnabled,
//	})
//}

//func Timeout(t *model.Timeout) echo.MiddlewareFunc {
//	return middleware.TimeoutWithConfig(middleware.TimeoutConfig{
//		ErrorMessage: "API timeout error",
//		OnTimeoutRouteErrorHandler: func(err error, c echo.Context) {
//			erroring.NewReportError("timeout reached: %ds. path: %s: %v", t.API, c.Path(), err)
//		},
//		Timeout: t.API * time.Second,
//	})
//}

//func RateLimiter(r *model.RateLimit) echo.MiddlewareFunc {
//	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
//		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
//			middleware.RateLimiterMemoryStoreConfig{
//				Rate:      rate.Limit(r.Limitation),
//				Burst:     r.Burst,
//				ExpiresIn: r.ExpiresIn * time.Minute,
//			},
//		),
//		IdentifierExtractor: func(c echo.Context) (string, error) {
//			if c.RealIP() == "" {
//				return "", fmt.Errorf("empty ip")
//			}
//			return c.RealIP(), nil
//		},
//		ErrorHandler: func(c echo.Context, err error) error {
//			msg := fmt.Sprintf("unable to identify the client: %v", err)
//			logrus.Error(msg)
//			erroring.NewReportError("%s", msg)
//			return erroring.ErrForbidden
//		},
//		DenyHandler: func(c echo.Context, identifier string, err error) error {
//			msg := fmt.Sprintf("to many attempts from %s on %s: %v", identifier, c.Path(), err)
//			logrus.Error(msg)
//			erroring.NewReportError("%s", msg)
//			return erroring.ErrTooManyAttempts
//		},
//	})
//}

//func CORS(cors *model.CORS) echo.MiddlewareFunc {
//	if cors == nil ||
//		cors.Headers == nil ||
//		len(cors.Headers) == 0 ||
//		(len(cors.Headers) == 1 && cors.Headers[0] == "") {
//		return middleware.CORS()
//	}
//	return middleware.CORSWithConfig(middleware.CORSConfig{
//		AllowOrigins: cors.Origins,
//		AllowHeaders: append([]string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization}, cors.Headers...),
//	})
//}
//
//func GetCurrentUserDetails(c echo.Context) (*model.User, error) {
//	u, ok := c.Get("user-details").(*model.User)
//	if !ok {
//		return nil, erroring.ErrUnauthorized
//	}
//	return u, nil
//}
//
//func GetCurrentUser(c echo.Context) (*model.JWTClaims, error) {
//	u, ok := c.Get("user").(*jwt.Token)
//	if !ok {
//		return nil, erroring.ErrUnauthorized
//	}
//	user, ok := u.Claims.(*model.JWTClaims)
//	if !ok {
//		return nil, erroring.ErrUnauthorized
//	}
//	if user.UserRID == uuid.Nil {
//		return nil, erroring.ErrUnauthorized
//	}
//	return user, nil
//}

func Public(route *echo.Route) *echo.Route {
	publicRoutes[route.Path] = true
	return route
}

//func AnonymousAccessAllowed(route *echo.Route) *echo.Route {
//	anonymousAccessAllowedRoutes[route.Path] = true
//	return route
//}
//
//func anonymousAllowed(c echo.Context) bool {
//	return anonymousAccessAllowedRoutes[c.Path()]
//}
//
//func skipCasbin(c echo.Context) bool {
//	return skipAuth(c) || anonymousAccessAllowedRoutes[c.Path()]
//}
//
//func skipAuth(c echo.Context) bool {
//	return publicRoutes[c.Path()]
//}
