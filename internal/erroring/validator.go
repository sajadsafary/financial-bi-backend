package erroring

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func validationError(l *i18n.Localizer, err validator.ValidationErrors) *ErrorResponse {
	m := make(map[string]interface{})
	for _, err := range err {
		t := err.Tag()

		// Required decimal fields are handled using 'dgt,' our custom tag that indicates they should be greater than 0.
		if err.Tag() == "dgt" {
			t = "required"
		}
		m[err.Field()] = []ErrorResponse{
			{
				ErrorType: t,
				Message:   localizeErrorMessage(l, "validation."+t, map[string]string{"field": err.Field(), "param": err.Param()}),
				Metadata: map[string]interface{}{
					"default": err.Error(),
				},
			},
		}
	}
	return &ErrorResponse{
		ErrorType:  typeValidation,
		Message:    localizeErrorMessage(l, "validation.error", nil),
		Metadata:   m,
		StatusCode: http.StatusBadRequest,
	}
}
