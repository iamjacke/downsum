package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	// Test multiple connection strings
	tests := []struct {
		name string
		dsn  string
	}{
		{
			name: "Direct connection (port 5432)",
			dsn:  "postgresql://postgres:r6IoCnm1HdogQqGu@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres?sslmode=require",
		},
		{
			name: "Transaction mode (port 6543)",
			dsn:  "postgresql://postgres:r6IoCnm1HdogQqGu@db.ihvzayhlnvwfauvbgino.supabase.co:6543/postgres?sslmode=require",
		},
		{
			name: "Direct with IPv6 in hostaddr",
			dsn:  "postgresql://postgres:r6IoCnm1HdogQqGu@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres?sslmode=require&hostaddr=2a05:d018:135e:164b:525:a607:a6ad:6c9d",
		},
		{
			name: "With database name 'postgres'",
			dsn:  "postgresql://postgres:r6IoCnm1HdogQqGu@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres?sslmode=prefer",
		},
		{
			name: "SSL disabled",
			dsn:  "postgresql://postgres:r6IoCnm1HdogQqGu@db.ihvzayhlnvwfauvbgino.supabase.co:5432/postgres?sslmode=disable",
		},
	}

	for i, test := range tests {
		fmt.Printf("\n=== Test %d: %s ===\n", i+1, test.name)
		fmt.Printf("DSN: %s\n", maskPassword(test.dsn))

		testConnection(test.dsn)

		time.Sleep(1 * time.Second)
	}
}

func testConnection(dsn string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Printf("❌ Failed to open: %v", err)
		return
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Printf("❌ Ping failed: %v", err)
		return
	}

	var version string
	err = db.QueryRowContext(ctx, "SELECT version()").Scan(&version)
	if err != nil {
		log.Printf("❌ Query failed: %v", err)
		return
	}

	fmt.Printf("✅ SUCCESS! Version: %s\n", version[:80])
}

func maskPassword(dsn string) string {
	// Simple masking for display
	return dsn[:50] + "****" + dsn[len(dsn)-30:]
}
