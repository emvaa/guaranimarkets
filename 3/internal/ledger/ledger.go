// Package ledger implements the append-only financial ledger.
//
// Rules:
//   - Entries are NEVER updated or deleted.
//   - Balance is derived from summing entries, but cached in accounts table.
//   - All writes happen inside DB transactions.
//   - Idempotency keys prevent duplicate entries.
package ledger

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/guarani-markets/core/internal/domain"
)

// ErrInsufficientFunds is returned when a debit would make balance negative.
var ErrInsufficientFunds = errors.New("ledger: insufficient funds")

// ErrDuplicateEntry is returned when an idempotency key already exists.
var ErrDuplicateEntry = errors.New("ledger: duplicate entry")

// ErrAccountNotFound is returned when the account doesn't exist.
var ErrAccountNotFound = errors.New("ledger: account not found")

// Service handles all ledger operations.
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// GetBalance returns the cached balance for an account.
// Uses the accounts table cache for O(1) reads.
func (s *Service) GetBalance(tx *sql.Tx, accountID string) (int64, error) {
	var balance int64
	var err error

	query := "SELECT balance FROM accounts WHERE id = ?"
	if tx != nil {
		err = tx.QueryRow(query, accountID).Scan(&balance)
	} else {
		err = s.db.QueryRow(query, accountID).Scan(&balance)
	}

	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrAccountNotFound
	}
	return balance, err
}

// Credit adds funds to an account (deposit, payout, refund).
// Must be called within a transaction.
func (s *Service) Credit(
	tx *sql.Tx,
	accountID string,
	amount int64,
	entryType domain.EntryType,
	marketID, betID *string,
	idempotencyKey *string,
	note *string,
) (*domain.LedgerEntry, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("ledger: credit amount must be positive, got %d", amount)
	}

	// Check idempotency
	if idempotencyKey != nil {
		existing, err := s.findByIdempotencyKey(tx, *idempotencyKey)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("ledger: check idempotency: %w", err)
		}
		if existing != nil {
			return existing, ErrDuplicateEntry
		}
	}

	// Get current balance
	currentBalance, err := s.getOrCreateBalance(tx, accountID)
	if err != nil {
		return nil, err
	}

	newBalance := currentBalance + amount

	// Update cached balance
	if err := s.updateBalance(tx, accountID, newBalance); err != nil {
		return nil, err
	}

	// Append ledger entry
	entry := &domain.LedgerEntry{
		ID:             uuid.New().String(),
		AccountID:      accountID,
		MarketID:       marketID,
		BetID:          betID,
		EntryType:      entryType,
		Amount:         amount,
		BalanceAfter:   newBalance,
		IdempotencyKey: idempotencyKey,
		Note:           note,
		CreatedAt:      time.Now().UTC(),
	}

	if err := s.insertEntry(tx, entry); err != nil {
		return nil, err
	}

	return entry, nil
}

// Debit removes funds from an account (bet placement, fee).
// Returns ErrInsufficientFunds if balance would go negative.
// Must be called within a transaction.
func (s *Service) Debit(
	tx *sql.Tx,
	accountID string,
	amount int64,
	entryType domain.EntryType,
	marketID, betID *string,
	idempotencyKey *string,
	note *string,
) (*domain.LedgerEntry, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("ledger: debit amount must be positive, got %d", amount)
	}

	// Check idempotency
	if idempotencyKey != nil {
		existing, err := s.findByIdempotencyKey(tx, *idempotencyKey)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("ledger: check idempotency: %w", err)
		}
		if existing != nil {
			return existing, ErrDuplicateEntry
		}
	}

	// Get current balance
	currentBalance, err := s.getOrCreateBalance(tx, accountID)
	if err != nil {
		return nil, err
	}

	if currentBalance < amount {
		return nil, ErrInsufficientFunds
	}

	newBalance := currentBalance - amount

	// Update cached balance
	if err := s.updateBalance(tx, accountID, newBalance); err != nil {
		return nil, err
	}

	// Append ledger entry
	entry := &domain.LedgerEntry{
		ID:             uuid.New().String(),
		AccountID:      accountID,
		MarketID:       marketID,
		BetID:          betID,
		EntryType:      entryType,
		Amount:         amount,
		BalanceAfter:   newBalance,
		IdempotencyKey: idempotencyKey,
		Note:           note,
		CreatedAt:      time.Now().UTC(),
	}

	if err := s.insertEntry(tx, entry); err != nil {
		return nil, err
	}

	return entry, nil
}

// GetHistory returns paginated ledger entries for an account.
func (s *Service) GetHistory(accountID string, limit, offset int) ([]*domain.LedgerEntry, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	rows, err := s.db.Query(`
		SELECT id, account_id, market_id, bet_id, entry_type, amount,
		       balance_after, idempotency_key, note, created_at
		FROM ledger_entries
		WHERE account_id = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, accountID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("ledger: get history: %w", err)
	}
	defer rows.Close()

	var entries []*domain.LedgerEntry
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// VerifyBalance recalculates balance from ledger and compares to cache.
// Used for auditing. Returns (calculated, cached, match).
func (s *Service) VerifyBalance(accountID string) (calculated, cached int64, match bool, err error) {
	// Sum all credits
	var credits, debits int64

	creditTypes := []domain.EntryType{
		domain.EntryDeposit, domain.EntryBetCredit,
		domain.EntryFeeCredit, domain.EntryRefund, domain.EntryRelease,
	}
	debitTypes := []domain.EntryType{
		domain.EntryWithdrawal, domain.EntryBetDebit,
		domain.EntryFeeDebit, domain.EntryReserve,
	}

	for _, et := range creditTypes {
		var sum sql.NullInt64
		if err = s.db.QueryRow(
			"SELECT COALESCE(SUM(amount),0) FROM ledger_entries WHERE account_id=? AND entry_type=?",
			accountID, et,
		).Scan(&sum); err != nil {
			return
		}
		credits += sum.Int64
	}

	for _, et := range debitTypes {
		var sum sql.NullInt64
		if err = s.db.QueryRow(
			"SELECT COALESCE(SUM(amount),0) FROM ledger_entries WHERE account_id=? AND entry_type=?",
			accountID, et,
		).Scan(&sum); err != nil {
			return
		}
		debits += sum.Int64
	}

	calculated = credits - debits

	if err = s.db.QueryRow(
		"SELECT balance FROM accounts WHERE id=?", accountID,
	).Scan(&cached); err != nil {
		return
	}

	match = calculated == cached
	return
}

// ─── Internal helpers ─────────────────────────────────────────────────────────

func (s *Service) getOrCreateBalance(tx *sql.Tx, accountID string) (int64, error) {
	var balance int64
	err := tx.QueryRow("SELECT balance FROM accounts WHERE id = ?", accountID).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		// Auto-create account
		now := time.Now().UnixMilli()
		_, err = tx.Exec(
			"INSERT INTO accounts(id, display_name, balance, created_at, updated_at) VALUES(?,?,0,?,?)",
			accountID, accountID, now, now,
		)
		if err != nil {
			return 0, fmt.Errorf("ledger: create account: %w", err)
		}
		return 0, nil
	}
	return balance, err
}

func (s *Service) updateBalance(tx *sql.Tx, accountID string, newBalance int64) error {
	_, err := tx.Exec(
		"UPDATE accounts SET balance=?, updated_at=? WHERE id=?",
		newBalance, time.Now().UnixMilli(), accountID,
	)
	return err
}

func (s *Service) insertEntry(tx *sql.Tx, e *domain.LedgerEntry) error {
	_, err := tx.Exec(`
		INSERT INTO ledger_entries(
			id, account_id, market_id, bet_id, entry_type,
			amount, balance_after, idempotency_key, note, created_at
		) VALUES(?,?,?,?,?,?,?,?,?,?)
	`,
		e.ID, e.AccountID, e.MarketID, e.BetID, e.EntryType,
		e.Amount, e.BalanceAfter, e.IdempotencyKey, e.Note,
		e.CreatedAt.UnixMilli(),
	)
	return err
}

func (s *Service) findByIdempotencyKey(tx *sql.Tx, key string) (*domain.LedgerEntry, error) {
	row := tx.QueryRow(`
		SELECT id, account_id, market_id, bet_id, entry_type, amount,
		       balance_after, idempotency_key, note, created_at
		FROM ledger_entries WHERE idempotency_key = ?
	`, key)
	return scanEntry(row)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanEntry(row scanner) (*domain.LedgerEntry, error) {
	var e domain.LedgerEntry
	var marketID, betID, idemKey, note sql.NullString
	var createdAtMs int64

	err := row.Scan(
		&e.ID, &e.AccountID, &marketID, &betID, &e.EntryType,
		&e.Amount, &e.BalanceAfter, &idemKey, &note, &createdAtMs,
	)
	if err != nil {
		return nil, err
	}

	if marketID.Valid {
		e.MarketID = &marketID.String
	}
	if betID.Valid {
		e.BetID = &betID.String
	}
	if idemKey.Valid {
		e.IdempotencyKey = &idemKey.String
	}
	if note.Valid {
		e.Note = &note.String
	}
	e.CreatedAt = time.UnixMilli(createdAtMs).UTC()

	return &e, nil
}
