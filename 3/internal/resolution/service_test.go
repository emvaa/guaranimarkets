package resolution_test

import (
	"testing"

	"github.com/guarani-markets/core/internal/account"
	"github.com/guarani-markets/core/internal/audit"
	"github.com/guarani-markets/core/internal/bet"
	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/market"
	"github.com/guarani-markets/core/internal/resolution"
	"github.com/guarani-markets/core/internal/testutil"
)

func TestResolveMarket(t *testing.T) {
	db := testutil.NewTestDB(t)

	auditSvc := audit.NewService(db)
	t.Cleanup(auditSvc.Close)

	ledgerSvc := ledger.NewService(db)
	marketRepo := market.NewRepository(db)
	betRepo := bet.NewRepository(db)
	marketSvc := market.NewService(db, auditSvc)
	betSvc := bet.NewService(db, marketRepo, ledgerSvc, auditSvc)
	resolutionSvc := resolution.NewService(db, marketRepo, betRepo, ledgerSvc, auditSvc)
	accountSvc := account.NewService(db, ledgerSvc)

	// Create market
	mkt, err := marketSvc.Create(market.CreateMarketRequest{
		Title:            "Test Resolution Market",
		InitialLiquidity: 1000.0,
		FeeBPS:           650,
		ActorID:          "admin",
	})
	if err != nil {
		t.Fatalf("create market: %v", err)
	}

	// Fund users
	for _, id := range []string{"winner1", "winner2", "loser1"} {
		_, _ = accountSvc.GetOrCreate(id)
		if _, err := accountSvc.Deposit(id, 100.0, "deposit-"+id); err != nil {
			t.Fatalf("fund %s: %v", id, err)
		}
	}

	// Place bets
	_, err = betSvc.Place(bet.PlaceBetRequest{
		MarketID: mkt.ID, AccountID: "winner1",
		Side: domain.SideYes, Amount: 20.0,
		IdempotencyKey: "w1-bet",
	})
	if err != nil {
		t.Fatalf("winner1 bet: %v", err)
	}

	_, err = betSvc.Place(bet.PlaceBetRequest{
		MarketID: mkt.ID, AccountID: "winner2",
		Side: domain.SideYes, Amount: 30.0,
		IdempotencyKey: "w2-bet",
	})
	if err != nil {
		t.Fatalf("winner2 bet: %v", err)
	}

	_, err = betSvc.Place(bet.PlaceBetRequest{
		MarketID: mkt.ID, AccountID: "loser1",
		Side: domain.SideNo, Amount: 15.0,
		IdempotencyKey: "l1-bet",
	})
	if err != nil {
		t.Fatalf("loser1 bet: %v", err)
	}

	// Capture balances before resolution
	balanceBefore := map[string]int64{}
	for _, id := range []string{"winner1", "winner2", "loser1"} {
		b, _ := ledgerSvc.GetBalance(nil, id)
		balanceBefore[id] = b
	}

	// Resolve YES
	summary, err := resolutionSvc.Resolve(domain.ResolutionRequest{
		MarketID: mkt.ID,
		Outcome:  domain.OutcomeYes,
		ActorID:  "admin",
	})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}

	t.Run("resolution summary is correct", func(t *testing.T) {
		if summary.Outcome != domain.OutcomeYes {
			t.Errorf("expected YES outcome, got %s", summary.Outcome)
		}
		if summary.WinnerCount != 2 {
			t.Errorf("expected 2 winners, got %d", summary.WinnerCount)
		}
		if summary.LoserCount != 1 {
			t.Errorf("expected 1 loser, got %d", summary.LoserCount)
		}
		if summary.TotalPool <= 0 {
			t.Error("total pool should be positive")
		}
	})

	t.Run("winners received payouts", func(t *testing.T) {
		for _, id := range []string{"winner1", "winner2"} {
			balanceAfter, _ := ledgerSvc.GetBalance(nil, id)
			if balanceAfter <= balanceBefore[id] {
				t.Errorf("%s: balance should increase after winning: before=%d after=%d",
					id, balanceBefore[id], balanceAfter)
			}
		}
	})

	t.Run("loser balance unchanged after resolution", func(t *testing.T) {
		balanceAfter, _ := ledgerSvc.GetBalance(nil, "loser1")
		if balanceAfter != balanceBefore["loser1"] {
			t.Errorf("loser1: balance should not change: before=%d after=%d",
				balanceBefore["loser1"], balanceAfter)
		}
	})

	t.Run("market is resolved", func(t *testing.T) {
		m, _ := marketSvc.GetByID(mkt.ID)
		if m.Status != domain.MarketStatusResolved {
			t.Errorf("expected resolved status, got %s", m.Status)
		}
		if m.Outcome == nil || *m.Outcome != domain.OutcomeYes {
			t.Error("expected YES outcome on market")
		}
	})

	t.Run("cannot resolve twice", func(t *testing.T) {
		_, err := resolutionSvc.Resolve(domain.ResolutionRequest{
			MarketID: mkt.ID,
			Outcome:  domain.OutcomeNo,
			ActorID:  "admin",
		})
		if err == nil {
			t.Error("expected error resolving already-resolved market")
		}
	})
}

func TestCancelMarket(t *testing.T) {
	db := testutil.NewTestDB(t)

	auditSvc := audit.NewService(db)
	t.Cleanup(auditSvc.Close)

	ledgerSvc := ledger.NewService(db)
	marketRepo := market.NewRepository(db)
	betRepo := bet.NewRepository(db)
	marketSvc := market.NewService(db, auditSvc)
	betSvc := bet.NewService(db, marketRepo, ledgerSvc, auditSvc)
	resolutionSvc := resolution.NewService(db, marketRepo, betRepo, ledgerSvc, auditSvc)
	accountSvc := account.NewService(db, ledgerSvc)

	mkt, _ := marketSvc.Create(market.CreateMarketRequest{
		Title:            "Cancel Test",
		InitialLiquidity: 500.0,
		FeeBPS:           650,
		ActorID:          "admin",
	})

	for _, id := range []string{"bettor1", "bettor2"} {
		_, _ = accountSvc.GetOrCreate(id)
		_, _ = accountSvc.Deposit(id, 50.0, "deposit-"+id)
	}

	_, _ = betSvc.Place(bet.PlaceBetRequest{
		MarketID: mkt.ID, AccountID: "bettor1",
		Side: domain.SideYes, Amount: 10.0,
		IdempotencyKey: "cancel-bet-1",
	})
	_, _ = betSvc.Place(bet.PlaceBetRequest{
		MarketID: mkt.ID, AccountID: "bettor2",
		Side: domain.SideNo, Amount: 10.0,
		IdempotencyKey: "cancel-bet-2",
	})

	// Cancel
	summary, err := resolutionSvc.Cancel(mkt.ID, "admin")
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}

	t.Run("all bets refunded", func(t *testing.T) {
		if len(summary.Payouts) != 2 {
			t.Errorf("expected 2 refunds, got %d", len(summary.Payouts))
		}
		for _, p := range summary.Payouts {
			if p.Status != domain.BetStatusRefunded {
				t.Errorf("expected refunded status, got %s", p.Status)
			}
			if p.PayoutAmount <= 0 {
				t.Error("refund amount should be positive")
			}
		}
	})

	t.Run("bettors got full refund", func(t *testing.T) {
		for _, id := range []string{"bettor1", "bettor2"} {
			balance, _ := ledgerSvc.GetBalance(nil, id)
			expected := domain.ToMicro(50.0)
			if balance != expected {
				t.Errorf("%s: expected full refund %d, got %d", id, expected, balance)
			}
		}
	})
}
