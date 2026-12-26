package handlers

import (
	"database/sql"
	"errors"
	"strconv"

	"github.com/Em1rGuven/crypto-market-service/database"
	"github.com/gofiber/fiber/v2"
)

func (h *Handlers) UserPortfolio(c *fiber.Ctx) error {
	userID, err := strconv.Atoi(c.Params("userid"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"err": "invalid userid"})
	}

	data, err := database.GetUserPortfolio(h.DB, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"err": err.Error()})
	}
	return c.JSON(data)
}

func (h *Handlers) UserNetWorth(c *fiber.Ctx) error {
	userID, err := strconv.Atoi(c.Params("userid"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"err": "invalid userid"})
	}

	data, err := database.GetUserNetWorth(h.DB, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"err": "user not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"err": err.Error()})
	}
	return c.JSON(data)
}

func (h *Handlers) TransactionHistory(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 50)
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	data, err := database.GetTransactionHistory(h.DB, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"err": err.Error()})
	}
	return c.JSON(data)
}

func (h *Handlers) MarketSummary(c *fiber.Ctx) error {
	data, err := database.GetMarketSummary(h.DB)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"err": err.Error()})
	}
	return c.JSON(data)
}

func (h *Handlers) MaskedUsers(c *fiber.Ctx) error {
	data, err := database.GetMaskedUsers(h.DB)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"err": err.Error()})
	}
	return c.JSON(data)
}
