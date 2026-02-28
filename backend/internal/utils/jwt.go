package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const minSecretLength = 32

var (
	// AccessTokenTTL is the time-to-live for access tokens.
	AccessTokenTTL = 15 * time.Minute
	// RefreshTokenTTL is the time-to-live for refresh tokens.
	RefreshTokenTTL = 7 * 24 * time.Hour
)

// Claims is the structure for access/refresh tokens.
// Can be extended as needed.
type Claims struct {
	UserID int64  `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

// GenerateAccessToken creates a signed JWT access token.
func GenerateAccessToken(secret string, userID int64, email string) (string, error) {
	if len(secret) < minSecretLength {
		return "", fmt.Errorf("JWT secret must be at least %d characters long", minSecretLength)
	}

	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(secret))
}

// GenerateRefreshToken creates a signed JWT refresh token.
func GenerateRefreshToken(secret string, userID int64, email string) (string, error) {
	if len(secret) < minSecretLength {
		return "", fmt.Errorf("JWT secret must be at least %d characters long", minSecretLength)
	}

	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(RefreshTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(secret))
}

// ValidateToken validates an access or refresh token
func ValidateToken(tokenStr, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(_ *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrTokenInvalidClaims
}
