# Lint Command

Run linters and formatters for the DownSum project.

## Steps

1. **Go Backend**
   ```bash
   cd backend

   # Format code
   gofmt -w .
   goimports -w . (if available)

   # Run linter
   golangci-lint run
   ```

2. **TypeScript Frontend**
   ```bash
   cd frontend

   # Format code
   npx prettier --write .

   # Run linter
   npx eslint . --fix

   # Type check
   npx tsc --noEmit
   ```

3. **Python Scripts**
   ```bash
   cd scripts

   # Format and lint
   ruff format .
   ruff check --fix .
   ```

4. **Report issues**
   - List any unfixable issues
   - Suggest manual fixes if needed

## Quick Fix Commands
- Go format: `gofmt -w backend/`
- Go lint: `cd backend && golangci-lint run`
- TS format: `cd frontend && npx prettier --write .`
- Python format: `ruff format scripts/`
