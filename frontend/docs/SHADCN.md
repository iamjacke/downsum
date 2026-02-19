# shadcn/ui Integration

The project already uses UI primitives from `shadcn/ui` inside `components/ui/`. To continue working with this component set:

1. **Install CLI** (already done): the command `npm add -D shadcn` adds the utility, and the `npm run shadcn` script proxies calls (e.g. `npm run shadcn -- add dialog`).
2. **`components.json` config** describes paths to Tailwind and aliases (`tailwind.config.ts`, `style.css`, `components`, `lib`, `hooks`). It must be updated if you change the project structure.
3. **Tailwind** is now built from `tailwind.config.ts`; the plugin uses `@tailwindcss/typography`, and the config is exported via `export default`.
4. **Add a new component**:
   - `npm run shadcn -- add accordion`
   - The CLI will place files in `components/ui/accordion.tsx` and `components/ui/accordion.css`, updating `components.json`.
5. **After generation**, run `npm run build` + `npm run test:smoke` to verify all imports are correct.
6. **If needed**, manually adapt alias imports (e.g. `import { Button } from "@/components/ui/button"`).

If theme customization is required, update `tailwind.config.ts` and `style.css` — the CLI already reads exactly those files.
