// Package amm implements the x*y=k Automated Market Maker for binary prediction markets.
//
// Design:
//   - Two pools: YES and NO, both in micro-units.
//   - Invariant: pool_yes * pool_no = k  (maintained after each trade)
//   - Odds are derived from pool ratios, not stored separately.
//   - All arithmetic uses integer math to avoid floating-point drift.
//
// Odds formula:
//   P(yes) = pool_no / (pool_yes + pool_no)
//   P(no)  = pool_yes / (pool_yes + pool_no)
//
// This is the standard CPMM (Constant Product Market Maker) interpretation
// for binary markets where buying YES reduces the YES pool and increases NO pool.
package amm

import (
	"errors"
	"fmt"

	"github.com/guarani-markets/core/internal/domain"
)

// ErrInsufficientLiquidity is returned when a trade would drain a pool to zero.
var ErrInsufficientLiquidity = errors.New("amm: insufficient liquidity")

// ErrInvalidAmount is returned for non-positive trade amounts.
var ErrInvalidAmount = errors.New("amm: amount must be positive")

// ErrInvalidPool is returned when pool state is invalid.
var ErrInvalidPool = errors.New("amm: invalid pool state")

// InitialLiquidity calculates the initial pool sizes for a new market.
// Both pools start equal so odds are 50/50.
// liquidityMicro is the total liquidity to seed (split equally).
func InitialLiquidity(liquidityMicro int64) (poolYes, poolNo int64, err error) {
	if liquidityMicro <= 0 {
		return 0, 0, ErrInvalidAmount
	}
	half := liquidityMicro / 2
	if half == 0 {
		return 0, 0, ErrInvalidAmount
	}
	return half, half, nil
}

// Quote calculates the outcome of a trade WITHOUT modifying state.
// amountNet is the amount after fees have been deducted.
func Quote(poolYes, poolNo int64, side domain.BetSide, amountNet int64, feeBPS int) (*domain.AMMQuote, error) {
	if amountNet <= 0 {
		return nil, ErrInvalidAmount
	}
	if poolYes <= 0 || poolNo <= 0 {
		return nil, ErrInvalidPool
	}

	// Fee calculation on gross amount
	// amountNet = amountIn * (10000 - feeBPS) / 10000
	// => amountIn = amountNet * 10000 / (10000 - feeBPS)
	amountIn := amountNet * 10000 / int64(10000-feeBPS)
	feeAmount := amountIn - amountNet

	// Current odds before trade
	oddsYesBefore := int(poolNo * 10000 / (poolYes + poolNo))
	oddsNoBefore := 10000 - oddsYesBefore

	// x * y = k invariant
	k := poolYes * poolNo

	var newPoolYes, newPoolNo, shares int64

	switch side {
	case domain.SideYes:
		// Buying YES: inject amountNet into NO pool, drain YES pool
		// New NO pool = poolNo + amountNet
		// New YES pool = k / newPoolNo
		newPoolNo = poolNo + amountNet
		newPoolYes = k / newPoolNo
		if newPoolYes <= 0 {
			return nil, ErrInsufficientLiquidity
		}
		shares = poolYes - newPoolYes
		if shares <= 0 {
			return nil, ErrInsufficientLiquidity
		}

	case domain.SideNo:
		// Buying NO: inject amountNet into YES pool, drain NO pool
		newPoolYes = poolYes + amountNet
		newPoolNo = k / newPoolYes
		if newPoolNo <= 0 {
			return nil, ErrInsufficientLiquidity
		}
		shares = poolNo - newPoolNo
		if shares <= 0 {
			return nil, ErrInsufficientLiquidity
		}

	default:
		return nil, fmt.Errorf("amm: unknown side %q", side)
	}

	// Odds after trade
	oddsYesAfter := int(newPoolNo * 10000 / (newPoolYes + newPoolNo))

	// Price impact in basis points
	var priceImpact int
	if side == domain.SideYes {
		priceImpact = oddsYesBefore - oddsYesAfter
	} else {
		priceImpact = oddsNoBefore - (10000 - oddsYesAfter)
	}
	if priceImpact < 0 {
		priceImpact = -priceImpact
	}

	return &domain.AMMQuote{
		Side:           side,
		AmountIn:       amountIn,
		AmountNet:      amountNet,
		FeeAmount:      feeAmount,
		Shares:         shares,
		OddsYesBPS:     oddsYesBefore,
		OddsNoBPS:      oddsNoBefore,
		PriceImpactBPS: priceImpact,
		PoolYesAfter:   newPoolYes,
		PoolNoAfter:    newPoolNo,
	}, nil
}

// QuoteFromGross calculates a quote given the gross amount (before fee).
func QuoteFromGross(poolYes, poolNo int64, side domain.BetSide, amountIn int64, feeBPS int) (*domain.AMMQuote, error) {
	if amountIn <= 0 {
		return nil, ErrInvalidAmount
	}
	feeAmount := amountIn * int64(feeBPS) / 10000
	amountNet := amountIn - feeAmount
	if amountNet <= 0 {
		return nil, ErrInvalidAmount
	}
	q, err := Quote(poolYes, poolNo, side, amountNet, feeBPS)
	if err != nil {
		return nil, err
	}
	// Override with gross-based values
	q.AmountIn = amountIn
	q.FeeAmount = feeAmount
	q.AmountNet = amountNet
	return q, nil
}

// ApplyTrade applies a confirmed trade to the pool and returns new pool values.
// This is called inside a DB transaction after the quote is accepted.
func ApplyTrade(poolYes, poolNo int64, side domain.BetSide, amountNet int64) (newPoolYes, newPoolNo, shares int64, err error) {
	if amountNet <= 0 {
		return 0, 0, 0, ErrInvalidAmount
	}
	if poolYes <= 0 || poolNo <= 0 {
		return 0, 0, 0, ErrInvalidPool
	}

	k := poolYes * poolNo

	switch side {
	case domain.SideYes:
		newPoolNo = poolNo + amountNet
		newPoolYes = k / newPoolNo
		if newPoolYes <= 0 {
			return 0, 0, 0, ErrInsufficientLiquidity
		}
		shares = poolYes - newPoolYes
		if shares <= 0 {
			return 0, 0, 0, ErrInsufficientLiquidity
		}

	case domain.SideNo:
		newPoolYes = poolYes + amountNet
		newPoolNo = k / newPoolYes
		if newPoolNo <= 0 {
			return 0, 0, 0, ErrInsufficientLiquidity
		}
		shares = poolNo - newPoolNo
		if shares <= 0 {
			return 0, 0, 0, ErrInsufficientLiquidity
		}

	default:
		return 0, 0, 0, fmt.Errorf("amm: unknown side %q", side)
	}

	return newPoolYes, newPoolNo, shares, nil
}

// PayoutForShares calculates the payout for a winning position.
// If outcome == YES, winning bets are YES bets.
// Payout = shares (1 share = 1 micro-unit of the winning pool).
// In a binary CPMM, winning shares are redeemed 1:1 from the losing pool.
//
// Simplified payout model:
//   total_payout_pool = pool_yes + pool_no  (all liquidity goes to winners)
//   winner_shares_total = sum of all winning shares
//   payout_per_share = total_payout_pool / winner_shares_total
func PayoutPerShare(totalPool, totalWinningShares int64) (int64, error) {
	if totalWinningShares <= 0 {
		return 0, errors.New("amm: no winning shares")
	}
	if totalPool <= 0 {
		return 0, errors.New("amm: empty pool")
	}
	// Returns micro-units per share (scaled by MicroUnit to preserve precision)
	return totalPool * int64(domain.MicroUnit) / totalWinningShares, nil
}

// Odds returns current YES and NO odds in basis points given pool sizes.
func Odds(poolYes, poolNo int64) (yesBPS, noBPS int) {
	total := poolYes + poolNo
	if total == 0 {
		return 5000, 5000
	}
	yesBPS = int(poolNo * 10000 / total)
	noBPS = 10000 - yesBPS
	return
}
