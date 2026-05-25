package http

import (
	"doublestar/financial/internal/financial/core/domain"

	"doublestar/financial/internal/financial/api/http/dto"

	"github.com/gofiber/fiber/v3"
)

func (c *Controller) GetTransaction(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	txn, err := c.srv.GetTransaction(ctx.Context(), id)
	if err != nil {
		if err == domain.ErrTransactionNotFound {
			return ctx.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: "transaction not found"})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	resp := &dto.TransactionResponse{}
	resp.FromDomain(txn)
	return ctx.JSON(resp)
}
