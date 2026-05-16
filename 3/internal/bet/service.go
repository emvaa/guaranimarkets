// Package bet handles bet placement with AMM integration, fee calculation,
// ledger writes, and idempotency — all within a single serialized DB transaction.
package bet

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/guarani-markets/core/internal/amm"
	"github.com/guarani-markets/core/internal/audit"
	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/market"
)

// PlaceBetRequest is the input for placing a bet.
type PlaceBetRequest struct {
	MarketID       string          `json:"market_id"`
	AccountID      string          `json:"account_id"`
	Side           domain.BetSide  `json:"side"`
	Amount         float64         `json:"amount"`          // gross amount in base units
	IdempotencyKey string          `json:"idempotency_key"` // required
	IPAddress      string          `json:"-"`
}

// PlaceBetResponse is returned after a successful bet.
type PlaceBetResponse struct {
	Bet   *domain.Bet      `json:"bet"`
	Quote *domain.AMMQuote `json:"quote"`
}

// Service handles bet placement.
type Service struct {
	db         *sql.DB
	repo       *Repository
	marketRepo *market.Repository
	ledger     *ledger.Service
	audit      *audit.Service
}

func NewService(
	db *sql.DB,
	marketRepo *market.Repository,
	ledgerSvc *ledger.Service,
	auditSvc *audit.Service,
) *Service {
	return &Service{
		db:         db,
		repo:       NewRepository(db),
		marketRepo: marketRepo,
		ledger:     ledgerSvc,
		audit:      auditSvc,
	}
}

// Place places a bet. Fully atomic: AMM update + ledger + bet record in one transaction.
//
// Concurrency safety:
//   - SQLite WAL with a single writer serializes all writes.
//   - Idempotency key prevents duplicate bets from retries.
//   - Balance check is inside the transaction to prevent race conditions.
func (s *Service) Place(req PlaceBetRequest) (*PlaceBetResponse, error) {
	// Validate input
	if err := validatePlaceBet(req); err != nil {
		return nil, err
	}

	// Check idempotency BEFORE acquiring the write lock
	existing, err := s.repo.GetByIdempotencyKey(req.IdempotencyKey)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("bet: check idempotency: %w", err)
	}
	if existing != nil {
		// Return the existing bet — idempotent response
		return &PlaceBetResponse{Bet: existing}, nil
	}

	amountMicro := domain.ToMicro(req.Amount)
	if amountMicro <= 0 {
		return nil, fmt.Errorf("bet: amount too small")
	}

	// Single serialized write transaction
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("bet: begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	// 1. Lock and read market state
	mkt, err := s.marketRepo.GetByIDTx(tx, req.MarketID)
	if err != nil {
		return nil, fmt.Errorf("bet: get market: %w", err)
	}
	if mkt.Status != domain.MarketStatusOpen {
		return nil, fmt.Errorf("bet: market is not open (status: %s)", mkt.Status)
	}
	if mkt.ClosesAt != nil && time.Now().After(*mkt.ClosesAt) {
		return nil, fmt.Errorf("bet: market has closed")
	}

	// 2. Calculate AMM quote
	quote, err := amm.QuoteFromGross(mkt.PoolYes, mkt.PoolNo, req.Side, amountMicro, mkt.FeeBPS)
	if err != nil {
		return nil, fmt.Errorf("bet: amm quote: %w", err)
	}

	// 3. Check account balance
	balance, err := s.ledger.GetBalance(tx, req.AccountID)
	if err != nil && !errors.Is(err, ledger.ErrAccountNotFound) {
		return nil, fmt.Errorf("bet: get balance: %w", err)
	}
	if balance < amountMicro {
		return nil, ledger.ErrInsufficientFunds
	}

	// 4. Build bet record
	betID := uuid.New().String()
	now := time.Now().UTC()
	b := &domain.Bet{
		ID:             betID,
		MarketID:       req.MarketID,
		AccountID:      req.AccountID,
		Side:           req.Side,
		AmountIn:       amountMicro,
		FeeAmount:      quote.FeeAmount,
		AmountNet:      quote.AmountNet,
		Shares:         quote.Shares,
		OddsYesBPS:     quote.OddsYesBPS,
		OddsNoBPS:      quote.OddsNoBPS,
		PoolYesBefore:  mkt.PoolYes,
		PoolNoBefore:   mkt.PoolNo,
		PoolYesAfter:   quote.PoolYesAfter,
		PoolNoAfter:    quote.PoolNoAfter,
		Status:         domain.BetStatusConfirmed,
		IdempotencyKey: req.IdempotencyKey,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	// 5. Insert bet
	if err := s.repo.Create(tx, b); err != nil {
		if errors.Is(err, ErrDuplicate) {
			// Race condition: another request with same key just committed
			_ = tx.Rollback()
			existing, _ := s.repo.GetByIdempotencyKey(req.IdempotencyKey)
			return &PlaceBetResponse{Bet: existing}, nil
		}
		return nil, fmt.Errorf("bet: insert: %w", err)
	}

	// 6. Debit user account (bet_debit)
	betIDStr := betID
	marketIDStr := req.MarketID
	idemDebit := "bet_debit:" + req.IdempotencyKey
	note := fmt.Sprintf("Bet on %s/%s", req.MarketID, req.Side)
	_, err = s.ledger.Debit(
		tx, req.AccountID, amountMicro,
		domain.EntryBetDebit,
		&marketIDStr, &betIDStr,
		&idemDebit, &note,
	)
	if err != nil && !errors.Is(err, ledger.ErrDuplicateEntry) {
		return nil, fmt.Errorf("bet: ledger debit: %w", err)
	}

	// 7. Credit fee to house account
	if quote.FeeAmount > 0 {
		houseAccount := "house"
		idemFee := "fee_credit:" + req.IdempotencyKey
		feeNote := fmt.Sprintf("Fee from bet %s", betID)
		_, err = s.ledger.Credit(
			tx, houseAccount, quote.FeeAmount,
			domain.EntryFeeCredit,
			&marketIDStr, &betIDStr,
			&idemFee, &feeNote,
		)
		if err != nil && !errors.Is(err, ledger.ErrDuplicateEntry) {
			return nil, fmt.Errorf("bet: fee credit: %w", err)
		}
	}

	// 8. Update AMM pools
	if err := s.marketRepo.UpdatePools(tx, req.MarketID, quote.PoolYesAfter, quote.PoolNoAfter); err != nil {
		return nil, fmt.Errorf("bet: update pools: %w", err)
	}

	// 9. Update market snapshot
	yesBPS, noBPS := amm.Odds(quote.PoolYesAfter, quote.PoolNoAfter)
	betTime := time.Now().UTC()

	// Get current snapshot stats
	var totalVolume int64
	var betCount int
	_ = tx.QueryRow(
		"SELECT COALESCE(total_volume,0), COALESCE(bet_count,0) FROM market_snapshots WHERE market_id=?",
		req.MarketID,
	).Scan(&totalVolume, &betCount)

	snapshot := &domain.MarketSnapshot{
		MarketID:    req.MarketID,
		OddsYesBPS:  yesBPS,
		OddsNoBPS:   noBPS,
		PoolYes:     quote.PoolYesAfter,
		PoolNo:      quote.PoolNoAfter,
		TotalVolume: totalVolume + amountMicro,
		BetCount:    betCount + 1,
		LastBetAt:   &betTime,
		UpdatedAt:   betTime,
	}
	if err := s.marketRepo.UpsertSnapshot(tx, snapshot); err != nil {
		return nil, fmt.Errorf("bet: update snapshot: %w", err)
	}

	// 10. Commit
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("bet: commit: %w", err)
	}

	// Async audit log
	s.audit.Log(domain.AuditEvent{
		EventType:    "bet.placed",
		ActorID:      req.AccountID,
		ResourceType: "bet",
		ResourceID:   betID,
		IPAddress:    req.IPAddress,
		Payload: map[string]any{
			"market_id":  req.MarketID,
			"side":       req.Side,
			"amount_in":  amountMicro,
			"shares":     quote.Shares,
			"odds_yes":   quote.OddsYesBPS,
			"fee_amount": quote.FeeAmount,
		},
	})

	return &PlaceBetResponse{Bet: b, Quote: quote}, nil
}

// GetByID returns a bet by ID.
func (s *Service) GetByID(id string) (*domain.Bet, error) {
	return s.repo.GetByID(id)
}

// ListByMarket returns bets for a market.
func (s *Service) ListByMarket(marketID string, limit, offset int) ([]*domain.Bet, error) {
	return s.repo.ListByMarket(marketID, limit, offset)
}

// ListByAccount returns bets for an account.
func (s *Service) ListByAccount(accountID string, limit, offset int) ([]*domain.Bet, error) {
	return s.repo.ListByAccount(accountID, limit, offset)
}

// ─── Validation ──────────────────────────────────────────────────────────────

func validatePlaceBet(req PlaceBetRequest) error {
	if req.MarketID == "" {
		return fmt.Errorf("bet: market_id is required")
	}
	if req.AccountID == "" {
		return fmt.Errorf("bet: account_id is required")
	}
	if req.Side != domain.SideYes && req.Side != domain.SideNo {
		return fmt.Errorf("bet: side must be 'yes' or 'no'")
	}
	if req.Amount <= 0 {
		return fmt.Errorf("bet: amount must be positive")
	}
	if req.IdempotencyKey == "" {
		return fmt.Errorf("bet: idempotency_key is required")
	}
	if len(req.IdempotencyKey) > 128 {
		return fmt.Errorf("bet: idempotency_key too long (max 128 chars)")
	}
	return nil
}
