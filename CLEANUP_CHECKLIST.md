# Checklist для очистки проекта DownSum

## ✅ Выполненные изменения

### [x] 1. Удалить дублирующиеся Python virtual environments
- `backend/lib/` - удалено (~150-200 MB)
- `venv/` - удалено (~150-200 MB)
- **Результат:** Экономия ~300-400 MB

### [x] 2. Удалить Python cache директории
- Все `__pycache__/` директории удалены
- Все `*.pyc` и `*.pyo` файлы удалены
- **Результат:** Экономия ~50-100 MB

### [x] 3. Удалить старую базу данных
- `backend/data/subtitles_old.db` удалена (725 KB)

### [x] 4. Удалить старый Python скрипт (без retry)
- `backend/short-en.py` удален
- Используется: `backend/short-en-retry.py` и `backend/main.py`

### [x] 5. Удалить немецкий скрипт
- `backend/short-de.py` удален

### [x] 6. Удалить файл с опечаткой (main.pyy)
- `backend/main.pyy` удален из git

**Общая экономия: ~350-500 MB**

---

## 🔴 Оставшиеся критичные изменения

### [ ] 7. Удалить неиспользуемые Go файлы

**Что удалить:**
- `backend/short_en.go`
- `backend/short_en_test.go`

**Команда:**
```bash
rm backend/short_en.go backend/short_en_test.go
```

**Почему:** Не импортируются нигде в коде, похоже на неудачный эксперимент с портированием Python на Go

---

### [ ] 8. Удалить скомпилированный Go бинарник

**Что удалить:**
- `backend/short_en_bin`

**Команда:**
```bash
rm backend/short_en_bin
```

**Почему:** Временный артефакт сборки, не должен быть в репозитории

---

## 🟡 Рекомендуемые изменения

### [ ] 9. Убрать storage из git репозитория

**Что сделать:**
- Добавить `storage/` в .gitignore
- Удалить из git (но сохранить локально)

**Команда:**
```bash
echo "storage/" >> .gitignore
git rm -r --cached storage/
```

**Почему:** Это пользовательские данные (95 MB, 678 директорий), не должны быть в репозитории

**⚠️ Внимание:** Файлы останутся локально, но будут удалены из git истории

**Потенциальная экономия в git:** 95 MB

---

### [ ] 10. Переместить утилитарные скрипты в tools/

**Что переместить:**
- `encrypt_post_token.py` (если есть в корне)
- `backend/encrypt_post_token.py`
- `backend/test-retry.py`

**Куда:** `tools/`

**Команда:**
```bash
mkdir -p tools
mv encrypt_post_token.py tools/ 2>/dev/null
mv backend/encrypt_post_token.py tools/ 2>/dev/null
mv backend/test-retry.py tools/
```

**Почему:** Лучшая организация, это dev утилиты, не production код

---

### [ ] 11. Добавить worker data в .gitignore

**Что сделать:**
- Добавить `backend/internal/worker/data/` в .gitignore

**Команда:**
```bash
echo "backend/internal/worker/data/" >> .gitignore
git rm -r --cached backend/internal/worker/data/ 2>/dev/null
```

**Почему:** Тестовые данные, не должны быть в репозитории

---

## 🟢 Опциональные улучшения

### [ ] 12. Обновить .gitignore (комплексно)

**Что добавить:**
```gitignore
# Python bytecode and cache
__pycache__/
*.py[cod]
*$py.class
backend/lib/
venv/

# User data and storage
storage/
backend/internal/worker/data/

# Binary outputs
backend/short_en_bin
backend/app

# Old databases
backend/data/subtitles_old.db
```

**Команда:**
```bash
cat >> .gitignore << 'EOF'

# Python bytecode and cache
__pycache__/
*.py[cod]
*$py.class
backend/lib/
venv/

# User data and storage
storage/
backend/internal/worker/data/

# Binary outputs
backend/short_en_bin
backend/app

# Old databases
backend/data/subtitles_old.db
EOF
```

**Почему:** Предотвратит добавление временных файлов в будущем

---

### [ ] 13. Удалить пустые untracked директории

**Что проверить:**
```bash
# Посмотреть пустые директории
find storage/ -type d -empty 2>/dev/null | head -20
```

**Почему:** Могут быть пустые папки от удаленных видео

---

## 📊 Итоговая статистика

| Категория | Статус | Экономия места |
|-----------|--------|----------------|
| Python venv дубликаты | ✅ Выполнено | ~300-400 MB |
| __pycache__ | ✅ Выполнено | ~50-100 MB |
| Старые файлы (py, db) | ✅ Выполнено | ~1 MB |
| Go файлы (осталось) | ⏳ Ожидает | ~1 MB |
| Storage (из git) | ⏳ Рекомендуется | 95 MB* |
| **Выполнено** | **6/13** | **~350-500 MB** |
| **Потенциал** | **7/13** | **+96 MB** |

*\* Файлы останутся локально, но не будут в git*

---

## 🔍 Команды для проверки после очистки

```bash
# Проверить размер репозитория
du -sh .git

# Проверить размер рабочей директории
du -sh .

# Проверить, что venv работает
source .venv/bin/activate
python --version
pip list

# Проверить, что backend собирается
cd backend && go test ./... && cd ..

# Проверить, что frontend собирается
cd frontend && npm install && npm run build && cd ..
```

---

## ⚠️ Важные замечания

1. **Backup:** Перед удалением сделайте коммит текущего состояния
2. **Storage:** Пункт #9 удаляет storage только из git, локально файлы останутся
3. **Venv:** Основное окружение `.venv/` сохранено и работает корректно
4. **Git history:** Для полной очистки storage из истории git потребуется `git filter-branch` или BFG
