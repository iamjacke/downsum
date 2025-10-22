# Система повторных попыток для DownSum

Этот документ описывает систему обработки сетевых ошибок и таймаутов при загрузке субтитров.

## Проблема

Система может сталкиваться с сетевыми ошибками при загрузке субтитров:
```
Read timed out
Connection refused
Network is unreachable
```

## Решение

### Go-клиент с встроенной логикой повторных попыток

#### Основные методы:

##### `GetSubtitleGoOutputWithRetry`
```go
func (s *SubtitleContentService) GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error)
```

- Использует встроенный Go-клиент downsub
- Автоматически повторяет попытки для сетевых ошибок
- Увеличивает задержку между попытками (30с, 60с, 90с)
- Логирует все попытки и результаты

##### `shouldRetryError`
```go
func (s *SubtitleContentService) shouldRetryError(err error) bool
```

Определяет, какие ошибки стоит повторять:
- `Read timed out`
- `timeout`
- `connection refused`
- `network is unreachable`
- `no route to host`
- `connection reset`
- `broken pipe`
- `context deadline exceeded`

### 2. Обновленный Worker

Worker использует `GetSubtitleGoOutputWithRetry` для надежной загрузки:

```go
// Получаем pyOut с повторными попытками для сетевых ошибок
pyOut, err := h.subtitleSvc.GetSubtitleGoOutputWithRetry(ctx, videoID, 3)
```

## Конфигурация

### dev.yaml
```yaml
# YouTube settings
youtube:
  max_retries: 3
  base_timeout: 30
  retry_backoff: 30
```

## Тестирование

### Запуск тестов Go сервиса:
```bash
cd backend && go test ./internal/service -v -run TestGetSubtitleGoOutputWithRetry
```

### Тесты проверяют:
1. **Базовый случай**: Работа с валидным video ID
2. **Повторные попытки**: Автоматическое восстановление после сетевых ошибок
3. **Обработка ошибок**: Корректная обработка невалидных данных

## Мониторинг

### Логи Go сервиса:
```
INFO    повторная попытка получения pyOut (downsub)    {"videoID": "7Oi5h2RNa0Q", "attempt": 1, "error": "Read timed out"}
INFO    pyOut успешно получен после повторной попытки (downsub)    {"videoID": "7Oi5h2RNa0Q", "attempts": 2}
```

## Преимущества

1. **Надежность**: Автоматическое восстановление после временных сетевых проблем
2. **Мониторинг**: Детальное логирование всех попыток
3. **Гибкость**: Настраиваемое количество попыток и задержки
4. **Нативная реализация**: Полностью на Go, без внешних зависимостей
5. **Умная логика**: Повторяются только сетевые ошибки, не логические

## Использование

### Рекомендуемый подход:
Всегда используйте `GetSubtitleGoOutputWithRetry` вместо `GetSubtitleGoOutput` для лучшей надежности:

```go
pyOut, err := subtitleSvc.GetSubtitleGoOutputWithRetry(ctx, videoID, 3)
if err != nil {
    return fmt.Errorf("failed to fetch subtitle: %w", err)
}
```
