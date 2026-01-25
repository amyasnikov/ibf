-- +goose Up
CREATE TABLE data_sources (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(64) NOT NULL,
    type_values JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT data_sources_name_uniq UNIQUE (name)
);

CREATE TABLE data_files (
    id BIGSERIAL PRIMARY KEY,
    data_source_id BIGINT NOT NULL REFERENCES data_sources(id) ON DELETE CASCADE,
    path TEXT NOT NULL,
    data BYTEA NOT NULL,
    checksum VARCHAR(32) NOT NULL,
    is_used BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT data_files_data_source_id_path_uniq UNIQUE (data_source_id, path)
);

CREATE INDEX data_files_data_source_id_created_at_idx
    ON data_files (data_source_id, created_at DESC);

CREATE TABLE jobs (
    id BIGSERIAL PRIMARY KEY,
    workflow VARCHAR NOT NULL,
    status VARCHAR NOT NULL,
    arguments JSONB NOT NULL DEFAULT '{}'::jsonb,
    logs JSONB NOT NULL DEFAULT '[]'::jsonb,
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS data_files;
DROP TABLE IF EXISTS data_sources;
