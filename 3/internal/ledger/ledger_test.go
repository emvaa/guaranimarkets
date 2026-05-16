package ledger_test

import (
	"testing"

	"github.com/guarani-markets/core/internal/domain"
	"github.com/guarani-markets/core/internal/ledger"
	"github.com/guarani-markets/core/internal/testutil"
)

func TestLedgerCredit(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := ledger.NewService(db)

	t.Run("credit creates account and entry", func(t *testing.T) {
		tx, _ := db.Begin()
		defer tx.Rollback()

		idem := "deposit-1"
		note := "test deposit"
		entry, err := svc.Credit(tx, "user1", 1_000_000, domain.EntryDeposit, nil, nil, &idem, &note)
		if err != nil {
			t.Fatalf("credit: %v", err)
		}
		if entry.Amount != 1_000_000 {
			t.Errorf("expected amount 1000000, got %d", entry.Amount)
		}
		if entry.BalanceAfter != 1_000_000 {
			t.Errorf("expected balance 1000000, got %d", entry.BalanceAfter)
		}
		tx.Commit()

		balance, err := svc.GetBalance(nil, "user1")
		if err != nil {
			t.Fatalf("get balance: %v", err)
		}
		if balance != 1_000_000 {
			t.Errorf("expected balance 1000000, got %d", balance)
		}
	})

	t.Run("multiple credits accumulate", func(t *testing.T) {
		tx, _ := db.Begin()
		defer tx.Rollback()

		idem1, idem2 := "dep-2", "dep-3"
		note := "test"
		svc.Credit(tx, "user2", 500_000, domain.EntryDeposit, nil, nil, &idem1, &note)
		svc.Credit(tx, "user2", 300_000, domain.EntryDeposit, nil, nil, &idem2, &note)
		tx.Commit()

		balance, _ := svc.GetBalance(nil, "user2")
		if balance != 800_000 {
			t.Errorf("expected 800000, got %d", balance)
		}
	})
}

func TestLedgerDebit(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := ledger.NewService(db)

	// Fund account
	tx, _ := db.Begin()
	idem := "fund"
	note := "fund"
	svc.Credit(tx, "user3", 10_000_000, domain.EntryDeposit, nil, nil, &idem, &note)
	tx.Commit()

	t.Run("debit reduces balance", func(t *testing.T) {
		tx, _ := db.Begin()
		defer tx.Rollback()

		idem := "debit-1"
		note := "test debit"
		entry, err := svc.Debit(tx, "user3", 3_000_000, domain.EntryBetDebit, nil, nil, &idem, &note)
		if err != nil {
			t.Fatalf("debit: %v", err)
		}
		if entry.BalanceAfter != 7_000_000 {
			t.Errorf("expected balance 7000000, got %d", entry.BalanceAfter)
		}
		tx.Commit()
	})

	t.Run("debit fails on insufficient funds", func(t *testing.T) {
		tx, _ := db.Begin()
		defer tx.Rollback()

		idem := "overdraft"
		note := "test"
		_, err := svc.Debit(tx, "user3", 999_999_999, domain.EntryBetDebit, nil, nil, &idem, &note)
		if err == nil {
			t.Error("expected insufficient funds error")
		}
	})
}

func TestLedgerIdempotency(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := ledger.NewService(db)

	t.Run("duplicate idempotency key returns existing entry", func(t *testing.T) {
		tx, _ := db.Begin()
		idem := "idem-key-1"
		note := "test"
		entry1, err := svc.Credit(tx, "user4", 1_000_000, domain.EntryDeposit, nil, nil, &idem, &note)
		if err != nil {
			t.Fatalf("first credit: %v", err)
		}
		tx.Commit()

		tx2, _ := db.Begin()
		entry2, err := svc.Credit(tx2, "user4", 1_000_000, domain.EntryDeposit, nil, nil, &idem, &note)
		tx2.Rollback()

		if err != ledger.ErrDuplicateEntry {
			t.Errorf("expected ErrDuplicateEntry, got %v", err)
		}
		if entry2 == nil || entry2.ID != entry1.ID {
			t.Error("expected same entry returned for duplicate key")
		}

		// Balance should only be credited once
		balance, _ := svc.GetBalance(nil, "user4")
		if balance != 1_000_000 {
			t.Errorf("expected balance 1000000 (not doubled), got %d", balance)
		}
	})
}

func TestLedgerVerifyBalance(t *testing.T) {
	db := testutil.NewTestDB(t)
	svc := ledger.NewService(db)

	tx, _ := db.Begin()
	idem1, idem2, idem3 := "v1", "v2", "v3"
	note := "test"
	svc.Credit(tx, "user5", 10_000_000, domain.EntryDeposit, nil, nil, &idem1, &note)
	svc.Debit(tx, "user5", 3_000_000, domain.EntryBetDebit, nil, nil, &idem2, &note)
	svc.Credit(tx, "user5", 1_500_000, domain.EntryBetCredit, nil, nil, &idem3, &note)
	tx.Commit()

	calculated, cached, match, err := svc.VerifyBalance("user5")
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !match {
		t.Errorf("balance mismatch: calculated=%d cached=%d", calculated, cached)
	}
	expected := int64(10_000_000 - 3_000_000 + 1_500_000)
	if calculated != expected {
		t.Errorf("expected %d, got %d", expected, calculated)
	}
}
