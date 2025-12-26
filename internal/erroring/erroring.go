package erroring

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgconn"
	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/sirupsen/logrus"
	"golang.org/x/text/language"
)

const (
	typeNotFound             = "not-found"
	typeValidation           = "validation"
	typeError                = "Error"
	tokenExpired             = "token-expired"
	invalidToken             = "invalid-token"
	typeUnauthorized         = "unauthorized"
	typeForbidden            = "forbidden"
	typeExpiredOtp           = "expired-otp"
	typeInsufficientKYCLevel = "insufficient-kyc-level"
	typePriceMisMatch        = "price-mismatch"
	shippingInsuranceLimit   = "shipping-insurance-limit"
)

func NewErrorHandler(bundle *i18n.Bundle, details bool) *errorHandler {
	return &errorHandler{b: bundle, details: details}
}

type errorHandler struct {
	b       *i18n.Bundle
	details bool
}

func localizeErrorMessage(l *i18n.Localizer, messageID string, templateData map[string]string) string {
	message, err := l.Localize(&i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: templateData,
	})
	if err != nil {
		logrus.Error("Failed to localize error message:", err.Error())
	}
	return message
}

func (e *errorHandler) Handle(err error, c echo.Context) {
	activeLanguage := language.Persian // Default to Persian
	lValue := c.Request().Header.Get("X-Lang")
	if t, _, err := language.ParseAcceptLanguage(lValue); err == nil && len(t) > 0 {
		activeLanguage = t[0]
	}
	l := i18n.NewLocalizer(e.b, activeLanguage.String())
	res := e.handle(err, l, c)
	c.JSON(res.StatusCode, res)
}

func (e *errorHandler) handle(err error, l *i18n.Localizer, c echo.Context) *ErrorResponse {
	switch {
	case isGormError(err):
		if res := gormError(err, l); res != nil {
			return res
		}
	//case isJWTError(err):
	//	return jwtError(err, l)
	default:
		switch eT := err.(type) {
		case *AlreadyExists:
			eT.response(l)
		case validator.ValidationErrors:
			return validationError(l, eT)
		//case *mysql.MySQLError:
		//	if res := mysqlError(eT, l); res != nil {
		//		return res
		//	}
		case *pgconn.PgError:
			if res := postgresError(eT, l); res != nil {
				return res
			}
		case *echo.HTTPError:
			return handleHTTP(l, eT)
		case reportError:
			//if e.sentryClient != nil {
			//	e.sentryClient.CaptureException(eT, &sentry.EventHint{
			//		Request: c.Request(),
			//	}, nil)
			//}
		case customError:
			return eT.response(l)
		}
	}
	msg := ""
	if e.details {
		msg = err.Error()
	}
	return &ErrorResponse{
		ErrorType:  typeError,
		Message:    localizeErrorMessage(l, "service-unavailable", nil),
		Metadata:   map[string]interface{}{"default": msg},
		StatusCode: http.StatusInternalServerError,
	}
}
