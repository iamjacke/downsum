# Интеграция shadcn/ui

Проект уже использует UI-примитивы из `shadcn/ui` внутри `components/ui/`. Чтобы работать с этим набором компонентов дальше:

1. **Установи CLI** (сделано): команда `npm add -D shadcn` добавляет утилиту, а скрипт `npm run shadcn` проксирует вызовы (например `npm run shadcn -- add dialog`).
2. **Конфиг `components.json`** описывает пути к Tailwind и aliases (`tailwind.config.ts`, `style.css`, `components`, `lib`, `hooks`). Обновлять его обязательно, если меняешь структуру.
3. **Tailwind** теперь билдится из `tailwind.config.ts`; в плагине используется `@tailwindcss/typography`, а конфиг экспортируется через `export default`.
4. **Добавить новый компонент**:
   - `npm run shadcn -- add accordion`
   - CLI положит файлы в `components/ui/accordion.tsx` и `components/ui/accordion.css`, обновив `components.json`.
5. **После генерации** запусти `npm run build` + `npm run test:smoke`, чтобы убедиться, что все импорты корректны.
6. **При необходимости** вручную адаптируй alias-импорты (например `import { Button } from "@/components/ui/button"`).

Если потребуется кастомизация темы, обновляй `tailwind.config.ts` и `style.css` — CLI уже смотрит именно на эти файлы.
