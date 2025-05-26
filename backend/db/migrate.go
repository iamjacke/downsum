package db

import (
	"embed"
	"log"
	"strings"

	"github.com/jmoiron/sqlx"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func RunMigrations(db *sqlx.DB) {
	files, err := migrationFiles.ReadDir("migrations")
	if err != nil {
		log.Fatalf("❌ Failed to read migrations: %v", err)
	}

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		content, err := migrationFiles.ReadFile("migrations/" + file.Name())
		if err != nil {
			log.Fatalf("❌ Failed to read migration %s: %v", file.Name(), err)
		}

		log.Printf("🧱 Running migration: %s", file.Name())
		_, err = db.Exec(string(content))
		if err != nil {
			log.Fatalf("❌ Migration %s failed: %v", file.Name(), err)
		}
	}
}
