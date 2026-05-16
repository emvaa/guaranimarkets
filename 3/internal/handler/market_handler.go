package handler

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/market"
)

// MarketHandler handles market HTTP endpoints.
type MarketHandler struct {
	svc *market.Service
}

func NewMarketHandler(svc *market.Service) *MarketHandler {
	return &MarketHandler{svc: svc}
}

// CreateMarket POST /markets
func (h *MarketHandler) CreateMarket(c *fiber.Ctx) error {
	type request struct {
		Title            string  `json:"title"`
		Description      string  `json:"description"`
		Category         string  `json:"category"`
		InitialLiquidity float64 `json:"initial_liquidity"`
		FeeBPS           int     `json:"fee_bps"`
		ClosesAt         *string `json:"closes_at"` // RFC3339
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.ErrBadRequest)
	}

	createReq := market.CreateMarketRequest{
		Title:            req.Title,
		Description:      req.Description,
		Category:         req.Category,
		InitialLiquidity: req.InitialLiquidity,
		FeeBPS:           req.FeeBPS,
		ActorID:          c.Locals("actor_id").(string),
	}

	if req.ClosesAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ClosesAt)
		if err != nil {
			return fail(c, fiber.NewError(fiber.StatusBadRequest, "closes_at must be RFC3339"))
		}
		createReq.ClosesAt = &t
	}

	m, err := h.svc.Create(createReq)
	if err != nil {
		return fail(c, err)
	}

	return created(c, m)
}

// GetMarket GET /markets/:id
func (h *MarketHandler) GetMarket(c *fiber.Ctx) error {
	id := c.Params("id")
	m, err := h.svc.GetByID(id)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, m)
}

// ListMarkets GET /markets
func (h *MarketHandler) ListMarkets(c *fiber.Ctx) error {
	status := c.Query("status")
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	markets, err := h.svc.List(status, limit, offset)
	if err != nil {
		return fail(c, err)
	}

	count := len(markets)
	if markets == nil {
		markets = []*domain.Market{}
	}

	return okList(c, markets, limit, offset, count)
}

// GetMarketSnapshot GET /markets/:id/snapshot
// Optimized for polling — cheap read from snapshot table.
func (h *MarketHandler) GetMarketSnapshot(c *fiber.Ctx) error {
	id := c.Params("id")
	snapshot, err := h.svc.GetSnapshot(id)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, snapshot)
}

// PauseMarket POST /markets/:id/pause
func (h *MarketHandler) PauseMarket(c *fiber.Ctx) error {
	id := c.Params("id")
	actorID := c.Locals("actor_id").(string)

	if err := h.svc.Pause(id, actorID); err != nil {
		return fail(c, err)
	}

	m, err := h.svc.GetByID(id)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, m)
}

// ResumeMarket POST /markets/:id/resume
func (h *MarketHandler) ResumeMarket(c *fiber.Ctx) error {
	id := c.Params("id")
	actorID := c.Locals("actor_id").(string)

	if err := h.svc.Resume(id, actorID); err != nil {
		return fail(c, err)
	}

	m, err := h.svc.GetByID(id)
	if err != nil {
		return fail(c, err)
	}
	return ok(c, m)
}
