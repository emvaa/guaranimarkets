package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/account"
	"github.com/guarani-markets/core/internal/bet"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/market"
)

// APIResponse is the standard response envelope.
type APIResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

// Meta holds pagination metadata.
type Meta struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Count  int `json:"count"`
}

func ok(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(APIResponse{Success: true, Data: data})
}

func created(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusCreated).JSON(APIResponse{Success: true, Data: data})
}

func okList(c *fiber.Ctx, data any, limit, offset, count int) error {
	return c.Status(fiber.StatusOK).JSON(APIResponse{
		Success: true,
		Data:    data,
		Meta:    &Meta{Limit: limit, Offset: offset, Count: count},
	})
}

func fail(c *fiber.Ctx, err error) error {
	status := fiber.StatusInternalServerError
	msg := "internal server error"

	if err != nil {
		msg = err.Error()
	}

	switch {
	case errors.Is(err, market.ErrNotFound),
		errors.Is(err, bet.ErrNotFound),
		errors.Is(err, account.ErrNotFound):
		status = fiber.StatusNotFound

	case errors.Is(err, ledger.ErrInsufficientFunds):
		status = fiber.StatusPaymentRequired

	case errors.Is(err, ledger.ErrDuplicateEntry),
		errors.Is(err, bet.ErrDuplicate):
		status = fiber.StatusConflict

	case isValidationError(err):
		status = fiber.StatusBadRequest
	}

	return c.Status(status).JSON(APIResponse{Success: false, Error: msg})
}

func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	// Errors from validation functions start with known prefixes
	msg := err.Error()
	prefixes := []string{
		"market: title", "market: initial_liquidity", "market: fee_bps",
		"bet: market_id", "bet: account_id", "bet: side", "bet: amount",
		"bet: idempotency_key", "resolution: market_id", "resolution: outcome",
		"account: deposit",
	}
	for _, p := range prefixes {
		if len(msg) >= len(p) && msg[:len(p)] == p {
			return true
		}
	}
	return false
}
