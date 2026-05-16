// Package domain contains core types shared across the system.
package domain

import "time"

// ─── Micro-unit helpers ───────────────────────────────────────────────────────
// All monetary values are stored as integers in micro-units (1 unit = 1_000_000 micro).
// This avoids floating-point rounding errors entirely.

const MicroUnit = 1_000_000 // 1.000000

// ToMicro converts a float64 amount to micro-units.
func ToMicro(amount float64) int64 {
	return int64(amount * float64(MicroUnit))
}

// FromMicro converts micro-units to float64.
func FromMicro(micro int64) float64 {
	return float64(micro) / float64(MicroUnit)
}

// ─── Market ──────────────────────────────────────────────────────────────────

type MarketStatus string

const (
	MarketStatusOpen      MarketStatus = "open"
	MarketStatusPaused    MarketStatus = "paused"
	MarketStatusResolving MarketStatus = "resolving"
	MarketStatusResolved  MarketStatus = "resolved"
	MarketStatusCancelled MarketStatus = "cancelled"
)

type MarketOutcome string

const (
	OutcomeYes       MarketOutcome = "yes"
	OutcomeNo        MarketOutcome = "no"
	OutcomeCancelled MarketOutcome = "cancelled"
)

type Market struct {
	ID          string       `json:"id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Category    string       `json:"category"`

	// AMM pools in micro-units
	PoolYes   int64 `json:"pool_yes"`
	PoolNo    int64 `json:"pool_no"`
	KConstant int64 `json:"k_constant"`

	Status    MarketStatus  `json:"status"`
	Outcome   *MarketOutcome `json:"outcome,omitempty"`
	ResolvedAt *time.Time   `json:"resolved_at,omitempty"`

	FeeBPS int `json:"fee_bps"` // e.g. 650 = 6.5%

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	ClosesAt  *time.Time `json:"closes_at,omitempty"`
}

// OddsYesBPS returns the implied probability of YES in basis points.
// In x*y=k AMM: P(yes) = pool_no / (pool_yes + pool_no)
func (m *Market) OddsYesBPS() int {
	total := m.PoolYes + m.PoolNo
	if total == 0 {
		return 5000 // 50%
	}
	return int(m.PoolNo * 10000 / total)
}

// OddsNoBPS returns the implied probability of NO in basis points.
func (m *Market) OddsNoBPS() int {
	return 10000 - m.OddsYesBPS()
}

// ─── Bet ─────────────────────────────────────────────────────────────────────

type BetSide string

const (
	SideYes BetSide = "yes"
	SideNo  BetSide = "no"
)

type BetStatus string

const (
	BetStatusPending   BetStatus = "pending"
	BetStatusConfirmed BetStatus = "confirmed"
	BetStatusWon       BetStatus = "won"
	BetStatusLost      BetStatus = "lost"
	BetStatusRefunded  BetStatus = "refunded"
)

type Bet struct {
	ID        string    `json:"id"`
	MarketID  string    `json:"market_id"`
	AccountID string    `json:"account_id"`

	Side      BetSide `json:"side"`

	AmountIn  int64 `json:"amount_in"`   // gross
	FeeAmount int64 `json:"fee_amount"`
	AmountNet int64 `json:"amount_net"`  // after fee
	Shares    int64 `json:"shares"`      // AMM shares received

	OddsYesBPS int `json:"odds_yes_bps"`
	OddsNoBPS  int `json:"odds_no_bps"`

	PoolYesBefore int64 `json:"pool_yes_before"`
	PoolNoBefore  int64 `json:"pool_no_before"`
	PoolYesAfter  int64 `json:"pool_yes_after"`
	PoolNoAfter   int64 `json:"pool_no_after"`

	Status       BetStatus `json:"status"`
	PayoutAmount int64     `json:"payout_amount"`
	PaidAt       *time.Time `json:"paid_at,omitempty"`

	IdempotencyKey string `json:"idempotency_key"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ─── Ledger ──────────────────────────────────────────────────────────────────

type EntryType string

const (
	EntryDeposit    EntryType = "deposit"
	EntryWithdrawal EntryType = "withdrawal"
	EntryBetDebit   EntryType = "bet_debit"
	EntryBetCredit  EntryType = "bet_credit"
	EntryFeeDebit   EntryType = "fee_debit"
	EntryFeeCredit  EntryType = "fee_credit"
	EntryRefund     EntryType = "refund"
	EntryReserve    EntryType = "reserve"
	EntryRelease    EntryType = "release"
)

type LedgerEntry struct {
	ID             string    `json:"id"`
	AccountID      string    `json:"account_id"`
	MarketID       *string   `json:"market_id,omitempty"`
	BetID          *string   `json:"bet_id,omitempty"`
	EntryType      EntryType `json:"entry_type"`
	Amount         int64     `json:"amount"`
	BalanceAfter   int64     `json:"balance_after"`
	IdempotencyKey *string   `json:"idempotency_key,omitempty"`
	Note           *string   `json:"note,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// ─── Account ─────────────────────────────────────────────────────────────────

type Account struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"display_name"`
	Balance     int64     `json:"balance"` // cached, derived from ledger
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ─── Market Snapshot (for polling) ───────────────────────────────────────────

type MarketSnapshot struct {
	MarketID    string     `json:"market_id"`
	OddsYesBPS  int        `json:"odds_yes_bps"`
	OddsNoBPS   int        `json:"odds_no_bps"`
	PoolYes     int64      `json:"pool_yes"`
	PoolNo      int64      `json:"pool_no"`
	TotalVolume int64      `json:"total_volume"`
	BetCount    int        `json:"bet_count"`
	LastBetAt   *time.Time `json:"last_bet_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ─── AMM Quote ───────────────────────────────────────────────────────────────

type AMMQuote struct {
	Side          BetSide `json:"side"`
	AmountIn      int64   `json:"amount_in"`
	AmountNet     int64   `json:"amount_net"`  // after fee
	FeeAmount     int64   `json:"fee_amount"`
	Shares        int64   `json:"shares"`
	OddsYesBPS    int     `json:"odds_yes_bps"`
	OddsNoBPS     int     `json:"odds_no_bps"`
	PriceImpactBPS int    `json:"price_impact_bps"`
	PoolYesAfter  int64   `json:"pool_yes_after"`
	PoolNoAfter   int64   `json:"pool_no_after"`
}

// ─── Payout Result ───────────────────────────────────────────────────────────

type PayoutResult struct {
	BetID        string  `json:"bet_id"`
	AccountID    string  `json:"account_id"`
	PayoutAmount int64   `json:"payout_amount"`
	Status       BetStatus `json:"status"`
}

// ─── Resolution Request ──────────────────────────────────────────────────────

type ResolutionRequest struct {
	MarketID string        `json:"market_id"`
	Outcome  MarketOutcome `json:"outcome"`
	ActorID  string        `json:"actor_id"`
}
