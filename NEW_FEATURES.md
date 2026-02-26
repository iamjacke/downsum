# DownSum — Новые возможности

> Дата: 2026-02-25
> Этот документ описывает все новые компоненты, добавленные в backend в рамках текущей итерации разработки.

---

## Содержание

1. [LLM Router — мультипровайдерный маршрутизатор AI](#1-llm-router)
2. [Иерархический чанкинг текста](#2-иерархический-чанкинг)
3. [Иерархический поиск (Retrieval cascade L1→L2→L3)](#3-иерархический-поиск)
4. [Гибридный поиск BM25 + векторный (RRF Fusion)](#4-гибридный-поиск-bm25--векторный)
5. [Context Budget Manager — управление токенами LLM](#5-context-budget-manager)
6. [Reranker — дорейтинг результатов поиска](#6-reranker)
7. [Схема БД: иерархические чанки (миграция 000032)](#7-схема-бд-миграция-000032)
8. [Конфигурация: Anthropic и Voyage AI](#8-конфигурация-anthropic--voyage-ai)
9. [Smoke-тесты — полное покрытие HTTP API](#9-smoke-тесты)
10. [Исправленные баги](#10-исправленные-баги)

---

## 1. LLM Router

**Расположение:** `backend/internal/llm/`

### Что это

Единый маршрутизатор для работы с несколькими LLM-провайдерами одновременно:

| Провайдер | Файл | Модель по умолчанию |
|-----------|------|---------------------|
| Anthropic (Claude) | `anthropic.go` | `claude-sonnet-4-6` |
| OpenAI (GPT) | `openai.go` | `gpt-4o` |
| Google (Gemini) | `gemini.go` | `gemini-2.0-flash` |

**Маршрутизация по тиру пользователя:**

| Тир | Провайдер |
|-----|-----------|
| `free` | OpenAI (дешевле) |
| `pro` | Anthropic Claude |
| `enterprise` | Anthropic Claude |

Если нужный провайдер недоступен (не задан API-ключ) — роутер автоматически переходит на следующий доступный.

### LLM Adapter (`llm_adapter.go`)

Адаптер, который позволяет использовать новый `llm.Router` вместо старого OpenAI-клиента в сервисах `RAGSummaryService` и `ChatService` без изменения их интерфейсов.

### Как настроить

В `backend/config/dev.yaml`:

```yaml
anthropic:
  api_key: "${ANTHROPIC_API_KEY}"
  model: "claude-sonnet-4-6"
```

В `.env`:

```
ANTHROPIC_API_KEY=sk-ant-...
```

### Ручное тестирование

**Требования:** RAG должен быть включён (`rag.enabled: true`), сервер запущен.

```bash
# 1. Войти через браузер: http://localhost:8080/api/v1/auth/login

# 2. Запросить суммаризацию с использованием LLM-роутера
curl -b cookies.txt -X POST http://localhost:8080/api/v1/summaries/create \
  -H "Content-Type: application/json" \
  -d '{"subtitle_id": 1}'

# 3. Проверить, что в логах сервера появилось сообщение от Anthropic/Claude:
# "provider":"anthropic" или "model":"claude-sonnet-4-6"
```

**Проверка переключения провайдера:**

```bash
# Отключить Anthropic (убрать ключ) — роутер должен переключиться на OpenAI
ANTHROPIC_API_KEY="" APP_ENV=DEV go run cmd/server/main.go cmd/server/setup.go
# В логах должно быть: "provider":"openai"
```

---

## 2. Иерархический чанкинг

**Расположение:** `backend/pkg/chunker/`

### Что это

Разбивает текст на 3 уровня фрагментов (чанков) для семантического поиска RAG:

| Уровень | Название | Размер | Граница разбивки |
|---------|----------|--------|-----------------|
| L1 | Section (раздел) | ~2000 символов | Двойной перенос строки (`\n\n`) |
| L2 | Paragraph (абзац) | ~500 символов | Одиночный перенос строки (`\n`) |
| L3 | Sentence (предложение) | ~100 символов | `.`, `!`, `?` |

Каждый чанк содержит:
- `ID` — уникальный UUID
- `ParentID` — ссылка на родительский чанк (L2 → L1, L3 → L2)
- `Level` — уровень (1, 2 или 3)
- `CharStart`, `CharEnd` — точные байтовые смещения в исходном тексте (для цитирования)

### Зачем 3 уровня

Плоский RAG на одном размере чанков работает плохо при больших корпусах (1M+ слов). Иерархия позволяет:
- Быстро найти релевантный **раздел** (L1)
- Уточнить по **абзацу** (L2)
- Вернуть точный **фрагмент** (L3) с ссылкой на источник

### Ручное тестирование

```bash
# Написать маленький Go-тест прямо в консоли:
cd backend
cat > /tmp/chunker_test.go << 'EOF'
package main

import (
    "fmt"
    "github.com/Jacke/downsum/pkg/chunker"
)

func main() {
    text := `Первый раздел документа.
Здесь идёт первый абзац раздела. Он содержит несколько предложений. Каждое предложение будет чанком L3.

Второй раздел.
Второй абзац второго раздела. И ещё одно предложение здесь.`

    c := chunker.New(chunker.Config{L1Size: 200, L2Size: 100, L3Size: 50})
    chunks := c.Chunk(text)

    for _, ch := range chunks {
        fmt.Printf("L%d [%d-%d] parent=%s: %q\n",
            ch.Level, ch.CharStart, ch.CharEnd, ch.ParentID, ch.Text)
    }
}
EOF

# Запустить через go run с временным файлом
cd backend && go test ./pkg/chunker/... -v
```

**Ожидаемый результат:**
- Чанки L1 охватывают целые разделы
- Чанки L2 — абзацы внутри L1, `ParentID` указывает на их L1-чанк
- Чанки L3 — отдельные предложения, `ParentID` указывает на L2-чанк
- `CharStart`/`CharEnd` не пересекаются и покрывают весь текст

---

## 3. Иерархический поиск

**Расположение:** `backend/internal/retrieval/hierarchical.go`

### Что это

Каскадный поиск в векторном хранилище по трём уровням чанков:

```
query → embed → L1 search (top 20 разделов)
                    ↓
                L2 search (top 30 абзацев)
                    ↓ (если есть результаты)
                L3 search (top 50 предложений)
                    ↓
              возвращает наиболее точные фрагменты
```

**Fallback-логика:**
- Если L2 пуст → возвращает L1 результаты
- Если L3 пуст → возвращает L2 результаты

Это гарантирует, что ответ всегда есть, даже если нижние уровни ещё не проиндексированы.

### Интерфейсы

```go
type EmbeddingProvider interface {
    GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
}

type VectorSearcher interface {
    Search(ctx context.Context, query []float32, topK int, filter map[string]any) ([]VectorSearchResult, error)
}
```

Реализации этих интерфейсов — существующий `QdrantStore` из `backend/internal/storage/`.

### Ручное тестирование

```bash
# Требования: Qdrant запущен, RAG включён, в БД есть проиндексированный ноутбук

# 1. Создать ноутбук
curl -b cookies.txt -X POST http://localhost:8080/api/v1/notebooks/ \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Notebook"}'
# → {"id": "nb-123", ...}

# 2. Добавить источник (YouTube URL)
curl -b cookies.txt -X POST http://localhost:8080/api/v1/workflows/youtube \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.youtube.com/watch?v=VIDEO_ID", "notebook_id": "nb-123"}'

# 3. Дождаться индексации, затем сделать RAG-запрос
curl -b cookies.txt -X POST http://localhost:8080/api/v1/notebooks/nb-123/query \
  -H "Content-Type: application/json" \
  -d '{"query": "о чём говорится в этом видео?"}'

# Ожидаемый результат: JSON с полем "content" (ответ LLM) и "citations" (ссылки на фрагменты)
```

---

## 4. Гибридный поиск BM25 + векторный

**Расположение:** `backend/internal/retrieval/bm25.go`, `hybrid.go`

### Что это

Объединяет два независимых метода поиска через **Reciprocal Rank Fusion (RRF)**:

| Метод | Тип | Плюсы |
|-------|-----|-------|
| **Векторный** | Семантический, приближённый | Понимает смысл, синонимы |
| **BM25** | Ключевые слова (TF-IDF) | Точные совпадения терминов |

**RRF-формула:** `score(d) = Σ 1 / (k + rank(d))` где k=60

Итоговый рейтинг лучше обоих по отдельности — это стандарт в современных RAG-системах.

### BM25-индекс

- In-memory, строится по набору чанков
- Токенизация: lowercase, разбивка на алфавитно-цифровые токены, фильтрация коротких (<= 2 символа)
- Параметры: k1=1.5, b=0.75 (стандарт Okapi BM25)
- Подходит для корпусов до ~50k чанков (в памяти)

### Ручное тестирование

Гибридный поиск активируется автоматически при RAG-запросах. Проверить работу можно через unit-тесты:

```bash
cd backend
go test ./internal/retrieval/... -v -run TestHybrid
go test ./internal/retrieval/... -v -run TestBM25
go test ./internal/retrieval/... -v -run TestRRF
```

**Вручную через API** (при включённом RAG):

```bash
# RAG-поиск — под капотом использует гибридный поиск
curl -b cookies.txt -X POST http://localhost:8080/api/v1/rag/search \
  -H "Content-Type: application/json" \
  -d '{"query": "ключевые слова из документа", "notebook_id": "nb-123"}'
```

---

## 5. Context Budget Manager

**Расположение:** `backend/internal/retrieval/context_budget.go`

### Что это

Управляет тем, что попадает в контекстное окно LLM при формировании промпта, чтобы не превысить лимит токенов.

**Стратегия (в порядке приоритета):**
1. Источники с найденными чанками → вставляются релевантные фрагменты (`ModeRAGChunks`)
2. Если чанков нет, но полный текст помещается в бюджет → вставляется целиком (`ModeFullText`)
3. Если не помещается → вставляется краткое резюме источника (`ModeSummary`)

**Настройки по умолчанию (Claude):**

```
Лимит модели:   200 000 токенов
Резерв системного промпта: 2 048 токенов
Резерв ответа:  4 096 токенов
Доступно для документов: 200 000 - 2 048 - 4 096 - история = ~193 856 токенов
```

**Оценка токенов:** ~4 символа = 1 токен (правило большого пальца для русского/английского).

### Почему это важно

Без бюджетирования при большом количестве источников легко выйти за лимит контекста. Менеджер гарантирует, что в промпт попадут наиболее релевантные фрагменты в рамках бюджета.

### Ручное тестирование

```bash
cd backend
go test ./internal/retrieval/... -v -run TestBudget
go test ./internal/retrieval/... -v -run TestBuild
```

---

## 6. Reranker

**Расположение:** `backend/internal/reranker/`

### Что это

Cross-encoder дорейтинг — переоценка найденных документов по совместному скору (запрос + документ) для повышения точности топ-N результатов.

**Файлы:**

| Файл | Описание |
|------|----------|
| `provider.go` | Интерфейс `Reranker` и типы `Document`, `RankedDocument` |
| `voyage.go` | Реализация через Voyage AI Rerank API |
| `adaptive.go` | Адаптивный обёртчик с оптимизацией |

### AdaptiveReranker

Умная обёртка над любым `Reranker`:

```
top документ имеет score > 0.95?
    ДА  → пропустить дорогой cross-encoder, вернуть как есть
    НЕТ → вызвать полный rerank
```

**Экономия:** при высокой уверенности векторного поиска (score ≥ 0.95) cross-encoder не вызывается — экономится время (~200-500ms) и деньги.

### Как настроить (Voyage AI)

В `.env`:

```
VOYAGE_API_KEY=pa-...
```

В `config/dev.yaml`:

```yaml
voyage:
  api_key: "${VOYAGE_API_KEY}"
  model_pro: "voyage-3"
  model_free: "voyage-3-lite"
```

### Ручное тестирование

```bash
cd backend
go test ./internal/reranker/... -v
```

Для интеграционного теста с реальным Voyage API:

```bash
VOYAGE_API_KEY=pa-... go test ./internal/reranker/... -v -run TestVoyage -integration
```

---

## 7. Схема БД: миграция 000032

**Файл:** `backend/db/migrations/000032_notebook_chunks_hierarchical.sql`

### Что добавлено

К таблице `notebook_chunks` добавлены 4 новых колонки:

| Колонка | Тип | Значение |
|---------|-----|----------|
| `level` | `INTEGER NOT NULL DEFAULT 3` | Уровень иерархии: 1=раздел, 2=абзац, 3=предложение |
| `parent_id` | `TEXT REFERENCES notebook_chunks(id)` | ID родительского чанка (NULL для L1) |
| `char_start` | `INTEGER NOT NULL DEFAULT 0` | Байтовое смещение начала в исходном документе |
| `char_end` | `INTEGER NOT NULL DEFAULT 0` | Байтовое смещение конца в исходном документе |

Добавлены индексы для быстрого поиска по уровню и родителю:

```sql
CREATE INDEX idx_notebook_chunks_parent_id ON notebook_chunks(parent_id);
CREATE INDEX idx_notebook_chunks_level ON notebook_chunks(level);
```

### Применение миграции

Миграция применяется **автоматически при запуске сервера**. Для ручного применения:

```bash
cd backend
goose -dir db/migrations sqlite3 ../storage/subtitles.db up
```

### Проверка

```bash
# Проверить, что колонки добавились
sqlite3 storage/subtitles.db ".schema notebook_chunks"
# Должны быть видны: level, parent_id, char_start, char_end

# Проверить индексы
sqlite3 storage/subtitles.db ".indexes notebook_chunks"
# Должны быть: idx_notebook_chunks_parent_id, idx_notebook_chunks_level
```

---

## 8. Конфигурация: Anthropic + Voyage AI

### Новые секции в конфиге

В `backend/internal/config/config.go` добавлены два новых блока конфигурации:

#### Anthropic

```yaml
# config/dev.yaml
anthropic:
  api_key: ""        # Задаётся через ANTHROPIC_API_KEY
  model: "claude-sonnet-4-6"
```

Переменные окружения:
- `ANTHROPIC_API_KEY` — API-ключ Anthropic
- `ANTHROPIC_MODEL` — переопределение модели

#### Voyage AI

```yaml
# config/dev.yaml
voyage:
  api_key: ""         # Задаётся через VOYAGE_API_KEY
  model_pro: "voyage-3"
  model_free: "voyage-3-lite"
```

Переменные окружения:
- `VOYAGE_API_KEY` — API-ключ Voyage AI
- `VOYAGE_MODEL_PRO` — модель для pro-пользователей
- `VOYAGE_MODEL_FREE` — модель для free-пользователей

### Ручная проверка конфига

```bash
cd backend

# Запуск с Anthropic
ANTHROPIC_API_KEY=sk-ant-... APP_ENV=DEV go run cmd/server/main.go cmd/server/setup.go

# Убедиться в логах, что провайдер инициализирован:
# "msg":"LLM provider registered","provider":"anthropic"
```

---

## 9. Smoke-тесты

**Расположение:** `backend/internal/tests/smoke/smoke_test.go`

### Что это

Автоматические тесты, которые покрывают **100% HTTP-маршрутов** бэкенда. Запускают настоящий бинарный сервер, сидируют тестовых пользователей в SQLite и делают HTTP-запросы ко всем эндпоинтам.

### Покрытие (~70 sub-тестов)

| Тест | Что проверяет |
|------|--------------|
| `TestHealth` | GET /health → 200 |
| `TestSwagger` | Swagger UI зарегистрирован |
| `TestPublicRoutes` | /list, /list2, /search, /view/*, /view/*/status |
| `TestAuth` | login, logout, refresh, profile, /me — с/без авторизации |
| `TestSubtitles` | Все /subtitles/* эндпоинты, 401 без токена |
| `TestSummaries` | Все /summaries/* эндпоинты, 401 без токена |
| `TestPromptTemplates` | CRUD /prompt-templates/ |
| `TestUserSettings` | /user/settings |
| `TestAPIUsage` | /usage/* |
| `TestYouTubePlaylist` | /youtube/* — 401 без токена |
| `TestBrowserTabs` | /browser-tabs/* — sync, latest |
| `TestNotebooks` | Полный CRUD: create→get→update→sources→chunks→summaries→delete |
| `TestRAG` | Все /rag/* — 401 или 404 при отключённом RAG |
| `TestWorkflows` | Все /workflows/* — 401 или 404 |
| `TestAdminRoutes` | /admin, /pool — 401/403/200 по роли |
| `TestRBACRoutes` | /admin/roles, /admin/permissions, /admin/users |
| `TestMiddlewareCoverage` | CORS preflight, невалидный JWT, rate limiter |
| `TestSubtitleFetchFlow` | Полный цикл: fetch → check status |

### Запуск

```bash
cd backend

# Запустить все smoke-тесты
go test ./internal/tests/smoke/... -v -timeout 180s

# Запустить один конкретный тест
go test ./internal/tests/smoke/... -v -timeout 60s -run TestAuth
go test ./internal/tests/smoke/... -v -timeout 60s -run TestNotebooks

# Тест завершается за ~2 секунды (сервер стартует, тесты выполняются, сервер останавливается)
```

### Что НЕ требуется для smoke-тестов

- **Qdrant** — RAG отключён в тестовом конфиге
- **Redis** — не нужен
- **OpenAI/Anthropic API** — не вызываются
- **Реальный YouTube** — DOWNSUB_STUB=1 мокирует загрузку
- **Google OAuth** — логин тестируется только на уровне маршрута

### Архитектурные особенности

- Сервер запускается с **отдельным конфигом** (минимальный `smoke-config.yaml` в `tmpdir`)
- HTTP и gRPC порты выбираются **динамически** (через `net.Listen(:0)`)
- **Двое тестовых пользователей** вставляются напрямую в SQLite: обычный (`role=user`) и администратор (`role=admin`)
- JWT-токены генерируются через `utils.GenerateAccessToken` с тестовым секретом
- Логи сервера пишутся в `server.log` в tmpdir (удобно для отладки)

---

## 10. Исправленные баги

В рамках той же итерации были исправлены критические и высокоприоритетные баги:

| # | Проблема | Файл | Исправление |
|---|----------|------|-------------|
| P0-1 | RLock при записи → deadlock | `status_service.go` | Заменён на `Lock()` |
| P0-2 | Хардкод admin/password | `middleware/admin.go` | `ADMIN_CREDS=login:pass` из env |
| P0-3 | `close of closed channel` | `worker/pool.go` | Правильная последовательность Stop/GracefulStop |
| P0-5 | Задача зависает в `pending` при ошибке | `subtitle_handler.go` | `SaveFailedSubtitle` при ошибке submit |
| P1-11 | Race condition при ротации refresh-токена | `handler/auth.go` | Атомарный CAS (`CompareAndSwapRefreshToken`) |
| P1-12 | Nil dereference в `buildHealTask` | `worker/pool.go` | Добавлена защитная проверка `if task == nil` |
| P2-15 | Пустые файлы субтитров сохранялись | `subtitle_content_service.go` | Проверка `len(content) == 0` перед сохранением |
| P2-18 | Path traversal в storage | `storage/service.go` | `safePath()` валидирует, что путь внутри корня |

Полный список — в `TODO.md`.

---

## Переменные окружения (сводная таблица)

| Переменная | Значение | Обязательна |
|-----------|---------|------------|
| `ANTHROPIC_API_KEY` | API-ключ Anthropic/Claude | Нет (LLM-роутер переключится на OpenAI) |
| `ANTHROPIC_MODEL` | Модель Claude | Нет (по умолчанию `claude-sonnet-4-6`) |
| `VOYAGE_API_KEY` | API-ключ Voyage AI | Нет (нужен для reranker и embedding) |
| `VOYAGE_MODEL_PRO` | Модель для pro-тира | Нет (по умолчанию `voyage-3`) |
| `VOYAGE_MODEL_FREE` | Модель для free-тира | Нет (по умолчанию `voyage-3-lite`) |
| `DOWNSUB_GRPC_PORT` | Порт gRPC сервера | Нет (по умолчанию `50051`) |

---

## Быстрая проверка всего сразу

```bash
cd backend

# 1. Сборка — убедиться, что всё компилируется
go build ./...

# 2. Юнит-тесты всех новых пакетов
go test ./pkg/chunker/... -v
go test ./internal/retrieval/... -v
go test ./internal/reranker/... -v
go test ./internal/llm/... -v

# 3. Smoke-тесты (полное HTTP-покрытие)
go test ./internal/tests/smoke/... -v -timeout 180s

# 4. Все тесты разом
go test ./... -timeout 300s
```

**Ожидаемый результат:** все тесты зелёные, `go build ./...` без ошибок.
