package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	instance *sql.DB
	once     sync.Once
)

// Open returns the singleton DB connection with WAL mode and optimal pragmas.
func Open() (*sql.DB, error) {
	var err error
	once.Do(func() {
		dsn := buildDSN()
		instance, err = sql.Open(driverName, dsn)
		if err != nil {
			return
		}

		// SQLite WAL: single writer, many readers.
		// MaxOpenConns=1 serializes all writes through one connection.
		instance.SetMaxOpenConns(1)
		instance.SetMaxIdleConns(1)
		instance.SetConnMaxLifetime(0)
		instance.SetConnMaxIdleTime(30 * time.Minute)

		if err = applyPragmas(instance); err != nil {
			return
		}
	})
	return instance, err
}

func buildDSN() string {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "./data/guarani.db"
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("db: cannot create data dir: %v", err)
	}

	// modernc/sqlite uses file URI with _pragma query params
	return fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=foreign_keys(on)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=cache_size(-32000)&_pragma=temp_store(MEMORY)", path)
}

func applyPragmas(db *sql.DB) error {
	// Additional pragmas not settable via URI
	pragmas := []string{
		"PRAGMA mmap_size=268435456;",    // 256 MB mmap
		"PRAGMA wal_autocheckpoint=1000;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return fmt.Errorf("pragma %q: %w", p, err)
		}
	}
	return nil
}

// Ping verifies the connection is alive.
func Ping(db *sql.DB) error {
	return db.Ping()
}
