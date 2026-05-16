package market

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/guarani-markets/core/internal/amm"
	"github.com/guarani-markets/core/internal/audit"
	"github.com/guarani-markets/core/internal/domain"
)

// Service handles market business logic.
type Service struct {
	db    *sql.DB
	repo  *Repository
	audit *audit.Service
}

func NewService(db *sql.DB, auditSvc *audit.Service) *Service {
	return &Service{
		db:    db,
		repo:  NewRepository(db),
		audit: auditSvc,
	}
}

// CreateMarketRequest is the input for creating a new market.
type CreateMarketRequest struct {
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Category         string     `json:"category"`
	InitialLiquidity float64    `json:"initial_liquidity"` // in base units
	FeeBPS           int        `json:"fee_bps"`           // 0 = use default (650)
	ClosesAt         *time.Time `json:"closes_at"`
	ActorID          string     `json:"-"`
}

// Create creates a new prediction market with initial AMM liquidity.
func (s *Service) Create(req CreateMarketRequest) (*domain.Market, error) {
	if req.Title == "" {
		return nil, fmt.Errorf("market: title is required")
	}
	if req.InitialLiquidity <= 0 {
		return nil, fmt.Errorf("market: initial_liquidity must be positive")
	}

	feeBPS := req.FeeBPS
	if feeBPS == 0 {
		feeBPS = 650 // default 6.5%
	}
	if feeBPS < 0 || feeBPS > 5000 {
		return nil, fmt.Errorf("market: fee_bps must be between 0 and 5000")
	}

	liquidityMicro := domain.ToMicro(req.InitialLiquidity)
	poolYes, poolNo, err := amm.InitialLiquidity(liquidityMicro)
	if err != nil {
		return nil, fmt.Errorf("market: init liquidity: %w", err)
	}

	m := &domain.Market{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		PoolYes:     poolYes,
		PoolNo:      poolNo,
		KConstant:   poolYes * poolNo,
		Status:      domain.MarketStatusOpen,
		FeeBPS:      feeBPS,
		ClosesAt:    req.ClosesAt,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("market: begin tx: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	if err := s.repo.Create(tx, m); err != nil {
		return nil, fmt.Errorf("market: create: %w", err)
	}

	// Create initial snapshot
	yesBPS, noBPS := amm.Odds(poolYes, poolNo)
	snapshot := &domain.MarketSnapshot{
		MarketID:   m.ID,
		OddsYesBPS: yesBPS,
		OddsNoBPS:  noBPS,
		PoolYes:    poolYes,
		PoolNo:     poolNo,
		UpdatedAt:  time.Now().UTC(),
	}
	if err := s.repo.UpsertSnapshot(tx, snapshot); err != nil {
		return nil, fmt.Errorf("market: create snapshot: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("market: commit: %w", err)
	}

	s.audit.Log(domain.AuditEvent{
		EventType:    "market.created",
		ActorID:      req.ActorID,
		ResourceType: "market",
		ResourceID:   m.ID,
		Payload:      map[string]any{"title": m.Title, "fee_bps": m.FeeBPS},
	})

	return m, nil
}

// GetByID returns a market by ID.
func (s *Service) GetByID(id string) (*domain.Market, error) {
	return s.repo.GetByID(id)
}

// List returns markets with optional status filter.
func (s *Service) List(status string, limit, offset int) ([]*domain.Market, error) {
	return s.repo.List(status, limit, offset)
}

// GetSnapshot returns the latest market snapshot for polling.
func (s *Service) GetSnapshot(marketID string) (*domain.MarketSnapshot, error) {
	return s.repo.GetSnapshot(marketID)
}

// Pause pauses an open market.
func (s *Service) Pause(marketID, actorID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	m, err := s.repo.GetByIDTx(tx, marketID)
	if err != nil {
		return err
	}
	if m.Status != domain.MarketStatusOpen {
		return fmt.Errorf("market: can only pause open markets, current status: %s", m.Status)
	}

	if err := s.repo.UpdateStatus(tx, marketID, domain.MarketStatusPaused); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	s.audit.Log(domain.AuditEvent{
		EventType:    "market.paused",
		ActorID:      actorID,
		ResourceType: "market",
		ResourceID:   marketID,
	})

	return nil
}

// Resume resumes a paused market.
func (s *Service) Resume(marketID, actorID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	m, err := s.repo.GetByIDTx(tx, marketID)
	if err != nil {
		return err
	}
	if m.Status != domain.MarketStatusPaused {
		return fmt.Errorf("market: can only resume paused markets, current status: %s", m.Status)
	}

	if err := s.repo.UpdateStatus(tx, marketID, domain.MarketStatusOpen); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	s.audit.Log(domain.AuditEvent{
		EventType:    "market.resumed",
		ActorID:      actorID,
		ResourceType: "market",
		ResourceID:   marketID,
	})

	return nil
}
