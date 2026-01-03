---
name: Анализ безопасности и архитектуры проекта DownSum
overview: ""
todos: []
---

# Анализ безопасности и архитектуры проекта DownSum

## Критические проблемы безопасности (требуют немедленного исправления)

### 1. **КРИТИЧНО: Хардкоженные секреты в коде**

**Расположение:**

- `cmd/server/main.go:108-109` - S3 credentials hardcoded
- `config.yaml:26, 39, 43, 48` - API keys в конфиге
- `config/dev.yaml:28` - Google client secret в plain text

**Проблема:**

```go
AccessKeyID:     "badd3fb306b5f5a7f1e04b39814d738d",
SecretAccessKey: "f3b2959514c6cf7cf2540e3a0d96d9ee08b830e17023bfccb63312b03fa8228a",
```

**Риск:** Полный доступ к S3 bucket, утечка API ключей OpenAI/Google/YouTube

**Решение:** Переместить ВСЕ секреты в переменные окружения

### 2. **КРИТИЧНО: Слабый секрет JWT в development**

**Расположение:**

- `cmd/server/main.go:170` - hardcoded "your-secret-key"
- `config/dev.yaml:33` - "dev-secret"

**Риск:** JWT токены могут быть подделаны

**Решение:** Генерировать криптографически стойкий секрет

### 3. **КРИТИЧНО: Отсутствие .gitignore для секретов**

**Проблема:** В репозитории `.gitignore` практически пустой (только `./lib`)

**Риск:** Секреты, API ключи, базы данных попадают в git

**Решение:** Добавить полноценный `.gitignore`

### 4. **ВЫСОКИЙ: JWT secret загружается из env в глобальную переменную**

**Расположение:**

- `internal/middleware/auth.go:17` - `var jwtSecret = os.Getenv("JWT_SECRET")`
- `internal/handler/auth.go:18-19` - аналогично

**Проблема:** Если env переменная не установлена - пустая строка как секрет!

**Решение:** Валидация при старте приложения + паника если секрет пустой

### 5. **ВЫСОКИЙ: SQL Injection защита есть, но неполная**

**Проблема:**

В `internal/repository/subtitle_repository.go:196`:

```go
likeQuery := "%" + query + "%"
```

Хотя используются placeholders, пользовательский ввод напрямую конкатенируется в LIKE паттерн.

**Риск:** Возможны проблемы с экранированием % и _

**Решение:** Экранировать специальные символы LIKE перед использованием

### 6. **СРЕДНИЙ: HttpOnly cookies, но Secure только в production**

**Расположение:** `internal/handler/auth.go:63`

**Проблема:** `Secure: true` хардкоджено, но не проверяется окружение

**Решение:** В dev использовать `Secure: false`, в prod - `true`

### 7. **СРЕДНИЙ: Отсутствие CSRF защиты**

**Проблема:** Cookies используются, но нет CSRF токенов

**Риск:** Cross-Site Request Forgery атаки

**Решение:** Добавить CSRF middleware (gorilla/csrf или аналог)

### 8. **СРЕДНИЙ: Rate limiting реализован, но лимиты слабые**

**Расположение:** `config/dev.yaml:47-50`

```yaml
requests: 5
per_seconds: 600  # 5 запросов за 10 минут
```

**Проблема:** Слишком агрессивные лимиты могут блокировать легитимных пользователей

**Решение:** Пересмотреть лимиты, добавить разные уровни для аутентифицированных пользователей

## Архитектурные проблемы

### 9. **Дублирование кода и структур**

**Проблема:**

- `config/config.go` vs `internal/config/config.go` - две разные системы конфигурации
- `summarizer/summarizer.go` vs `internal/summarizer/summarizer.go` - дублирование
- `svc/service.go` - неиспользуемый файл

**Решение:** Консолидировать в одну систему конфигурации

### 10. **Python зависимости в Go проекте**

**Проблема:**

- `bin/`, `pyvenv.cfg`, `requirements.txt` - Python venv в backend
- Удалённые Python файлы в git status: `encrypt_post_token.py`, `main.py`, `short-en.py`, `test-retry.py`

**Решение:** Удалить Python артефакты, если они не используются

### 11. **Захламлённый корень проекта**

**Проблемы:**

- `short_en_bin`, `short_en.go` - тестовые/debug файлы в корне
- `config.yaml` в корне дублирует `config/dev.yaml`
- `storage/` директория с тестовыми данными в репозитории
- `data/subtitles.db` - база данных в репозитории
- `test.log` - лог файл в репозитории

**Решение:** Очистить корень, переместить в правильные места

### 12. **Отсутствие graceful degradation для внешних сервисов**

**Расположение:** `cmd/server/main.go:251-258`

**Проблема:** YouTube service может упасть, но приложение продолжает работать без проверок

**Решение:** Добавить health checks и circuit breakers

### 13. **Неиспользуемые директории**

- `cmd/api/` - пустая
- `internal/api/` - пустая
- `internal/metadata/` - пустая
- `internal/subtitle/` - дублирует функциональность
- `pkg/utils/` vs `internal/utils/` - дублирование

**Решение:** Удалить или документировать назначение

## Улучшения безопасности

### 14. **Добавить input validation**

**Где:** Все HTTP handlers

**Что добавить:**

- Валидация URL (youtube.com/watch?v=...)
- Валидация videoID формата
- Валидация длины строк
- Защита от path traversal в filename параметрах

### 15. **Добавить audit logging**

**Что логировать:**

- Все аутентификации (успешные и неуспешные)
- Изменения данных пользователей
- Доступ к чужим ресурсам
- Rate limit violations

### 16. **Добавить Content Security Policy headers**

**Решение:** Добавить middleware для security headers:

- X-Frame-Options
- X-Content-Type-Options
- Content-Security-Policy
- Strict-Transport-Security (HSTS)

### 17. **Улучшить обработку ошибок**

**Проблема:** Ошибки могут содержать чувствительную информацию

**Решение:**

- Sanitize error messages в production
- Не возвращать stack traces клиенту
- Логировать детально, отдавать общие сообщения

### 18. **Добавить database migration версионирование**

**Проблема:** Migrations есть, но нет проверки версии схемы

**Решение:** Добавить версионирование схемы БД

## Улучшения архитектуры

### 19. **Реализовать dependency injection**

**Проблема:** В `cmd/server/main.go` 470+ строк с ручной инициализацией

**Решение:** Использовать DI контейнер (wire, fx, dig)

### 20. **Добавить контекстные timeout'ы**

**Проблема:** Некоторые операции могут зависнуть бесконечно

**Решение:** Добавить context.WithTimeout для всех внешних вызовов

### 21. **Реализовать circuit breaker для внешних API**

**Где:** OpenAI, YouTube API, S3

**Решение:** Использовать github.com/sony/gobreaker

### 22. **Добавить метрики и мониторинг**

**Текущее состояние:** Prometheus metrics частично реализованы

**Улучшения:**

- Метрики для всех эндпоинтов
- Метрики для воркер пулов
- Метрики для внешних API
- Дашборд в Grafana

### 23. **Улучшить структуру тестов**

**Проблемы:**

- Тесты разбросаны по разным местам
- `internal/tests/` vs `*_test.go` в пакетах
- Мало интеграционных тестов

**Решение:** Унифицировать структуру тестов

## Что можно удалить

### 24. **Устаревший/неиспользуемый код**

**Удалить:**

- Python файлы и venv (`bin/`, `pyvenv.cfg`, `requirements.txt`)
- `short_en.go`, `short_en_bin` - debug файлы
- `config.yaml` в корне
- `storage/` с тестовыми данными
- `data/subtitles.db` из репозитория
- `test.log`
- `tmp/main` - бинарник
- `cmd/server/__debug_bin2971832220` - debug бинарник
- Пустые директории: `cmd/api/`, `internal/api/`, `internal/metadata/`
- `svc/service.go` - неиспользуемый
- `summarizer/summarizer.go` (оставить только `internal/summarizer/`)

### 25. **Закомментированный код**

**Расположение:** `cmd/server/main.go:352-365`

**Решение:** Удалить или раскомментировать

## Что добавить

### 26. **Документацию**

**Добавить:**

- API документация (Swagger уже есть, но неполная)
- Deployment guide
- Security guidelines
- Contributing guidelines
- Changelog

### 27. **CI/CD Pipeline**

**Добавить:**

- GitHub Actions / GitLab CI
- Автоматические тесты
- Security scanning (gosec, trivy)
- Lint checks (golangci-lint)
- Dependency vulnerability scanning

### 28. **Proper .env файлы**

**Добавить:**

- `.env.example` с шаблоном переменных
- `.env` в .gitignore
- Документация по настройке env

### 29. **Health check endpoints**

**Добавить:**

- `/health` - базовый health check
- `/health/ready` - readiness probe
- `/health/live` - liveness probe
- Проверки доступности БД, S3, OpenAI

### 30. **Backup и recovery стратегия**

**Добавить:**

- Скрипты для backup БД
- Процедура восстановления
- Документация

## Приоритеты исправления

**P0 (немедленно):**

1. Убрать хардкоженные секреты (#1)
2. Добавить валидацию JWT секрета (#4)
3. Создать полноценный .gitignore (#3)
4. Исправить Secure flag для cookies (#6)

**P1 (срочно):**

5. CSRF защита (#7)
6. SQL LIKE экранирование (#5)
7. Input validation (#14)
8. Security headers (#16)
9. Удалить секреты из конфигов (#1)

**P2 (важно):**

10. Консолидация конфигурации (#9)
11. Audit logging (#15)
12. Cleanup корня проекта (#11, #24)
13. Health checks (#29)

**P3 (желательно):**

14. DI контейнер (#19)
15. Circuit breakers (#21)
16. Метрики и мониторинг (#22)
17. CI/CD (#27)
18. Документация (#26)