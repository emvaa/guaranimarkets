// Package testutil provides shared test helpers.
// Uses modernc.org/sqlite (pure Go, no CGO) so tests run on any platform.
package testutil

import (
	"database/sql"
	"embed"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

// NewTestDB creates an in-memory SQLite database with the full schema applied.
// Uses the pure-Go modernc driver — no CGO required.
func NewTestDB(t *testing.T) *sql.DB {
	t.Helper()

	// modernc/sqlite in-memory DSN
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("testutil: open db: %v", err)
	}

	// Single connection for in-memory DB (shared cache requires same conn)
	db.SetMaxOpenConns(1)

	// Apply pragmas
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			t.Fatalf("testutil: pragma %s: %v", p, err)
		}
	}

	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		t.Fatalf("testutil: read schema: %v", err)
	}

	// modernc/sqlite requires executing statements one at a time
	if err := execMulti(db, string(schema)); err != nil {
		t.Fatalf("testutil: apply schema: %v", err)
	}

	t.Cleanup(func() { db.Close() })
	return db
}

// execMulti splits a SQL string on semicolons and executes each statement.
func execMulti(db *sql.DB, sql string) error {
	stmts := splitStatements(sql)
	for _, stmt := range stmts {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// splitStatements splits SQL on semicolons, ignoring those inside strings/comments.
func splitStatements(input string) []string {
	var stmts []string
	var current strings.Builder
	inSingleQuote := false
	inLineComment := false
	inBlockComment := false

	runes := []rune(input)
	for i := 0; i < len(runes); i++ {
		ch := runes[i]

		// Line comment
		if !inSingleQuote && !inBlockComment && i+1 < len(runes) && ch == '-' && runes[i+1] == '-' {
			inLineComment = true
		}
		if inLineComment {
			if ch == '\n' {
				inLineComment = false
			}
			current.WriteRune(ch)
			continue
		}

		// Block comment
		if !inSingleQuote && !inBlockComment && i+1 < len(runes) && ch == '/' && runes[i+1] == '*' {
			inBlockComment = true
		}
		if inBlockComment {
			if i+1 < len(runes) && ch == '*' && runes[i+1] == '/' {
				inBlockComment = false
				current.WriteRune(ch)
				current.WriteRune(runes[i+1])
				i++
			} else {
				current.WriteRune(ch)
			}
			continue
		}

		// Single-quoted string
		if ch == '\'' {
			inSingleQuote = !inSingleQuote
		}

		if ch == ';' && !inSingleQuote {
			stmts = append(stmts, current.String())
			current.Reset()
		} else {
			current.WriteRune(ch)
		}
	}

	if s := strings.TrimSpace(current.String()); s != "" {
		stmts = append(stmts, s)
	}
	return stmts
}
