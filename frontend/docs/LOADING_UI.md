# Loading UI

This project uses a single reusable loading panel for search and list refresh
states to avoid flicker and keep feedback consistent.

Usage:

```tsx
import { LoadingPanel } from "@/components/ui/loading-panel";

<LoadingPanel
  title="Ведётся поиск субтитров"
  message="Мы обращаемся к API и покажем результат сразу, как только он будет готов."
/>;
```

Notes:
- `LoadingPanel` is a presentational component (no business logic).
- Keep text short; the panel is designed for the extension popup width.
- Prefer this component over ad-hoc loaders so behavior stays consistent.
