package handlers

import (
	"database/sql"

	"github.com/Em1rGuven/crypto-market-service/transactions"
	"github.com/gofiber/fiber/v2"
)

type PriceProvider interface {
	GetPrice(string) (float64, bool)
}

type Handlers struct {
	DB       *sql.DB
	Provider PriceProvider
}

type Request struct {
	UserID int     `json:"userid"`
	Amount float64 `json:"amount"`
}

func (h *Handlers) Buy(c *fiber.Ctx) error {
	crypto := c.Params("crypto", "unknown")

	req := new(Request)
	if err := c.BodyParser(req); err != nil {
		return c.JSON(fiber.Map{
			"code": 400,
			"err":  err,
		})
	}

	if req.Amount <= 0 {
		return c.JSON(fiber.Map{
			"code": 400,
			"err":  "amount cannot be negative",
		})
	}

	price, ok := h.Provider.GetPrice(crypto)
	if !ok {
		return c.JSON(fiber.Map{
			"code": 404,
			"err":  "invalid entity",
		})
	}

	if err := transactions.Buy(h.DB, req.UserID, crypto, req.Amount, price); err != nil {
		return c.JSON(fiber.Map{
			"code": 500,
			"err":  err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "done",
	})
}

func (h *Handlers) Sell(c *fiber.Ctx) error {
	crypto := c.Params("crypto", "unknown")

	req := new(Request)
	if err := c.BodyParser(req); err != nil {
		return c.JSON(fiber.Map{
			"err": err,
		})
	}

	if req.Amount <= 0 {
		return c.JSON(fiber.Map{
			"code": 400,
			"err":  "amount cannot be negative",
		})
	}

	price, ok := h.Provider.GetPrice(crypto)
	if !ok {
		return c.JSON(fiber.Map{
			"code": 404,
			"err":  "invalid entity",
		})
	}
	if err := transactions.Sell(h.DB, req.UserID, crypto, req.Amount, price); err != nil {
		return c.JSON(fiber.Map{
			"err": err,
		})
	}

	return c.JSON(fiber.Map{
		"message": "done",
	})
}
