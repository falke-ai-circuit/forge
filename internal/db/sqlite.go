// Package db handles SQLite connection and migrations
package db

import (
	"database/sql"
	"embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

// DB holds the database connection
type DB struct {
	Conn *sql.DB
}

// New creates a new database connection
func New(dbPath string) (*DB, error) {
	// TODO: Implement connection with modernc.org/sqlite
	// TODO: Enable WAL mode
	// TODO: Run migrations
	return nil, fmt.Errorf("not implemented")
}

// Close closes the database connection
func (d *DB) Close() error {
	if d.Conn != nil {
		return d.Conn.Close()
	}
	return nil
}

// TODO: Implement migration runner
// TODO: Implement schema loading from schema.sql
