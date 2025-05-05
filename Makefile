WATCHER = fswatch -o frontend | xargs -n1 -I{} make build-ext

build-ext:
	cd frontend && npm run build
	cp frontend/dist/index.html extension/popup.html
	cp frontend/dist/style.css extension/style.css
	cp frontend/dist/script.js extension/script.js
	echo "✅ Extension built."

watch:
	make run & make build-ext && fswatch -o frontend | xargs -n1 -I{} make build-ext

# ==== CONFIG ====
EXT_DIR=extension
SRC_DIR=frontend
WATCHER = fswatch -o $(SRC_DIR) | xargs -n1 -I{} make frontend

# ==== TARGETS ====

# Установка зависимостей Python
install-deps:
	pip install pycryptodome requests

# Сборка Go-сервера
run:
	reflex -r '\.go$$' -s -- sh -c 'go run backend/main.go'

# ==== FRONTEND ====
.PHONY: frontend

frontend:
	cd $(SRC_DIR) && npm install && npm run build
	@echo "✅ Frontend built successfully."

watch-frontend:
	cd $(SRC_DIR) && npm run dev

# ==== COMBO ====

run-dev:
	@echo "🚀 Starting Go server + watching frontend..."
	@{ \
		$(MAKE) run & \
		$(MAKE) watch-frontend; \
	}

# (если хочешь вотчить по fswatch)
watch-ext:
	@echo "👁️ Watching $(SRC_DIR)... Press Ctrl+C to stop."
	@$(WATCHER)

# ==== EXTENSION COPY ====

.PHONY: ext

ext:
	@mkdir -p $(EXT_DIR)
	@cp $(SRC_DIR)/manifest.json $(EXT_DIR)/
	@cp $(SRC_DIR)/icon.png $(EXT_DIR)/
	@cp $(SRC_DIR)/style.css $(EXT_DIR)/style.css
	@cp $(SRC_DIR)/script.js $(EXT_DIR)/script.js
	@cp $(SRC_DIR)/popup.html $(EXT_DIR)/popup.html
	@echo "📦 Extension files built into $(EXT_DIR)/"

clean-ext:
	@rm -rf $(EXT_DIR)/*.html $(EXT_DIR)/*.js $(EXT_DIR)/*.css
	@echo "🧹 Extension build cleaned."
