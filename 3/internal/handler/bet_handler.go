package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/amm"
	"github.com/guarani-markets/core/internal/bet"
	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/market"
)

// BetHandler handles bet HTTP endpoints.
type BetHandler struct {
	betSvc    *bet.Service
	marketSvc *market.Service
}

func NewBetHandler(betSvc *bet.Service, marketSvc *market.Service) *BetHandler {
	return &BetHandler{betSvc: betSvc, marketSvc: marketSvc}
}

// PlaceBet POST /bets
func (h *BetHandler) PlaceBet(c *fiber.Ctx) error {
	type request struct {
		MarketID       string  `json:"market_id"`
		AccountID      string  `json:"account_id"`
		Side           string  `json:"side"`
		Amount         float64 `json:"amount"`
		IdempotencyKey string  `json:"idempotency_key"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.ErrBadRequest)
	}

	resp, err := h.betSvc.Place(bet.PlaceBetRequest{
		MarketID:       req.MarketID,
		AccountID:      req.AccountID,
		Side:           domain.BetSide(req.Side),
		Amount:         req.Amount,
		IdempotencyKey: req.IdempotencyKey,
		IPAddress:      c.IP(),
	})
	if err != nil {
		return fail(c, err)
	}

	return created(c, resp)
}

// GetBet GET /bets/:id
func (h *BetHandler) GetBet(c *fiber.Ctx) error {
	id := c.Params("id")
	b, err := h.betSvc.GetByID(id)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, b)
}

// ListBetsByMarket GET /markets/:id/bets
func (h *BetHandler) ListBetsByMarket(c *fiber.Ctx) error {
	marketID := c.Params("id")
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)

	bets, err := h.betSvc.ListByMarket(marketID, limit, offset)
	if err != nil {
		return fail(c, err)
	}

	if bets == nil {
		bets = []*domain.Bet{}
	}
	return okList(c, bets, limit, offset, len(bets))
}

// ListBetsByAccount GET /accounts/:id/bets
func (h *BetHandler) ListBetsByAccount(c *fiber.Ctx) error {
	accountID := c.Params("id")
	limit := c.QueryInt("limit", 50)
	offset := c.QueryInt("offset", 0)

	bets, err := h.betSvc.ListByAccount(accountID, limit, offset)
	if err != nil {
		return fail(c, err)
	}

	if bets == nil {
		bets = []*domain.Bet{}
	}
	return okList(c, bets, limit, offset, len(bets))
}

// QuoteBet POST /bets/quote
// Returns an AMM quote without placing a bet. Used for UI previews.
func (h *BetHandler) QuoteBet(c *fiber.Ctx) error {
	type request struct {
		MarketID string  `json:"market_id"`
		Side     string  `json:"side"`
		Amount   float64 `json:"amount"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.ErrBadRequest)
	}

	if req.MarketID == "" || req.Side == "" || req.Amount <= 0 {
		return fail(c, fiber.NewError(fiber.StatusBadRequest, "market_id, side, and amount are required"))
	}

	mkt, err := h.marketSvc.GetByID(req.MarketID)
	if err != nil {
		return fail(c, err)
	}

	amountMicro := domain.ToMicro(req.Amount)
	quote, err := amm.QuoteFromGross(mkt.PoolYes, mkt.PoolNo, domain.BetSide(req.Side), amountMicro, mkt.FeeBPS)
	if err != nil {
		return fail(c, err)
	}

	return ok(c, quote)
}
