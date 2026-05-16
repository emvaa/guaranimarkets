package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/account"
	"github.com/guarani-markets/core/internal/domain"
)

// AccountHandler handles account HTTP endpoints.
type AccountHandler struct {
	svc *account.Service
}

func NewAccountHandler(svc *account.Service) *AccountHandler {
	return &AccountHandler{svc: svc}
}

// CreateAccount POST /accounts
func (h *AccountHandler) CreateAccount(c *fiber.Ctx) error {
	type request struct {
		DisplayName string `json:"display_name"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.ErrBadRequest)
	}

	if req.DisplayName == "" {
		return fail(c, fiber.NewError(fiber.StatusBadRequest, "display_name is required"))
	}

	acc, err := h.svc.Create(req.DisplayName)
	if err != nil {
		return fail(c, err)
	}

	return created(c, acc)
}

// GetAccount GET /accounts/:id
func (h *AccountHandler) GetAccount(c *fiber.Ctx) error {
	acc, err := h.svc.GetByID(c.Params("id"))
	if err != nil {
		return fail(c, err)
	}
	return ok(c, acc)
}

// GetBalance GET /accounts/:id/balance
func (h *AccountHandler) GetBalance(c *fiber.Ctx) error {
	balance, err := h.svc.GetBalance(c.Params("id"))
	if err != nil {
		return fail(c, err)
	}

	return ok(c, fiber.Map{
		"account_id":    c.Params("id"),
		"balance_micro": balance,
		"balance":       domain.FromMicro(balance),
	})
}

// Deposit POST /accounts/:id/deposit
func (h *AccountHandler) Deposit(c *fiber.Ctx) error {
	type request struct {
		Amount         float64 `json:"amount"`
		IdempotencyKey string  `json:"idempotency_key"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.ErrBadRequest)
	}

	if req.IdempotencyKey == "" {
		return fail(c, fiber.NewError(fiber.StatusBadRequest, "idempotency_key is required"))
	}

	entry, err := h.svc.Deposit(c.Params("id"), req.Amount, req.IdempotencyKey)
	if err != nil {
		return fail(c, err)
	}

	return created(c, entry)
}

// GetLedger GET /accounts/:id/ledger
func (h *AccountHandler) GetLedger(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)

	entries, err := h.svc.GetLedgerHistory(c.Params("id"), limit, offset)
	if err != nil {
		return fail(c, err)
	}

	if entries == nil {
		entries = []*domain.LedgerEntry{}
	}
	return okList(c, entries, limit, offset, len(entries))
}

// VerifyBalance GET /accounts/:id/verify
// Audit endpoint: recalculates balance from ledger and compares to cache.
func (h *AccountHandler) VerifyBalance(c *fiber.Ctx) error {
	calculated, cached, match, err := h.svc.VerifyBalance(c.Params("id"))
	if err != nil {
		return fail(c, err)
	}

	return ok(c, fiber.Map{
		"account_id":  c.Params("id"),
		"calculated":  calculated,
		"cached":      cached,
		"match":       match,
		"discrepancy": calculated - cached,
	})
}
