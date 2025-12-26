package user

import (
	"financial-bi/pkg/logic"
	"financial-bi/pkg/model"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Product struct {
	logic logic.Product
}

func NewProduct(l logic.Product) *Product {
	return &Product{
		logic: l,
	}
}

// GetProducts returns the Product
//
//	@Summary		Get products
//	@Description	Get products
//	@Tags			Product
//	@Accept			json
//	@Produce		json
//	@Param			limit	query		int		true	"Limit rows."
//	@Param			offset	query		int		false	"Offset rows."
//	@Param			sort	query		string	false	"Sort by"
//	@Param			asc		query		bool	false	"Asc"	default(false)
//	@Success		200		{object}	model.ProductsResponse
//	@Failure		400		{object}	erroring.ErrorResponse
//	@Failure		500		{object}	erroring.ErrorResponse
//	@Router			/products [get]
func (p *Product) GetProducts(c echo.Context) error {
	r := &model.PaginationRequest{}
	if err := c.Bind(r); err != nil {
		return err
	}
	response, err := p.logic.GetAll(c.Request().Context(), r)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response)
}

// GetProductByID godoc
//
//	@Summary		Get product By ID
//	@Description	Retrieve just n product.
//	@Tags			Product
//	@Accept			json
//	@Produce		json
//	@Security		Bearer
//	@Param			id	path		int	true	"Provide product ID."
//	@Success		200	{object}	model.ProductResponse
//	@Failure		400	{object}	erroring.ErrorResponse
//	@Failure		401	{object}	erroring.ErrorResponse
//	@Failure		404	{object}	erroring.ErrorResponse
//	@Failure		500	{object}	erroring.ErrorResponse
//	@Router			/products/{id} [get]
func (a *Product) GetProductByID(c echo.Context) error {
	request := &model.IDRequest{}
	if err := c.Bind(request); err != nil {
		return err
	}
	response, err := a.logic.GetByID(c.Request().Context(), request)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response)
}
