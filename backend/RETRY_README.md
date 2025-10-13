# Система повторных попыток для DownSum

Этот документ описывает улучшения, внесенные в систему для обработки сетевых ошибок и таймаутов.

## Проблема

Исходная система сталкивалась с ошибками таймаута при выполнении Python скрипта:
```
requests.exceptions.ReadTimeout: HTTPSConnectionPool(host='get.downsub.com', port=443): Read timed out. (read timeout=30)
```

## Решение

### 1. Улучшенный Python скрипт (`short-en-retry.py`)

Новый скрипт включает:
- Логику повторных попыток с экспоненциальным backoff
- Увеличение таймаута с каждой попыткой
- Логирование попыток в stderr
- Обработку различных типов сетевых ошибок

#### Использование:
```bash
# Базовое использование
python3 short-en-retry.py 7Oi5h2RNa0Q

# С настройкой количества повторных попыток
python3 short-en-retry.py 7Oi5h2RNa0Q --retries 5

# С кастомным ключом шифрования
python3 short-en-retry.py 7Oi5h2RNa0Q --key "custom_key"
```

#### Особенности:
- **Экспоненциальный backoff**: 1с, 2с, 4с между попытками
- **Увеличение таймаута**: 30с, 60с, 120с для каждой попытки
- **Логирование**: Все попытки логируются в stderr
- **JSON вывод**: Результат выводится в формате JSON для Go сервиса

### 2. Улучшенный Go сервис

#### Новые методы:

##### `GetSubtitlePyOutputWithRetry`
```go
func (s *SubtitleContentService) GetSubtitlePyOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error)
```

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

### 3. Обновленный Worker

Worker теперь использует `GetSubtitlePyOutputWithRetry` вместо `GetSubtitlePyOutput`:

```go
// Получаем pyOut с повторными попытками для сетевых ошибок
pyOut, err := h.subtitleSvc.GetSubtitlePyOutputWithRetry(ctx, videoID, 3)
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

### Запуск тестов Python скрипта:
```bash
python3 test-retry.py
```

### Тесты проверяют:
1. **Базовый случай**: Работа с валидным video ID
2. **Настройка повторных попыток**: Работа с кастомным количеством попыток
3. **Обработка ошибок**: Корректная обработка невалидных данных

## Мониторинг

### Логи Go сервиса:
```
INFO    повторная попытка получения pyOut    {"videoID": "7Oi5h2RNa0Q", "attempt": 1, "error": "Read timed out"}
INFO    pyOut успешно получен после повторной попытки    {"videoID": "7Oi5h2RNa0Q", "attempts": 2}
```

### Логи Python скрипта (stderr):
```
[ℹ️] Попытка 1/3, таймаут: 30с
[⚠️] Таймаут на попытке 1: Read timed out
[⏳] Ожидание 1с перед следующей попыткой...
[ℹ️] Попытка 2/3, таймаут: 60с
```

## Преимущества

1. **Надежность**: Автоматическое восстановление после временных сетевых проблем
2. **Мониторинг**: Детальное логирование всех попыток
3. **Гибкость**: Настраиваемое количество попыток и задержки
4. **Обратная совместимость**: Старые методы продолжают работать
5. **Умная логика**: Повторяются только сетевые ошибки, не логические

## Миграция

### Для существующих пользователей:
1. Заменить вызовы `GetSubtitlePyOutput` на `GetSubtitlePyOutputWithRetry`
2. Обновить Python скрипт на `short-en-retry.py`
3. Настроить конфигурацию в `dev.yaml`

### Для новых проектов:
Использовать новые методы по умолчанию для лучшей надежности.
