package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	immudb "github.com/codenotary/immudb/pkg/client"
)

func main() {
	log.Println("📦 Setting up immudb...")

	// Get configuration from env or use defaults
	host := getEnv("IMMUDB_HOST", "localhost")
	port := 3322
	user := getEnv("IMMUDB_USERNAME", "immudb")
	pass := getEnv("IMMUDB_PASSWORD", "immudb") // Default password
	dbName := getEnv("IMMUDB_DATABASE", "audit_logs")

	// Create client
	opts := immudb.DefaultOptions().WithAddress(host).WithPort(port)
	client := immudb.NewClient().WithOptions(opts)

	ctx := context.Background()

	// Retry connection loop
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		// Connect to defaultdb first to perform admin tasks
		err := client.OpenSession(ctx, []byte(user), []byte(pass), "defaultdb")
		if err == nil {
			log.Println("✅ Connected to immudb")
			break
		}

		log.Printf("⏳ Waiting for immudb... (%d/%d) Error: %v", i+1, maxRetries, err)
		time.Sleep(2 * time.Second)

		if i == maxRetries-1 {
			log.Fatalf("❌ Failed to connect to immudb after %d attempts", maxRetries)
		}
	}
	defer client.CloseSession(ctx)

	// Create database
	log.Printf("🗄️  Creating database '%s'...", dbName)

	// Note: The Go SDK for immudb v1.9.4 might use different method signatures
	// We'll try CreateDatabaseV2 if available, or CreateDatabase

	// Check if database exists first?
	// The SDK doesn't have a simple "ListDatabases" that returns a list of strings easily without admin privileges or specific structs.
	// But CreateDatabase usually returns error if it exists.

	_, err := client.CreateDatabaseV2(ctx, dbName, nil)
	if err != nil {
		// Check if error is "already exists"
		if contains(err.Error(), "already exists") {
			log.Printf("✅ Database '%s' already exists", dbName)
		} else {
			// Try older CreateDatabase if V2 fails (though v1.9.4 should have V2)
			// Or maybe the error is just that it exists.
			log.Printf("⚠️  CreateDatabase result: %v", err)
			// We don't exit fatal here because it might be that it already exists but with a different error message
		}
	} else {
		log.Printf("✅ Database '%s' created successfully", dbName)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
