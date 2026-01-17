-- +goose Up
CREATE TABLE IF NOT EXISTS youtube_tokens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL UNIQUE,
    access_token TEXT NOT NULL,
    refresh_token TEXT NOT NULL,
    token_type TEXT NOT NULL DEFAULT 'Bearer',
    expiry TIMESTAMP NOT NULL,
    scopes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_youtube_tokens_user_id ON youtube_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_youtube_tokens_expiry ON youtube_tokens(expiry);

-- +goose Down
DROP INDEX IF EXISTS idx_youtube_tokens_expiry;
DROP INDEX IF EXISTS idx_youtube_tokens_user_id;
DROP TABLE IF EXISTS youtube_tokens;
