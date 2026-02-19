# DownSum Authorization Setup Instructions

## Local Development

### 1. Create a .env file in the backend root directory:

```bash
# Copy the contents from env.example and fill in real values
cp env.example .env
```

### 2. Required variables for local development:

```bash
# JWT secrets (generate new ones for security)
JWT_SECRET=your-super-secret-jwt-key-at-least-32-chars-long
REFRESH_TOKEN_SECRET=your-super-secret-refresh-token-key-at-least-32-chars-long

# Google OAuth2 (obtain from Google Cloud Console)
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=http://localhost:8080/api/v1/auth/callback

# OpenAI (for summarization functionality)
OPENAI_API_KEY=sk-your-openai-api-key
```

### 3. Setting up Google OAuth2:

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select an existing one
3. Enable the Google+ API
4. Go to "Credentials" -> "Create Credentials" -> "OAuth 2.0 Client IDs"
5. Select "Web application"
6. Add to "Authorized redirect URIs":
   - `http://localhost:8080/api/v1/auth/callback` (for local development)
   - `https://downsum-production.up.railway.app/api/v1/auth/callback` (for production)
7. Copy the Client ID and Client Secret into the .env file

### 4. Running locally:

```bash
# Install dependencies
go mod tidy

# Start the server
go run cmd/server/main.go cmd/server/setup.go

# Or use the dev script
./downsum-dev.sh run
```

### 5. Testing authorization:

1. Open a browser and navigate to: `http://localhost:8080/api/v1/auth/login`
2. You should receive a JSON response containing the Google OAuth URL
3. Navigate to that URL
4. Authorize through Google
5. You will be redirected to the callback URL with cookies set

## Production (Railway)

### Environment variables for Railway:

```bash
# Required
JWT_SECRET=your-production-jwt-secret-at-least-32-chars
REFRESH_TOKEN_SECRET=your-production-refresh-secret-at-least-32-chars
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=https://downsum-production.up.railway.app/api/v1/auth/callback

# Optional
OPENAI_API_KEY=sk-your-openai-api-key
YOUTUBE_API_KEY=your-youtube-api-key
S3_ACCESS_KEY_ID=your-s3-access-key
S3_SECRET_ACCESS_KEY=your-s3-secret-key
S3_REGION=us-east-1
S3_ENDPOINT=https://your-project.supabase.co/storage/v1/s3
S3_BUCKET=subtitles
```

### Setting up in Railway:

1. Go to your Railway project
2. Open the "Variables" tab
3. Add all the environment variables from the list above
4. Ensure that `GOOGLE_REDIRECT_URL` points to your Railway domain

## API Endpoints

### Authorization:
- `GET /api/v1/auth/login` - Get Google OAuth URL
- `GET /api/v1/auth/callback` - Google OAuth callback
- `POST /api/v1/auth/refresh` - Refresh access token
- `POST /api/v1/auth/logout` - Log out
- `GET /api/v1/auth/profile` - Get user profile (requires authorization)

### Swagger documentation:
- `http://localhost:8080/swagger/` (local)
- `https://downsum-production.up.railway.app/swagger/` (production)

## Debugging

### Checking environment variables:
```bash
# Verify all variables are loaded
go run cmd/server/main.go cmd/server/setup.go
```

### Authorization logs:
In development mode, the middleware outputs detailed authorization logs.

### Checking cookies:
After successful authorization, the browser should have the following cookies set:
- `access_token` (HttpOnly, Secure in production)
- `refresh_token` (HttpOnly, Secure in production)
