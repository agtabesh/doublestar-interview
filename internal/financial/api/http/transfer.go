package http

import (
	"doublestar/financial/internal/financial/core/domain"

	"doublestar/financial/internal/financial/api/http/dto"

	"github.com/gofiber/fiber/v3"
)

func (c *Controller) Transfer(ctx fiber.Ctx) error {
	var req dto.TransferRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid request body"})
	}

	saga, err := c.srv.CreateTransfer(ctx.Context(), req.From, req.To, req.Amount)
	if err != nil {
		switch err {
		case domain.ErrSelfTransfer:
			return ctx.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: err.Error()})
		case domain.ErrInvalidAmount:
			return ctx.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: err.Error()})
		default:
			return ctx.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
		}
	}

	resp := &dto.TransferResponse{}
	resp.FromDomain(saga)
	return ctx.JSON(resp)
}
