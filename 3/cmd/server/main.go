// Guarani Markets — Financial Core Server
// Binary prediction markets with x*y=k AMM, append-only ledger, and atomic payouts.
package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"github.com/guarani-markets/core/internal/account"
	"github.com/guarani-markets/core/internal/audit"
	"github.com/guarani-markets/core/internal/bet"
	"github.com/guarani-markets/core/internal/db"
	"github.com/guarani-markets/core/internal/handler"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/market"
	"github.com/guarani-markets/core/internal/middleware"
	"github.com/guarani-markets/core/internal/resolution"
)

func main() {
	// Load .env (ignored in production where env vars are set directly)
	_ = godotenv.Load()

	// ── Database ──────────────────────────────────────────────────────────────
	database, err := db.Open()
	if err != nil {
		log.Fatalf("db: open: %v", err)
	}

	if err := db.Migrate(database); err != nil {
		log.Fatalf("db: migrate: %v", err)
	}

	log.Println("db: connected and migrated")

	// ── Services ──────────────────────────────────────────────────────────────
	auditSvc := audit.NewService(database)
	defer auditSvc.Close()

	ledgerSvc := ledger.NewService(database)
	marketRepo := market.NewRepository(database)
	marketSvc := market.NewService(database, auditSvc)
	betRepo := bet.NewRepository(database)
	betSvc := bet.NewService(database, marketRepo, ledgerSvc, auditSvc)
	resolutionSvc := resolution.NewService(database, marketRepo, betRepo, ledgerSvc, auditSvc)
	accountSvc := account.NewService(database, ledgerSvc)

	// ── Fiber App ─────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:               "Guarani Markets v1.0",
		ReadTimeout:           10 * time.Second,
		WriteTimeout:          30 * time.Second,
		IdleTimeout:           120 * time.Second,
		BodyLimit:             1 * 1024 * 1024, // 1 MB
		DisableStartupMessage: false,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"success": false,
				"error":   err.Error(),
			})
		},
	})

	// ── Global Middleware ─────────────────────────────────────────────────────
	middleware.Register(app)

	// ── Handlers ──────────────────────────────────────────────────────────────
	healthH := handler.NewHealthHandler(database)
	marketH := handler.NewMarketHandler(marketSvc)
	betH := handler.NewBetHandler(betSvc, marketSvc)
	resolutionH := handler.NewResolutionHandler(resolutionSvc)
	accountH := handler.NewAccountHandler(accountSvc)
	auditH := handler.NewAuditHandler(auditSvc)
	pollingH := handler.NewPollingHandler(marketSvc)

	// ── Routes ────────────────────────────────────────────────────────────────
	api := app.Group("/api/v1")

	// ── Health (no auth, no rate limit) ───────────────────────────────────────
	api.Get("/health", healthH.Health)
	api.Get("/ready", healthH.Ready)

	// ── Polling (optimized, ETag-based, no auth) ──────────────────────────────
	poll := api.Group("/poll")
	poll.Get("/markets/:id/odds", pollingH.GetOdds)
	poll.Get("/odds", pollingH.GetAllOdds)

	// ── Markets (public reads) ─────────────────────────────────────────────────
	markets := api.Group("/markets", middleware.UserAuth())
	markets.Get("/", marketH.ListMarkets)
	markets.Get("/:id", marketH.GetMarket)
	markets.Get("/:id/snapshot", marketH.GetMarketSnapshot)
	markets.Get("/:id/bets", betH.ListBetsByMarket)

	// ── Markets (admin writes) ─────────────────────────────────────────────────
	marketsAdmin := api.Group("/markets", middleware.APIKeyAuth())
	marketsAdmin.Post("/", middleware.IdempotencyMiddleware(database), marketH.CreateMarket)
	marketsAdmin.Post("/:id/pause", marketH.PauseMarket)
	marketsAdmin.Post("/:id/resume", marketH.ResumeMarket)
	marketsAdmin.Post("/:id/resolve", resolutionH.ResolveMarket)
	marketsAdmin.Post("/:id/cancel", resolutionH.CancelMarket)

	// ── Bets ──────────────────────────────────────────────────────────────────
	bets := api.Group("/bets", middleware.UserAuth())
	bets.Post("/", middleware.IdempotencyMiddleware(database), betH.PlaceBet)
	bets.Post("/quote", betH.QuoteBet)
	bets.Get("/:id", betH.GetBet)

	// ── Accounts ──────────────────────────────────────────────────────────────
	accounts := api.Group("/accounts")
	accounts.Post("/", middleware.APIKeyAuth(), accountH.CreateAccount)
	accounts.Get("/:id", middleware.UserAuth(), accountH.GetAccount)
	accounts.Get("/:id/balance", middleware.UserAuth(), accountH.GetBalance)
	accounts.Get("/:id/ledger", middleware.UserAuth(), accountH.GetLedger)
	accounts.Get("/:id/bets", middleware.UserAuth(), betH.ListBetsByAccount)
	accounts.Get("/:id/verify", middleware.APIKeyAuth(), accountH.VerifyBalance)
	accounts.Post("/:id/deposit",
		middleware.APIKeyAuth(),
		middleware.IdempotencyMiddleware(database),
		accountH.Deposit,
	)

	// ── Audit ─────────────────────────────────────────────────────────────────
	api.Get("/audit/:resource_type/:resource_id", middleware.APIKeyAuth(), auditH.GetAuditLog)

	// ── Background jobs ───────────────────────────────────────────────────────
	go runCleanupJob(database)

	// ── Start server ──────────────────────────────────────────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("server: listening on :%s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Printf("server: listen error: %v", err)
		}
	}()

	<-quit
	log.Println("server: shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("server: shutdown error: %v", err)
	}

	log.Println("server: stopped")
}

// runCleanupJob runs periodic maintenance tasks.
func runCleanupJob(database *sql.DB) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		log.Println("cleanup: purging expired idempotency keys")
		middleware.CleanupIdempotencyKeys(database)
	}
}
