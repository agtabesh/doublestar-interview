package http

import (
	"doublestar/financial/internal/financial/core/domain"

	"doublestar/financial/internal/financial/api/http/dto"

	"github.com/gofiber/fiber/v3"
)

func (c *Controller) GetAccount(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	state, err := c.srv.GetAccount(ctx.Context(), id)
	if err != nil {
		if err == domain.ErrAccountNotFound {
			return ctx.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	resp := &dto.AccountResponse{}
	resp.FromDomain(state)
	return ctx.JSON(resp)
}
