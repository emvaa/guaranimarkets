// Package account handles account management and balance operations.
package account

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/ledger"
)

var ErrNotFound = errors.New("account: not found")

// Service handles account operations.
type Service struct {
	db     *sql.DB
	ledger *ledger.Service
}

func NewService(db *sql.DB, ledgerSvc *ledger.Service) *Service {
	return &Service{db: db, ledger: ledgerSvc}
}

// GetOrCreate returns an existing account or creates a new one.
func (s *Service) GetOrCreate(id string) (*domain.Account, error) {
	acc, err := s.GetByID(id)
	if err == nil {
		return acc, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	// Create new account
	now := time.Now().UnixMilli()
	_, err = s.db.Exec(
		"INSERT OR IGNORE INTO accounts(id, display_name, balance, created_at, updated_at) VALUES(?,?,0,?,?)",
		id, id, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("account: create: %w", err)
	}

	return s.GetByID(id)
}

// Create creates a new account with a display name.
func (s *Service) Create(displayName string) (*domain.Account, error) {
	id := uuid.New().String()
	now := time.Now().UnixMilli()

	_, err := s.db.Exec(
		"INSERT INTO accounts(id, display_name, balance, created_at, updated_at) VALUES(?,?,0,?,?)",
		id, displayName, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("account: create: %w", err)
	}

	return &domain.Account{
		ID:          id,
		DisplayName: displayName,
		Balance:     0,
		CreatedAt:   time.UnixMilli(now).UTC(),
		UpdatedAt:   time.UnixMilli(now).UTC(),
	}, nil
}

// GetByID returns an account by ID.
func (s *Service) GetByID(id string) (*domain.Account, error) {
	var acc domain.Account
	var createdAtMs, updatedAtMs int64

	err := s.db.QueryRow(
		"SELECT id, display_name, balance, created_at, updated_at FROM accounts WHERE id = ?",
		id,
	).Scan(&acc.ID, &acc.DisplayName, &acc.Balance, &createdAtMs, &updatedAtMs)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("account: get: %w", err)
	}

	acc.CreatedAt = time.UnixMilli(createdAtMs).UTC()
	acc.UpdatedAt = time.UnixMilli(updatedAtMs).UTC()
	return &acc, nil
}

// Deposit adds funds to an account.
func (s *Service) Deposit(accountID string, amount float64, idempotencyKey string) (*domain.LedgerEntry, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("account: deposit amount must be positive")
	}

	amountMicro := domain.ToMicro(amount)

	// Ensure account exists
	if _, err := s.GetOrCreate(accountID); err != nil {
		return nil, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("account: begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	idem := idempotencyKey
	note := fmt.Sprintf("Deposit of %.6f", amount)
	entry, err := s.ledger.Credit(
		tx, accountID, amountMicro,
		domain.EntryDeposit,
		nil, nil,
		&idem, &note,
	)
	if err != nil {
		return nil, fmt.Errorf("account: deposit: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("account: deposit commit: %w", err)
	}

	return entry, nil
}

// GetBalance returns the current balance for an account.
func (s *Service) GetBalance(accountID string) (int64, error) {
	return s.ledger.GetBalance(nil, accountID)
}

// GetLedgerHistory returns paginated ledger history.
func (s *Service) GetLedgerHistory(accountID string, limit, offset int) ([]*domain.LedgerEntry, error) {
	return s.ledger.GetHistory(accountID, limit, offset)
}

// VerifyBalance runs a ledger audit for an account.
func (s *Service) VerifyBalance(accountID string) (calculated, cached int64, match bool, err error) {
	return s.ledger.VerifyBalance(accountID)
}
