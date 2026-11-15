-- +goose Up
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    is_superuser BOOLEAN NOT NULL DEFAULT FALSE,
    identity_source VARCHAR(64) NOT NULL default 'local',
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

CREATE TABLE api_tokens (
    id BIGINT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    token_hash BYTEA NOT NULL,
    allow_write BOOLEAN NOT NULL DEFAULT FALSE,
    allow_workflows BOOLEAN NOT NULL DEFAULT FALSE,
    allow_apply BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_api_tokens_user_id ON api_tokens(user_id);

CREATE TABLE teams (
    id BIGSERIAL PRIMARY KEY,
    short_name VARCHAR(50) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    identity_source varchar(64) NOT NULL DEFAULT 'local',
    external_id TEXT NOT NULL DEFAULT '',
    allow_create_infra BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT teams_short_name_uniq UNIQUE (short_name)
);

CREATE UNIQUE INDEX teams_external_identity_uniq
    ON teams (identity_source, external_id)
    WHERE external_id <> '';

CREATE TABLE settings (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    ldap JSONB NOT NULL DEFAULT '{}'::jsonb
);

INSERT INTO settings DEFAULT VALUES;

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
    dedup_length INTEGER NOT NULL DEFAULT 3,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT infras_team_name_uniq UNIQUE (team_id, name)
);

CREATE TABLE jobs (
    id BIGSERIAL PRIMARY KEY,
    workflow VARCHAR NOT NULL,
    status VARCHAR NOT NULL,
    river_job_id BIGINT NOT NULL UNIQUE,
    arguments JSONB NOT NULL DEFAULT '{}'::jsonb,
    output JSONB NOT NULL DEFAULT '{}'::jsonb,
    logs JSONB NOT NULL DEFAULT '[]'::jsonb,
    started_by VARCHAR(255) NOT NULL,
    owner_teams BIGINT[] NOT NULL,
    started_at TIMESTAMPTZ NULL,
    finished_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE provider_types (
    id BIGSERIAL PRIMARY KEY,
    infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    link VARCHAR(255) NOT NULL,
    version VARCHAR(128) NOT NULL,
    schema JSONB NOT NULL DEFAULT '{}'::jsonb,
    secret_overrides TEXT[] NOT NULL DEFAULT '{}',
    locked_by_job_id BIGINT NULL REFERENCES jobs(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT provider_types_infra_name_uniq UNIQUE (infra_id, name),
    CONSTRAINT provider_types_infra_link_version_uniq UNIQUE (infra_id, link, version)
);

CREATE TABLE providers (
    id BIGSERIAL PRIMARY KEY,
    infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    -- deferred because an infra delete cascades to both tables in an undefined order; the provider type
    -- repository makes it IMMEDIATE when deleting a provider type
    provider_type_id BIGINT NOT NULL CONSTRAINT providers_provider_type_id_fkey REFERENCES provider_types(id)
        DEFERRABLE INITIALLY DEFERRED,
    name VARCHAR(255) NOT NULL,
    values JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT providers_infra_name_uniq UNIQUE (infra_id, name)
);

CREATE TABLE infra_scopes (
    id BIGSERIAL PRIMARY KEY,
    infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    deduplicator VARCHAR(255) NOT NULL,
    state JSONB NOT NULL DEFAULT '{}'::jsonb,
    granted_to BIGINT NULL REFERENCES teams(id) ON DELETE SET NULL,
    default_provider_id BIGINT NULL REFERENCES providers(id) ON DELETE SET NULL,
    locked_by_job_id BIGINT NULL REFERENCES jobs(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT infra_scopes_infra_name_uniq UNIQUE (infra_id, name),
    CONSTRAINT infra_scopes_infra_deduplicator_uniq UNIQUE (infra_id, deduplicator),
    -- target of the composite FK blocks (scope_id, infra_id)
    CONSTRAINT infra_scopes_id_infra_uniq UNIQUE (id, infra_id)
);

CREATE INDEX infra_scopes_granted_to_idx
    ON infra_scopes (granted_to)
    WHERE granted_to IS NOT NULL;

-- providers recorded in the scope's IaC state; they must stay configured until their resources are destroyed
CREATE TABLE infra_scope_providers (
    scope_id BIGINT NOT NULL REFERENCES infra_scopes(id) ON DELETE CASCADE,
    -- deferred because an infra delete cascades to both scopes and providers in an undefined order; the provider
    -- repository makes it IMMEDIATE when deleting a provider
    provider_id BIGINT NOT NULL CONSTRAINT infra_scope_providers_provider_id_fkey REFERENCES providers(id)
        DEFERRABLE INITIALLY DEFERRED,
    PRIMARY KEY (scope_id, provider_id)
);

CREATE INDEX infra_scope_providers_provider_id_idx
    ON infra_scope_providers (provider_id);

CREATE TABLE data_sources (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(64) NOT NULL,
    type_values JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    locked_by_job_id BIGINT NULL REFERENCES jobs(id) ON DELETE SET NULL,
    CONSTRAINT data_sources_team_name_uniq UNIQUE (team_id, name)
);

CREATE TABLE data_files (
    id BIGSERIAL PRIMARY KEY,
    data_source_id BIGINT NOT NULL REFERENCES data_sources(id) ON DELETE CASCADE,
    path TEXT NOT NULL,
    data BYTEA NOT NULL,
    checksum VARCHAR(32) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT data_files_data_source_id_path_uniq UNIQUE (data_source_id, path)
);

CREATE INDEX data_files_data_source_id_created_at_idx
    ON data_files (data_source_id, created_at DESC);

CREATE TABLE infra_data_sources (
    infra_id       BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    data_source_id BIGINT NOT NULL REFERENCES data_sources(id) ON DELETE CASCADE,
    ref_count      INT NOT NULL CHECK (ref_count > 0),
    PRIMARY KEY (infra_id, data_source_id)
);

CREATE INDEX infra_data_sources_data_source_id_idx
    ON infra_data_sources (data_source_id);

CREATE TABLE block_templates (
    id BIGSERIAL PRIMARY KEY,
    infra_id BIGINT NOT NULL REFERENCES infras(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    form_fields JSONB NOT NULL DEFAULT '[]'::jsonb,
    validator_type VARCHAR(64) NOT NULL,
    validator_data_source BIGINT NULL CONSTRAINT block_templates_validator_data_source_fkey REFERENCES data_sources(id) ON DELETE RESTRICT,
    validator_path TEXT NOT NULL DEFAULT '',
    validator_context JSONB NOT NULL DEFAULT '{}'::jsonb,
    iac_data_source_id BIGINT NOT NULL CONSTRAINT block_templates_iac_data_source_id_fkey REFERENCES data_sources(id) ON DELETE RESTRICT,
    iac_path TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT block_templates_infra_name_uniq UNIQUE (infra_id, name),
    -- target of the composite FK blocks (block_template_id, infra_id)
    CONSTRAINT block_templates_id_infra_uniq UNIQUE (id, infra_id)
);

CREATE TABLE blocks (
    id BIGSERIAL PRIMARY KEY,
    owner_managed BOOLEAN NOT NULL DEFAULT FALSE,
    name VARCHAR(255) NOT NULL,
    infra_id BIGINT NOT NULL,
    scope_id BIGINT NOT NULL,
    block_template_id BIGINT NOT NULL,
    values JSONB NOT NULL DEFAULT '{}'::jsonb,
    outputs JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(32) NOT NULL DEFAULT 'new',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT blocks_scope_name_uniq UNIQUE (scope_id, name),
    -- composite keys guarantee that a block, its scope and its template belong to the same infra
    CONSTRAINT blocks_scope_fkey FOREIGN KEY (scope_id, infra_id)
        REFERENCES infra_scopes (id, infra_id) ON DELETE CASCADE,
    -- deferred because an infra delete cascades to both blocks and block templates in one statement; the block
    -- template repository makes it IMMEDIATE when deleting a template, so a template used by a block cannot be deleted
    CONSTRAINT blocks_block_template_fkey FOREIGN KEY (block_template_id, infra_id)
        REFERENCES block_templates (id, infra_id) DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX blocks_infra_name_idx ON blocks (infra_id, name);

CREATE TABLE saved_filters (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(40) NOT NULL,
    scope_id BIGINT NULL REFERENCES infra_scopes(id) ON DELETE CASCADE,
    belongs_to_owner BOOLEAN NOT NULL,
    weight SMALLINT NOT NULL,
    filters JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT saved_filters_scope_name_uniq UNIQUE (scope_id, name)
);

CREATE INDEX saved_filters_scope_weight_name_idx
    ON saved_filters (scope_id, weight, name);

CREATE TABLE dynamic_relations (
    id BIGSERIAL PRIMARY KEY,
    type VARCHAR(64) NOT NULL,
    src_block_template_id BIGINT NULL REFERENCES block_templates(id) ON DELETE CASCADE,
    src_block_id BIGINT NULL REFERENCES blocks(id) ON DELETE CASCADE,
    dst_block_template_id BIGINT NULL REFERENCES block_templates(id) ON DELETE CASCADE,
    dst_block_id BIGINT NULL REFERENCES blocks(id) ON DELETE CASCADE,
    -- deferred for the same reason as infra_scope_providers_provider_id_fkey; the provider repository makes it IMMEDIATE
    dst_provider_id BIGINT NULL CONSTRAINT dynamic_relations_dst_provider_id_fkey REFERENCES providers(id)
        DEFERRABLE INITIALLY DEFERRED,
    dst_provider_type_id BIGINT NULL REFERENCES provider_types(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX dynamic_relations_block_block_uniq
    ON dynamic_relations (src_block_id, dst_block_id)
    WHERE type = 'block-block';

CREATE UNIQUE INDEX dynamic_relations_block_provider_uniq
    ON dynamic_relations (src_block_id, dst_provider_id)
    WHERE type = 'block-provider';

CREATE UNIQUE INDEX dynamic_relations_blocktemplate_blocktemplate_uniq
    ON dynamic_relations (src_block_template_id, dst_block_template_id)
    WHERE type = 'blocktemplate-blocktemplate';

CREATE UNIQUE INDEX dynamic_relations_blocktemplate_providertype_uniq
    ON dynamic_relations (src_block_template_id, dst_provider_type_id)
    WHERE type = 'blocktemplate-providertype';

CREATE INDEX dynamic_relations_dst_block_id_idx
    ON dynamic_relations (dst_block_id)
    WHERE dst_block_id IS NOT NULL;

CREATE INDEX dynamic_relations_dst_block_template_id_idx
    ON dynamic_relations (dst_block_template_id)
    WHERE dst_block_template_id IS NOT NULL;

CREATE INDEX dynamic_relations_dst_provider_id_idx
    ON dynamic_relations (dst_provider_id)
    WHERE dst_provider_id IS NOT NULL;

CREATE INDEX dynamic_relations_dst_provider_type_id_idx
    ON dynamic_relations (dst_provider_type_id)
    WHERE dst_provider_type_id IS NOT NULL;

CREATE TABLE audit_entries (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    actor_id BIGINT NOT NULL,
    actor_name TEXT NOT NULL,
    object_type VARCHAR(64) NOT NULL,
    object_id BIGINT NOT NULL,
    object_name TEXT NOT NULL,
    context_name TEXT NOT NULL,
    context_scope BIGINT NULL REFERENCES infra_scopes(id) ON DELETE SET NULL,
    context_infra BIGINT NULL REFERENCES infras(id) ON DELETE SET NULL,
    context_team BIGINT NULL REFERENCES teams(id) ON DELETE SET NULL,
    context_datasource BIGINT NULL REFERENCES data_sources(id) ON DELETE SET NULL,
    action VARCHAR(16) NOT NULL,
    job_name VARCHAR(64),
    job_id BIGINT,
    details JSONB NOT NULL,
    owner_teams BIGINT[] NOT NULL
);

CREATE INDEX audit_entries_created_at_idx ON audit_entries (created_at DESC);
CREATE INDEX audit_entries_actor_id_idx ON audit_entries (actor_id);
CREATE INDEX audit_entries_context_scope_idx ON audit_entries (context_scope) WHERE context_scope IS NOT NULL;
CREATE INDEX audit_entries_context_infra_idx ON audit_entries (context_infra) WHERE context_infra IS NOT NULL;
CREATE INDEX audit_entries_context_team_idx ON audit_entries (context_team) WHERE context_team IS NOT NULL;
CREATE INDEX audit_entries_context_datasource_idx ON audit_entries (context_datasource) WHERE context_datasource IS NOT NULL;
CREATE INDEX audit_entries_object_idx ON audit_entries (object_type, object_id);

-- +goose Down
DROP TABLE IF EXISTS audit_entries;
DROP TABLE IF EXISTS api_tokens;
DROP TABLE IF EXISTS dynamic_relations;
DROP TABLE IF EXISTS blocks;
DROP TABLE IF EXISTS block_templates;
DROP TABLE IF EXISTS infra_data_sources;
DROP TABLE IF EXISTS data_files;
DROP TABLE IF EXISTS infra_scope_providers;
DROP TABLE IF EXISTS infra_scopes;
DROP TABLE IF EXISTS providers;
DROP TABLE IF EXISTS provider_types;
DROP TABLE IF EXISTS data_sources;
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS infras;
DROP TABLE IF EXISTS team_users;
DROP TABLE IF EXISTS teams;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
