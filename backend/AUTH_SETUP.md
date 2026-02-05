# Инструкции по настройке авторизации DownSum

## Локальная разработка

### 1. Создайте файл .env в корне backend директории:

```bash
# Скопируйте содержимое из env.example и заполните реальными значениями
cp env.example .env
```

### 2. Обязательные переменные для локальной разработки:

```bash
# JWT секреты (сгенерируйте новые для безопасности)
JWT_SECRET=your-super-secret-jwt-key-at-least-32-chars-long
REFRESH_TOKEN_SECRET=your-super-secret-refresh-token-key-at-least-32-chars-long

# Google OAuth2 (получите в Google Cloud Console)
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=http://localhost:8080/api/v1/auth/callback

# OpenAI (для функциональности суммаризации)
OPENAI_API_KEY=sk-your-openai-api-key
```

### 3. Настройка Google OAuth2:

1. Перейдите в [Google Cloud Console](https://console.cloud.google.com/)
2. Создайте новый проект или выберите существующий
3. Включите Google+ API
4. Перейдите в "Credentials" → "Create Credentials" → "OAuth 2.0 Client IDs"
5. Выберите "Web application"
6. Добавьте в "Authorized redirect URIs":
   - `http://localhost:8080/api/v1/auth/callback` (для локальной разработки)
   - `https://downsum-production.up.railway.app/api/v1/auth/callback` (для production)
7. Скопируйте Client ID и Client Secret в .env файл

### 4. Запуск локально:

```bash
# Установите зависимости
go mod tidy

# Запустите сервер
go run cmd/server/main.go cmd/server/setup.go

# Или используйте dev скрипт
./downsum-dev.sh run
```

### 5. Тестирование авторизации:

1. Откройте браузер и перейдите на: `http://localhost:8080/api/v1/auth/login`
2. Вы должны получить JSON с URL для Google OAuth
3. Перейдите по полученному URL
4. Авторизуйтесь через Google
5. Вы будете перенаправлены на callback URL с установленными cookies

## Production (Railway)

### Переменные окружения для Railway:

```bash
# Обязательные
JWT_SECRET=your-production-jwt-secret-at-least-32-chars
REFRESH_TOKEN_SECRET=your-production-refresh-secret-at-least-32-chars
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=https://downsum-production.up.railway.app/api/v1/auth/callback

# Опциональные
OPENAI_API_KEY=sk-your-openai-api-key
YOUTUBE_API_KEY=your-youtube-api-key
S3_ACCESS_KEY_ID=your-s3-access-key
S3_SECRET_ACCESS_KEY=your-s3-secret-key
S3_REGION=us-east-1
S3_ENDPOINT=https://tdutwxpkdtjfmlxkapnx.supabase.co/storage/v1/s3
S3_BUCKET=subtitles
```

### Настройка в Railway:

1. Перейдите в ваш Railway проект
2. Откройте вкладку "Variables"
3. Добавьте все переменные окружения из списка выше
4. Убедитесь что `GOOGLE_REDIRECT_URL` указывает на ваш Railway домен

## API Endpoints

### Авторизация:
- `GET /api/v1/auth/login` - Получить Google OAuth URL
- `GET /api/v1/auth/callback` - Callback от Google OAuth
- `POST /api/v1/auth/refresh` - Обновить access token
- `POST /api/v1/auth/logout` - Выйти из системы
- `GET /api/v1/auth/profile` - Получить профиль пользователя (требует авторизации)

### Swagger документация:
- `http://localhost:8080/swagger/` (локально)
- `https://downsum-production.up.railway.app/swagger/` (production)

## Отладка

### Проверка переменных окружения:
```bash
# Проверьте что все переменные загружены
go run cmd/server/main.go cmd/server/setup.go
```

### Логи авторизации:
В development режиме middleware выводит подробные логи авторизации.

### Проверка cookies:
После успешной авторизации в браузере должны быть установлены:
- `access_token` (HttpOnly, Secure в production)
- `refresh_token` (HttpOnly, Secure в production)
