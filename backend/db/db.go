package db

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

var DB *sqlx.DB

func InitDB(path string) {
	var err error
	log.Printf("InitDB: %s", path)

	DB, err = sqlx.Connect("sqlite", path)
	if err != nil {
		log.Fatalf("❌ Failed to connect to SQLite: %v", err)
	}
	if _, err := DB.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		log.Fatalf("❌ Failed to enable WAL mode: %v", err)
	}

	// RunMigrations(DB)
}
