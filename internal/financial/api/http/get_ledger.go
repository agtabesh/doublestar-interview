package http

import (
	"strconv"
	"time"

	"doublestar/financial/internal/financial/api/http/dto"
	"doublestar/financial/internal/financial/core/port"

	"github.com/gofiber/fiber/v3"
)

func (c *Controller) GetLedger(ctx fiber.Ctx) error {
	transactionID := ctx.Query("transaction_id", "")
	accountID := ctx.Query("account_id", "")
	fromStr := ctx.Query("from", "")
	toStr := ctx.Query("to", "")
	limitStr := ctx.Query("limit", "50")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 50
	}

	filter := port.LedgerFilter{
		TransactionID: transactionID,
		AccountID:     accountID,
		Limit:         limit,
	}

	if fromStr != "" {
		t, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid 'from' date, use RFC3339"})
		}
		filter.From = &t
	}
	if toStr != "" {
		t, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid 'to' date, use RFC3339"})
		}
		filter.To = &t
	}

	entries, err := c.srv.GetLedgerEntries(ctx.Context(), filter)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	items := make([]dto.LedgerEntryResponse, len(entries))
	for i, e := range entries {
		items[i].FromDomain(&e)
	}

	return ctx.JSON(dto.LedgerListResponse{Entries: items})
}
