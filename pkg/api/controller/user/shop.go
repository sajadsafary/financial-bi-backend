package user

import (
	"financial-bi/pkg/logic"
	"financial-bi/pkg/model"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Shop struct {
	logic logic.Shop
}

func NewShop(l logic.Shop) *Shop {
	return &Shop{
		logic: l,
	}
}

// Get returns the Shop
//
//	@Summary		Get Shops
//	@Description	Get Shops
//	@Tags			Shop
//	@Accept			json
//	@Produce		json
//	@Param			limit	query		int		true	"Limit rows."
//	@Param			offset	query		int		false	"Offset rows."
//	@Param			sort	query		string	false	"Sort by"
//	@Param			asc		query		bool	false	"Asc"	default(false)
//	@Success		200		{object}	model.ShopsResponse
//	@Failure		400		{object}	erroring.ErrorResponse
//	@Failure		500		{object}	erroring.ErrorResponse
//	@Router			/shops [get]
func (s *Shop) Get(c echo.Context) error {
	r := &model.PaginationRequest{}
	if err := c.Bind(r); err != nil {
		return err
	}
	response, err := s.logic.GetAll(c.Request().Context(), r)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response)
}

// GetByID godoc
//
//	@Summary		Get shop By ID
//	@Description	Retrieve just n shop.
//	@Tags			Shop
//	@Accept			json
//	@Produce		json
//	@Security		Bearer
//	@Param			id	path		int	true	"Provide shop ID."
//	@Success		200	{object}	model.ShopResponse
//	@Failure		400	{object}	erroring.ErrorResponse
//	@Failure		401	{object}	erroring.ErrorResponse
//	@Failure		404	{object}	erroring.ErrorResponse
//	@Failure		500	{object}	erroring.ErrorResponse
//	@Router			/shops/{id} [get]
func (s *Shop) GetByID(c echo.Context) error {
	request := &model.IDRequest{}
	if err := c.Bind(request); err != nil {
		return err
	}
	response, err := s.logic.GetByID(c.Request().Context(), request)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response)
}
