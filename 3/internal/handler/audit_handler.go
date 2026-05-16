package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/audit"
	"github.com/guarani-markets/core/internal/domain"
)

// AuditHandler handles audit log endpoints.
type AuditHandler struct {
	svc *audit.Service
}

func NewAuditHandler(svc *audit.Service) *AuditHandler {
	return &AuditHandler{svc: svc}
}

// GetAuditLog GET /audit/:resource_type/:resource_id
func (h *AuditHandler) GetAuditLog(c *fiber.Ctx) error {
	resourceType := c.Params("resource_type")
	resourceID := c.Params("resource_id")
	limit := c.QueryInt("limit", 50)

	events, err := h.svc.Query(resourceType, resourceID, limit)
	if err != nil {
		return fail(c, err)
	}

	if events == nil {
		events = []domain.AuditEvent{}
	}
	return okList(c, events, limit, 0, len(events))
}
