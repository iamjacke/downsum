# Railway Production Environment Variables

## Обязательные переменные для Railway:

```bash
# JWT секреты (сгенерируйте новые для production)
JWT_SECRET=your-production-jwt-secret-at-least-32-chars-long
REFRESH_TOKEN_SECRET=your-production-refresh-token-secret-at-least-32-chars-long

# Google OAuth2 (используйте те же credentials что и для локальной разработки)
GOOGLE_CLIENT_ID=559497539587-h0r3sr7hnfrhsoticg57g4dc91igk5kr.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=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
GOOGLE_REDIRECT_URL=https://downsum-production.up.railway.app/api/v1/auth/callback

# OpenAI (для функциональности суммаризации)
OPENAI_API_KEY=sk-your-openai-api-key

# S3 Storage (Supabase)
S3_ACCESS_KEY_ID=your-s3-access-key-id
S3_SECRET_ACCESS_KEY=your-s3-secret-access-key
S3_REGION=us-east-1
S3_ENDPOINT=https://tdutwxpkdtjfmlxkapnx.supabase.co/storage/v1/s3
S3_BUCKET=subtitles

# YouTube API (опционально)
YOUTUBE_API_KEY=your-youtube-api-key

# App Environment
APP_ENV=PROD
```

## Инструкции по настройке в Railway:

1. **Перейдите в ваш Railway проект**
2. **Откройте вкладку "Variables"**
3. **Добавьте каждую переменную из списка выше**

### Важные моменты:

- **JWT_SECRET** и **REFRESH_TOKEN_SECRET** должны быть разными для production и иметь минимум 32 символа
- **GOOGLE_REDIRECT_URL** должен указывать на ваш Railway домен
- Убедитесь что в Google Cloud Console добавлен правильный redirect URI для production

## Проверка после деплоя:

1. **Swagger UI**: `https://downsum-production.up.railway.app/swagger/`
2. **Login endpoint**: `https://downsum-production.up.railway.app/api/v1/auth/login`
3. **Profile endpoint**: `https://downsum-production.up.railway.app/api/v1/auth/profile` (требует авторизации)

## Тестирование авторизации в production:

1. Откройте `https://downsum-production.up.railway.app/api/v1/auth/login`
2. Скопируйте URL из JSON ответа
3. Откройте этот URL в браузере
4. Авторизуйтесь через Google
5. Вы будете перенаправлены на callback с установленными cookies
6. Проверьте что `https://downsum-production.up.railway.app/api/v1/auth/profile` возвращает ваш профиль
