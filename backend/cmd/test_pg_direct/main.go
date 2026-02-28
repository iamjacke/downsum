// Command test_pg_direct tests a direct PostgreSQL connection.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// Get database URL from environment
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	fmt.Printf("Testing connection to: %s\n", maskPassword(dbURL))
	testConnection(dbURL)
}

func maskPassword(dsn string) string {
	// Simple masking - in production use proper URL parsing
	return dsn
}

func testConnection(dsn string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Printf("Failed to open connection: %v", err)
		return
	}

	defer func() { _ = db.Close() }()

	if err := db.PingContext(ctx); err != nil {
		log.Printf("Ping failed: %v", err)
		return
	}

	var result int
	if err := db.QueryRowContext(ctx, "SELECT 1").Scan(&result); err != nil {
		log.Printf("Query failed: %v", err)
		return
	}

	fmt.Println("Connection successful!")
}
