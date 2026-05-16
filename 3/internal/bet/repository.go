package bet

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/guarani-markets/core/internal/domain"
)

var ErrNotFound = errors.New("bet: not found")
var ErrDuplicate = errors.New("bet: duplicate idempotency key")

// Repository handles bet persistence.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create inserts a new bet within a transaction.
func (r *Repository) Create(tx *sql.Tx, b *domain.Bet) error {
	now := time.Now().UnixMilli()
	_, err := tx.Exec(`
		INSERT INTO bets(
			id, market_id, account_id, side,
			amount_in, fee_amount, amount_net, shares,
			odds_yes_bps, odds_no_bps,
			pool_yes_before, pool_no_before, pool_yes_after, pool_no_after,
			status, payout_amount,
			idempotency_key, created_at, updated_at
		) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	`,
		b.ID, b.MarketID, b.AccountID, b.Side,
		b.AmountIn, b.FeeAmount, b.AmountNet, b.Shares,
		b.OddsYesBPS, b.OddsNoBPS,
		b.PoolYesBefore, b.PoolNoBefore, b.PoolYesAfter, b.PoolNoAfter,
		b.Status, b.PayoutAmount,
		b.IdempotencyKey, now, now,
	)
	if err != nil {
		// SQLite UNIQUE constraint violation
		if isUniqueConstraint(err) {
			return ErrDuplicate
		}
		return fmt.Errorf("bet: create: %w", err)
	}
	return nil
}

// GetByID fetches a bet by ID.
func (r *Repository) GetByID(id string) (*domain.Bet, error) {
	row := r.db.QueryRow(`
		SELECT id, market_id, account_id, side,
		       amount_in, fee_amount, amount_net, shares,
		       odds_yes_bps, odds_no_bps,
		       pool_yes_before, pool_no_before, pool_yes_after, pool_no_after,
		       status, payout_amount, paid_at,
		       idempotency_key, created_at, updated_at
		FROM bets WHERE id = ?
	`, id)
	return scanBet(row)
}

// GetByIdempotencyKey fetches a bet by idempotency key.
func (r *Repository) GetByIdempotencyKey(key string) (*domain.Bet, error) {
	row := r.db.QueryRow(`
		SELECT id, market_id, account_id, side,
		       amount_in, fee_amount, amount_net, shares,
		       odds_yes_bps, odds_no_bps,
		       pool_yes_before, pool_no_before, pool_yes_after, pool_no_after,
		       status, payout_amount, paid_at,
		       idempotency_key, created_at, updated_at
		FROM bets WHERE idempotency_key = ?
	`, key)
	return scanBet(row)
}

// ListByMarket returns all bets for a market.
func (r *Repository) ListByMarket(marketID string, limit, offset int) ([]*domain.Bet, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.db.Query(`
		SELECT id, market_id, account_id, side,
		       amount_in, fee_amount, amount_net, shares,
		       odds_yes_bps, odds_no_bps,
		       pool_yes_before, pool_no_before, pool_yes_after, pool_no_after,
		       status, payout_amount, paid_at,
		       idempotency_key, created_at, updated_at
		FROM bets WHERE market_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, marketID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanBets(rows)
}

// ListByAccount returns all bets for an account.
func (r *Repository) ListByAccount(accountID string, limit, offset int) ([]*domain.Bet, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := r.db.Query(`
		SELECT id, market_id, account_id, side,
		       amount_in, fee_amount, amount_net, shares,
		       odds_yes_bps, odds_no_bps,
		       pool_yes_before, pool_no_before, pool_yes_after, pool_no_after,
		       status, payout_amount, paid_at,
		       idempotency_key, created_at, updated_at
		FROM bets WHERE account_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, accountID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanBets(rows)
}

// GetWinningBetsByMarket returns all winning bets for payout processing.
func (r *Repository) GetWinningBetsByMarket(tx *sql.Tx, marketID string, side domain.BetSide) ([]*domain.Bet, error) {
	rows, err := tx.Query(`
		SELECT id, market_id, account_id, side,
		       amount_in, fee_amount, amount_net, shares,
		       odds_yes_bps, odds_no_bps,
		       pool_yes_before, pool_no_before, pool_yes_after, pool_no_after,
		       status, payout_amount, paid_at,
		       idempotency_key, created_at, updated_at
		FROM bets
		WHERE market_id = ? AND side = ? AND status = 'confirmed'
	`, marketID, side)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanBets(rows)
}

// GetAllBetsByMarket returns all confirmed bets for a market (for refunds).
func (r *Repository) GetAllBetsByMarket(tx *sql.Tx, marketID string) ([]*domain.Bet, error) {
	rows, err := tx.Query(`
		SELECT id, market_id, account_id, side,
		       amount_in, fee_amount, amount_net, shares,
		       odds_yes_bps, odds_no_bps,
		       pool_yes_before, pool_no_before, pool_yes_after, pool_no_after,
		       status, payout_amount, paid_at,
		       idempotency_key, created_at, updated_at
		FROM bets
		WHERE market_id = ? AND status = 'confirmed'
	`, marketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanBets(rows)
}

// UpdateStatus updates a bet's status and payout.
func (r *Repository) UpdateStatus(tx *sql.Tx, betID string, status domain.BetStatus, payoutAmount int64) error {
	now := time.Now().UnixMilli()
	var paidAt *int64
	if status == domain.BetStatusWon || status == domain.BetStatusRefunded {
		paidAt = &now
	}

	_, err := tx.Exec(`
		UPDATE bets
		SET status = ?, payout_amount = ?, paid_at = ?, updated_at = ?
		WHERE id = ?
	`, status, payoutAmount, paidAt, now, betID)
	return err
}

// SumSharesBySide returns total shares for a side in a market.
func (r *Repository) SumSharesBySide(tx *sql.Tx, marketID string, side domain.BetSide) (int64, error) {
	var total sql.NullInt64
	err := tx.QueryRow(`
		SELECT COALESCE(SUM(shares), 0)
		FROM bets
		WHERE market_id = ? AND side = ? AND status = 'confirmed'
	`, marketID, side).Scan(&total)
	return total.Int64, err
}

// ─── Scanners ─────────────────────────────────────────────────────────────────

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBet(row rowScanner) (*domain.Bet, error) {
	var b domain.Bet
	var paidAtMs sql.NullInt64
	var createdAtMs, updatedAtMs int64

	err := row.Scan(
		&b.ID, &b.MarketID, &b.AccountID, &b.Side,
		&b.AmountIn, &b.FeeAmount, &b.AmountNet, &b.Shares,
		&b.OddsYesBPS, &b.OddsNoBPS,
		&b.PoolYesBefore, &b.PoolNoBefore, &b.PoolYesAfter, &b.PoolNoAfter,
		&b.Status, &b.PayoutAmount, &paidAtMs,
		&b.IdempotencyKey, &createdAtMs, &updatedAtMs,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("bet: scan: %w", err)
	}

	if paidAtMs.Valid {
		t := time.UnixMilli(paidAtMs.Int64).UTC()
		b.PaidAt = &t
	}
	b.CreatedAt = time.UnixMilli(createdAtMs).UTC()
	b.UpdatedAt = time.UnixMilli(updatedAtMs).UTC()

	return &b, nil
}

func scanBets(rows *sql.Rows) ([]*domain.Bet, error) {
	var bets []*domain.Bet
	for rows.Next() {
		b, err := scanBet(rows)
		if err != nil {
			return nil, err
		}
		bets = append(bets, b)
	}
	return bets, rows.Err()
}

func isUniqueConstraint(err error) bool {
	if err == nil {
		return false
	}
	return contains(err.Error(), "UNIQUE constraint failed")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
