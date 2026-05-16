package testutil

import (
	"database/sql"

	"github.com/guarani-markets/core/internal/account"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/market"
)

// Services holds references to initialized services for use in integration tests.
type Services struct {
	DB         *sql.DB
	MarketSvc  *market.Service
	AccountSvc *account.Service
	LedgerSvc  *ledger.Service
}
