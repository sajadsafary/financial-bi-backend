package erroring

import (
	"net/http"

	"github.com/jackc/pgconn"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func postgresError(err *pgconn.PgError, l *i18n.Localizer) *ErrorResponse {
	switch err.Code {
	case "23505":
		return &ErrorResponse{
			ErrorType:  typeError,
			Message:    localizeErrorMessage(l, "already-exists", map[string]string{"entity": err.ConstraintName}),
			Metadata:   nil,
			StatusCode: http.StatusBadRequest,
		}
	case "23514":
		return &ErrorResponse{
			ErrorType:  typeError,
			Message:    localizeErrorMessage(l, "temporary-issue", nil),
			Metadata:   nil,
			StatusCode: http.StatusBadRequest,
		}
	}
	return nil
}
