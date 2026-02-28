// Command supabase_inspect connects to a Supabase PostgreSQL database and prints schema and storage information.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	defaultTimeoutSeconds = 10
	defaultObjectsLimit   = 50
)

func main() {
	dsn := strings.TrimSpace(os.Getenv("SUPABASE_DB_URL"))
	if dsn == "" {
		log.Fatal("SUPABASE_DB_URL is required")
	}

	dsn = ensureSSLMode(dsn)
	host := extractHost(dsn)

	timeout := defaultTimeoutSeconds

	if v := strings.TrimSpace(os.Getenv("SUPABASE_DB_TIMEOUT_SECONDS")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			timeout = parsed
		}
	}

	objectsLimit := defaultObjectsLimit

	if v := strings.TrimSpace(os.Getenv("SUPABASE_OBJECTS_LIMIT")); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			objectsLimit = parsed
		}
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("failed to open Supabase DB: %v", err)
	}

	defer func() { _ = db.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Printf("failed to connect to Supabase DB: %v", err)
		return
	}

	printHeader("SUPABASE DATABASE INSPECTOR")
	fmt.Printf("Connected to: %s\n", host)
	fmt.Printf("Timeout: %ds\n", timeout)
	fmt.Println()

	// Database version
	if err := printDatabaseInfo(ctx, db); err != nil {
		log.Printf("Warning: failed to get database info: %v", err)
	}

	// List all schemas
	if err := listSchemas(ctx, db); err != nil {
		log.Printf("Warning: failed to list schemas: %v", err)
	}

	// List tables by schema
	if err := listTablesBySchema(ctx, db); err != nil {
		log.Printf("failed to list tables: %v", err)
		return
	}

	// Storage statistics
	if err := printStorageStats(ctx, db); err != nil {
		log.Printf("Warning: failed to get storage stats: %v", err)
	}

	// Recent storage objects
	if err := printRecentStorageObjects(ctx, db, objectsLimit); err != nil {
		log.Printf("Warning: failed to read storage.objects: %v", err)
	}

	// Auth statistics
	if err := printAuthStats(ctx, db); err != nil {
		log.Printf("Warning: failed to get auth stats: %v", err)
	}

	printFooter()
}

func printHeader(title string) {
	line := strings.Repeat("=", 80)

	fmt.Println(line)

	padding := (80 - len(title)) / 2
	fmt.Printf("%s%s\n", strings.Repeat(" ", padding), title)
	fmt.Println(line)
	fmt.Println()
}

func printSectionHeader(title string) {
	fmt.Println()
	fmt.Printf("--- %s ---\n", title)
	fmt.Println()
}

func printFooter() {
	fmt.Println()
	fmt.Println(strings.Repeat("=", 80))
}

func ensureSSLMode(dsn string) string {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return dsn
	}

	query := parsed.Query()
	if query.Get("sslmode") == "" {
		query.Set("sslmode", "require")
		parsed.RawQuery = query.Encode()
	}

	return parsed.String()
}

func extractHost(dsn string) string {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return "unknown"
	}

	if parsed.Hostname() == "" {
		return "unknown"
	}

	return parsed.Hostname()
}

func printDatabaseInfo(ctx context.Context, db *sql.DB) error {
	var version string

	err := db.QueryRowContext(ctx, "SELECT version()").Scan(&version)
	if err != nil {
		return err
	}

	// Extract PostgreSQL version
	parts := strings.SplitN(version, " on ", 2)

	printSectionHeader("DATABASE INFO")
	fmt.Printf("  Version: %s\n", parts[0])

	// Get database size
	var dbSize string

	err = db.QueryRowContext(ctx, "SELECT pg_size_pretty(pg_database_size(current_database()))").Scan(&dbSize)
	if err == nil {
		fmt.Printf("  Size: %s\n", dbSize)
	}

	return nil
}

func listSchemas(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `
		SELECT schema_name,
		       COUNT(*) as table_count
		FROM information_schema.tables
		WHERE table_type = 'BASE TABLE'
			AND schema_name NOT IN ('pg_catalog', 'information_schema')
		GROUP BY schema_name
		ORDER BY schema_name
	`)
	if err != nil {
		return err
	}

	defer func() { _ = rows.Close() }()

	printSectionHeader("SCHEMAS")

	for rows.Next() {
		var schema string

		var count int

		if err := rows.Scan(&schema, &count); err != nil {
			return err
		}

		fmt.Printf("  * %-20s (%d tables)\n", schema, count)
	}

	return rows.Err()
}

func listTablesBySchema(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `
		SELECT table_schema, table_name,
		       pg_size_pretty(pg_total_relation_size(quote_ident(table_schema) || '.' || quote_ident(table_name))) as size
		FROM information_schema.tables
		WHERE table_type = 'BASE TABLE'
			AND table_schema NOT IN ('pg_catalog', 'information_schema')
		ORDER BY table_schema, table_name
	`)
	if err != nil {
		return err
	}

	defer func() { _ = rows.Close() }()

	printSectionHeader("TABLES")

	currentSchema := ""

	for rows.Next() {
		var schema, name, size string

		if err := rows.Scan(&schema, &name, &size); err != nil {
			return err
		}

		if schema != currentSchema {
			if currentSchema != "" {
				fmt.Println()
			}

			fmt.Printf("  [%s]\n", schema)
			currentSchema = schema
		}

		fmt.Printf("    * %-30s %s\n", name, size)
	}

	return rows.Err()
}

func printStorageStats(ctx context.Context, db *sql.DB) error {
	printSectionHeader("STORAGE STATISTICS")

	// Total buckets
	var bucketCount int

	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM storage.buckets").Scan(&bucketCount)
	if err != nil {
		return err
	}

	fmt.Printf("  Total buckets: %d\n", bucketCount)

	// Buckets with object counts
	rows, err := db.QueryContext(ctx, `
		SELECT b.name,
		       COUNT(o.id) as object_count,
		       COALESCE(SUM((o.metadata->>'size')::bigint), 0) as total_size
		FROM storage.buckets b
		LEFT JOIN storage.objects o ON b.id = o.bucket_id
		GROUP BY b.name
		ORDER BY object_count DESC
	`)
	if err != nil {
		return err
	}

	defer func() { _ = rows.Close() }()

	fmt.Println("\n  Buckets:")

	for rows.Next() {
		var name string

		var count int

		var size int64

		if err := rows.Scan(&name, &count, &size); err != nil {
			return err
		}

		sizeStr := formatBytes(size)
		fmt.Printf("    * %-20s %6d objects  %s\n", name, count, sizeStr)
	}

	return rows.Err()
}

func printRecentStorageObjects(ctx context.Context, db *sql.DB, limit int) error {
	printSectionHeader(fmt.Sprintf("RECENT STORAGE OBJECTS (last %d)", limit))

	rows, err := db.QueryContext(ctx, `
		SELECT name,
		       bucket_id,
		       created_at,
		       (metadata->>'size')::bigint as size,
		       metadata->>'mimetype' as mimetype
		FROM storage.objects
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return err
	}

	defer func() { _ = rows.Close() }()

	fmt.Printf("  %-50s %-12s %-10s %s\n", "NAME", "BUCKET", "SIZE", "CREATED")
	fmt.Printf("  %s\n", strings.Repeat("-", 100))

	for rows.Next() {
		var name, bucketID, mimetype sql.NullString

		var size sql.NullInt64

		var createdAt time.Time

		if err := rows.Scan(&name, &bucketID, &createdAt, &size, &mimetype); err != nil {
			return err
		}

		nameStr := truncate(name.String, 48)
		bucketStr := truncate(bucketID.String, 10)
		sizeStr := "-"

		if size.Valid {
			sizeStr = formatBytes(size.Int64)
		}

		fmt.Printf("  %-50s %-12s %-10s %s\n",
			nameStr,
			bucketStr,
			sizeStr,
			createdAt.Format("2006-01-02 15:04"))
	}

	return rows.Err()
}

func printAuthStats(ctx context.Context, db *sql.DB) error {
	printSectionHeader("AUTH STATISTICS")

	// Total users
	var totalUsers int

	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM auth.users").Scan(&totalUsers)
	if err != nil {
		return err
	}

	fmt.Printf("  Total users: %d\n", totalUsers)

	// Confirmed users
	var confirmedUsers int

	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM auth.users WHERE confirmed_at IS NOT NULL").Scan(&confirmedUsers)
	if err == nil {
		fmt.Printf("  Confirmed users: %d\n", confirmedUsers)
	}

	// Active sessions
	var activeSessions int

	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM auth.sessions WHERE NOT EXISTS (SELECT 1 FROM auth.sessions s WHERE s.not_after < NOW())").Scan(&activeSessions)
	if err == nil {
		fmt.Printf("  Active sessions: %d\n", activeSessions)
	}

	return nil
}

func formatBytes(bytes int64) string {
	const unit = 1024

	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0

	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	return s[:maxLen-3] + "..."
}
