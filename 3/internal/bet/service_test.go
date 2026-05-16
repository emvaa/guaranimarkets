package bet_test

import (
	"testing"
	"time"

	"github.com/guarani-markets/core/internal/account"
	"github.com/guarani-markets/core/internal/audit"
	"github.com/guarani-markets/core/internal/bet"
	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/market"
	"github.com/guarani-markets/core/internal/testutil"
)

func createTestMarket(t *testing.T, svc *market.Service) *domain.Market {
	t.Helper()
	m, err := svc.Create(market.CreateMarketRequest{
		Title:            "Will it rain tomorrow?",
		Description:      "Test market",
		Category:         "weather",
		InitialLiquidity: 1000.0,
		FeeBPS:           650,
		ActorID:          "admin",
	})
	if err != nil {
		t.Fatalf("create market: %v", err)
	}
	return m
}

func fundAccount(t *testing.T, svc *ledger.Service, db interface {
	Begin() (interface{ Commit() error; Rollback() error; Exec(string, ...any) (interface{}, error); QueryRow(string, ...any) interface{ Scan(...any) error } }, error)
}, accountID string, amount float64) {
	t.Helper()
	// Use the db directly via ledger service helper
	_ = accountID
	_ = amount
}

func TestPlaceBet(t *testing.T) {
	db := testutil.NewTestDB(t)

	auditSvc := audit.NewService(db)
	t.Cleanup(auditSvc.Close)

	ledgerSvc := ledger.NewService(db)
	marketRepo := market.NewRepository(db)
	marketSvc := market.NewService(db, auditSvc)
	betSvc := bet.NewService(db, marketRepo, ledgerSvc, auditSvc)
	accountSvc := account.NewService(db, ledgerSvc)

	// Setup market
	mkt := createTestMarket(t, marketSvc)

	// Fund user1 via deposit
	_, _ = accountSvc.GetOrCreate("user1")
	_, err := accountSvc.Deposit("user1", 100.0, "setup-deposit-user1")
	if err != nil {
		t.Fatalf("fund user1: %v", err)
	}

	t.Run("place YES bet successfully", func(t *testing.T) {
		resp, err := betSvc.Place(bet.PlaceBetRequest{
			MarketID:       mkt.ID,
			AccountID:      "user1",
			Side:           domain.SideYes,
			Amount:         10.0,
			IdempotencyKey: "test-bet-1",
		})
		if err != nil {
			t.Fatalf("place bet: %v", err)
		}
		if resp.Bet == nil {
			t.Fatal("expected bet in response")
		}
		if resp.Bet.Side != domain.SideYes {
			t.Errorf("expected YES side, got %s", resp.Bet.Side)
		}
		if resp.Bet.Status != domain.BetStatusConfirmed {
			t.Errorf("expected confirmed status, got %s", resp.Bet.Status)
		}
		if resp.Bet.FeeAmount <= 0 {
			t.Error("expected fee to be deducted")
		}
		if resp.Bet.Shares <= 0 {
			t.Error("expected positive shares")
		}

		// Verify balance was deducted
		balance, err := ledgerSvc.GetBalance(nil, "user1")
		if err != nil {
			t.Fatalf("get balance: %v", err)
		}
		expectedBalance := domain.ToMicro(100.0) - domain.ToMicro(10.0)
		if balance != expectedBalance {
			t.Errorf("expected balance %d, got %d", expectedBalance, balance)
		}
	})

	t.Run("idempotent bet returns same result", func(t *testing.T) {
		resp1, err := betSvc.Place(bet.PlaceBetRequest{
			MarketID:       mkt.ID,
			AccountID:      "user1",
			Side:           domain.SideYes,
			Amount:         5.0,
			IdempotencyKey: "idem-test-1",
		})
		if err != nil {
			t.Fatalf("first bet: %v", err)
		}

		resp2, err := betSvc.Place(bet.PlaceBetRequest{
			MarketID:       mkt.ID,
			AccountID:      "user1",
			Side:           domain.SideYes,
			Amount:         5.0,
			IdempotencyKey: "idem-test-1",
		})
		if err != nil {
			t.Fatalf("second bet: %v", err)
		}

		if resp1.Bet.ID != resp2.Bet.ID {
			t.Errorf("idempotent bets should return same ID: %s vs %s", resp1.Bet.ID, resp2.Bet.ID)
		}
	})

	t.Run("insufficient funds returns error", func(t *testing.T) {
		_, err := betSvc.Place(bet.PlaceBetRequest{
			MarketID:       mkt.ID,
			AccountID:      "user1",
			Side:           domain.SideYes,
			Amount:         99999.0,
			IdempotencyKey: "broke-bet",
		})
		if err == nil {
			t.Error("expected insufficient funds error")
		}
	})

	t.Run("bet on paused market fails", func(t *testing.T) {
		mkt2 := createTestMarket(t, marketSvc)
		if err := marketSvc.Pause(mkt2.ID, "admin"); err != nil {
			t.Fatalf("pause market: %v", err)
		}

		_, err := betSvc.Place(bet.PlaceBetRequest{
			MarketID:       mkt2.ID,
			AccountID:      "user1",
			Side:           domain.SideYes,
			Amount:         1.0,
			IdempotencyKey: "paused-market-bet-" + time.Now().String(),
		})
		if err == nil {
			t.Error("expected error for paused market")
		}
	})

	t.Run("missing idempotency key fails", func(t *testing.T) {
		_, err := betSvc.Place(bet.PlaceBetRequest{
			MarketID:  mkt.ID,
			AccountID: "user1",
			Side:      domain.SideYes,
			Amount:    1.0,
		})
		if err == nil {
			t.Error("expected error for missing idempotency key")
		}
	})
}

func TestPlaceBetUpdatesOdds(t *testing.T) {
	db := testutil.NewTestDB(t)

	auditSvc := audit.NewService(db)
	t.Cleanup(auditSvc.Close)

	ledgerSvc := ledger.NewService(db)
	marketRepo := market.NewRepository(db)
	marketSvc := market.NewService(db, auditSvc)
	betSvc := bet.NewService(db, marketRepo, ledgerSvc, auditSvc)
	accountSvc := account.NewService(db, ledgerSvc)

	mkt := createTestMarket(t, marketSvc)
	_, _ = accountSvc.GetOrCreate("user2")
	_, err := accountSvc.Deposit("user2", 500.0, "setup-deposit-user2")
	if err != nil {
		t.Fatalf("fund user2: %v", err)
	}

	// Get initial odds
	initialMkt, _ := market.NewRepository(db).GetByID(mkt.ID)
	initialYesBPS := initialMkt.OddsYesBPS()

	// Place a large YES bet — should move odds
	_, err = betSvc.Place(bet.PlaceBetRequest{
		MarketID:       mkt.ID,
		AccountID:      "user2",
		Side:           domain.SideYes,
		Amount:         200.0,
		IdempotencyKey: "large-yes-bet",
	})
	if err != nil {
		t.Fatalf("place bet: %v", err)
	}

	updatedMkt, _ := market.NewRepository(db).GetByID(mkt.ID)
	updatedYesBPS := updatedMkt.OddsYesBPS()

	// Buying YES drains the YES pool → YES becomes more expensive (higher probability)
	if updatedYesBPS <= initialYesBPS {
		t.Errorf("YES odds should increase after buying YES: before=%d after=%d",
			initialYesBPS, updatedYesBPS)
	}
}
