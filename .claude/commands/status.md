# Status Command

Check the current state of the DownSum project.

## Steps

1. **Git Status**
   ```bash
   git status
   git log --oneline -5
   ```

2. **Backend Status**
   - Check if server is running: `lsof -i :8080` or `lsof -i :8666`
   - Check health: `curl -s http://localhost:8080/health`

3. **Environment Check**
   - Verify `.env` file exists in backend/
   - Check required env vars are set (without showing values):
     - JWT_SECRET
     - GOOGLE_CLIENT_ID
     - OPENAI_API_KEY

4. **Database Status**
   - Check database file exists: `ls -la storage/subtitles.db`
   - Show table counts (if sqlite3 available)

5. **Dependencies**
   - Go: `go mod verify`
   - Node (if applicable): Check for outdated packages

## Output Format
```
=== DownSum Status ===
Git: [branch] - [last commit]
Server: [running/stopped] on port [8080/8666]
Database: [size] - [record counts]
Environment: [ok/missing vars]
```
