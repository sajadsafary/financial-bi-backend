package erroring

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func strconvError(l *i18n.Localizer, err *strconv.NumError) *ErrorResponse {
	message := localizeErrorMessage(l, "bad-request", nil)
	metadataMap := make(map[string]any)
	parseParts := strings.Split(err.Func, "Parse")
	requiredType := ""
	if len(parseParts) > 1 {
		requiredType = parseParts[1]
	}
	metadataMap["path-param"] = []ErrorResponse{
		{
			ErrorType: "type-mismatch",
			Message: localizeErrorMessage(l, "validation.type-mismatch",
				map[string]string{
					"inputType":    err.Num,
					"requiredType": requiredType,
					"field":        "path-param",
				},
			),
			Metadata: nil,
		},
	}
	metadataMap["default"] = err.Error()
	return &ErrorResponse{
		ErrorType:  typeValidation,
		Message:    message,
		Metadata:   metadataMap,
		StatusCode: http.StatusBadRequest,
	}
}

func unmarshalType(l *i18n.Localizer, err *json.UnmarshalTypeError) *ErrorResponse {
	metadataMap := make(map[string]any)
	metadataMap[err.Field] = []ErrorResponse{
		{
			ErrorType: "validation.type-mismatch",
			Message: localizeErrorMessage(l, "validation.type-mismatch",
				map[string]string{
					"inputType":    err.Value,
					"requiredType": err.Type.String(),
					"field":        err.Field,
				},
			),
			Metadata: map[string]interface{}{
				"default": err.Error(),
			},
		},
	}
	return &ErrorResponse{
		ErrorType:  typeValidation,
		Message:    localizeErrorMessage(l, "validation.error", nil),
		Metadata:   metadataMap,
		StatusCode: http.StatusBadRequest,
	}
}

func unauthorized(l *i18n.Localizer, err error) *ErrorResponse {
	return &ErrorResponse{
		ErrorType:  typeError,
		Message:    localizeErrorMessage(l, "unauthorized", nil),
		Metadata:   map[string]any{"default": err.Error()},
		StatusCode: http.StatusUnauthorized,
	}
}

func handleHTTP(l *i18n.Localizer, err *echo.HTTPError) *ErrorResponse {
	switch e := err.Internal.(type) {
	case *strconv.NumError:
		return strconvError(l, e)
	case *json.UnmarshalTypeError:
		return unmarshalType(l, e)
		//case *echojwt.TokenExtractionError, *echojwt.TokenParsingError, *echojwt.TokenError:
		//	return unauthorized(l, e)
	}
	if err.Code == 404 {
		return &ErrorResponse{
			ErrorType: typeNotFound,
			Message: localizeErrorMessage(
				l,
				"route-not-found",
				nil,
			),
			Metadata: map[string]any{
				"default": err.Error(),
			},
			StatusCode: http.StatusNotFound,
		}
	}
	return &ErrorResponse{
		ErrorType:  typeError,
		Message:    fmt.Sprintf("%v", err.Message),
		Metadata:   map[string]any{"default": err.Error()},
		StatusCode: err.Code,
	}
}
