package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/resolution"
)

// ResolutionHandler handles market resolution endpoints.
type ResolutionHandler struct {
	svc *resolution.Service
}

func NewResolutionHandler(svc *resolution.Service) *ResolutionHandler {
	return &ResolutionHandler{svc: svc}
}

// ResolveMarket POST /markets/:id/resolve
func (h *ResolutionHandler) ResolveMarket(c *fiber.Ctx) error {
	type request struct {
		Outcome string `json:"outcome"` // "yes" or "no"
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.ErrBadRequest)
	}

	summary, err := h.svc.Resolve(domain.ResolutionRequest{
		MarketID: c.Params("id"),
		Outcome:  domain.MarketOutcome(req.Outcome),
		ActorID:  c.Locals("actor_id").(string),
	})
	if err != nil {
		return fail(c, err)
	}

	return ok(c, summary)
}

// CancelMarket POST /markets/:id/cancel
func (h *ResolutionHandler) CancelMarket(c *fiber.Ctx) error {
	actorID := c.Locals("actor_id").(string)

	summary, err := h.svc.Cancel(c.Params("id"), actorID)
	if err != nil {
		return fail(c, err)
	}

	return ok(c, summary)
}
