# Cleanup Checklist for the DownSum Project

## Completed Changes

### [x] 1. Remove duplicate Python virtual environments
- `backend/lib/` - removed (~150-200 MB)
- `venv/` - removed (~150-200 MB)
- **Result:** ~300-400 MB saved

### [x] 2. Remove Python cache directories
- All `__pycache__/` directories removed
- All `*.pyc` and `*.pyo` files removed
- **Result:** ~50-100 MB saved

### [x] 3. Remove old database
- `backend/data/subtitles_old.db` removed (725 KB)

### [x] 4. Remove old Python script (without retry)
- `backend/short-en.py` removed
- In use: `backend/short-en-retry.py` and `backend/main.py`

### [x] 5. Remove German script
- `backend/short-de.py` removed

### [x] 6. Remove file with typo (main.pyy)
- `backend/main.pyy` removed from git

**Total savings: ~350-500 MB**

---

## Remaining Critical Changes

### [ ] 7. Remove unused Go files

**What to remove:**
- `backend/short_en.go`
- `backend/short_en_test.go`

**Command:**
```bash
rm backend/short_en.go backend/short_en_test.go
```

**Why:** Not imported anywhere in the code; appears to be a failed experiment porting Python to Go.

---

### [ ] 8. Remove compiled Go binary

**What to remove:**
- `backend/short_en_bin`

**Command:**
```bash
rm backend/short_en_bin
```

**Why:** Temporary build artifact; should not be in the repository.

---

## Recommended Changes

### [ ] 9. Remove storage from the git repository

**What to do:**
- Add `storage/` to .gitignore
- Remove from git (but keep locally)

**Command:**
```bash
echo "storage/" >> .gitignore
git rm -r --cached storage/
```

**Why:** This is user data (95 MB, 678 directories) and should not be in the repository.

**Warning:** Files will remain locally but will be removed from git history.

**Potential git savings:** 95 MB

---

### [ ] 10. Move utility scripts to tools/

**What to move:**
- `encrypt_post_token.py` (if present in root)
- `backend/encrypt_post_token.py`
- `backend/test-retry.py`

**Destination:** `tools/`

**Command:**
```bash
mkdir -p tools
mv encrypt_post_token.py tools/ 2>/dev/null
mv backend/encrypt_post_token.py tools/ 2>/dev/null
mv backend/test-retry.py tools/
```

**Why:** Better organization; these are dev utilities, not production code.

---

### [ ] 11. Add worker data to .gitignore

**What to do:**
- Add `backend/internal/worker/data/` to .gitignore

**Command:**
```bash
echo "backend/internal/worker/data/" >> .gitignore
git rm -r --cached backend/internal/worker/data/ 2>/dev/null
```

**Why:** Test data that should not be in the repository.

---

## Optional Improvements

### [ ] 12. Update .gitignore (comprehensive)

**What to add:**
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

**Command:**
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

**Why:** Prevents temporary files from being added in the future.

---

### [ ] 13. Remove empty untracked directories

**What to check:**
```bash
# View empty directories
find storage/ -type d -empty 2>/dev/null | head -20
```

**Why:** There may be empty folders left over from deleted videos.

---

## Summary Statistics

| Category | Status | Space Saved |
|----------|--------|-------------|
| Python venv duplicates | Done | ~300-400 MB |
| __pycache__ | Done | ~50-100 MB |
| Old files (py, db) | Done | ~1 MB |
| Go files (remaining) | Pending | ~1 MB |
| Storage (from git) | Recommended | 95 MB* |
| **Completed** | **6/13** | **~350-500 MB** |
| **Potential** | **7/13** | **+96 MB** |

*\* Files will remain locally but will not be in git*

---

## Commands to Verify After Cleanup

```bash
# Check repository size
du -sh .git

# Check working directory size
du -sh .

# Verify venv works
source .venv/bin/activate
python --version
pip list

# Verify backend builds
cd backend && go test ./... && cd ..

# Verify frontend builds
cd frontend && npm install && npm run build && cd ..
```

---

## Important Notes

1. **Backup:** Make a commit of the current state before deleting anything.
2. **Storage:** Item #9 removes storage from git only; files remain locally.
3. **Venv:** The main `.venv/` environment is preserved and working correctly.
4. **Git history:** Full removal of storage from git history requires `git filter-branch` or BFG.
