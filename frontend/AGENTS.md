# Repository Guidelines

## Project Structure & Module Organization
The root package is a Vite + React extension UI. Key entry points are `main.tsx` and
`popup.tsx`. Core UI lives in `components/` (feature components) and `components/ui/`
(shared UI primitives). Shared utilities are in `lib/`, typed constants in
`constants.ts`, and shared types in `types.ts`. Styles are split between
`style.css` and Tailwind helpers in `styles/uiClasses.ts`. Build output lands in
`dist/` and is generated.

This repo also contains standalone Next.js apps in `web/`, `ssr/`, and
`ssr-pages/`. Each has its own `package.json`, `src/`, and `public/`, and should be
treated as separate apps with their own commands.

## Build, Test, and Development Commands
Root (extension UI):
- `npm run dev`: start the Vite dev server for the extension UI.
- `npm run build`: production build into `dist/`.
- `npm run build-ext`: build the extension bundle using `vite.extension.config.ts`.
- `npm run preview`: serve the built assets locally.

Sub-apps (`web/`, `ssr/`, `ssr-pages/`):
- `npm run dev`: Next.js dev server (Turbopack).
- `npm run build` / `npm run start`: production build and run.
- `npm run lint`: run Next.js ESLint checks.

## Coding Style & Naming Conventions
Use TypeScript + React conventions and follow existing formatting: 2-space
indentation and double quotes. Component files in `components/` use PascalCase
(`SubtitleModal.tsx`), while `components/ui/` uses kebab-case (`button.tsx`).
Hooks live in `hooks/` and are prefixed with `use-` (`use-is-dark.ts`). Tailwind
CSS is configured in `tailwind.config.js`; prefer utility classes over bespoke CSS
unless the pattern is reused.

## Testing Guidelines
No automated test runner is configured in this repo. Validate changes via manual
checks and `npm run lint` in the Next.js sub-apps. If you add tests, document the
framework and commands here and add scripts to the relevant `package.json`.

## Commit & Pull Request Guidelines
Commit messages use Conventional Commits (for example: `fix: ...`,
`test: ...`, `refactor: ...`). PRs should include a short summary, a linked issue
when applicable, and screenshots or GIFs for UI changes (extension popup and/or
Next.js pages). Call out any config or build script changes and how to verify
them.
