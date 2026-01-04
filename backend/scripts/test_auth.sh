#!/bin/bash

# Test script for OAuth + Refresh Token flow
# This script simulates manual token generation and tests refresh functionality

set -e

BASE_URL="http://localhost:8080/api/v1"
COOKIE_JAR="test_cookies.txt"

echo "🧪 Testing Auth + Refresh Token Flow"
echo "======================================"

# Cleanup
rm -f $COOKIE_JAR

# Step 1: Get login URL
echo ""
echo "1️⃣  Getting OAuth login URL..."
LOGIN_RESPONSE=$(curl -s "$BASE_URL/auth/login")
LOGIN_URL=$(echo $LOGIN_RESPONSE | jq -r '.url')
echo "✅ Login URL: ${LOGIN_URL:0:80}..."

# Step 2: Manual OAuth simulation - we'll create tokens directly for testing
echo ""
echo "2️⃣  Manual token generation (simulating OAuth callback)..."
echo "⚠️  For real OAuth flow, you need to:"
echo "   1. Open: $LOGIN_URL"
echo "   2. Login with Google"
echo "   3. Get redirected back with code"
echo ""
echo "📝 For testing, we'll use utils to generate tokens directly..."

# Step 3: Check if we can generate tokens using Go utils
cd backend
GO_TEST_TOKEN=$(go run -tags test << 'GOCODE'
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
    accessToken, err := utils.GenerateAccessToken(jwtSecret, 1, "iamjacke@gmail.com")
    if err != nil {
        fmt.Printf("ERROR generating access token: %v\n", err)
        os.Exit(1)
    }

    refreshToken, err := utils.GenerateRefreshToken(refreshSecret, 1, "iamjacke@gmail.com")
    if err != nil {
        fmt.Printf("ERROR generating refresh token: %v\n", err)
        os.Exit(1)
    }

    fmt.Printf("ACCESS_TOKEN=%s\n", accessToken)
    fmt.Printf("REFRESH_TOKEN=%s\n", refreshToken)
}
GOCODE
)

if [ $? -ne 0 ]; then
    echo "❌ Failed to generate tokens. Error:"
    echo "$GO_TEST_TOKEN"
    exit 1
fi

ACCESS_TOKEN=$(echo "$GO_TEST_TOKEN" | grep "ACCESS_TOKEN=" | cut -d= -f2)
REFRESH_TOKEN=$(echo "$GO_TEST_TOKEN" | grep "REFRESH_TOKEN=" | cut -d= -f2)

cd ..

echo "✅ Generated test tokens"
echo "   Access Token: ${ACCESS_TOKEN:0:50}..."
echo "   Refresh Token: ${REFRESH_TOKEN:0:50}..."

# Step 4: Test protected endpoint with access token
echo ""
echo "3️⃣  Testing protected endpoint with access_token cookie..."
curl -s -c $COOKIE_JAR -b "access_token=$ACCESS_TOKEN" \
    "$BASE_URL/auth/profile" | jq '.' || echo "❌ Profile request failed"

# Step 5: Save refresh token to database
echo ""
echo "4️⃣  Saving refresh token to database..."
sqlite3 storage/subtitles.db << SQL
UPDATE users SET refresh_token = '$REFRESH_TOKEN', updated_at = CURRENT_TIMESTAMP WHERE id = 1;
SQL
echo "✅ Refresh token saved to DB for user ID 1"

# Step 6: Test refresh endpoint
echo ""
echo "5️⃣  Testing refresh token endpoint..."
REFRESH_RESPONSE=$(curl -s -i -c $COOKIE_JAR -b "refresh_token=$REFRESH_TOKEN" \
    -X POST "$BASE_URL/auth/refresh")

echo "$REFRESH_RESPONSE"

# Extract new tokens from Set-Cookie headers
NEW_ACCESS=$(echo "$REFRESH_RESPONSE" | grep -i "set-cookie: access_token=" | sed 's/.*access_token=\([^;]*\).*/\1/')
NEW_REFRESH=$(echo "$REFRESH_RESPONSE" | grep -i "set-cookie: refresh_token=" | sed 's/.*refresh_token=\([^;]*\).*/\1/')

if [ -n "$NEW_ACCESS" ] && [ -n "$NEW_REFRESH" ]; then
    echo ""
    echo "✅ Refresh successful! New tokens received:"
    echo "   New Access Token: ${NEW_ACCESS:0:50}..."
    echo "   New Refresh Token: ${NEW_REFRESH:0:50}..."

    # Step 7: Verify new access token works
    echo ""
    echo "6️⃣  Testing new access token..."
    curl -s -b "access_token=$NEW_ACCESS" "$BASE_URL/auth/profile" | jq '.' && echo ""

    # Step 8: Check database for token rotation
    echo ""
    echo "7️⃣  Checking database for token rotation..."
    DB_TOKEN=$(sqlite3 storage/subtitles.db "SELECT refresh_token FROM users WHERE id = 1;")
    if [ "$DB_TOKEN" = "$NEW_REFRESH" ]; then
        echo "✅ Token rotation confirmed! Database has new refresh token"
    else
        echo "⚠️  Token mismatch:"
        echo "   DB Token: ${DB_TOKEN:0:50}..."
        echo "   New Token: ${NEW_REFRESH:0:50}..."
    fi
else
    echo "❌ Refresh failed - no new tokens in response"
fi

echo ""
echo "🎉 Test completed!"
echo ""

# Cleanup
rm -f $COOKIE_JAR
