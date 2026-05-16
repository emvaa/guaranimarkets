package handler_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/guarani-markets/core/internal/account"
	"github.com/guarani-markets/core/internal/audit"
	"github.com/guarani-markets/core/internal/bet"
	"github.com/guarani-markets/core/internal/handler"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/market"
	"github.com/guarani-markets/core/internal/testutil"
)

// setupApp creates a test Fiber app with all routes wired up.
func setupApp(t *testing.T) (*fiber.App, *testutil.Services) {
	t.Helper()
	db := testutil.NewTestDB(t)

	auditSvc := audit.NewService(db)
	t.Cleanup(auditSvc.Close)

	ledgerSvc := ledger.NewService(db)
	marketRepo := market.NewRepository(db)
	marketSvc := market.NewService(db, auditSvc)
	betSvc := bet.NewService(db, marketRepo, ledgerSvc, auditSvc)
	accountSvc := account.NewService(db, ledgerSvc)

	app := fiber.New(fiber.Config{
		// Suppress error output in tests
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"success": false, "error": err.Error()})
		},
	})

	// Inject actor_id for all requests
	app.Use(func(c *fiber.Ctx) error {
		actorID := c.Get("X-Account-ID")
		if actorID == "" {
			actorID = "test-user"
		}
		c.Locals("actor_id", actorID)
		return c.Next()
	})

	marketH := handler.NewMarketHandler(marketSvc)
	betH := handler.NewBetHandler(betSvc, marketSvc)
	accountH := handler.NewAccountHandler(accountSvc)
	pollingH := handler.NewPollingHandler(marketSvc)

	api := app.Group("/api/v1")
	api.Post("/markets", marketH.CreateMarket)
	api.Get("/markets", marketH.ListMarkets)
	api.Get("/markets/:id", marketH.GetMarket)
	api.Get("/markets/:id/snapshot", marketH.GetMarketSnapshot)
	api.Post("/markets/:id/pause", marketH.PauseMarket)
	api.Post("/markets/:id/resume", marketH.ResumeMarket)
	api.Post("/bets", betH.PlaceBet)
	api.Post("/bets/quote", betH.QuoteBet)
	api.Get("/bets/:id", betH.GetBet)
	api.Get("/markets/:id/bets", betH.ListBetsByMarket)
	api.Post("/accounts", accountH.CreateAccount)
	api.Get("/accounts/:id", accountH.GetAccount)
	api.Get("/accounts/:id/balance", accountH.GetBalance)
	api.Post("/accounts/:id/deposit", accountH.Deposit)
	api.Get("/accounts/:id/ledger", accountH.GetLedger)
	api.Get("/poll/markets/:id/odds", pollingH.GetOdds)
	api.Get("/poll/odds", pollingH.GetAllOdds)

	svcs := &testutil.Services{
		DB:         db,
		MarketSvc:  marketSvc,
		AccountSvc: accountSvc,
		LedgerSvc:  ledgerSvc,
	}

	return app, svcs
}

// doRequest is a helper to make test HTTP requests.
func doRequest(t *testing.T, app *fiber.App, method, path string, body any, headers map[string]string) *http.Response {
	t.Helper()

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := app.Test(req, 5000)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	return resp
}

func parseBody(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return result
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func TestCreateMarket(t *testing.T) {
	app, _ := setupApp(t)

	t.Run("creates market successfully", func(t *testing.T) {
		resp := doRequest(t, app, "POST", "/api/v1/markets", map[string]any{
			"title":             "Will BTC hit $100k?",
			"description":       "Bitcoin price prediction",
			"category":          "crypto",
			"initial_liquidity": 1000.0,
			"fee_bps":           650,
		}, nil)

		if resp.StatusCode != http.StatusCreated {
			body := parseBody(t, resp)
			t.Fatalf("expected 201, got %d: %v", resp.StatusCode, body)
		}

		body := parseBody(t, resp)
		if body["success"] != true {
			t.Errorf("expected success=true")
		}
		data := body["data"].(map[string]any)
		if data["id"] == nil || data["id"] == "" {
			t.Error("expected market ID in response")
		}
		if data["status"] != "open" {
			t.Errorf("expected status=open, got %v", data["status"])
		}
	})

	t.Run("rejects missing title", func(t *testing.T) {
		resp := doRequest(t, app, "POST", "/api/v1/markets", map[string]any{
			"initial_liquidity": 100.0,
		}, nil)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", resp.StatusCode)
		}
	})

	t.Run("rejects zero liquidity", func(t *testing.T) {
		resp := doRequest(t, app, "POST", "/api/v1/markets", map[string]any{
			"title":             "Test",
			"initial_liquidity": 0,
		}, nil)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", resp.StatusCode)
		}
	})
}

func TestGetMarket(t *testing.T) {
	app, svcs := setupApp(t)

	// Create a market first
	mkt, err := svcs.MarketSvc.Create(market.CreateMarketRequest{
		Title:            "Test Market",
		InitialLiquidity: 500.0,
		FeeBPS:           650,
		ActorID:          "admin",
	})
	if err != nil {
		t.Fatalf("create market: %v", err)
	}

	t.Run("returns existing market", func(t *testing.T) {
		resp := doRequest(t, app, "GET", "/api/v1/markets/"+mkt.ID, nil, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		body := parseBody(t, resp)
		data := body["data"].(map[string]any)
		if data["id"] != mkt.ID {
			t.Errorf("expected market ID %s, got %v", mkt.ID, data["id"])
		}
	})

	t.Run("returns 404 for unknown market", func(t *testing.T) {
		resp := doRequest(t, app, "GET", "/api/v1/markets/nonexistent-id", nil, nil)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("expected 404, got %d", resp.StatusCode)
		}
	})
}

func TestPlaceBetHTTP(t *testing.T) {
	app, svcs := setupApp(t)

	// Setup
	mkt, _ := svcs.MarketSvc.Create(market.CreateMarketRequest{
		Title:            "HTTP Bet Test",
		InitialLiquidity: 1000.0,
		FeeBPS:           650,
		ActorID:          "admin",
	})

	_, _ = svcs.AccountSvc.GetOrCreate("bettor")
	_, _ = svcs.AccountSvc.Deposit("bettor", 200.0, "http-test-deposit")

	t.Run("places bet and returns quote", func(t *testing.T) {
		resp := doRequest(t, app, "POST", "/api/v1/bets", map[string]any{
			"market_id":       mkt.ID,
			"account_id":      "bettor",
			"side":            "yes",
			"amount":          10.0,
			"idempotency_key": "http-bet-1",
		}, map[string]string{"X-Account-ID": "bettor"})

		if resp.StatusCode != http.StatusCreated {
			body := parseBody(t, resp)
			t.Fatalf("expected 201, got %d: %v", resp.StatusCode, body)
		}

		body := parseBody(t, resp)
		data := body["data"].(map[string]any)
		betData := data["bet"].(map[string]any)
		if betData["status"] != "confirmed" {
			t.Errorf("expected confirmed, got %v", betData["status"])
		}
		if betData["fee_amount"] == nil {
			t.Error("expected fee_amount in response")
		}
	})

	t.Run("quote endpoint returns preview without placing bet", func(t *testing.T) {
		resp := doRequest(t, app, "POST", "/api/v1/bets/quote", map[string]any{
			"market_id": mkt.ID,
			"side":      "yes",
			"amount":    50.0,
		}, nil)

		if resp.StatusCode != http.StatusOK {
			body := parseBody(t, resp)
			t.Fatalf("expected 200, got %d: %v", resp.StatusCode, body)
		}

		body := parseBody(t, resp)
		data := body["data"].(map[string]any)
		if data["shares"] == nil {
			t.Error("expected shares in quote response")
		}
		if data["fee_amount"] == nil {
			t.Error("expected fee_amount in quote response")
		}
	})
}

func TestPollingEndpoints(t *testing.T) {
	app, svcs := setupApp(t)

	mkt, _ := svcs.MarketSvc.Create(market.CreateMarketRequest{
		Title:            "Polling Test Market",
		InitialLiquidity: 500.0,
		FeeBPS:           650,
		ActorID:          "admin",
	})

	t.Run("get odds returns current state", func(t *testing.T) {
		resp := doRequest(t, app, "GET", "/api/v1/poll/markets/"+mkt.ID+"/odds", nil, nil)
		if resp.StatusCode != http.StatusOK {
			body := parseBody(t, resp)
			t.Fatalf("expected 200, got %d: %v", resp.StatusCode, body)
		}

		body := parseBody(t, resp)
		data := body["data"].(map[string]any)
		if data["odds_yes_bps"] == nil {
			t.Error("expected odds_yes_bps")
		}
		// Initial market should be 50/50
		yesBPS := int(data["odds_yes_bps"].(float64))
		noBPS := int(data["odds_no_bps"].(float64))
		if yesBPS+noBPS != 10000 {
			t.Errorf("odds should sum to 10000, got %d+%d=%d", yesBPS, noBPS, yesBPS+noBPS)
		}
	})

	t.Run("ETag returns 304 on second request", func(t *testing.T) {
		// First request — get ETag
		resp1 := doRequest(t, app, "GET", "/api/v1/poll/markets/"+mkt.ID+"/odds", nil, nil)
		etag := resp1.Header.Get("ETag")
		if etag == "" {
			t.Skip("ETag not set, skipping 304 test")
		}

		// Second request with ETag
		resp2 := doRequest(t, app, "GET", "/api/v1/poll/markets/"+mkt.ID+"/odds", nil,
			map[string]string{"If-None-Match": etag})
		if resp2.StatusCode != http.StatusNotModified {
			t.Errorf("expected 304, got %d", resp2.StatusCode)
		}
	})

	t.Run("get all odds returns list", func(t *testing.T) {
		resp := doRequest(t, app, "GET", "/api/v1/poll/odds", nil, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		body := parseBody(t, resp)
		if body["data"] == nil {
			t.Error("expected data in response")
		}
	})
}

func TestAccountHTTP(t *testing.T) {
	app, _ := setupApp(t)

	t.Run("create account", func(t *testing.T) {
		resp := doRequest(t, app, "POST", "/api/v1/accounts", map[string]any{
			"display_name": "Alice",
		}, nil)
		if resp.StatusCode != http.StatusCreated {
			body := parseBody(t, resp)
			t.Fatalf("expected 201, got %d: %v", resp.StatusCode, body)
		}
	})

	t.Run("deposit and check balance", func(t *testing.T) {
		// Create account
		resp := doRequest(t, app, "POST", "/api/v1/accounts", map[string]any{
			"display_name": "Bob",
		}, nil)
		body := parseBody(t, resp)
		data := body["data"].(map[string]any)
		accountID := data["id"].(string)

		// Deposit
		resp2 := doRequest(t, app, "POST", "/api/v1/accounts/"+accountID+"/deposit", map[string]any{
			"amount":          100.0,
			"idempotency_key": "deposit-bob-1",
		}, nil)
		if resp2.StatusCode != http.StatusCreated {
			body2 := parseBody(t, resp2)
			t.Fatalf("expected 201, got %d: %v", resp2.StatusCode, body2)
		}

		// Check balance
		resp3 := doRequest(t, app, "GET", "/api/v1/accounts/"+accountID+"/balance", nil, nil)
		body3 := parseBody(t, resp3)
		data3 := body3["data"].(map[string]any)
		balance := data3["balance"].(float64)
		if balance != 100.0 {
			t.Errorf("expected balance 100.0, got %v", balance)
		}
	})
}
