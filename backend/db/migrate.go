package db

import (
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pressly/goose/v3"
)

func RunMigrations(db *sqlx.DB) {
	// Получаем путь к миграциям относительно корня проекта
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

// getDSN извлекает DSN из sqlx.DB для повторного подключения через goose
func getDSN(db *sqlx.DB) string {
	// Попытка получить DSN из переменной окружения или конфига
	// (можно доработать под ваш способ хранения)
	dsn := os.Getenv("DB_PATH")
	if dsn == "" {
		dsn = "data/subtitles.db"
	}
	return dsn
}
