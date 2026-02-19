# Summarization: Frontend Integration with Backend

This document describes how the frontend should work with subtitle summarization based on
`../backend/README.md`. Focus: UI/UX, API contracts, states, and call order.

---

## 1) How Summarization Works on the Backend (Summary)

### New Async Pipeline
- `POST /api/v1/summaries/create` — create a summarization task in the worker pool.
- `GET /api/v1/summaries/{summary_id}/status` — execution status.
- `GET /api/v1/summaries/{summary_id}/content` — the finished text.
- Result is saved to `storage/{videoID}/summaries/{summaryID}.txt` and the `summaries` table.

### Auto-Summarization on `fetch`
- `GET /api/v1/fetch/{url}` can automatically trigger summarization.
- To disable auto-summary — add `skip_summary=true` to the query string.

### Legacy
- `GET /api/v1/view/{videoID}/summary` — reads `summary_common.txt`.
- Use as a fallback if the new pipeline is unavailable.

---

## 2) Key Data Requirements on the Frontend

The new API works by `summary_id`, and creating a summary requires a **`subtitle_id`**.
Current frontend data uses `videoId`, which is insufficient.

Recommended fields:

```ts
type SubtitleData = {
  videoId: string;
  subtitleId?: number;       // required for POST /summaries/create
  summaryId?: number;         // needed for status/content
  summaryStatus?: {
    state?: string;           // queued | running | completed | error (expected)
    progress?: number;        // 0..100
  };
  summary?: string;
  ...
};
```

If `subtitle_id` is not returned in list/search responses — a separate endpoint or
a change to the API response is needed.

---

## 3) API Contracts (for Frontend)

### 3.1. Create Summary
`POST /api/v1/summaries/create`

Body (example from README):
```json
{
  "subtitle_id": 123,
  "template_id": 1,
  "language": "en",
  "provider": "openrouter",
  "model": "google/gemma-2-9b-it:free"
}
```

Notes:
- `provider` and `model` are optional (defaults from config are used if omitted).
- `template_id` must exist (usually `1`).
- `language` should be provided when known.

Expected response (not described in README): the frontend needs a `summary_id`.
Confirm the response format in the backend code.

---

### 3.2. Summary Status
`GET /api/v1/summaries/{summary_id}/status`

Expected (verify in code):
```json
{
  "state": "queued|running|completed|error",
  "progress": 0
}
```

---

### 3.3. Summary Content
`GET /api/v1/summaries/{summary_id}/content`

Response: plain text.

---

### 3.4. Legacy Fallback
`GET /api/v1/view/{videoID}/summary`

Response: `summary_common.txt` (plain text).

---

## 4) UX and Frontend Scenarios

### 4.1. Summary Button (in video card)
States:
- **Ready** — summary is available, open the modal.
- **Generating** — show progress (state/progress).
- **Missing** — show "Generate Summary" button.

Algorithm:
1) If `summaryId` exists and `summaryStatus.state === "completed"` → open content.
2) If `summaryId` exists but state is not final → continue polling.
3) If no `summaryId` → call `/summaries/create`.

---

### 4.2. Creating a Summary
1) Verify that `subtitle_id` is available.
2) `POST /summaries/create` with `template_id=1` and `language`.
3) Save `summary_id` in `SubtitleData`.
4) Start polling the summary status.

---

### 4.3. Polling Summary Status
Frequency: 2–3 seconds.
Completion:
- `completed` → fetch `/content`, save `summary`, and display.
- `error` → show error and retry button.

---

### 4.4. Opening a Summary
On open:
- If `summaryId` exists → `GET /summaries/{id}/content`.
- Otherwise → fallback to `/view/{videoID}/summary`.

---

## 5) Errors and UX Messages

Recommended cases:
- `subtitle_id` is missing → "Subtitle ID is missing. Required for summary."
- `summaries/create` failed (AI keys not configured) → "Summary unavailable."
- `status`/`content` unreachable → "Network error, please try again."

---

## 6) Authentication

If summary endpoints are protected:
- Add `credentials: "include"` to all summary requests.
- On 401 — call `/auth/refresh`, then retry the request.

---

## 7) Recommended Frontend Architecture

### Hooks
- `use-summary-actions`: create/status/content (+ retry/abort).
- `use-summary-status-poller`: polling summary statuses.

### Components
- `SummaryButton` inside the video card:
  - decides what to show (Generate / Progress / Open).
- `SummaryModal`: displays summary text, loading/error state.

---

## 8) Fallback and Compatibility

- The new pipeline should be the **default**.
- Legacy `/view/{videoID}/summary` used as a fallback path.

---

## 9) Validation Checklist

- [ ] `subtitle_id` is present in list data.
- [ ] `POST /summaries/create` returns `summary_id`.
- [ ] Status updates correctly.
- [ ] Content opens and displays.
- [ ] Errors are shown in the UI, not just in the console.
