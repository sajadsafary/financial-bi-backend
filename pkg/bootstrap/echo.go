package bootstrap

import (
	"financial-bi/internal/erroring"
	"financial-bi/pkg/model"
	"financial-bi/pkg/store"

	"github.com/labstack/echo-contrib/echoprometheus"
	"github.com/labstack/echo/v4"
	echoMiddlewere "github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
	"go.elastic.co/apm/module/apmechov4/v2"
)

func NewEcho(env *model.Env) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.Use(echoMiddlewere.RequestLoggerWithConfig(echoMiddlewere.RequestLoggerConfig{
		LogURI:       true,
		LogStatus:    true,
		LogRemoteIP:  true,
		LogMethod:    true,
		LogUserAgent: !env.Log.Debug,
		LogLatency:   true,
		LogError:     true,
		LogValuesFunc: func(c echo.Context, v echoMiddlewere.RequestLoggerValues) error {
			if v.Error == nil {
				if !env.Log.Debug {
					return nil
				}
				logrus.WithFields(logrus.Fields{
					"URI":          v.URI,
					"status":       v.Status,
					"remoteIP":     v.RemoteIP,
					"method":       v.Method,
					"userAgent":    v.UserAgent,
					"latency":      v.Latency,
					"responseSize": v.ResponseSize,
				}).Info("request")
			} else {

				logrus.WithFields(logrus.Fields{
					"URI":          v.URI,
					"status":       v.Status,
					"error":        v.Error,
					"remoteIP":     v.RemoteIP,
					"method":       v.Method,
					"userAgent":    v.UserAgent,
					"latency":      v.Latency,
					"responseSize": v.ResponseSize,
				}).Warn("request error")
			}
			return nil
		},
	}))
	e.Use(echoprometheus.NewMiddleware("silver"))
	e.Use(apmechov4.Middleware())
	e.Binder = store.NewBinder()
	//sentryClient, err := store.NewSentry(env)
	//if err != nil {
	//	logrus.Fatalf("sentry.Init: %s", err)
	//}
	e.HTTPErrorHandler = erroring.NewErrorHandler(store.NewLocalizerBundle(env.Locale.ErrorDir), env.App.ErrorDetails).Handle

	//e.Use(middleware.CORS(env.CORS))
	//e.Use(middleware.RateLimiter(env.RateLimit))
	//e.Use(middleware.Timeout(env.Timeout))
	//e.Use(middleware.Sentry())
	//e.Use(middleware.Security(env.Security))
	if env.Server.Recover {
		e.Use(echoMiddlewere.RecoverWithConfig(echoMiddlewere.RecoverConfig{
			LogErrorFunc: func(c echo.Context, err error, stack []byte) error {
				logrus.WithError(err).WithField("stack", string(stack)).Error("Echo Panic Recover")
				return err
			},
		}))
	}

	return e
}
