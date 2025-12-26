package user

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type Root struct{}

func NewRoot() *Root {
	return &Root{}
}

// Health godoc
//
//	@Summary		Health Check
//	@Description	Get application health status.
//	@Tags			System
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	string
//	@Failure		500	{object}	erroring.ErrorResponse
//	@Router			/health [get]
func (r *Root) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, "financial-bi")
}
