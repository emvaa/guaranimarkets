// Package middleware provides Fiber middleware for the Guarani Markets API.
package middleware

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

// Register attaches all global middleware to the Fiber app.
func Register(app *fiber.App) {
	// Panic recovery
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	// Request ID for tracing
	app.Use(requestid.New())

	// CORS
	allowedOrigins := os.Getenv("CORS_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "*"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-Idempotency-Key,X-Request-ID",
	}))

	// Compression
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	// Rate limiting
	maxReqs := 200
	app.Use(limiter.New(limiter.Config{
		Max:        maxReqs,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "rate limit exceeded",
			})
		},
	}))

	// Request logger
	app.Use(requestLogger())
}

func requestLogger() fiber.Handler {
	logger := log.New(os.Stdout, "", 0)
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		logger.Printf(
			"[%s] %s %s %d %s | ip=%s rid=%s",
			time.Now().Format("2006-01-02T15:04:05Z07:00"),
			c.Method(),
			c.Path(),
			c.Response().StatusCode(),
			duration,
			c.IP(),
			c.Locals("requestid"),
		)
		return err
	}
}

// APIKeyAuth is a simple API key middleware for admin endpoints.
// In production, replace with proper JWT/OAuth.
func APIKeyAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := os.Getenv("ADMIN_API_KEY")
		if apiKey == "" {
			// No key configured — allow all (dev mode)
			setActorID(c, "system")
			return c.Next()
		}

		auth := c.Get("Authorization")
		key := strings.TrimPrefix(auth, "Bearer ")
		if key == "" {
			key = c.Get("X-API-Key")
		}

		if key != apiKey {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "unauthorized",
			})
		}

		setActorID(c, "admin")
		return c.Next()
	}
}

// UserAuth extracts the user ID from the request.
// Minimal implementation — integrate with your auth service as needed.
func UserAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// In production: validate JWT, extract user ID
		// For now: accept X-Account-ID header (dev/testing)
		accountID := c.Get("X-Account-ID")
		if accountID == "" {
			accountID = "anonymous"
		}
		setActorID(c, accountID)
		return c.Next()
	}
}

func setActorID(c *fiber.Ctx, id string) {
	c.Locals("actor_id", id)
}
