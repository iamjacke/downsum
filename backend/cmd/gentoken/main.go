// Command gentoken generates JWT access and refresh tokens for testing.
package main

import (
	"fmt"
	"os"

	"github.com/Jacke/downsum/internal/utils"
)

func main() {
	jwtSecret := os.Getenv("JWT_SECRET")
	refreshSecret := os.Getenv("REFRESH_TOKEN_SECRET")

	if jwtSecret == "" {
		fmt.Println("ERROR: JWT_SECRET not set")
		os.Exit(1)
	}

	if refreshSecret == "" {
		fmt.Println("ERROR: REFRESH_TOKEN_SECRET not set")
		os.Exit(1)
	}

	// Generate test tokens for user ID 1
	accessToken, err := utils.GenerateAccessToken(jwtSecret, 1, "test@example.com")
	if err != nil {
		fmt.Printf("ERROR generating access token: %v\n", err)
		os.Exit(1)
	}

	refreshToken, err := utils.GenerateRefreshToken(refreshSecret, 1, "test@example.com")
	if err != nil {
		fmt.Printf("ERROR generating refresh token: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("ACCESS_TOKEN=%s\n", accessToken)
	fmt.Printf("REFRESH_TOKEN=%s\n", refreshToken)
}
