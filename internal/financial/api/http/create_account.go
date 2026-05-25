package http

import (
	"doublestar/financial/internal/financial/core/domain"

	"doublestar/financial/internal/financial/api/http/dto"

	"github.com/gofiber/fiber/v3"
)

func (c *Controller) CreateAccount(ctx fiber.Ctx) error {
	var req dto.CreateAccountRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid request body"})
	}
	if req.ID == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "id is required"})
	}
	if req.Balance < 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "balance must be non-negative"})
	}

	account := req.ToDomain()
	if err := c.srv.CreateAccount(ctx.Context(), account); err != nil {
		if err == domain.ErrDuplicateAccount {
			return ctx.Status(fiber.StatusConflict).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	resp := &dto.AccountResponse{}
	resp.FromDomain(account)
	return ctx.Status(fiber.StatusCreated).JSON(resp)
}
