# Суммаризация: фронтенд‑интеграция с backend

Документ описывает, как фронтенду работать с суммаризацией субтитров на базе
`../backend/README.md`. Фокус: UI/UX, API‑контракты, состояния и порядок вызовов.

---

## 1) Как устроена суммаризация на бэкенде (сводка)

### Новый асинхронный пайплайн
- `POST /api/v1/summaries/create` — создание задачи суммаризации в worker pool.
- `GET /api/v1/summaries/{summary_id}/status` — статус выполнения.
- `GET /api/v1/summaries/{summary_id}/content` — готовый текст.
- Результат сохраняется в `storage/{videoID}/summaries/{summaryID}.txt` и таблицу `summaries`.

### Авто‑суммаризация при `fetch`
- `GET /api/v1/fetch/{url}` может автоматически запускать суммаризацию.
- Если нужно отключить авто‑summary — добавить `skip_summary=true` в query.

### Legacy
- `GET /api/v1/view/{videoID}/summary` — читает `summary_common.txt`.
- Использовать как fallback, если новый пайплайн недоступен.

---

## 2) Ключевые требования к данным на фронтенде

Новый API работает по `summary_id`, а создание summary требует **`subtitle_id`**.
Текущие данные на фронте используют `videoId`, этого недостаточно.

Рекомендуемые поля:

```ts
type SubtitleData = {
  videoId: string;
  subtitleId?: number;       // обязателен для POST /summaries/create
  summaryId?: number;         // нужен для status/content
  summaryStatus?: {
    state?: string;           // queued | running | completed | error (ожидаемо)
    progress?: number;        // 0..100
  };
  summary?: string;
  ...
};
```

Если `subtitle_id` не приходит в list/search — нужен отдельный endpoint или
изменение ответа API.

---

## 3) API‑контракты (для фронтенда)

### 3.1. Создать summary
`POST /api/v1/summaries/create`

Body (пример из README):
```json
{
  "subtitle_id": 123,
  "template_id": 1,
  "language": "en",
  "provider": "openrouter",
  "model": "google/gemma-2-9b-it:free"
}
```

Примечания:
- `provider` и `model` можно не передавать (берутся дефолты из config).
- `template_id` должен существовать (обычно `1`).
- `language` желательно передавать, если известен.

Ожидаемый ответ (не описан в README): фронту нужен `summary_id`.
Нужно подтвердить формат ответа в бэкенде.

---

### 3.2. Статус summary
`GET /api/v1/summaries/{summary_id}/status`

Ожидаемо (проверьте в коде):
```json
{
  "state": "queued|running|completed|error",
  "progress": 0
}
```

---

### 3.3. Контент summary
`GET /api/v1/summaries/{summary_id}/content`

Ответ: plain text.

---

### 3.4. Legacy fallback
`GET /api/v1/view/{videoID}/summary`

Ответ: `summary_common.txt` (plain text).

---

## 4) UX и сценарии на фронте

### 4.1. Кнопка Summary (в карточке видео)
Состояния:
- **Ready** — summary готова, открываем модалку.
- **Generating** — показываем прогресс (state/progress).
- **Missing** — кнопка “Generate Summary”.

Алгоритм:
1) Если есть `summaryId` и `summaryStatus.state === "completed"` → открыть контент.
2) Если есть `summaryId`, но состояние не финальное → продолжить polling.
3) Если `summaryId` нет → вызвать `/summaries/create`.

---

### 4.2. Создание summary
1) Проверить, что есть `subtitle_id`.
2) `POST /summaries/create` с `template_id=1` и `language`.
3) Сохранить `summary_id` в `SubtitleData`.
4) Запустить polling статуса summary.

---

### 4.3. Polling summary
Частота: 2–3 секунды.
Завершение:
- `completed` → забираем `/content`, сохраняем `summary` и показываем.
- `error` → показываем ошибку и кнопку retry.

---

### 4.4. Открытие summary
При открытии:
- Если `summaryId` есть → `GET /summaries/{id}/content`.
- Если нет → fallback `/view/{videoID}/summary`.

---

## 5) Ошибки и UX‑сообщения

Рекомендуемые кейсы:
- `subtitle_id` отсутствует → “Subtitle ID отсутствует. Нужен для summary.”
- `summaries/create` отказал (AI ключи не настроены) → “Summary недоступна.”
- `status`/`content` недоступны → “Ошибка сети, попробуйте ещё раз.”

---

## 6) Аутентификация

Если summary‑эндпоинты защищены:
- Добавить `credentials: "include"` на все summary‑запросы.
- При 401 — дергать `/auth/refresh`, затем повторять запрос.

---

## 7) Рекомендуемая архитектура на фронте

### Хуки
- `use-summary-actions`: create/status/content (+ retry/abort).
- `use-summary-status-poller`: polling summary статусов.

### Компоненты
- `SummaryButton` внутри карточки:
  - решает, что показать (Generate / Progress / Open).
- `SummaryModal`: отображает summary текст, состояние loading/error.

---

## 8) Fallback и совместимость

- Новый пайплайн должен быть **по умолчанию**.
- Legacy `/view/{videoID}/summary` использовать как резервный путь.

---

## 9) Checklist для валидации

- [ ] `subtitle_id` есть в данных списка.
- [ ] `POST /summaries/create` возвращает `summary_id`.
- [ ] Статус корректно обновляется.
- [ ] Контент открывается и отображается.
- [ ] Ошибки показываются в UI, не только в консоли.

