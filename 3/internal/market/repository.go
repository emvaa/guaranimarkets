package market

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/guarani-markets/core/internal/domain"
)

var ErrNotFound = errors.New("market: not found")
var ErrInvalidStatus = errors.New("market: invalid status transition")

// Repository handles all market DB operations.
type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// GetByID fetches a market by ID. Uses a read-only query (no lock needed in WAL).
func (r *Repository) GetByID(id string) (*domain.Market, error) {
	row := r.db.QueryRow(`
		SELECT id, title, description, category,
		       pool_yes, pool_no, k_constant,
		       status, outcome, resolved_at,
		       fee_bps, created_at, updated_at, closes_at
		FROM markets WHERE id = ? AND deleted_at IS NULL
	`, id)
	return scanMarket(row)
}

// GetByIDTx fetches a market within a transaction (for atomic updates).
func (r *Repository) GetByIDTx(tx *sql.Tx, id string) (*domain.Market, error) {
	row := tx.QueryRow(`
		SELECT id, title, description, category,
		       pool_yes, pool_no, k_constant,
		       status, outcome, resolved_at,
		       fee_bps, created_at, updated_at, closes_at
		FROM markets WHERE id = ? AND deleted_at IS NULL
	`, id)
	return scanMarket(row)
}

// List returns markets with optional status filter.
func (r *Repository) List(status string, limit, offset int) ([]*domain.Market, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var rows *sql.Rows
	var err error

	if status != "" {
		rows, err = r.db.Query(`
			SELECT id, title, description, category,
			       pool_yes, pool_no, k_constant,
			       status, outcome, resolved_at,
			       fee_bps, created_at, updated_at, closes_at
			FROM markets
			WHERE status = ? AND deleted_at IS NULL
			ORDER BY created_at DESC
			LIMIT ? OFFSET ?
		`, status, limit, offset)
	} else {
		rows, err = r.db.Query(`
			SELECT id, title, description, category,
			       pool_yes, pool_no, k_constant,
			       status, outcome, resolved_at,
			       fee_bps, created_at, updated_at, closes_at
			FROM markets
			WHERE deleted_at IS NULL
			ORDER BY created_at DESC
			LIMIT ? OFFSET ?
		`, limit, offset)
	}

	if err != nil {
		return nil, fmt.Errorf("market: list: %w", err)
	}
	defer rows.Close()

	var markets []*domain.Market
	for rows.Next() {
		m, err := scanMarket(rows)
		if err != nil {
			return nil, err
		}
		markets = append(markets, m)
	}
	return markets, rows.Err()
}

// Create inserts a new market.
func (r *Repository) Create(tx *sql.Tx, m *domain.Market) error {
	now := time.Now().UnixMilli()
	var closesAt *int64
	if m.ClosesAt != nil {
		ms := m.ClosesAt.UnixMilli()
		closesAt = &ms
	}

	_, err := tx.Exec(`
		INSERT INTO markets(
			id, title, description, category,
			pool_yes, pool_no, k_constant,
			status, fee_bps,
			created_at, updated_at, closes_at
		) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
	`,
		m.ID, m.Title, m.Description, m.Category,
		m.PoolYes, m.PoolNo, m.KConstant,
		m.Status, m.FeeBPS,
		now, now, closesAt,
	)
	return err
}

// UpdatePools updates pool values after a trade. Called within a transaction.
func (r *Repository) UpdatePools(tx *sql.Tx, marketID string, poolYes, poolNo int64) error {
	result, err := tx.Exec(`
		UPDATE markets
		SET pool_yes = ?, pool_no = ?, updated_at = ?
		WHERE id = ? AND status = 'open'
	`, poolYes, poolNo, time.Now().UnixMilli(), marketID)
	if err != nil {
		return fmt.Errorf("market: update pools: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("market: update pools: market %s not open or not found", marketID)
	}
	return nil
}

// UpdateStatus transitions market status.
func (r *Repository) UpdateStatus(tx *sql.Tx, marketID string, status domain.MarketStatus) error {
	_, err := tx.Exec(`
		UPDATE markets SET status = ?, updated_at = ? WHERE id = ?
	`, status, time.Now().UnixMilli(), marketID)
	return err
}

// Resolve sets the market outcome and status to resolved.
func (r *Repository) Resolve(tx *sql.Tx, marketID string, outcome domain.MarketOutcome) error {
	now := time.Now().UnixMilli()
	result, err := tx.Exec(`
		UPDATE markets
		SET status = 'resolved', outcome = ?, resolved_at = ?, updated_at = ?
		WHERE id = ? AND status IN ('open','paused','resolving')
	`, outcome, now, now, marketID)
	if err != nil {
		return fmt.Errorf("market: resolve: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("market: resolve: market %s cannot be resolved (wrong status)", marketID)
	}
	return nil
}

// Cancel marks a market as cancelled.
func (r *Repository) Cancel(tx *sql.Tx, marketID string) error {
	now := time.Now().UnixMilli()
	_, err := tx.Exec(`
		UPDATE markets
		SET status = 'cancelled', outcome = 'cancelled', updated_at = ?
		WHERE id = ? AND status IN ('open','paused','resolving')
	`, now, marketID)
	return err
}

// GetSnapshot returns the latest market snapshot for polling.
func (r *Repository) GetSnapshot(marketID string) (*domain.MarketSnapshot, error) {
	row := r.db.QueryRow(`
		SELECT market_id, odds_yes_bps, odds_no_bps,
		       pool_yes, pool_no, total_volume, bet_count,
		       last_bet_at, updated_at
		FROM market_snapshots WHERE market_id = ?
	`, marketID)

	var s domain.MarketSnapshot
	var lastBetAtMs sql.NullInt64
	var updatedAtMs int64

	err := row.Scan(
		&s.MarketID, &s.OddsYesBPS, &s.OddsNoBPS,
		&s.PoolYes, &s.PoolNo, &s.TotalVolume, &s.BetCount,
		&lastBetAtMs, &updatedAtMs,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if lastBetAtMs.Valid {
		t := time.UnixMilli(lastBetAtMs.Int64).UTC()
		s.LastBetAt = &t
	}
	s.UpdatedAt = time.UnixMilli(updatedAtMs).UTC()

	return &s, nil
}

// UpsertSnapshot updates or creates the market snapshot.
func (r *Repository) UpsertSnapshot(tx *sql.Tx, s *domain.MarketSnapshot) error {
	now := time.Now().UnixMilli()
	var lastBetAtMs *int64
	if s.LastBetAt != nil {
		ms := s.LastBetAt.UnixMilli()
		lastBetAtMs = &ms
	}

	_, err := tx.Exec(`
		INSERT INTO market_snapshots(
			market_id, odds_yes_bps, odds_no_bps,
			pool_yes, pool_no, total_volume, bet_count,
			last_bet_at, updated_at
		) VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(market_id) DO UPDATE SET
			odds_yes_bps = excluded.odds_yes_bps,
			odds_no_bps  = excluded.odds_no_bps,
			pool_yes     = excluded.pool_yes,
			pool_no      = excluded.pool_no,
			total_volume = excluded.total_volume,
			bet_count    = excluded.bet_count,
			last_bet_at  = excluded.last_bet_at,
			updated_at   = excluded.updated_at
	`,
		s.MarketID, s.OddsYesBPS, s.OddsNoBPS,
		s.PoolYes, s.PoolNo, s.TotalVolume, s.BetCount,
		lastBetAtMs, now,
	)
	return err
}

// ─── Scanner ─────────────────────────────────────────────────────────────────

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMarket(row rowScanner) (*domain.Market, error) {
	var m domain.Market
	var outcome sql.NullString
	var resolvedAtMs, closesAtMs sql.NullInt64
	var createdAtMs, updatedAtMs int64

	err := row.Scan(
		&m.ID, &m.Title, &m.Description, &m.Category,
		&m.PoolYes, &m.PoolNo, &m.KConstant,
		&m.Status, &outcome, &resolvedAtMs,
		&m.FeeBPS, &createdAtMs, &updatedAtMs, &closesAtMs,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("market: scan: %w", err)
	}

	if outcome.Valid {
		o := domain.MarketOutcome(outcome.String)
		m.Outcome = &o
	}
	if resolvedAtMs.Valid {
		t := time.UnixMilli(resolvedAtMs.Int64).UTC()
		m.ResolvedAt = &t
	}
	if closesAtMs.Valid {
		t := time.UnixMilli(closesAtMs.Int64).UTC()
		m.ClosesAt = &t
	}

	m.CreatedAt = time.UnixMilli(createdAtMs).UTC()
	m.UpdatedAt = time.UnixMilli(updatedAtMs).UTC()

	return &m, nil
}
