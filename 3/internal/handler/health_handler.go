package handler

import (
	"database/sql"
	"runtime"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/db"
)

// HealthHandler handles health and readiness endpoints.
type HealthHandler struct {
	database  *sql.DB
	startTime time.Time
}

func NewHealthHandler(database *sql.DB) *HealthHandler {
	return &HealthHandler{
		database:  database,
		startTime: time.Now(),
	}
}

// Health GET /health
// Returns service status, uptime, and memory stats.
// Used by load balancers and monitoring.
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	if err := db.Ping(h.database); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status": "unhealthy",
			"db":     err.Error(),
		})
	}

	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	return c.JSON(fiber.Map{
		"status":       "ok",
		"service":      "guarani-markets",
		"version":      "1.0.0",
		"uptime_sec":   int(time.Since(h.startTime).Seconds()),
		"time":         time.Now().UTC(),
		"memory_mb":    ms.Alloc / 1024 / 1024,
		"goroutines":   runtime.NumGoroutine(),
	})
}

// Ready GET /ready
// Lightweight readiness probe — just checks DB ping.
func (h *HealthHandler) Ready(c *fiber.Ctx) error {
	if err := db.Ping(h.database); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"ready": false,
		})
	}
	return c.JSON(fiber.Map{"ready": true})
}
