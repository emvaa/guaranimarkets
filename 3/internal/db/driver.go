// driver.go registers the SQLite driver.
// Default: modernc.org/sqlite (pure Go, no CGO required).
// To use go-sqlite3 (CGO, better performance on Linux):
//   CGO_ENABLED=1 go build -tags sqlite3_cgo ./...
package db

import _ "modernc.org/sqlite"

// driverName is the registered sql.DB driver name.
const driverName = "sqlite"
