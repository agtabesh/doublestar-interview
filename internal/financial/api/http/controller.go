package http

import (
	financialsrv "doublestar/financial/internal/financial/core/service"

	"github.com/gofiber/fiber/v3"
)

type Controller struct {
	srv *financialsrv.Service
}

func New(app *fiber.App, srv *financialsrv.Service) *Controller {
	c := &Controller{srv: srv}
	app.Post("/accounts", c.CreateAccount)
	app.Get("/accounts/:id", c.GetAccount)
	app.Post("/transactions/transfer", c.Transfer)
	app.Get("/transactions/:id", c.GetTransaction)
	app.Get("/ledger", c.GetLedger)
	return c
}
