package middleware

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// IdempotencyMiddleware caches responses for idempotent requests.
// Only applies to POST requests with an X-Idempotency-Key header.
// Cached responses are returned for 24 hours.
func IdempotencyMiddleware(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Only POST requests
		if c.Method() != fiber.MethodPost {
			return c.Next()
		}

		key := c.Get("X-Idempotency-Key")
		if key == "" {
			return c.Next()
		}

		// Hash the request body to detect body changes
		bodyHash := hashBody(c.Body())

		// Check cache
		var status int
		var body string
		var requestHash string
		err := db.QueryRow(
			"SELECT response_status, response_body, request_hash FROM idempotency_keys WHERE key = ? AND expires_at > ?",
			key, time.Now().UnixMilli(),
		).Scan(&status, &body, &requestHash)

		if err == nil {
			// Cache hit
			if requestHash != bodyHash {
				return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
					"success": false,
					"error":   "idempotency key reused with different request body",
				})
			}
			c.Set("X-Idempotency-Replay", "true")
			c.Status(status)
			return c.SendString(body)
		}

		// Cache miss — process request
		if err := c.Next(); err != nil {
			return err
		}

		// Cache the response
		responseBody := string(c.Response().Body())
		responseStatus := c.Response().StatusCode()
		expiresAt := time.Now().Add(24 * time.Hour).UnixMilli()

		_, _ = db.Exec(
			"INSERT OR IGNORE INTO idempotency_keys(key, request_hash, response_status, response_body, created_at, expires_at) VALUES(?,?,?,?,?,?)",
			key, bodyHash, responseStatus, responseBody, time.Now().UnixMilli(), expiresAt,
		)

		return nil
	}
}

// CleanupIdempotencyKeys removes expired keys. Run periodically.
func CleanupIdempotencyKeys(db *sql.DB) {
	_, _ = db.Exec("DELETE FROM idempotency_keys WHERE expires_at < ?", time.Now().UnixMilli())
}

func hashBody(body []byte) string {
	h := sha256.Sum256(body)
	return hex.EncodeToString(h[:])
}

// GenerateIdempotencyKey generates a new idempotency key.
func GenerateIdempotencyKey() string {
	return uuid.New().String()
}

// idempotencyResponse is used for JSON serialization of cached responses.
type idempotencyResponse struct {
	Status int             `json:"status"`
	Body   json.RawMessage `json:"body"`
}
