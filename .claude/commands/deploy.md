# Deploy Command

Automate the full deployment workflow for DownSum.

## Steps

1. **Check current state**
   - Run `git status` to see changes
   - Run `git diff --stat` to understand scope of changes

2. **Run tests for affected code**
   - If Go files changed: `cd backend && go test ./...`
   - If TypeScript files changed: `cd frontend && npm test` (if tests exist)
   - If tests fail, STOP and report the failures

3. **Lint check**
   - For Go: `cd backend && golangci-lint run` (if available)
   - Report any critical issues

4. **Stage and commit**
   - Stage relevant files (not `.env`, credentials, or large binaries)
   - Create commit with conventional commit message based on changes:
     - `feat:` for new features
     - `fix:` for bug fixes
     - `refactor:` for code improvements
     - `docs:` for documentation
     - `chore:` for maintenance
   - Commit message should explain WHY, not just WHAT

5. **Push to remote**
   - Push to current branch: `git push`
   - If on feature branch, suggest creating PR

6. **Verify deployment** (if pushing to main)
   - Wait 10 seconds for deployment to start
   - Check health endpoint: `curl -s https://downsum-production.up.railway.app/health`
   - Report deployment status

7. **Report summary**
   - Files changed
   - Commit hash
   - Deployment status
   - Any warnings or issues

## Important Notes
- NEVER commit `.env` files or credentials
- NEVER force push to main
- If tests fail, fix them before deploying
- If unsure about changes, ask before committing
