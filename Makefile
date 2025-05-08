# ==== CONFIG ====

SRC_DIR := frontend
EXT_DIR := extension
BACKEND_DIR := backend
WATCHER := fswatch -o $(SRC_DIR) | xargs -n1 -I{} make build-extension

# ==== PYTHON DEPS ====

.PHONY: install-python-deps
install-python-deps:
	pip install pycryptodome requests
	@echo "🐍 Python dependencies installed."

# ==== FRONTEND ====

.PHONY: build-frontend
build-frontend:
	cd $(SRC_DIR) && npm install && npm run build
	@echo "✅ Frontend built successfully."

.PHONY: dev-frontend
dev-frontend:
	cd $(SRC_DIR) && npm run dev

# ==== EXTENSION ====

.PHONY: build-extension
build-extension:
	cd $(SRC_DIR) && npm run build
	@echo "🔌 Chrome Extension assets copied to $(EXT_DIR)/"

.PHONY: clean-extension
clean-extension:
	@rm -rf $(EXT_DIR)/*.html $(EXT_DIR)/*.js $(EXT_DIR)/*.css
	@echo "🧹 Extension build cleaned."

.PHONY: watch-extension
watch-extension:
	@echo "👀 Watching $(SRC_DIR)... Press Ctrl+C to stop."
	@$(WATCHER)

# ==== BACKEND ====

.PHONY: dev-backend
dev-backend:
	cd $(BACKEND_DIR) && go run .

.PHONY: watch-backend
watch-backend:
	cd $(BACKEND_DIR) && reflex -r '\.go$$' -s -- sh -c 'go run .'

# ==== COMBINED DEV ====

.PHONY: dev
dev:
	@echo "🚀 Starting local Go server + frontend watcher..."
	@{ \
		$(MAKE) watch-backend & \
		$(MAKE) dev-frontend; \
	}

# ==== PRODUCTION (RAILWAY) ====

.PHONY: build-prod
build-prod:
	@echo "🔧 Preparing production build for Railway..."
	$(MAKE) build-frontend
	@echo "🚢 Railway build ready. Make sure Dockerfile and railway.json are set up."

.PHONY: run-prod
run-prod:
	cd $(BACKEND_DIR) && go build -o app main.go && ./app

# ==== HELP ====

.PHONY: help
help:
	@echo "🛠️  Available make commands:"
	@echo "  make dev               - Start local dev server and frontend dev server"
	@echo "  make watch-backend     - Watch and reload Go backend"
	@echo "  make dev-frontend      - Start frontend in dev mode"
	@echo "  make build-frontend    - Build frontend for production"
	@echo "  make build-extension   - Build extension from frontend dist"
	@echo "  make clean-extension   - Clean extension files"
	@echo "  make build-prod        - Full Railway-ready build"
	@echo "  make run-prod          - Build and run backend binary"