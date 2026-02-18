set dotenv-path := "backend/.env"

# ==== CONFIG ====

SRC_DIR := "frontend"
EXT_DIR := "extension"
BACKEND_DIR := "backend"

# ==== FRONTEND ====

# Build the Vite frontend for production (clean install + build)
build-frontend:
    cd {{SRC_DIR}} && npm cache clean --force && npm install && npm run build
    echo "✅ Frontend built successfully."

# Start Vite dev server with hot reload
dev-frontend:
    cd {{SRC_DIR}} && npm run dev

# ==== EXTENSION ====

# Build Chrome Extension assets from Vite frontend
build-extension:
    cd {{SRC_DIR}} && npm run build && npm run build-ext
    echo "🔌 Chrome Extension assets copied to {{EXT_DIR}}/"

# Remove all built extension files (html, js, css)
clean-extension:
    rm -rf {{EXT_DIR}}/*.html {{EXT_DIR}}/*.js {{EXT_DIR}}/*.css
    echo "🧹 Extension build cleaned."

# Watch frontend changes and rebuild extension automatically
watch-extension:
    echo "👀 Watching {{SRC_DIR}}... Press Ctrl+C to stop."
    fswatch -o {{SRC_DIR}} | xargs -n1 -I{} just build-extension

# ==== BACKEND ====

# Run all Go backend tests
backend-test:
    cd {{BACKEND_DIR}} && go test ./...

# Format all Go source files with gofmt
fmt-backend:
    cd {{BACKEND_DIR}} && gofmt -w $(find . -name '*.go' -type f)

# Install air (hot-reload tool) if not present
ensure-air:
    if ! command -v air >/dev/null 2>&1; then \
      echo "air not found, installing..."; \
      go install github.com/air-verse/air@latest; \
      echo "✅ air installed."; \
    else \
      echo "✅ air already installed."; \
    fi

# Install swag (Swagger generator) if not present
ensure-swag:
    if ! command -v swag >/dev/null 2>&1; then \
      echo "swag not found, installing..."; \
      go install github.com/swaggo/swag/cmd/swag@latest; \
      echo "✅ swag installed."; \
    else \
      echo "✅ swag already installed."; \
    fi

# Generate Swagger/OpenAPI documentation from Go annotations
generate-swagger: ensure-swag
    cd {{BACKEND_DIR}} && swag init -g main.go -o docs

# Run Go backend server (single run, no hot-reload)
dev-backend:
    cd {{BACKEND_DIR}} && APP_ENV=DEV go run ./cmd/server

# Run Go backend with hot-reload using air (restarts on code changes)
watch-backend: ensure-air
    cd {{BACKEND_DIR}} && APP_ENV=DEV air -c .air.toml

# ==== COMBINED DEV ====

# Start full dev environment: backend (hot-reload) + frontend (Vite)
dev:
    echo "🚀 Starting local Go server + frontend watcher..."
    just watch-backend &
    just dev-frontend

# ==== PRODUCTION ====

# Build frontend for Railway deployment
build-prod:
    echo "🔧 Preparing production build for Railway..."
    just build-frontend
    echo "🚢 Railway build ready. Make sure Dockerfile and railway.json are set up."

# Build and run Go backend binary for production
run-prod:
    cd {{BACKEND_DIR}} && go build -o app main.go && ./app

# ==== LITESTREAM ====

# Restore production database from S3 via Litestream
db-restore:
    cd {{BACKEND_DIR}} && ./scripts/litestream-restore.sh

# Restore production database to a custom path
db-restore-to path:
    cd {{BACKEND_DIR}} && ./scripts/litestream-restore.sh {{path}}

# ==== HELP ====

# List all available just commands
help:
    echo "🛠️  Available just commands:"
    just --summary

# Display OPENAI_API_KEY environment variable (for debugging)
show-env:
    echo "OPENAI_API_KEY: $OPENAI_API_KEY"
