// Package resolution handles market resolution and payout distribution.
//
// Resolution flow:
//  1. Validate market can be resolved
//  2. Set market status to 'resolving' (prevents new bets)
//  3. Calculate total winning shares
//  4. Calculate payout per share from total pool
//  5. For each winning bet: credit payout to account, mark bet as 'won'
//  6. For each losing bet: mark bet as 'lost'
//  7. Set market status to 'resolved'
//
// Cancellation flow:
//  1. Set market to 'cancelled'
//  2. Refund all confirmed bets (amount_in, not amount_net — full refund)
package resolution

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/guarani-markets/core/internal/amm"
	"github.com/guarani-markets/core/internal/audit"
	"github.com/guarani-markets/core/internal/bet"
	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/market"
)

// Service handles market resolution.
type Service struct {
	db         *sql.DB
	marketRepo *market.Repository
	betRepo    *bet.Repository
	ledger     *ledger.Service
	audit      *audit.Service
}

func NewService(
	db *sql.DB,
	marketRepo *market.Repository,
	betRepo *bet.Repository,
	ledgerSvc *ledger.Service,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		db:         db,
		marketRepo: marketRepo,
		betRepo:    betRepo,
		ledger:     ledgerSvc,
		audit:      auditSvc,
	}
}

// ResolutionSummary is returned after resolving a market.
type ResolutionSummary struct {
	MarketID      string                 `json:"market_id"`
	Outcome       domain.MarketOutcome   `json:"outcome"`
	TotalPool     int64                  `json:"total_pool"`
	WinningShares int64                  `json:"winning_shares"`
	PayoutPerShare int64                 `json:"payout_per_share"` // micro-units per share
	Payouts       []domain.PayoutResult  `json:"payouts"`
	WinnerCount   int                    `json:"winner_count"`
	LoserCount    int                    `json:"loser_count"`
	ResolvedAt    time.Time              `json:"resolved_at"`
}

// Resolve resolves a market with a given outcome and distributes payouts.
// This is a heavy operation — it processes all bets in a single transaction.
// For very large markets, consider batching (not needed at this scale).
func (s *Service) Resolve(req domain.ResolutionRequest) (*ResolutionSummary, error) {
	if req.MarketID == "" {
		return nil, fmt.Errorf("resolution: market_id required")
	}
	if req.Outcome != domain.OutcomeYes && req.Outcome != domain.OutcomeNo {
		return nil, fmt.Errorf("resolution: outcome must be 'yes' or 'no'")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("resolution: begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	// 1. Read and validate market
	mkt, err := s.marketRepo.GetByIDTx(tx, req.MarketID)
	if err != nil {
		return nil, fmt.Errorf("resolution: get market: %w", err)
	}
	if mkt.Status == domain.MarketStatusResolved {
		return nil, fmt.Errorf("resolution: market already resolved")
	}
	if mkt.Status == domain.MarketStatusCancelled {
		return nil, fmt.Errorf("resolution: market is cancelled")
	}

	// 2. Lock market into 'resolving' state (prevents new bets)
	if err := s.marketRepo.UpdateStatus(tx, req.MarketID, domain.MarketStatusResolving); err != nil {
		return nil, fmt.Errorf("resolution: set resolving: %w", err)
	}

	// 3. Determine winning and losing sides
	winningSide := domain.BetSide(req.Outcome) // "yes" or "no"
	losingSide := domain.SideNo
	if winningSide == domain.SideNo {
		losingSide = domain.SideYes
	}

	// 4. Get total winning shares
	totalWinningShares, err := s.betRepo.SumSharesBySide(tx, req.MarketID, winningSide)
	if err != nil {
		return nil, fmt.Errorf("resolution: sum winning shares: %w", err)
	}

	// 5. Total pool = pool_yes + pool_no
	totalPool := mkt.PoolYes + mkt.PoolNo

	// 6. Calculate payout per share
	// If no winners, pool goes to house
	var payoutPerShare int64
	if totalWinningShares > 0 {
		var err error
		payoutPerShare, err = amm.PayoutPerShare(totalPool, totalWinningShares)
		if err != nil {
			return nil, fmt.Errorf("resolution: payout per share: %w", err)
		}
	}

	// 7. Process winning bets
	winningBets, err := s.betRepo.GetWinningBetsByMarket(tx, req.MarketID, winningSide)
	if err != nil {
		return nil, fmt.Errorf("resolution: get winning bets: %w", err)
	}

	var payouts []domain.PayoutResult
	marketIDStr := req.MarketID

	for _, b := range winningBets {
		// payout = shares * payoutPerShare / MicroUnit
		payout := b.Shares * payoutPerShare / int64(domain.MicroUnit)
		if payout <= 0 {
			payout = 0
		}

		betIDStr := b.ID
		idemKey := "payout:" + b.ID
		note := fmt.Sprintf("Payout for winning bet %s (market: %s, outcome: %s)", b.ID, req.MarketID, req.Outcome)

		if payout > 0 {
			_, err = s.ledger.Credit(
				tx, b.AccountID, payout,
				domain.EntryBetCredit,
				&marketIDStr, &betIDStr,
				&idemKey, &note,
			)
			if err != nil {
				return nil, fmt.Errorf("resolution: credit payout for bet %s: %w", b.ID, err)
			}
		}

		if err := s.betRepo.UpdateStatus(tx, b.ID, domain.BetStatusWon, payout); err != nil {
			return nil, fmt.Errorf("resolution: mark bet won %s: %w", b.ID, err)
		}

		payouts = append(payouts, domain.PayoutResult{
			BetID:        b.ID,
			AccountID:    b.AccountID,
			PayoutAmount: payout,
			Status:       domain.BetStatusWon,
		})
	}

	// 8. Process losing bets
	losingBets, err := s.betRepo.GetWinningBetsByMarket(tx, req.MarketID, losingSide)
	if err != nil {
		return nil, fmt.Errorf("resolution: get losing bets: %w", err)
	}

	for _, b := range losingBets {
		if err := s.betRepo.UpdateStatus(tx, b.ID, domain.BetStatusLost, 0); err != nil {
			return nil, fmt.Errorf("resolution: mark bet lost %s: %w", b.ID, err)
		}
	}

	// 9. Resolve market
	if err := s.marketRepo.Resolve(tx, req.MarketID, req.Outcome); err != nil {
		return nil, fmt.Errorf("resolution: resolve market: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("resolution: commit: %w", err)
	}

	summary := &ResolutionSummary{
		MarketID:       req.MarketID,
		Outcome:        req.Outcome,
		TotalPool:      totalPool,
		WinningShares:  totalWinningShares,
		PayoutPerShare: payoutPerShare,
		Payouts:        payouts,
		WinnerCount:    len(winningBets),
		LoserCount:     len(losingBets),
		ResolvedAt:     time.Now().UTC(),
	}

	s.audit.Log(domain.AuditEvent{
		EventType:    "market.resolved",
		ActorID:      req.ActorID,
		ResourceType: "market",
		ResourceID:   req.MarketID,
		Payload: map[string]any{
			"outcome":          req.Outcome,
			"total_pool":       totalPool,
			"winning_shares":   totalWinningShares,
			"payout_per_share": payoutPerShare,
			"winner_count":     len(winningBets),
			"loser_count":      len(losingBets),
		},
	})

	return summary, nil
}

// Cancel cancels a market and refunds all bets.
func (s *Service) Cancel(marketID, actorID string) (*ResolutionSummary, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("resolution: begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	mkt, err := s.marketRepo.GetByIDTx(tx, marketID)
	if err != nil {
		return nil, fmt.Errorf("resolution: get market: %w", err)
	}
	if mkt.Status == domain.MarketStatusResolved {
		return nil, fmt.Errorf("resolution: cannot cancel resolved market")
	}
	if mkt.Status == domain.MarketStatusCancelled {
		return nil, fmt.Errorf("resolution: market already cancelled")
	}

	// Cancel market first
	if err := s.marketRepo.Cancel(tx, marketID); err != nil {
		return nil, fmt.Errorf("resolution: cancel market: %w", err)
	}

	// Refund all confirmed bets
	allBets, err := s.betRepo.GetAllBetsByMarket(tx, marketID)
	if err != nil {
		return nil, fmt.Errorf("resolution: get bets for refund: %w", err)
	}

	marketIDStr := marketID
	var payouts []domain.PayoutResult

	for _, b := range allBets {
		// Full refund = amount_in (gross, including fee)
		refundAmount := b.AmountIn
		betIDStr := b.ID
		idemKey := "refund:" + b.ID
		note := fmt.Sprintf("Refund for cancelled market %s", marketID)

		_, err = s.ledger.Credit(
			tx, b.AccountID, refundAmount,
			domain.EntryRefund,
			&marketIDStr, &betIDStr,
			&idemKey, &note,
		)
		if err != nil {
			return nil, fmt.Errorf("resolution: refund bet %s: %w", b.ID, err)
		}

		if err := s.betRepo.UpdateStatus(tx, b.ID, domain.BetStatusRefunded, refundAmount); err != nil {
			return nil, fmt.Errorf("resolution: mark refunded %s: %w", b.ID, err)
		}

		payouts = append(payouts, domain.PayoutResult{
			BetID:        b.ID,
			AccountID:    b.AccountID,
			PayoutAmount: refundAmount,
			Status:       domain.BetStatusRefunded,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("resolution: commit: %w", err)
	}

	summary := &ResolutionSummary{
		MarketID:    marketID,
		Outcome:     domain.OutcomeCancelled,
		TotalPool:   mkt.PoolYes + mkt.PoolNo,
		Payouts:     payouts,
		WinnerCount: 0,
		LoserCount:  0,
		ResolvedAt:  time.Now().UTC(),
	}

	s.audit.Log(domain.AuditEvent{
		EventType:    "market.cancelled",
		ActorID:      actorID,
		ResourceType: "market",
		ResourceID:   marketID,
		Payload: map[string]any{
			"refund_count": len(allBets),
		},
	})

	return summary, nil
}
