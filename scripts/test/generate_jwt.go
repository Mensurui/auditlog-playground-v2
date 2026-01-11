package main

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims represents JWT claims
type Claims struct {
	UserID string   `json:"user_id"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

func main() {
	// Get JWT secret from environment or use default
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-super-secret-jwt-key-change-in-production"
	}

	// Create claims
	claims := &Claims{
		UserID: "admin-user",
		Roles:  []string{"admin", "viewer"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "audit-log-system",
		},
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign token
	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		fmt.Printf("Error generating token: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🔑 JWT Token Generated Successfully!")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("\nToken: %s\n\n", tokenString)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("\n📋 Token Details:")
	fmt.Printf("  User ID: %s\n", claims.UserID)
	fmt.Printf("  Roles: %v\n", claims.Roles)
	fmt.Printf("  Expires: %s\n", claims.ExpiresAt.Time.Format(time.RFC3339))
	fmt.Println("\n💡 Usage Examples:")
	fmt.Println("\n1. Search logs:")
	fmt.Printf("   curl -H \"Authorization: Bearer %s\" \\\n", tokenString)
	fmt.Println("     \"http://localhost:8080/api/v1/logs?service_origin=payment-service&limit=10\"")
	fmt.Println("\n2. Verify log:")
	fmt.Printf("   curl -X POST -H \"Authorization: Bearer %s\" \\\n", tokenString)
	fmt.Println("     -H \"Content-Type: application/json\" \\")
	fmt.Println("     -d '{\"key\":\"payment-service:2026-01-11T12:00:00Z:abc-123\"}' \\")
	fmt.Println("     http://localhost:8080/api/v1/verify")
	fmt.Println()
}
