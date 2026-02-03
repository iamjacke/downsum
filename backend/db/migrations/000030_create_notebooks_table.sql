-- +goose Up
-- +goose StatementBegin

-- Notebooks table - collection of content sources
CREATE TABLE IF NOT EXISTS notebooks (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vector_namespace TEXT NOT NULL UNIQUE,
    settings_json TEXT DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_notebooks_owner_id ON notebooks(owner_id);

-- Notebook sources table - content sources within a notebook
CREATE TABLE IF NOT EXISTS notebook_sources (
    id TEXT PRIMARY KEY,
    notebook_id TEXT NOT NULL REFERENCES notebooks(id) ON DELETE CASCADE,
    source_type TEXT NOT NULL, -- youtube, pdf, docx, txt, url
    input TEXT NOT NULL, -- URL, file path, etc.
    title TEXT,
    status TEXT NOT NULL DEFAULT 'pending', -- pending, processing, completed, failed, non_retryable
    content_id TEXT, -- Reference to processed content
    error_message TEXT,
    metadata_json TEXT DEFAULT '{}',
    added_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP,
    UNIQUE(notebook_id, source_type, input)
);

CREATE INDEX idx_notebook_sources_notebook_id ON notebook_sources(notebook_id);
CREATE INDEX idx_notebook_sources_status ON notebook_sources(status);
CREATE INDEX idx_notebook_sources_content_id ON notebook_sources(content_id);

-- Notebook content table - processed content for RAG
CREATE TABLE IF NOT EXISTS notebook_content (
    id TEXT PRIMARY KEY,
    notebook_id TEXT NOT NULL REFERENCES notebooks(id) ON DELETE CASCADE,
    source_id TEXT NOT NULL REFERENCES notebook_sources(id) ON DELETE CASCADE,
    source_type TEXT NOT NULL,
    title TEXT NOT NULL,

    -- Content stats
    char_count INTEGER DEFAULT 0,
    word_count INTEGER DEFAULT 0,
    chunk_count INTEGER DEFAULT 0,
    embedding_count INTEGER DEFAULT 0,

    -- Processing metadata
    language TEXT,
    summary_id TEXT,
    raw_content_path TEXT, -- Storage path for raw content

    -- Timestamps
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_notebook_content_notebook_id ON notebook_content(notebook_id);
CREATE INDEX idx_notebook_content_source_id ON notebook_content(source_id);

-- Notebook chunks table - chunks for RAG retrieval
CREATE TABLE IF NOT EXISTS notebook_chunks (
    id TEXT PRIMARY KEY,
    notebook_id TEXT NOT NULL REFERENCES notebooks(id) ON DELETE CASCADE,
    content_id TEXT NOT NULL REFERENCES notebook_content(id) ON DELETE CASCADE,
    chunk_index INTEGER NOT NULL,
    content TEXT NOT NULL,

    -- Position info
    start_char INTEGER,
    end_char INTEGER,
    page_number INTEGER, -- For PDFs
    start_time TEXT, -- For videos
    end_time TEXT,
    speaker TEXT, -- For transcripts

    -- Embedding reference
    embedding_id TEXT,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_notebook_chunks_notebook_id ON notebook_chunks(notebook_id);
CREATE INDEX idx_notebook_chunks_content_id ON notebook_chunks(content_id);
CREATE INDEX idx_notebook_chunks_embedding_id ON notebook_chunks(embedding_id);

-- Notebook summaries table - generated summaries
CREATE TABLE IF NOT EXISTS notebook_summaries (
    id TEXT PRIMARY KEY,
    notebook_id TEXT NOT NULL REFERENCES notebooks(id) ON DELETE CASCADE,
    content_id TEXT REFERENCES notebook_content(id) ON DELETE CASCADE, -- NULL for notebook-level summary

    summary_type TEXT NOT NULL, -- base, deep, custom
    summary TEXT NOT NULL,

    -- Generation metadata
    provider TEXT NOT NULL,
    model TEXT NOT NULL,
    language TEXT,
    token_count INTEGER DEFAULT 0,
    cost REAL DEFAULT 0,

    -- Request params for caching
    params_hash TEXT,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_notebook_summaries_notebook_id ON notebook_summaries(notebook_id);
CREATE INDEX idx_notebook_summaries_content_id ON notebook_summaries(content_id);
CREATE INDEX idx_notebook_summaries_params_hash ON notebook_summaries(params_hash);

-- Workflow instances table - track workflow executions
CREATE TABLE IF NOT EXISTS workflow_instances (
    id TEXT PRIMARY KEY,
    workflow_type TEXT NOT NULL, -- process_content, add_source, batch_add, query
    notebook_id TEXT REFERENCES notebooks(id) ON DELETE SET NULL,
    source_id TEXT,

    -- Status tracking
    status TEXT NOT NULL DEFAULT 'pending', -- pending, running, completed, failed, cancelled

    -- Input/Output (JSON)
    input_json TEXT,
    output_json TEXT,
    error_message TEXT,

    -- Timing
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE INDEX idx_workflow_instances_notebook_id ON workflow_instances(notebook_id);
CREATE INDEX idx_workflow_instances_status ON workflow_instances(status);
CREATE INDEX idx_workflow_instances_workflow_type ON workflow_instances(workflow_type);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS workflow_instances;
DROP TABLE IF EXISTS notebook_summaries;
DROP TABLE IF EXISTS notebook_chunks;
DROP TABLE IF EXISTS notebook_content;
DROP TABLE IF EXISTS notebook_sources;
DROP TABLE IF EXISTS notebooks;

-- +goose StatementEnd
