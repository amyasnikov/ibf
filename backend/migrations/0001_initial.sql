-- +goose Up
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    is_superuser BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_username_uniq UNIQUE (username),
    CONSTRAINT users_email_uniq UNIQUE (email)
);

CREATE TABLE sessions (
    id VARCHAR(64) PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE teams (
    id BIGSERIAL PRIMARY KEY,
    short_name VARCHAR(8) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT teams_short_name_uniq UNIQUE (short_name)
);

CREATE TABLE team_users (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, team_id)
);

CREATE TABLE infras (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    executable VARCHAR(255) NOT NULL DEFAULT '',
    type VARCHAR(64) NOT NULL DEFAULT 'terraform',
    dedup_is_suffix BOOLEAN NOT NULL DEFAULT FALSE,
    dedup_length INTEGER NOT NULL DEFAULT 3,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT infras_team_name_uniq UNIQUE (team_id, name)
);

CREATE TABLE infra_tenants (
    id BIGSERIAL PRIMARY KEY,
    infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    deduplicator VARCHAR(255) NOT NULL,
    state JSONB NOT NULL DEFAULT '{}'::jsonb,
    granted_to BIGINT NULL REFERENCES teams(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT infra_tenants_infra_name_uniq UNIQUE (infra_id, name),
    CONSTRAINT infra_tenants_infra_deduplicator_uniq UNIQUE (infra_id, deduplicator)
);

CREATE TABLE jobs (
    id BIGSERIAL PRIMARY KEY,
    workflow VARCHAR NOT NULL,
    status VARCHAR NOT NULL,
    arguments JSONB NOT NULL DEFAULT '{}'::jsonb,
    logs JSONB NOT NULL DEFAULT '[]'::jsonb,
    started_at TIMESTAMPTZ NULL,
    finished_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE data_sources (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(64) NOT NULL,
    type_values JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_syncing BOOLEAN NOT NULL DEFAULT FALSE,
    last_sync_job_id BIGINT NULL REFERENCES jobs(id) ON DELETE SET NULL,
    CONSTRAINT data_sources_team_name_uniq UNIQUE (team_id, name)
);

CREATE TABLE provider_types (
    id BIGSERIAL PRIMARY KEY,
    infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    link VARCHAR(255) NOT NULL,
    version VARCHAR(128) NOT NULL,
    schema JSONB NOT NULL DEFAULT '{}'::jsonb,
    schema_is_syncing BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_sync_job_id BIGINT NULL REFERENCES jobs(id) ON DELETE SET NULL,
    CONSTRAINT provider_types_infra_name_uniq UNIQUE (infra_id, name),
    CONSTRAINT provider_types_infra_link_version_uniq UNIQUE (infra_id, link, version)
);

CREATE TABLE providers (
    id BIGSERIAL PRIMARY KEY,
    infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    provider_type_id BIGINT NOT NULL REFERENCES provider_types(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    values JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT providers_infra_name_uniq UNIQUE (infra_id, name)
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

CREATE TABLE block_templates (
    id BIGSERIAL PRIMARY KEY,
    infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    form_fields JSONB NOT NULL DEFAULT '[]'::jsonb,
    validator_type VARCHAR(64) NOT NULL,
    validator_file_id BIGINT NULL REFERENCES data_files(id),
    validation_context JSONB NOT NULL DEFAULT '{}'::jsonb,
    iac_data_source_id BIGINT NOT NULL REFERENCES data_sources(id),
    iac_path TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT block_templates_infra_name_uniq UNIQUE (infra_id, name)
);

CREATE TABLE dynamic_relations (
    id BIGSERIAL PRIMARY KEY,
    type VARCHAR(64) NOT NULL,
    requestor_id BIGINT NOT NULL,
    dependency_id BIGINT NOT NULL,
    CONSTRAINT dynamic_relations_type_requestor_dependency_uniq UNIQUE (type, requestor_id, dependency_id)
);

-- +goose Down
DROP TABLE IF EXISTS dynamic_relations;
DROP TABLE IF EXISTS block_templates;
DROP TABLE IF EXISTS data_files;
DROP TABLE IF EXISTS providers;
DROP TABLE IF EXISTS provider_types;
DROP TABLE IF EXISTS data_sources;
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS infra_tenants;
DROP TABLE IF EXISTS infras;
DROP TABLE IF EXISTS team_users;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
