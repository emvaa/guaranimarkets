-- ============================================================
-- Guarani Markets — Initial Schema
-- SQLite WAL mode
-- ============================================================

-- ============================================================
-- MARKETS
-- ============================================================
CREATE TABLE IF NOT EXISTS markets (
    id              TEXT PRIMARY KEY,           -- UUID
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    category        TEXT NOT NULL DEFAULT 'general',

    -- AMM pools (stored as integers in micro-units, 6 decimal places)
    pool_yes        INTEGER NOT NULL DEFAULT 0, -- micro-units
    pool_no         INTEGER NOT NULL DEFAULT 0, -- micro-units
    k_constant      INTEGER NOT NULL DEFAULT 0, -- pool_yes * pool_no at creation

    -- State machine: open | paused | resolving | resolved | cancelled
    status          TEXT NOT NULL DEFAULT 'open'
                        CHECK(status IN ('open','paused','resolving','resolved','cancelled')),

    -- Resolution
    outcome         TEXT CHECK(outcome IN ('yes','no','cancelled')),
    resolved_at     INTEGER,                    -- Unix ms

    -- Fee config (basis points, e.g. 650 = 6.5%)
    fee_bps         INTEGER NOT NULL DEFAULT 650,

    -- Timestamps (Unix ms)
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL,
    closes_at       INTEGER,                    -- optional close time

    -- Soft delete
    deleted_at      INTEGER
);

CREATE INDEX IF NOT EXISTS idx_markets_status    ON markets(status);
CREATE INDEX IF NOT EXISTS idx_markets_closes_at ON markets(closes_at);

-- ============================================================
-- LEDGER  (append-only, never UPDATE/DELETE)
-- ============================================================
CREATE TABLE IF NOT EXISTS ledger_entries (
    id              TEXT PRIMARY KEY,           -- UUID
    account_id      TEXT NOT NULL,              -- user / system account
    market_id       TEXT,                       -- nullable for deposits/withdrawals
    bet_id          TEXT,                       -- nullable

    -- Entry type
    entry_type      TEXT NOT NULL
                        CHECK(entry_type IN (
                            'deposit',
                            'withdrawal',
                            'bet_debit',        -- user places bet
                            'bet_credit',       -- payout to user
                            'fee_debit',        -- fee taken from bet
                            'fee_credit',       -- fee credited to house
                            'refund',           -- market cancelled
                            'reserve',          -- funds reserved
                            'release'           -- reserved funds released
                        )),

    -- Amount in micro-units (always positive; direction from entry_type)
    amount          INTEGER NOT NULL CHECK(amount > 0),

    -- Running balance snapshot for this account (denormalized for speed)
    balance_after   INTEGER NOT NULL,

    -- Idempotency
    idempotency_key TEXT UNIQUE,

    -- Metadata
    note            TEXT,
    created_at      INTEGER NOT NULL,

    FOREIGN KEY(market_id) REFERENCES markets(id)
);

CREATE INDEX IF NOT EXISTS idx_ledger_account    ON ledger_entries(account_id, created_at);
CREATE INDEX IF NOT EXISTS idx_ledger_market     ON ledger_entries(market_id);
CREATE INDEX IF NOT EXISTS idx_ledger_bet        ON ledger_entries(bet_id);
CREATE INDEX IF NOT EXISTS idx_ledger_idem       ON ledger_entries(idempotency_key);

-- ============================================================
-- BETS
-- ============================================================
CREATE TABLE IF NOT EXISTS bets (
    id              TEXT PRIMARY KEY,           -- UUID
    market_id       TEXT NOT NULL,
    account_id      TEXT NOT NULL,

    -- Position
    side            TEXT NOT NULL CHECK(side IN ('yes','no')),

    -- Amounts in micro-units
    amount_in       INTEGER NOT NULL CHECK(amount_in > 0),  -- gross amount user sent
    fee_amount      INTEGER NOT NULL DEFAULT 0,              -- fee deducted
    amount_net      INTEGER NOT NULL CHECK(amount_net > 0), -- amount_in - fee_amount
    shares          INTEGER NOT NULL CHECK(shares > 0),     -- shares received from AMM

    -- Odds at time of bet (stored as basis points, e.g. 6500 = 65.00%)
    odds_yes_bps    INTEGER NOT NULL,
    odds_no_bps     INTEGER NOT NULL,

    -- Pool snapshot at time of bet
    pool_yes_before INTEGER NOT NULL,
    pool_no_before  INTEGER NOT NULL,
    pool_yes_after  INTEGER NOT NULL,
    pool_no_after   INTEGER NOT NULL,

    -- State: pending | confirmed | won | lost | refunded
    status          TEXT NOT NULL DEFAULT 'confirmed'
                        CHECK(status IN ('pending','confirmed','won','lost','refunded')),

    -- Payout
    payout_amount   INTEGER DEFAULT 0,
    paid_at         INTEGER,

    -- Idempotency
    idempotency_key TEXT UNIQUE NOT NULL,

    -- Timestamps
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL,

    FOREIGN KEY(market_id) REFERENCES markets(id)
);

CREATE INDEX IF NOT EXISTS idx_bets_market       ON bets(market_id);
CREATE INDEX IF NOT EXISTS idx_bets_account      ON bets(account_id);
CREATE INDEX IF NOT EXISTS idx_bets_status       ON bets(status);
CREATE INDEX IF NOT EXISTS idx_bets_idem         ON bets(idempotency_key);

-- ============================================================
-- ACCOUNTS  (minimal — no auth, just balance tracking)
-- ============================================================
CREATE TABLE IF NOT EXISTS accounts (
    id              TEXT PRIMARY KEY,           -- UUID or external user ID
    display_name    TEXT NOT NULL DEFAULT '',
    -- Balance is derived from ledger, but we cache it here for fast reads
    -- This is updated atomically within the same transaction as ledger writes
    balance         INTEGER NOT NULL DEFAULT 0 CHECK(balance >= 0),
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_accounts_id ON accounts(id);

-- ============================================================
-- AUDIT LOG  (immutable event log)
-- ============================================================
CREATE TABLE IF NOT EXISTS audit_log (
    id              TEXT PRIMARY KEY,
    event_type      TEXT NOT NULL,
    actor_id        TEXT,
    resource_type   TEXT NOT NULL,
    resource_id     TEXT NOT NULL,
    payload         TEXT NOT NULL DEFAULT '{}',  -- JSON
    ip_address      TEXT,
    created_at      INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_resource    ON audit_log(resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_actor       ON audit_log(actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_created     ON audit_log(created_at);

-- ============================================================
-- IDEMPOTENCY KEYS  (deduplication store)
-- ============================================================
CREATE TABLE IF NOT EXISTS idempotency_keys (
    key             TEXT PRIMARY KEY,
    request_hash    TEXT NOT NULL,
    response_status INTEGER NOT NULL,
    response_body   TEXT NOT NULL,
    created_at      INTEGER NOT NULL,
    expires_at      INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_idem_expires ON idempotency_keys(expires_at);

-- ============================================================
-- MARKET SNAPSHOTS  (for polling / cheap reads)
-- ============================================================
CREATE TABLE IF NOT EXISTS market_snapshots (
    market_id       TEXT PRIMARY KEY,
    odds_yes_bps    INTEGER NOT NULL,
    odds_no_bps     INTEGER NOT NULL,
    pool_yes        INTEGER NOT NULL,
    pool_no         INTEGER NOT NULL,
    total_volume    INTEGER NOT NULL DEFAULT 0,
    bet_count       INTEGER NOT NULL DEFAULT 0,
    last_bet_at     INTEGER,
    updated_at      INTEGER NOT NULL,

    FOREIGN KEY(market_id) REFERENCES markets(id)
);

-- ============================================================
-- SCHEMA VERSION
-- ============================================================
CREATE TABLE IF NOT EXISTS schema_migrations (
    version     INTEGER PRIMARY KEY,
    applied_at  INTEGER NOT NULL
);

INSERT OR IGNORE INTO schema_migrations(version, applied_at)
VALUES (1, strftime('%s','now') * 1000);
