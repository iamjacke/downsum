WATCHER = fswatch -o $(SRC_DIR) | xargs -n1 -I{} make ext

run-dev:
	@echo "🚀 Starting server and watching frontend..."
	@{ \
		$(MAKE) run & \
		$(MAKE) watch-ext; \
	}

watch-ext:
	@echo "👁️ Watching $(SRC_DIR)... Press Ctrl+C to stop."
	@$(WATCHER)

run:
	go run backend/main.go

install-deps:
	pip install pycryptodome requests

EXT_DIR=extension
SRC_DIR=frontend

ext:
	@mkdir -p $(EXT_DIR)
	@cp $(SRC_DIR)/index.html $(EXT_DIR)/popup.html
	@cp $(SRC_DIR)/style.css $(EXT_DIR)/style.css
	@cp $(SRC_DIR)/script.js $(EXT_DIR)/script.js
	@echo "✅ Extension files built into $(EXT_DIR)/"

clean-ext:
	@rm -rf $(EXT_DIR)/popup.html $(EXT_DIR)/popup.css $(EXT_DIR)/popup.js
	@echo "🧹 Extension build cleaned."

