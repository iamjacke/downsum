-- +goose Up
CREATE TABLE IF NOT EXISTS browser_tab_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    captured_at TIMESTAMP NOT NULL,
    source TEXT NOT NULL,
    tabs_json TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_browser_tab_snapshots_user_id
ON browser_tab_snapshots(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_browser_tab_snapshots_user_id;
DROP TABLE IF EXISTS browser_tab_snapshots;
