package db

import (
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pressly/goose/v3"
)

func RunMigrations(db *sqlx.DB) {
	// Get the migrations path relative to the project root
	migrationsDir := "db/migrations"

	dbGoose, err := goose.OpenDBWithDriver("sqlite3", getDSN(db))
	if err != nil {
		log.Fatalf("❌ Failed to open DB for goose: %v", err)
	}
	defer dbGoose.Close()

	if err := goose.Up(dbGoose, migrationsDir); err != nil {
		log.Fatalf("❌ Goose migrations failed: %v", err)
	}
	log.Printf("✅ Goose migrations applied successfully")
}

// getDSN extracts the DSN from sqlx.DB for reconnecting via goose
func getDSN(db *sqlx.DB) string {
	// Attempt to get the DSN from an environment variable or config
	// (can be extended to match your storage approach)
	dsn := os.Getenv("DB_PATH")
	if dsn == "" {
		dsn = "data/subtitles.db"
	}
	return dsn
}
