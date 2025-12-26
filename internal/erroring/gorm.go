package erroring

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	ErrRecordNotFound = gorm.ErrRecordNotFound
	ErrDuplicatedKey  = gorm.ErrDuplicatedKey
)

func isGormError(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound) ||
		errors.Is(err, gorm.ErrInvalidTransaction) ||
		errors.Is(err, gorm.ErrNotImplemented) ||
		errors.Is(err, gorm.ErrMissingWhereClause) ||
		errors.Is(err, gorm.ErrUnsupportedRelation) ||
		errors.Is(err, gorm.ErrPrimaryKeyRequired) ||
		errors.Is(err, gorm.ErrModelValueRequired) ||
		errors.Is(err, gorm.ErrModelAccessibleFieldsRequired) ||
		errors.Is(err, gorm.ErrSubQueryRequired) ||
		errors.Is(err, gorm.ErrInvalidData) ||
		errors.Is(err, gorm.ErrUnsupportedDriver) ||
		errors.Is(err, gorm.ErrRegistered) ||
		errors.Is(err, gorm.ErrInvalidField) ||
		errors.Is(err, gorm.ErrEmptySlice) ||
		errors.Is(err, gorm.ErrDryRunModeUnsupported) ||
		errors.Is(err, gorm.ErrInvalidDB) ||
		errors.Is(err, gorm.ErrInvalidValue) ||
		errors.Is(err, gorm.ErrInvalidValueOfLength) ||
		errors.Is(err, gorm.ErrPreloadNotAllowed) ||
		errors.Is(err, gorm.ErrDuplicatedKey) ||
		errors.Is(err, gorm.ErrForeignKeyViolated)
}

func gormError(err error, l *i18n.Localizer) *ErrorResponse {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return gormNotFound(l)
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return gormDuplicatedKey(l)
	}
	// TODO: Handle other gorm errors
	return nil
}

func gormNotFound(l *i18n.Localizer) *ErrorResponse {
	message := localizeErrorMessage(l, "not-found", nil)
	return &ErrorResponse{
		ErrorType:  typeNotFound,
		Message:    message,
		Metadata:   nil,
		StatusCode: http.StatusNotFound,
	}
}

func gormDuplicatedKey(l *i18n.Localizer) *ErrorResponse {
	message := localizeErrorMessage(l, "duplicated-key", nil)
	return &ErrorResponse{
		ErrorType:  typeValidation,
		Message:    message,
		Metadata:   nil,
		StatusCode: http.StatusBadRequest,
	}
}
