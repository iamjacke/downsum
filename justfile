set dotenv-load := true

# ==== CONFIG ====

SRC_DIR := "frontend"
EXT_DIR := "extension"
BACKEND_DIR := "backend"
VENV_DIR := ".venv"
PY := ".venv/bin/python"
UV := ".venv/bin/uv"

# ==== PYTHON & UV ====

init-venv:
    python3 -m venv {{VENV_DIR}}
    {{PY}} -m pip install --upgrade pip
    {{PY}} -m pip install uv
    echo "✅ Virtual environment and uv installed."

install-python-deps:
    {{UV}} pip install pycryptodome requests youtube-transcript-api
    echo "🐍 Python dependencies installed via uv."

activate-venv:
    echo "Run this to activate the venv:"
    echo "source {{VENV_DIR}}/bin/activate"

# ==== DEPENDENCIES ====

ensure-yt-dlp:
    if ! command -v yt-dlp >/dev/null 2>&1; then \
      echo "yt-dlp not found, installing..."; \
      {{UV}} -m pip install --user -U yt-dlp || brew install yt-dlp || sudo apt install yt-dlp -y || apt install yt-dlp -y; \
      echo "✅ yt-dlp installed."; \
    else \
      echo "✅ yt-dlp already installed."; \
    fi

# ==== FRONTEND ====
build-frontend: ensure-yt-dlp
    cd {{SRC_DIR}} && npm cache clean --force && npm install && npm run build
    echo "✅ Frontend built successfully."

dev-frontend:
    cd {{SRC_DIR}} && npm run dev

# ==== EXTENSION ====

build-extension:
    cd {{SRC_DIR}} && npm run build && npm run build-ext
    echo "🔌 Chrome Extension assets copied to {{EXT_DIR}}/"

clean-extension:
    rm -rf {{EXT_DIR}}/*.html {{EXT_DIR}}/*.js {{EXT_DIR}}/*.css
    echo "🧹 Extension build cleaned."

watch-extension:
    echo "👀 Watching {{SRC_DIR}}... Press Ctrl+C to stop."
    fswatch -o {{SRC_DIR}} | xargs -n1 -I{} just build-extension

# ==== BACKEND ====

backend-test: 
    cd {{BACKEND_DIR}} && go test ./...

ensure-air:
    if ! command -v air >/dev/null 2>&1; then \
      echo "air not found, installing..."; \
      go install github.com/air-verse/air@latest; \
      echo "✅ air installed."; \
    else \
      echo "✅ air already installed."; \
    fi

ensure-swag:
    if ! command -v swag >/dev/null 2>&1; then \
      echo "swag not found, installing..."; \
      go install github.com/swaggo/swag/cmd/swag@latest; \
      echo "✅ swag installed."; \
    else \
      echo "✅ swag already installed."; \
    fi

generate-swagger: ensure-swag
    cd {{BACKEND_DIR}} && swag init -g main.go -o docs

dev-backend: ensure-yt-dlp
    cd {{BACKEND_DIR}} && go run ./cmd/server

watch-backend: ensure-air
    cd {{BACKEND_DIR}} && ENV=DEV air -c .air.toml

# ==== COMBINED DEV ====

dev: ensure-yt-dlp
    echo "🚀 Starting local Go server + frontend watcher..."
    just watch-backend &
    just dev-frontend

# ==== PRODUCTION ====

build-prod:
    echo "🔧 Preparing production build for Railway..."
    just build-frontend
    echo "🚢 Railway build ready. Make sure Dockerfile and railway.json are set up."

run-prod:
    cd {{BACKEND_DIR}} && go build -o app main.go && ./app

# ==== HELP ====

help:
    echo "🛠️  Available just commands:"
    just --summary

show-env:
    echo "OPENAI_API_KEY: $OPENAI_API_KEY"		
