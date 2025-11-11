package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	// Database connection string
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://saas_admin:SaasAdmin@2025@103.185.249.234:5432/wallet?sslmode=disable"
	}

	log.Println("Connecting to database...")
	log.Printf("Connection string: postgres://saas_admin:***@103.185.249.234:5432/wallet")

	// Connect to database
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatalf("Failed to open database connection: %v", err)
	}
	defer db.Close()

	// Test connection
	log.Println("Testing database connection...")
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("✅ Database connection successful!")

	// Check existing tables
	log.Println("\nChecking existing tables...")
	rows, err := db.Query(`
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = 'public'
		ORDER BY table_name
	`)
	if err != nil {
		log.Fatalf("Failed to query tables: %v", err)
	}
	defer rows.Close()

	tableCount := 0
	fmt.Println("\nExisting tables:")
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			log.Fatalf("Failed to scan table name: %v", err)
		}
		fmt.Printf("  - %s\n", tableName)
		tableCount++
	}

	if tableCount == 0 {
		fmt.Println("  (No tables found - database is empty)")
	}

	fmt.Printf("\nTotal tables: %d\n", tableCount)
}
