# Railway Production Environment Variables

## Required variables for Railway:

```bash
# JWT secrets (generate new ones for production)
JWT_SECRET=your-production-jwt-secret-at-least-32-chars-long
REFRESH_TOKEN_SECRET=your-production-refresh-token-secret-at-least-32-chars-long

# Google OAuth2 (obtain from Google Cloud Console)
GOOGLE_CLIENT_ID=your-google-client-id.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=https://your-app.up.railway.app/api/v1/auth/callback

# OpenAI (for summarization functionality)
OPENAI_API_KEY=sk-your-openai-api-key

# S3 Storage (Supabase or other S3-compatible provider)
S3_ACCESS_KEY_ID=your-s3-access-key-id
S3_SECRET_ACCESS_KEY=your-s3-secret-access-key
S3_REGION=us-east-1
S3_ENDPOINT=https://your-project.supabase.co/storage/v1/s3
S3_BUCKET=subtitles

# YouTube API (optional)
YOUTUBE_API_KEY=your-youtube-api-key

# App Environment
APP_ENV=PROD
```

## Setup instructions for Railway:

1. **Go to your Railway project**
2. **Open the "Variables" tab**
3. **Add each variable from the list above**

### Important notes:

- **JWT_SECRET** and **REFRESH_TOKEN_SECRET** must be different for production and must be at least 32 characters long
- **GOOGLE_REDIRECT_URL** must point to your Railway domain
- Ensure the correct redirect URI for production is added in Google Cloud Console

## Verification after deployment:

1. **Swagger UI**: `https://your-app.up.railway.app/swagger/`
2. **Login endpoint**: `https://your-app.up.railway.app/api/v1/auth/login`
3. **Profile endpoint**: `https://your-app.up.railway.app/api/v1/auth/profile` (requires authorization)

## Testing authorization in production:

1. Open `https://your-app.up.railway.app/api/v1/auth/login`
2. Copy the URL from the JSON response
3. Open that URL in a browser
4. Authorize through Google
5. You will be redirected to the callback with cookies set
6. Verify that `https://your-app.up.railway.app/api/v1/auth/profile` returns your profile
