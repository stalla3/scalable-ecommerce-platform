package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/lib/pq"
)

// RunMigrations executes the schema SQL file
func RunMigrations(db *sql.DB) error {
	schemaPath := filepath.Join("internal", "database", "schema.sql")
	schemaSQL, err := os.ReadFile(schemaPath)
	if err != nil {
		// Try alternative path for running from cmd directory
		schemaPath = filepath.Join("..", "internal", "database", "schema.sql")
		schemaSQL, err = os.ReadFile(schemaPath)
		if err != nil {
			return fmt.Errorf("failed to read schema file: %w", err)
		}
	}

	if _, err := db.Exec(string(schemaSQL)); err != nil {
		return fmt.Errorf("failed to execute migrations: %w", err)
	}

	return nil
}

