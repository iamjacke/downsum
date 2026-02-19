# Loading UI

This project uses a single reusable loading panel for search and list refresh
states to avoid flicker and keep feedback consistent.

Usage:

```tsx
import { LoadingPanel } from "@/components/ui/loading-panel";

<LoadingPanel
  title="Searching for subtitles"
  message="We are contacting the API and will show the result as soon as it is ready."
/>;
```

Notes:
- `LoadingPanel` is a presentational component (no business logic).
- Keep text short; the panel is designed for the extension popup width.
- Prefer this component over ad-hoc loaders so behavior stays consistent.
