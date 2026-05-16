package handler

import (
	"crypto/md5"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/market"
)

// PollingHandler provides optimized polling endpoints.
// No websockets — clients poll these endpoints at their own cadence.
// Uses ETags to avoid sending unchanged data (304 Not Modified).
type PollingHandler struct {
	marketSvc *market.Service
}

func NewPollingHandler(marketSvc *market.Service) *PollingHandler {
	return &PollingHandler{marketSvc: marketSvc}
}

// GetOdds GET /poll/markets/:id/odds
// Ultra-cheap endpoint for polling current odds.
// Returns 304 if odds haven't changed since last poll (via ETag).
//
// Recommended polling interval: 2-5 seconds.
// Response is tiny (~200 bytes) — safe to poll frequently.
func (h *PollingHandler) GetOdds(c *fiber.Ctx) error {
	id := c.Params("id")

	snapshot, err := h.marketSvc.GetSnapshot(id)
	if err != nil {
		return fail(c, err)
	}

	// ETag based on odds + pool values + updated_at
	etag := computeETag(
		snapshot.OddsYesBPS,
		snapshot.OddsNoBPS,
		snapshot.PoolYes,
		snapshot.PoolNo,
		snapshot.UpdatedAt.UnixMilli(),
	)

	// Check If-None-Match header
	if c.Get("If-None-Match") == etag {
		return c.SendStatus(fiber.StatusNotModified)
	}

	c.Set("ETag", etag)
	c.Set("Cache-Control", "no-cache")

	return ok(c, fiber.Map{
		"market_id":    snapshot.MarketID,
		"odds_yes_bps": snapshot.OddsYesBPS,
		"odds_no_bps":  snapshot.OddsNoBPS,
		"odds_yes_pct": fmt.Sprintf("%.2f%%", float64(snapshot.OddsYesBPS)/100),
		"odds_no_pct":  fmt.Sprintf("%.2f%%", float64(snapshot.OddsNoBPS)/100),
		"pool_yes":     snapshot.PoolYes,
		"pool_no":      snapshot.PoolNo,
		"total_volume": snapshot.TotalVolume,
		"bet_count":    snapshot.BetCount,
		"last_bet_at":  snapshot.LastBetAt,
		"updated_at":   snapshot.UpdatedAt,
	})
}

// GetAllOdds GET /poll/odds
// Returns odds for all open markets in a single request.
// Efficient for dashboards that show multiple markets.
func (h *PollingHandler) GetAllOdds(c *fiber.Ctx) error {
	markets, err := h.marketSvc.List("open", 100, 0)
	if err != nil {
		return fail(c, err)
	}

	type oddsEntry struct {
		MarketID   string    `json:"market_id"`
		Title      string    `json:"title"`
		OddsYesBPS int       `json:"odds_yes_bps"`
		OddsNoBPS  int       `json:"odds_no_bps"`
		OddsYesPct string    `json:"odds_yes_pct"`
		OddsNoPct  string    `json:"odds_no_pct"`
		PoolYes    int64     `json:"pool_yes"`
		PoolNo     int64     `json:"pool_no"`
		UpdatedAt  time.Time `json:"updated_at"`
	}

	result := make([]oddsEntry, 0, len(markets))
	for _, m := range markets {
		yesBPS := m.OddsYesBPS()
		noBPS := m.OddsNoBPS()
		result = append(result, oddsEntry{
			MarketID:   m.ID,
			Title:      m.Title,
			OddsYesBPS: yesBPS,
			OddsNoBPS:  noBPS,
			OddsYesPct: fmt.Sprintf("%.2f%%", float64(yesBPS)/100),
			OddsNoPct:  fmt.Sprintf("%.2f%%", float64(noBPS)/100),
			PoolYes:    m.PoolYes,
			PoolNo:     m.PoolNo,
			UpdatedAt:  m.UpdatedAt,
		})
	}

	// ETag over all market IDs + updated_at
	var etagInput int64
	for _, m := range markets {
		etagInput += m.UpdatedAt.UnixMilli()
	}
	etag := fmt.Sprintf(`"%x"`, etagInput)

	if c.Get("If-None-Match") == etag {
		return c.SendStatus(fiber.StatusNotModified)
	}

	c.Set("ETag", etag)
	c.Set("Cache-Control", "no-cache")

	return okList(c, result, 100, 0, len(result))
}

func computeETag(values ...any) string {
	h := md5.New()
	for _, v := range values {
		fmt.Fprintf(h, "%v|", v)
	}
	return fmt.Sprintf(`"%x"`, h.Sum(nil))
}
