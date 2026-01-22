CREATE TABLE IF NOT EXISTS subtitles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    video_id TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    added_at TIMESTAMP NOT NULL,
    author TEXT,
    author_url TEXT,
    url TEXT NOT NULL,
    thumbnail TEXT,
    user_id TEXT,
    status TEXT NOT NULL DEFAULT 'pending',
    error TEXT NOT NULL DEFAULT '',
    rag_status TEXT DEFAULT 'pending',
    rag_processed_at TIMESTAMP,
    chunks_count INTEGER DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS subtitle_chunks (
    id TEXT PRIMARY KEY,
    subtitle_id INTEGER NOT NULL,
    chunk_index INTEGER NOT NULL,
    content TEXT NOT NULL,
    token_count INTEGER NOT NULL DEFAULT 0,
    start_time TEXT,
    end_time TEXT,
    speaker TEXT,
    embedding_id TEXT,
    chunk_summary TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (subtitle_id) REFERENCES subtitles(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_subtitle_chunks_subtitle_id ON subtitle_chunks(subtitle_id);
CREATE INDEX IF NOT EXISTS idx_subtitle_chunks_embedding_id ON subtitle_chunks(embedding_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_subtitle_chunks_unique ON subtitle_chunks(subtitle_id, chunk_index);

CREATE TABLE IF NOT EXISTS summary_tiers (
    id TEXT PRIMARY KEY,
    summary_id TEXT NOT NULL,
    tier_level INTEGER NOT NULL DEFAULT 1,
    focus_areas TEXT,
    content TEXT NOT NULL,
    citations TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (summary_id) REFERENCES summaries(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_summary_tiers_summary_id ON summary_tiers(summary_id);
CREATE INDEX IF NOT EXISTS idx_summary_tiers_tier_level ON summary_tiers(tier_level);

CREATE TABLE IF NOT EXISTS summary_params (
    id TEXT PRIMARY KEY,
    summary_id TEXT NOT NULL,
    params_hash TEXT NOT NULL,
    language TEXT NOT NULL DEFAULT 'en',
    model TEXT NOT NULL,
    provider TEXT NOT NULL,
    temperature REAL DEFAULT 0.7,
    max_tokens INTEGER DEFAULT 4000,
    focus_areas TEXT,
    include_timestamps INTEGER DEFAULT 0,
    include_topics INTEGER DEFAULT 0,
    include_action_items INTEGER DEFAULT 0,
    custom_instructions TEXT,
    tone_style TEXT DEFAULT 'formal',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (summary_id) REFERENCES summaries(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_summary_params_hash ON summary_params(params_hash);
CREATE INDEX IF NOT EXISTS idx_summary_params_summary_id ON summary_params(summary_id); 
