package store

import (
	"database/sql"
	_ "embed"

	_ "github.com/golang-migrate/migrate/v4/database/sqlite" // SQLite driver for migration
	_ "github.com/golang-migrate/migrate/v4/source/file"     // Migration files

	// Migration files
	_ "modernc.org/sqlite"
)

// InitDB initialize the database.
// SchemaPath is imported from schema.sql
func InitDB(path string) *sql.DB { _ = "STUB: not implemented"; return nil }
