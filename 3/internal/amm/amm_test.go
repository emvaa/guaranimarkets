package amm_test

import (
	"testing"

	"github.com/guarani-markets/core/internal/amm"
	"github.com/guarani-markets/core/internal/domain"
)

func TestInitialLiquidity(t *testing.T) {
	t.Run("splits liquidity 50/50", func(t *testing.T) {
		poolYes, poolNo, err := amm.InitialLiquidity(1_000_000_000) // 1000 units
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if poolYes != poolNo {
			t.Errorf("expected equal pools, got yes=%d no=%d", poolYes, poolNo)
		}
		if poolYes+poolNo > 1_000_000_000 {
			t.Errorf("total exceeds input: %d", poolYes+poolNo)
		}
	})

	t.Run("rejects zero liquidity", func(t *testing.T) {
		_, _, err := amm.InitialLiquidity(0)
		if err == nil {
			t.Error("expected error for zero liquidity")
		}
	})
}

func TestOdds(t *testing.T) {
	t.Run("equal pools = 50/50", func(t *testing.T) {
		yes, no := amm.Odds(500_000_000, 500_000_000)
		if yes != 5000 || no != 5000 {
			t.Errorf("expected 5000/5000, got %d/%d", yes, no)
		}
	})

	t.Run("yes pool smaller = yes more likely", func(t *testing.T) {
		// Smaller YES pool means YES is more expensive (higher probability)
		yes, no := amm.Odds(300_000_000, 700_000_000)
		if yes <= 5000 {
			t.Errorf("expected yes > 50%%, got %d bps", yes)
		}
		if yes+no != 10000 {
			t.Errorf("odds must sum to 10000, got %d", yes+no)
		}
	})

	t.Run("odds sum to 10000", func(t *testing.T) {
		cases := [][2]int64{
			{100, 900},
			{500, 500},
			{999, 1},
			{1, 999},
			{333, 667},
		}
		for _, c := range cases {
			yes, no := amm.Odds(c[0], c[1])
			if yes+no != 10000 {
				t.Errorf("pools %d/%d: odds sum %d != 10000", c[0], c[1], yes+no)
			}
		}
	})
}

func TestQuoteFromGross(t *testing.T) {
	poolYes := int64(500_000_000) // 500 units
	poolNo := int64(500_000_000)  // 500 units
	feeBPS := 650                 // 6.5%

	t.Run("buy YES reduces YES pool", func(t *testing.T) {
		amountIn := int64(10_000_000) // 10 units
		q, err := amm.QuoteFromGross(poolYes, poolNo, domain.SideYes, amountIn, feeBPS)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Fee check
		expectedFee := amountIn * int64(feeBPS) / 10000
		if q.FeeAmount != expectedFee {
			t.Errorf("fee: expected %d, got %d", expectedFee, q.FeeAmount)
		}

		// Net amount
		if q.AmountNet != amountIn-expectedFee {
			t.Errorf("net: expected %d, got %d", amountIn-expectedFee, q.AmountNet)
		}

		// Shares must be positive
		if q.Shares <= 0 {
			t.Errorf("shares must be positive, got %d", q.Shares)
		}

		// YES pool should decrease (we bought YES)
		if q.PoolYesAfter >= poolYes {
			t.Errorf("YES pool should decrease: before=%d after=%d", poolYes, q.PoolYesAfter)
		}

		// NO pool should increase
		if q.PoolNoAfter <= poolNo {
			t.Errorf("NO pool should increase: before=%d after=%d", poolNo, q.PoolNoAfter)
		}

		// k invariant: new_yes * new_no ≈ old_yes * old_no
		// (small rounding due to integer division is acceptable)
		kBefore := poolYes * poolNo
		kAfter := q.PoolYesAfter * q.PoolNoAfter
		diff := kBefore - kAfter
		if diff < 0 {
			diff = -diff
		}
		// Allow 0.01% tolerance
		tolerance := kBefore / 10000
		if diff > tolerance {
			t.Errorf("k invariant violated: before=%d after=%d diff=%d", kBefore, kAfter, diff)
		}
	})

	t.Run("buy NO reduces NO pool", func(t *testing.T) {
		amountIn := int64(10_000_000)
		q, err := amm.QuoteFromGross(poolYes, poolNo, domain.SideNo, amountIn, feeBPS)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if q.PoolNoAfter >= poolNo {
			t.Errorf("NO pool should decrease: before=%d after=%d", poolNo, q.PoolNoAfter)
		}
		if q.PoolYesAfter <= poolYes {
			t.Errorf("YES pool should increase: before=%d after=%d", poolYes, q.PoolYesAfter)
		}
	})

	t.Run("larger bet has higher price impact", func(t *testing.T) {
		small, _ := amm.QuoteFromGross(poolYes, poolNo, domain.SideYes, 1_000_000, feeBPS)
		large, _ := amm.QuoteFromGross(poolYes, poolNo, domain.SideYes, 100_000_000, feeBPS)

		if large.PriceImpactBPS <= small.PriceImpactBPS {
			t.Errorf("larger bet should have higher price impact: small=%d large=%d",
				small.PriceImpactBPS, large.PriceImpactBPS)
		}
	})

	t.Run("rejects zero amount", func(t *testing.T) {
		_, err := amm.QuoteFromGross(poolYes, poolNo, domain.SideYes, 0, feeBPS)
		if err == nil {
			t.Error("expected error for zero amount")
		}
	})
}

func TestPayoutPerShare(t *testing.T) {
	t.Run("equal distribution", func(t *testing.T) {
		// 1000 units total pool, 1000 winning shares
		totalPool := int64(1_000_000_000)
		totalShares := int64(1_000_000_000)

		pps, err := amm.PayoutPerShare(totalPool, totalShares)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// payout per share = totalPool * MicroUnit / totalShares = 1 * MicroUnit
		expected := int64(domain.MicroUnit)
		if pps != expected {
			t.Errorf("expected %d, got %d", expected, pps)
		}
	})

	t.Run("rejects zero shares", func(t *testing.T) {
		_, err := amm.PayoutPerShare(1_000_000, 0)
		if err == nil {
			t.Error("expected error for zero shares")
		}
	})
}

func TestApplyTrade(t *testing.T) {
	t.Run("apply YES trade", func(t *testing.T) {
		poolYes := int64(500_000_000)
		poolNo := int64(500_000_000)
		amountNet := int64(9_350_000) // after 6.5% fee on 10 units

		newYes, newNo, shares, err := amm.ApplyTrade(poolYes, poolNo, domain.SideYes, amountNet)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if shares <= 0 {
			t.Errorf("shares must be positive")
		}
		if newYes >= poolYes {
			t.Errorf("YES pool should decrease")
		}
		if newNo <= poolNo {
			t.Errorf("NO pool should increase")
		}

		// Verify k invariant
		kBefore := poolYes * poolNo
		kAfter := newYes * newNo
		diff := kBefore - kAfter
		if diff < 0 {
			diff = -diff
		}
		if diff > kBefore/10000 {
			t.Errorf("k invariant violated")
		}
	})
}
