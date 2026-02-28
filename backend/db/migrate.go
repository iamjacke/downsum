package db

import (
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3" // registers the sqlite3 driver for goose
	"github.com/pressly/goose/v3"
)

// RunMigrations applies all pending database migrations using goose.
func RunMigrations(_ *sqlx.DB) {
	// Get the migrations path relative to the project root
	migrationsDir := "db/migrations"

	dbGoose, err := goose.OpenDBWithDriver("sqlite3", getDSN())
	if err != nil {
		log.Fatalf("Failed to open DB for goose: %v", err)
	}

	if err := goose.Up(dbGoose, migrationsDir); err != nil {
		if closeErr := dbGoose.Close(); closeErr != nil {
			log.Printf("Failed to close goose DB: %v", closeErr)
		}

		log.Fatalf("Goose migrations failed: %v", err)
	}

	if err := dbGoose.Close(); err != nil {
		log.Printf("Failed to close goose DB: %v", err)
	}

	log.Printf("Goose migrations applied successfully")
}

// getDSN returns the database DSN from an environment variable or a default path.
func getDSN() string {
	// Attempt to get the DSN from an environment variable or config
	// (can be extended to match your storage approach)
	dsn := os.Getenv("DB_PATH")
	if dsn == "" {
		dsn = "data/subtitles.db"
	}

	return dsn
}
